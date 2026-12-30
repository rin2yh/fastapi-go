//go:build !arm64 && !amd64

package p112

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p111"
	"unsafe"
)

func Fn1012(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	b6 = *(*int64)(unsafe.Add(a, uint32(bo)+uint32(_consts[0])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 79457
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 106664
	bx = m.G16
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_Format(m, by, D+106044, b)
	a = m.M
b:
	bm = m.G1
	Fn780(m, bm+79421, 561, bm+2244)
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
	Fn780(m, aj+79421, 563, aj+2244)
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
	af = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[1])))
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
	bq = Fn927(m, l3, l1+l2<<2, b+56, U, b+52, l2, S, bp+79457, U)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 79457
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 106664
	br = m.G16
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, B+106044, b+32)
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
	Fn780(m, bf+79421, Q, bf+2244)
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
	bB = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[2])))
	W = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[3])))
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
	Fn780(m, a7+79421, I, a7+2244)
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
	bD = m.G20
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
	ar = Fn783(m, W)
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
	aV = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[4])))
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
	Fn780(m, aT+79421, 564, aT+2244)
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
	bG = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[2])))
	X = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[5])))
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
	aB = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[1])))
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
	aQ = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[1])))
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
	bI = m.G20
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_GivenExceptionMatches(m, az, bJ)
	a = m.M
	if bK == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aa:
	aA = Fn783(m, X)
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
	bQ = m.G32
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
	aJ = Fn772(m, x, aH, aI)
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
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[6])))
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
	aZ = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[4])))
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
	F = Fn1000(m, n, o, 0)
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
func Fn1749(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ag, d, p, f, q, ah, ai, aj, r, ak, al, b, s, t, c, u int32
	var am, an, ao, v, ap, h, aq, ar, as, w, at, x, y, au, av, aw int32
	var ax, z, A, ay, B, C, az, D, aA, E, aB, F, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, k, aM, G, aN, H, I, J, aO, K, L int32
	var aP, aQ, N, aR, O, P, aS, aT, Q, aU, R, S, T, aV, aW, U int32
	var V, aX, W, aY, X, aZ, Y, a0, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var a9, e, Z, ba, aa, ab, ac, i, j, l, ad, g int32
	var bb, bc, ae, n, bd, af, o, be float64
	_, _, _, _ = aj, ao, aK, a8
	ag = m.G0
	d = ag - 80
	m.G0 = d
	p = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	f = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if f != 0 {
		goto q
	}
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = q + 46261
	ah = m.G17
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, q+67147, d)
	a = m.M
d:
	ac = m.G1
	Fn1659(m, ac+4383, 137, ac+2352)
	a = m.M
	g = 0
b:
	m.G0 = d + 80
	return g
l:
	if 1073741823 < l {
		g = j
		goto b
	}
	ad = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	if ad != 0 {
		g = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	g = j
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	j = b
	l = i
	goto l
q:
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < r {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = r + 1
r:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = l1
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = f
	b = m.Env.PyObject_VectorcallMethod(m, al, d+72, int32(-2147483646), int32(0))
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto m
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	if b == 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if c != 0 {
		goto s
	}
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = u + 46261
	am = m.G17
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, u+67147, d+16)
	a = m.M
c:
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aa {
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	if ab != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto d
s:
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ap = m.G25
	if v != ap {
		goto t
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = m.G25
	if h != aq {
		goto u
	}
	bb = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bc = *(*float64)(unsafe.Add(a, uint32(b)+8))
	ar = m.Env.PyFloat_FromDouble(m, base.F64_add(bb, bc))
	a = m.M
	e = ar
a:
	if e == 0 {
		goto c
	}
	Z = e
v:
	ba = *(*int32)(unsafe.Add(a, uint32(b)))
	j = Z
	l = ba
	goto l
t:
	aL = m.G27
	if v != aL {
		goto w
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = m.G27
	if k != aM {
		goto x
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(G) {
		goto y
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	H = aN * (1 - G&3)
	if H != 0 {
		goto z
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if I < 1073741824 {
		T = I
		goto n
	}
o:
	Z = c
	goto v
u:
	as = m.G27
	if h != as {
		goto A
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(w) {
		goto B
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+12))
	x = at * (1 - w&3)
	if x != 0 {
		goto C
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if y <= 1073741823 {
		goto D
	}
	g = b
	goto b
A:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if aw&1 == 0 {
		goto h
	}
	ax = m.G25
	z = *(*int32)(unsafe.Add(a, uint32(ax)+48))
	if z == 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if A == 0 {
		goto h
	}
	ay = m.T0[A].(func(*base.Module, int32, int32) int32)(m, b, c)
	a = m.M
	e = ay
	goto a
i:
	bd = *(*float64)(unsafe.Add(a, uint32(b)+8))
	av = m.Env.PyFloat_FromDouble(m, base.F64_add(n, bd))
	a = m.M
	e = av
	goto a
B:
	ae = m.Env.PyLong_AsDouble(m, c)
	a = m.M
	if base.F64_ne(ae, float64(-1)) != 0 {
		n = ae
		goto i
	}
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au != 0 {
		goto c
	}
	n = float64(-1)
	goto i
C:
	n = base.F64_convert_i32_s(x)
	goto i
D:
	i = y + 1
	goto g
h:
	B = *(*int32)(unsafe.Add(a, uint32(h)+48))
	if B == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if C == 0 {
		goto e
	}
	az = m.G39
	D = m.T0[C].(func(*base.Module, int32, int32) int32)(m, b, c)
	a = m.M
	if az != D {
		e = D
		goto a
	}
	aA = m.G39
	E = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < E {
		goto e
	}
	aB = m.G39
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = F
	if F != 0 {
		goto e
	}
	aC = m.G39
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = 43
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aG
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = aE
	aH = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = d + 72
	aI = m.G16
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, aH+106444, d+32)
	a = m.M
	goto c
w:
	a9 = m.Env.PyNumber_Add(m, b, c)
	a = m.M
	e = a9
	goto a
j:
	U = *(*int32)(unsafe.Add(a, uint32(k)+48))
	if U == 0 {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if V == 0 {
		goto f
	}
	aX = m.G39
	W = m.T0[V].(func(*base.Module, int32, int32) int32)(m, b, c)
	a = m.M
	if aX != W {
		e = W
		goto a
	}
	aY = m.G39
	X = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < X {
		goto f
	}
	aZ = m.G39
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = Y
	if Y != 0 {
		goto f
	}
	a0 = m.G39
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = 43
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = a4
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = a2
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = d + 72
	a6 = m.G16
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, a5+106444, d+48)
	a = m.M
	goto c
k:
	be = *(*float64)(unsafe.Add(a, uint32(c)+8))
	aW = m.Env.PyFloat_FromDouble(m, base.F64_add(o, be))
	a = m.M
	e = aW
	goto a
E:
	af = m.Env.PyLong_AsDouble(m, b)
	a = m.M
	if base.F64_ne(af, float64(-1)) != 0 {
		o = af
		goto k
	}
	aV = m.Env.PyErr_Occurred(m)
	a = m.M
	if aV != 0 {
		goto c
	}
	o = float64(-1)
	goto k
F:
	o = base.F64_convert_i32_s(R)
	goto k
n:
	*(*int32)(unsafe.Add(a, uint32(c))) = T + 1
	goto o
x:
	aT = m.G25
	if k != aT {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(Q) {
		goto E
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+12))
	R = aU * (1 - Q&3)
	if R != 0 {
		goto F
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= S {
		goto o
	}
	T = S
	goto n
p:
	aR = m.G27
	O = *(*int32)(unsafe.Add(a, uint32(aR)+48))
	if O == 0 {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if P == 0 {
		goto j
	}
	aS = m.T0[P].(func(*base.Module, int32, int32) int32)(m, b, c)
	a = m.M
	e = aS
	goto a
y:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aQ&1 == 0 {
		goto p
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if N <= 1073741823 {
		goto G
	}
	g = b
	goto b
z:
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(J) {
		goto p
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	K = aO * (1 - J&3)
	if K != 0 {
		goto H
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	if L <= 1073741823 {
		goto I
	}
	g = b
	goto b
H:
	aP = m.Env.PyLong_FromSsize_t(m, K+H)
	a = m.M
	e = aP
	goto a
I:
	i = L + 1
	goto g
G:
	i = N + 1
	goto g
}
func Fn2405(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	b3 = *(*int64)(unsafe.Add(a, uint32(bh)+uint32(_consts[8])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = B + 41212
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B + 106664
	bp = m.G16
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, B+106044, b+48)
	a = m.M
a:
	bf = m.G1
	Fn2266(m, bf+41177, 329, bf+777)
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
	Fn2266(m, ba+41177, 331, ba+777)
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
	Fn2266(m, a7+41177, 331, a7+777)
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
	bZ = Fn2359(m)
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
	a4 = 29040
J:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a3 + a4
	b0 = m.G34
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, a3+55209, b+32)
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
	Fn2266(m, aX+41177, 331, aX+777)
	a = m.M
	goto g
j:
	bv = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[11])))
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
	bs = m.G20
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_GivenExceptionMatches(m, Z, bt)
	a = m.M
	if bu == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	aa = Fn2273(m, I)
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
	bn = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[9])))
	I = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[10])))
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
	bj = Fn2356(m, l3, l1+l2<<2, b+104, H, b+100, l2, F, bi+41212, H)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z + 41212
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = z + 106664
	bk = m.G16
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, z+106044, b+80)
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
	bA = m.G32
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
	c = Fn2257(m, t, aj, ak, al)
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
	bB = m.G13
	if aq == bB {
		goto V
	}
	bC = m.G11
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
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[12])))
	if bP == 0 {
		goto C
	}
	bQ = m.G26
	if f == bQ {
		goto D
	}
	bR = m.G14
	if f == bR {
		goto D
	}
	bS = m.G5
	if f != bS {
		goto Y
	}
D:
	bT = m.G26
	aP = base.B2i32(f == bT)
Z:
	if aP == 0 {
		goto C
	}
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[13])))
	bW = m.G12
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	Fn2299(m, bX, bV, 0)
	a = m.M
aa:
	aQ = m.G1
	Fn2266(m, aQ+41177, 332, aQ+777)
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
	bF = m.G34
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, bE+106128, b)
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
	ay = 29040
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ax + ay
	bI = m.G34
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, ax+55209, b+16)
	a = m.M
	goto d
ai:
	ay = 106664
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
	bN = Fn2357(m, bM)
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
	a4 = 106664
	goto J
}
func Fn4598(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, bl, b, bm, S, ag, bn, bo, f, ah, bp, bq, br, bs, bt, T int32
	var bu, bv, bw, bx, ai, aj, by, ak, bz, al, bA, bB, k, bC, bD, bE int32
	var bF, am, an, C, bG, bH, bI, ao, ap, aq, bJ, ar, bK, as, bL, bM int32
	var l, at, au, bN, bO, av, aw, U, ax, ay, az, aA, aB, c, bP, aC int32
	var bQ, aD, bR, bS, e, bT, bU, bV, bW, aE, aF, r, aG, aH, n, t int32
	var V, d, aI, bX, bY, aJ, aK, aL, D, bZ, aM, b0, E, F, W, G int32
	var aN, h, H, u, j, i, b1, b2, aO, b3, X, aP, Y, aQ, Z, aR int32
	var aa, aS, aT, b4, b5, b6, aU, aV, aW, aX, s, g, aY, aZ, a0, b7 int32
	var b8, a1, I, a2, b9, ca, cb, cc, a3, J, a4, a5, a6, a7, a8, K int32
	var L, N, ab, a9, v, w, x, y, ba, bb, O, z, A, bc, bd, ac int32
	var cd, ad, P, Q, ae, be, o, p, bf, bg, bh, q, R, bi, bj, bk int32
	var B int32
	var ce int64
	_, _, _ = bt, bx, bI
	af = 0
	bl = m.G0
	b = bl - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	bm = m.G1
	ce = *(*int64)(unsafe.Add(a, uint32(bm)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ce
	if l3 == af {
		goto p
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S < 0 {
		goto a
	}
	if S == 0 {
		goto p
	}
	if l2 != 0 {
		goto q
	}
	ag = 0
	bn = m.G1
	bo = Fn4584(m, l3, l1+l2<<2, b+72, b+68, ag, S, bn+25809)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bo < ag {
		goto J
	}
	if f != 0 {
		goto K
	}
	ah = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ah + 25809
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bq
	br = m.G16
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, ah+96156, b+48)
	a = m.M
a:
	bk = m.G1
	Fn4497(m, bk+25781, 76, bk+1938)
	a = m.M
	B = 0
f:
	m.G0 = b + 80
	return B
d:
	R = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if R == 0 {
		B = q
		goto f
	}
	bi = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bi {
		B = q
		goto f
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bj
	if bj != 0 {
		B = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	B = q
	goto f
g:
	bh = m.G1
	Fn4497(m, bh+25781, 78, bh+1938)
	a = m.M
	q = 0
	goto d
e:
	if p == 0 {
		q = o
		goto d
	}
	bf = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bf {
		q = o
		goto d
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bg
	if bg != 0 {
		q = o
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	q = o
	goto d
r:
	if 1073741823 < ad {
		o = P
		p = Q
		goto e
	}
	be = ad + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = be
	if be != 0 {
		o = P
		p = Q
		goto e
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	o = P
	p = Q
	goto e
s:
	cd = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = cd
	P = 0
	Q = bd
	ae = ac
	goto r
h:
	bc = m.G1
	Fn4497(m, bc+25781, O, bc+1938)
	a = m.M
	if A != 0 {
		bd = z
		ac = A
		goto s
	}
	o = 0
	p = z
	goto e
j:
	ba = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ba {
		O = v
		z = w
		A = y
		goto h
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bb
	if bb != 0 {
		O = v
		z = w
		A = y
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	O = v
	z = w
	A = y
	goto h
t:
	v = a9
	w = g
	x = h
	y = c
	goto j
k:
	a9 = 83
	goto t
l:
	ab = 0
	if L == ab {
		O = K
		z = ab
		A = N
		goto h
	}
	v = K
	w = ab
	x = L
	y = N
	goto j
u:
	ap = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ap {
		goto v
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aq
	if aq != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	if ao == 0 {
		goto L
	}
	bJ = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[15])))
	bK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bK)+72))
	if as == 0 {
		goto M
	}
	bL = m.T0[as].(func(*base.Module, int32, int32) int32)(m, f, ar)
	a = m.M
	l = bL
N:
	if l == 0 {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < at {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = at + 1
O:
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = au
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	av = m.Env.PyObject_VectorcallMethod(m, bO, b+72, int32(-2147483647), au)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aw {
		goto m
	}
	U = aw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		ay = U
		goto P
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ax {
		goto m
	}
	ay = ax
P:
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = az
	if az != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	if av != 0 {
		c = av
		goto w
	}
	goto g
q:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C + 25809
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C + 29040
	bG = m.G16
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, C+106044, b+16)
	a = m.M
	goto a
K:
	by = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[15])))
	bz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bz)+72))
	if al == 0 {
		goto Q
	}
	bA = m.T0[al].(func(*base.Module, int32, int32) int32)(m, f, ak)
	a = m.M
	k = bA
R:
	if k == 0 {
		goto g
	}
	bC = m.G26
	if k == bC {
		goto x
	}
	bD = m.G14
	if k == bD {
		goto x
	}
	bE = m.G5
	if k != bE {
		goto S
	}
x:
	bF = m.G26
	ao = base.B2i32(k == bF)
	goto u
J:
	if f == 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
p:
	if l2 != 0 {
		goto q
	}
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 25809
	bu = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bu
	bv = m.G16
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, T+96156, b)
	a = m.M
	goto a
Q:
	bB = m.Env.PyObject_GetAttr(m, f, ak)
	a = m.M
	k = bB
	goto R
S:
	am = 0
	an = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if am <= an {
		ao = an
		goto u
	}
	K = 78
	L = k
	N = am
	goto l
w:
	bP = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[18])))
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bQ)+72))
	if aD == 0 {
		goto T
	}
	bR = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, f, aC)
	a = m.M
	e = bR
U:
	if e == 0 {
		goto y
	}
	bT = m.G26
	if e == bT {
		goto z
	}
	bU = m.G14
	if e == bU {
		goto z
	}
	bV = m.G5
	if e != bV {
		goto V
	}
z:
	bW = m.G26
	aF = base.B2i32(e == bW)
W:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if aF != 0 {
		goto X
	}
	if 1073741823 < r {
		goto A
	}
	aG = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	if aG != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	aH = 0
	n = m.Env.PyList_New(m, aH)
	a = m.M
	if n == aH {
		goto y
	}
	t = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < t {
		d = n
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = t + 1
	if t == 1073741823 {
		d = n
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = t
	if t == 0 {
		V = n
		goto B
	}
	d = n
b:
	aI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bX = m.G11
	if aI == bX {
		goto Y
	}
	bY = m.G13
	if aI != bY {
		goto Z
	}
Y:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if aJ <= 1073741823 {
		goto aa
	}
	h = d
	H = 0
	u = 0
n:
	j = H
	i = 0
c:
	if u != 0 {
		goto ab
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b2 = m.G11
	aO = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if b1 != b2 {
		goto ac
	}
	if aO <= j {
		goto i
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	X = *(*int32)(unsafe.Add(a, uint32(b3+j<<2)))
	aP = *(*int32)(unsafe.Add(a, uint32(X)))
	if aP < 1073741824 {
		Z = X
		aR = aP
		goto C
	}
	aa = X
D:
	s = j + 1
	g = aa
ad:
	if i == 0 {
		goto o
	}
	aY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aY {
		goto o
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aZ
	if aZ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	a0 = m.Env.PySequence_Contains(m, c, g)
	a = m.M
	if 0 <= a0 {
		goto ae
	}
	a9 = 82
	goto t
L:
	aA = 0
	aB = m.Env.PyList_New(m, aA)
	a = m.M
	if aB == aA {
		goto g
	}
	c = aB
	goto w
M:
	bM = m.Env.PyObject_GetAttr(m, f, ar)
	a = m.M
	l = bM
	goto N
T:
	bS = m.Env.PyObject_GetAttr(m, f, aC)
	a = m.M
	e = bS
	goto U
E:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a7 {
		goto F
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a8
	if a8 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	K = 81
	L = D
	N = c
	goto l
y:
	a6 = m.G1
	Fn4497(m, a6+25781, 81, a6+1938)
	a = m.M
	bd = 0
	ac = c
	goto s
V:
	aE = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= aE {
		aF = aE
		goto W
	}
	K = 81
	L = e
	N = c
	goto l
B:
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	d = V
	goto b
X:
	if 1073741823 < r {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = r + 1
	if r == 1073741823 {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r != 0 {
		d = e
		goto b
	}
	V = e
	goto B
G:
	if 1073741823 < W {
		h = E
		H = F
		u = G
		goto n
	}
	aN = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aN
	if aN != 0 {
		h = E
		H = F
		u = G
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = E
	H = F
	u = G
	goto n
Z:
	D = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if D == 0 {
		goto E
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(bZ)+112))
	if aM == 0 {
		goto E
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(d)))
	E = D
	F = -1
	W = b0
	G = aM
	goto G
aa:
	aK = aJ + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	aL = 0
	E = d
	F = aL
	W = aK
	G = aL
	goto G
i:
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aU {
		goto H
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aV
	if aV != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
H:
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if aW <= 1073741823 {
		goto af
	}
	o = c
	p = i
	goto e
ab:
	aS = m.T0[u].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if aS != 0 {
		s = j
		g = aS
		goto ad
	}
	aT = m.Env.PyErr_Occurred(m)
	a = m.M
	if aT == 0 {
		goto i
	}
	b4 = m.G15
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = Fn4521(m, aT, b5)
	a = m.M
	if b6 != 0 {
		goto ag
	}
	v = 81
	w = i
	x = h
	y = c
	goto j
C:
	*(*int32)(unsafe.Add(a, uint32(Z))) = aR + 1
	aa = Z
	goto D
ac:
	if aO <= j {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h+16+j<<2)))
	aQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aQ {
		aa = Y
		goto D
	}
	Z = Y
	aR = aQ
	goto C
ag:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
af:
	aX = aW + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aX
	ad = aX
	P = c
	Q = i
	ae = c
	goto r
ae:
	if a0 != 0 {
		j = s
		i = g
		goto c
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b8 = m.G11
	if b7 != b8 {
		goto ah
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a1 <= I {
		goto I
	}
	if I <= a1>>1 {
		goto I
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a2 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a2 + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I + 1
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b9+I<<2))) = g
	j = s
	i = g
	goto c
ah:
	cb = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	a3 = 0
	J = m.Env.PyObject_VectorcallMethod(m, cc, b+72, int32(-2147483646), a3)
	a = m.M
	if J == a3 {
		goto k
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a4 {
		j = s
		i = g
		goto c
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a5
	if a5 != 0 {
		j = s
		i = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	j = s
	i = g
	goto c
I:
	ca = m.Env.PyList_Append(m, c, g)
	a = m.M
	if 0 <= ca {
		j = s
		i = g
		goto c
	}
	goto k
	goto k
}
func Fn4603(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b0, c, b1, s, t, ah, b2, b3, b4, ai, b5, b6, aj, ak, I, b7 int32
	var al, am, b, L, o, b8, b9, an, ca, N, ao, O, ap, P, aq, Q int32
	var ar, as, cb, cc, cd, at, au, av, aw, ax, ay, az, J, aA, aB, aC int32
	var ce, R, cf, C, aD, aE, cg, ch, ci, aF, i, cj, ck, aG, cl, cm int32
	var cn, aH, co, cp, S, T, aI, aJ, aK, aL, u, aM, p, aN, cq, cr int32
	var cs, ct, q, aO, j, aP, aQ, aR, aS, aT, aU, aV, aW, aX, cu, cv int32
	var cw, cx, aY, aZ, a0, a1, a2, cy, a3, cz, a4, cA, a5, cB, cC, a6 int32
	var a7, a8, a9, ba, bb, bc, bd, v, w, x, D, y, be, bf, bg, bh int32
	var bi, bj, bk, bl, r, cD, E, U, cE, d, cF, e, cG, cH, cI, cJ int32
	var bm, cK, bn, V, bo, W, X, bp, bq, Y, br, cL, F, bs, Z, aa int32
	var bt, cM, bu, ab, z, cN, cO, cP, K, ac, bv, ad, bw, cQ, bx, ae int32
	var by, cR, bz, G, af, cS, ag, cT, f, bA, bB, cU, bC, g, bD, h int32
	var bE, bF, bG, bH, H, bI, bJ, bK, bL, k, l, n, bM, bN, bO, bP int32
	var bQ, bR, bS, cV, cW, A, bT, bU, cX, cY, bV, bW, bX, bY, B, bZ int32
	_, _ = b4, cn
	b0 = m.G0
	c = b0 - 48
	m.G0 = c
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if b1 != 0 {
		bZ = 0
		goto L
	}
	if l2 != 0 {
		goto M
	}
	r = 121
a:
	cD = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cD == 0 {
		goto N
	}
	E = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(E)+88))
	if U != 0 {
		goto O
	}
	d = 0
P:
	cF = m.G15
	e = *(*int32)(unsafe.Add(a, uint32(cF)))
	if d == e {
		f = U
		goto Q
	}
	cG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+84))
	if -1 < cH {
		goto i
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if cI&64 == 0 {
		goto i
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(cJ)+84))
	if -1 < bm {
		goto q
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if cK&64 == 0 {
		goto q
	}
	bn = 1
	if d == e {
		F = bn
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if V == 0 {
		goto R
	}
	bo = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if 1 <= bo {
		goto S
	}
	bs = 0
T:
	ag = bs
r:
	if ag == 0 {
		goto b
	}
	cT = *(*int32)(unsafe.Add(a, uint32(E)+88))
	f = cT
Q:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(E)+88)) = bA
	if f != 0 {
		goto U
	}
	bB = *(*int32)(unsafe.Add(a, uint32(E)+92))
	cU = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(bB))) = bC
	k = bA
	l = cU
	n = bC
d:
	if l == 0 {
		goto j
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bM {
		goto j
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bN
	if bN != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	if k == 0 {
		goto k
	}
	bO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bO {
		goto k
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bP
	if bP != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	if n == 0 {
		goto l
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bQ {
		goto l
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bR
	if bR != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	bS = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = bS + 48983
	cV = m.G6
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	A = m.Env.PyObject_CallFunction(m, cW, bS+29040, c)
	a = m.M
	if A != 0 {
		goto V
	}
	if f == 0 {
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bT {
		goto b
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bU
	if bU == 0 {
		bX = f
		goto s
	}
b:
	bY = m.G1
	Fn4497(m, bY+37055, r, bY+1938)
	a = m.M
N:
	B = 0
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4510(m, l0)
	a = m.M
	bZ = B
L:
	m.G0 = c + 48
	return bZ
M:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if t == 0 {
		ah = m.G1
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = ah + 97854
		b2 = m.G43
		b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
		b4 = m.Env.PyErr_Format(m, b3, ah+10539, c+16)
		a = m.M
		r = 122
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(t)+4))
	b5 = m.G11
	if ai == b5 {
		goto W
	}
	b6 = m.G13
	if ai != b6 {
		goto X
	}
W:
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aj {
		ak = 0
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aj + 1
	ak = 0
Y:
	am = 0
	b = t
	L = ak
Z:
	o = am
aa:
	if L != 0 {
		goto ab
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b9 = m.G11
	an = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if b8 != b9 {
		goto ac
	}
	if an <= o {
		goto h
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b)+12))
	N = *(*int32)(unsafe.Add(a, uint32(ca+o<<2)))
	ao = *(*int32)(unsafe.Add(a, uint32(N)))
	if ao < 1073741824 {
		P = N
		aq = ao
		goto t
	}
	Q = N
u:
	ay = Q
	az = o + 1
ad:
	J = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = ay
	if J == 0 {
		goto m
	}
	aA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aA {
		goto m
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aB
	if aB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
m:
	aC = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[20])))
	R = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[21])))
	cf = *(*int32)(unsafe.Add(a, uint32(R)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, ce, R, cf)
	a = m.M
	if C == 0 {
		goto ae
	}
	aD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aD {
		i = C
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aD + 1
	i = C
v:
	cj = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+8))
	if ck != 0 {
		goto af
	}
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aG + 71584
	cl = m.G17
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_Format(m, cm, aG+67147, c+32)
	a = m.M
	aH = 0
	v = i
	w = aH
	x = 121
	D = b
	y = aH
w:
	be = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < be {
		goto x
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bf
	if bf != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
x:
	if w == 0 {
		goto n
	}
	bg = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bg {
		goto n
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bh
	if bh != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
n:
	if y == 0 {
		goto o
	}
	bi = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bi {
		goto o
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bj
	if bj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	if v == 0 {
		r = x
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bk {
		r = x
		goto a
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bl
	if bl != 0 {
		r = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	r = x
	goto a
y:
	v = 0
	w = ba
	x = bb
	D = bc
	y = bd
	goto w
z:
	a9 = 0
	ba = a9
	bb = a7
	bc = a8
	bd = a9
	goto y
A:
	a7 = 122
	a8 = a6
	goto z
X:
	I = m.Env.PyObject_GetIter(m, t)
	a = m.M
	if I == 0 {
		r = 122
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	al = *(*int32)(unsafe.Add(a, uint32(b7)+112))
	if al == 0 {
		a6 = I
		goto A
	}
	am = -1
	b = I
	L = al
	goto Z
B:
	a7 = 121
	a8 = b
	goto z
ag:
	cy = m.G26
	a3 = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < a3 {
		goto ah
	}
	cz = m.G26
	*(*int32)(unsafe.Add(a, uint32(cz))) = a3 + 1
ah:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)))
	cA = m.G26
	if 1073741823 < a4 {
		B = cA
		goto e
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = a5
	cB = m.G26
	if a5 != 0 {
		B = cB
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	cC = m.G26
	B = cC
	goto e
h:
	at = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < at {
		goto C
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	if au != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
C:
	av = m.G14
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aw {
		B = av
		goto e
	}
	ax = m.G14
	*(*int32)(unsafe.Add(a, uint32(ax))) = aw + 1
	B = ax
	goto e
ab:
	ar = m.T0[L].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if ar != 0 {
		ay = ar
		az = o
		goto ad
	}
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto h
	}
	cb = m.G15
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = Fn4521(m, as, cc)
	a = m.M
	if cd == 0 {
		a6 = b
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
t:
	*(*int32)(unsafe.Add(a, uint32(P))) = aq + 1
	Q = P
	goto u
ac:
	if an <= o {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(b+16+o<<2)))
	ap = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ap {
		Q = O
		goto u
	}
	P = O
	aq = ap
	goto t
ae:
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE == 0 {
		goto ai
	}
	cg = m.G20
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_GivenExceptionMatches(m, aE, ch)
	a = m.M
	if ci == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ai:
	aF = Fn4500(m, R)
	a = m.M
	if aF == 0 {
		goto B
	}
	i = aF
	goto v
af:
	co = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cp = m.G32
	if co == cp {
		goto aj
	}
	u = i
	aM = -2147483648
	p = 0
	aN = c + 40
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = p
	cq = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = cs
	ct = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[22])))
	if q == 0 {
		aW = u
		aX = p
		goto al
	}
	aO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aO {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aO + 1
am:
	j = m.Env.PyObject_Vectorcall(m, u, aN, aM, q)
	a = m.M
	if p == 0 {
		goto p
	}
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
	aR = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aR {
		goto D
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aS
	if aS != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
D:
	aT = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aT {
		goto E
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aU
	if aU != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
E:
	if j != 0 {
		goto an
	}
	aV = 0
	aW = aV
	aX = aV
al:
	v = aW
	w = 0
	x = 121
	D = b
	y = aX
	goto w
aj:
	S = *(*int32)(unsafe.Add(a, uint32(i)+8))
	T = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aI {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aI + 1
ao:
	aJ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aJ {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aJ + 1
ap:
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aK {
		goto F
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aL
	if aL != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	u = S
	aM = 1
	p = T
	aN = c + 36
	goto ak
an:
	cu = m.G26
	if j == cu {
		goto G
	}
	cv = m.G14
	if j == cv {
		goto G
	}
	cw = m.G5
	if j != cw {
		goto aq
	}
G:
	cx = m.G26
	a0 = base.B2i32(j == cx)
ar:
	a1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a1 {
		goto H
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a2
	if a2 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
H:
	if a0 == 0 {
		o = az
		goto aa
	}
	goto ag
aq:
	aY = 0
	aZ = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if aY <= aZ {
		a0 = aZ
		goto ar
	}
	ba = j
	bb = 121
	bc = b
	bd = aY
	goto y
O:
	cE = *(*int32)(unsafe.Add(a, uint32(U)+4))
	d = cE
	goto P
i:
	cS = m.Env.PyErr_GivenExceptionMatches(m, d, e)
	a = m.M
	ag = cS
	goto r
q:
	if bm&67108864 == 0 {
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 <= Z {
		goto as
	}
	af = 0
I:
	ag = af
	goto r
c:
	bs = F
	goto T
R:
	Y = d
at:
	if Y == 0 {
		goto au
	}
	br = *(*int32)(unsafe.Add(a, uint32(Y)+128))
	if br != e {
		Y = br
		goto at
	}
	F = bn
	goto c
S:
	W = V + 16
	X = bo + -1
av:
	bp = *(*int32)(unsafe.Add(a, uint32(W)))
	bq = base.B2i32(bp == e)
	if bp == e {
		F = bq
		goto c
	}
	if X != 0 {
		W = W + 4
		X = X + -1
		goto av
	}
	F = bq
	goto c
au:
	cL = m.G23
	F = base.B2i32(e == cL)
	goto c
as:
	aa = e + 16
	bt = Z
aw:
	cM = *(*int32)(unsafe.Add(a, uint32(aa)))
	if d == cM {
		goto ax
	}
	bu = bt + -1
	if bu != 0 {
		aa = aa + 4
		bt = bu
		goto aw
	}
	ab = 0
ay:
	z = *(*int32)(unsafe.Add(a, uint32(e+16+ab<<2)))
	cN = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+84))
	if -1 < cO {
		goto f
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(z)+87)))
	if cP&64 == 0 {
		goto f
	}
	K = 1
	if d == z {
		G = K
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if ac == 0 {
		goto az
	}
	bv = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if bv < 1 {
		goto f
	}
	ad = ac + 16
	bw = bv
aA:
	cQ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if cQ == z {
		G = K
		goto g
	}
	bx = bw + -1
	if bx == 0 {
		goto f
	}
	ad = ad + 4
	bw = bx
	goto aA
ax:
	af = 1
	goto I
g:
	af = G
	goto I
aB:
	G = 0
	goto g
f:
	bz = ab + 1
	if bz != Z {
		ab = bz
		goto ay
	}
	goto aB
az:
	ae = d
aC:
	if ae == 0 {
		goto aD
	}
	by = *(*int32)(unsafe.Add(a, uint32(ae)+128))
	if by != z {
		ae = by
		goto aC
	}
	G = K
	goto g
aD:
	cR = m.G23
	if z == cR {
		G = K
		goto g
	}
	goto f
U:
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bD {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bD + 1
aE:
	h = m.Env.PyException_GetTraceback(m, f)
	a = m.M
	if h == 0 {
		goto J
	}
	bE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bE {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bE + 1
J:
	bF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bF {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bF + 1
aF:
	bG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bG {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bG + 1
aG:
	bH = *(*int32)(unsafe.Add(a, uint32(E)+92))
	H = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = f
	bI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bI {
		goto K
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bJ
	if bJ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	if h == 0 {
		k = g
		l = H
		n = 0
		goto d
	}
aH:
	bK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bK {
		k = g
		l = H
		n = h
		goto d
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bL
	if bL != 0 {
		k = g
		l = H
		n = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	k = g
	l = H
	n = h
	goto d
K:
	if h != 0 {
		goto aH
	}
	k = g
	l = H
	n = 0
	goto d
s:
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
	goto b
V:
	m.Env.PyException_SetCause(m, A, f)
	a = m.M
	cX = m.G6
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	m.Env.PyErr_SetObject(m, cY, A)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bV {
		goto b
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bW
	if bW != 0 {
		goto b
	}
	bX = A
	goto s
}
func Fn5011(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b1, b, d, b2, b3, aC, b4, b5, b6, l, aD, b7, b8, b9, I, ca int32
	var cb, aE, aF, J, cc, aG, K, L, aH, aI, aJ, cd, am, h, n, ce int32
	var aK, cf, an, aL, ao, aM, aN, ap, aq, u, aO, ar, aP, aQ, cg, ch int32
	var ci, v, aR, aS, aT, aU, aV, f, aW, aX, c, aY, cj, ck, aZ, a0 int32
	var N, a1, cl, a2, as, a3, a4, w, cm, cn, co, cp, at, a5, a6, a7 int32
	var cq, cr, cs, O, a8, au, a9, ba, av, bb, x, y, bc, bd, P, e int32
	var be, bf, ct, aw, i, z, bg, cu, cv, bh, bi, bj, bk, bl, A, B int32
	var Q, bm, bn, R, bo, bp, cw, g, bq, cx, cy, cz, br, bs, cA, ax int32
	var cB, C, bt, bu, cC, cD, cE, bv, o, bw, bx, by, bz, bA, bB, j int32
	var S, ay, cF, cG, bC, bD, bE, T, U, V, bF, cH, az, W, bG, bH int32
	var bI, bJ, bK, bL, aA, cI, bM, bN, cJ, cK, cL, D, E, F, G, H int32
	var X, Y, bO, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, bP int32
	var bQ, p, q, r, s, t, bR, bS, bT, bU, bV, bW, bX, bY, k, cM int32
	var bZ, b0, al, aB int32
	_, _, _, _, _ = b9, cp, cs, cz, cL
	b1 = m.G0
	b = b1 - 80
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch b2 {
	case 0:
		goto K
	case 1:
		goto L
	default:
		aB = 0
	}
r:
	m.G0 = b + 80
	return aB
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4670(m, l0)
	a = m.M
	aB = al
	goto r
a:
	cM = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cM != 0 {
		goto M
	}
	al = 0
	goto c
d:
	if s == 0 {
		goto i
	}
	bR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bR {
		goto i
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bS
	if bS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	if p == 0 {
		goto j
	}
	bT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bT {
		goto j
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bU
	if bU != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	if q == 0 {
		goto k
	}
	bV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bV {
		goto k
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bW
	if bW != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	if t == 0 {
		k = r
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bX {
		k = r
		goto a
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bY
	if bY != 0 {
		k = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = r
	goto a
s:
	bP = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bP {
		p = af
		q = ag
		r = ah
		s = aj
		t = ak
		goto d
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = bQ
	if bQ != 0 {
		p = af
		q = ag
		r = ah
		s = aj
		t = ak
		goto d
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	p = af
	q = ag
	r = ah
	s = aj
	t = ak
	goto d
l:
	if ac == 0 {
		p = Z
		q = aa
		r = ab
		s = ad
		t = ae
		goto d
	}
	af = Z
	ag = aa
	ah = ab
	ai = ac
	aj = ad
	ak = ae
	goto s
e:
	bO = 0
	Z = bO
	aa = bO
	ab = X
	ac = f
	ad = c
	ae = Y
	goto l
b:
	Z = D
	aa = E
	ab = F
	ac = G
	ad = 0
	ae = H
	goto l
t:
	bK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bK {
		goto u
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bL
	if bL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	aA = 0
	cI = Fn4931(m)
	a = m.M
	if cI == aA {
		goto N
	}
	D = i
	E = 0
	F = P
	G = f
	H = aA
	goto b
v:
	bI = 0
	D = bI
	E = g
	F = 1025
	G = f
	H = bI
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aX
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aW
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if W == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bG {
		goto n
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bH
	if bH != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	aB = az
	goto r
O:
	if S <= 1073741823 {
		goto P
	}
	az = j
	goto m
f:
	bF = 0
	D = bF
	E = bF
	F = T
	G = U
	H = V
	goto b
w:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cj = m.G13
	if aY == cj {
		goto Q
	}
	ck = m.G11
	if aY != ck {
		goto R
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aZ != 2 {
		w = aZ
		goto x
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	N = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a1 {
		a2 = a0
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = a1 + 1
	cl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a2 = cl
S:
	as = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(as)))
	if a3 <= 1073741823 {
		ba = N
		av = as
		bb = a3
		goto y
	}
	x = N
	y = as
z:
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bc {
		A = x
		B = y
		goto g
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bd
	if bd == 0 {
		bj = x
		bk = y
		bl = c
		goto A
	}
	A = x
	B = y
g:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = A
	if Q == 0 {
		goto o
	}
	bm = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bm {
		goto o
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bn
	if bn != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
o:
	R = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = B
	if R == 0 {
		goto p
	}
	bo = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bo {
		goto p
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bp
	if bp != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
p:
	cw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	g = *(*int32)(unsafe.Add(a, uint32(cw)+8))
	if g != 0 {
		goto T
	}
	bq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bq + 21361
	cx = m.G17
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_Format(m, cy, bq+67147, b+16)
	a = m.M
	T = 1025
	U = f
	V = 0
	goto f
h:
	aR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aR {
		goto B
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aS
	if aS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
B:
	aT = m.G5
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < aU {
		al = aT
		goto c
	}
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(aV))) = aU + 1
	al = aV
	goto c
C:
	aP = m.T0[ar].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if aP != 0 {
		f = u
		aW = aO
		aX = ar
		c = aP
		goto w
	}
	aQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aQ == 0 {
		v = u
		goto h
	}
	cg = m.G15
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = Fn4694(m, aQ, ch)
	a = m.M
	if ci != 0 {
		goto U
	}
	T = 1026
	U = u
	V = 0
	goto f
q:
	ce = m.G11
	aK = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if am != ce {
		goto V
	}
	if aK <= n {
		v = h
		goto h
	}
	cf = *(*int32)(unsafe.Add(a, uint32(h)+12))
	an = *(*int32)(unsafe.Add(a, uint32(cf+n<<2)))
	aL = *(*int32)(unsafe.Add(a, uint32(an)))
	if aL < 1073741824 {
		aN = aL
		ap = an
		goto D
	}
	aq = an
E:
	f = h
	aW = n + 1
	aX = 0
	c = aq
	goto w
L:
	L = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aH
	if l2 != 0 {
		goto W
	}
	T = 1025
	U = L
	V = aH
	goto f
K:
	b3 = m.G5
	if l2 == b3 {
		goto X
	}
	aC = 1025
	if l2 == 0 {
		k = aC
		goto a
	}
	b4 = m.G1
	b5 = m.G16
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	m.Env.PyErr_SetString(m, b6, b4+38697)
	a = m.M
	k = aC
	goto a
X:
	l = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if l == 0 {
		aD = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = aD + 97854
		b7 = m.G43
		b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
		b9 = m.Env.PyErr_Format(m, b8, aD+10539, b)
		a = m.M
		k = 1026
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ca = m.G11
	if I == ca {
		goto Y
	}
	cb = m.G13
	if I != cb {
		goto Z
	}
Y:
	aE = 0
	aF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aF {
		am = I
		h = l
		n = aE
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aF + 1
	am = I
	h = l
	n = aE
	goto q
Z:
	J = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if J == 0 {
		k = 1026
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(J)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(cc)+112))
	if aG != 0 {
		u = J
		aO = -1
		ar = aG
		goto C
	}
	K = 0
	af = K
	ag = K
	ah = 1026
	ai = J
	aj = K
	ak = K
	goto s
W:
	aI = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if aJ != 0 {
		u = L
		aO = aI
		ar = aJ
		goto C
	}
	cd = *(*int32)(unsafe.Add(a, uint32(L)+4))
	am = cd
	h = L
	n = aI
	goto q
D:
	*(*int32)(unsafe.Add(a, uint32(ap))) = aN + 1
	aq = ap
	goto E
V:
	if aK <= n {
		v = h
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(h+n<<2+16)))
	aM = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aM {
		aq = ao
		goto E
	}
	aN = aM
	ap = ao
	goto D
U:
	m.Env.PyErr_Clear(m)
	a = m.M
	v = u
	goto h
A:
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	A = bj
	B = bk
	goto g
R:
	P = 1026
	e = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if e != 0 {
		goto aa
	}
	X = P
	Y = 0
	goto e
y:
	*(*int32)(unsafe.Add(a, uint32(av))) = bb + 1
	x = ba
	y = av
	goto z
ab:
	O = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a8 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = a8 + 1
ac:
	au = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741824 <= a9 {
		x = O
		y = au
		goto z
	}
	ba = O
	av = au
	bb = a9
	goto y
x:
	if w < 3 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	cm = m.G1
	cn = m.G34
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = m.Env.PyErr_Format(m, co, cm+106128, b+32)
	a = m.M
	X = 1026
	Y = 0
	goto e
Q:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a4 == 2 {
		goto ab
	}
	w = a4
	goto x
ad:
	at = 0
	a5 = 1026
	if w < at {
		X = a5
		Y = at
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w
	a6 = m.G1
	if w == 1 {
		goto ae
	}
	a7 = 29040
af:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a6 + a7
	cq = m.G34
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_Format(m, cr, a6+55209, b+48)
	a = m.M
	X = a5
	Y = at
	goto e
ae:
	a7 = 106664
	goto af
aa:
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < be {
		goto F
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bf
	if bf != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
F:
	ct = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(ct)+112))
	i = m.T0[aw].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if i == 0 {
		bJ = 0
		goto t
	}
	z = m.T0[aw].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if z == 0 {
		bJ = 1
		goto t
	}
	bg = 0
	cu = m.T0[aw].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	cv = Fn4934(m, cu, 2)
	a = m.M
	if cv < bg {
		Z = i
		aa = z
		ab = P
		ac = f
		ad = bg
		ae = e
		goto l
	}
	bh = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bh {
		A = i
		B = z
		goto g
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bi
	if bi != 0 {
		A = i
		B = z
		goto g
	}
	bj = i
	bk = z
	bl = e
	goto A
T:
	br = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < br {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = br + 1
ag:
	bs = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[23])))
	ax = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[24])))
	cB = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cA, ax, cB)
	a = m.M
	if C == 0 {
		goto ah
	}
	bt = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bt {
		o = C
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bt + 1
	o = C
G:
	bw = 1025
	bx = m.Env.PyObject_IsInstance(m, g, o)
	a = m.M
	if bx != -1 {
		goto ai
	}
	D = o
	E = g
	F = bw
	G = f
	H = 0
	goto b
ah:
	bu = m.Env.PyErr_Occurred(m)
	a = m.M
	if bu == 0 {
		goto aj
	}
	cC = m.G20
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_GivenExceptionMatches(m, bu, cD)
	a = m.M
	if cE == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aj:
	bv = Fn4666(m, ax)
	a = m.M
	if bv == 0 {
		goto v
	}
	o = bv
	goto G
ai:
	by = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < by {
		goto H
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bz
	if bz != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	bA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bA {
		goto I
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bB
	if bB != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
I:
	j = *(*int32)(unsafe.Add(a, uint32(d)+20))
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if bx == 0 {
		goto O
	}
	if 1073741823 < S {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = S + 1
ak:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ay
	cF = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	bC = m.Env.PyObject_VectorcallMethod(m, cG, b+72, int32(-2147483647), ay)
	a = m.M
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
	if bC != 0 {
		az = bC
		goto m
	}
	T = bw
	U = f
	V = ay
	goto f
P:
	*(*int32)(unsafe.Add(a, uint32(j))) = S + 1
	cH = *(*int32)(unsafe.Add(a, uint32(d)+20))
	az = cH
	goto m
N:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bJ
	bM = m.G1
	if i != 0 {
		goto al
	}
	bN = 29040
am:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bM + bN
	cJ = m.G34
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_Format(m, cK, bM+55209, b+64)
	a = m.M
	D = i
	E = 0
	F = P
	G = f
	H = aA
	goto b
al:
	bN = 106664
	goto am
M:
	bZ = 0
	Fn4949(m, bZ)
	a = m.M
	b0 = m.G1
	Fn4659(m, b0+37055, k, b0+1823)
	a = m.M
	al = bZ
	goto c
}
func Fn6821(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bi, b, ac, bj, B, ad, N, ae, O, af, P, bk, bl, Q, ag, R int32
	var ah, C, bm, bn, bo, S, bp, bq, ai, T, U, aj, br, ak, al, V int32
	var n, o, bs, bt, bu, bv, am, bw, an, e, g, bx, ao, by, bz, c int32
	var bA, bB, bC, bD, ap, aq, ar, as, at, au, bE, W, bF, v, av, aw int32
	var bG, bH, bI, ax, bJ, ay, bK, az, bL, bM, i, bN, aA, bO, aB, bP int32
	var bQ, p, D, aC, bR, aD, bS, aE, bT, bU, d, aF, X, bV, bW, Y int32
	var aG, Z, aH, aI, aJ, w, q, j, r, s, aK, aL, f, aM, bX, bY int32
	var aN, x, aO, aP, bZ, b0, aa, ab, aQ, aR, aS, aT, y, t, aU, aV int32
	var aW, aX, aY, aZ, a0, a1, a2, a3, E, F, G, a4, a5, k, l, a6 int32
	var a7, h, a8, u, H, a9, ba, I, bb, bc, z, J, b1, b2, b3, K int32
	var bd, be, L, bf, bg, bh, A int32
	var b4 int64
	_, _ = bo, b3
	bi = m.G0
	b = bi - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ac = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bj
	b4 = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b4
	if l3 == 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto d
	}
	if B == 0 {
		goto m
	}
	ad = l1 + l2<<2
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
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 39788
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 29040
	bm = m.G16
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, C+106044, b)
	a = m.M
e:
	L = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if L == 0 {
		goto h
	}
	bf = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bf {
		goto h
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bg
	if bg != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
h:
	bh = m.G1
	Fn6255(m, bh+39750, 1533, bh+2714)
	a = m.M
	A = 0
f:
	m.G0 = b + 80
	return A
d:
	K = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if K == 0 {
		goto e
	}
	bd = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bd {
		goto e
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = be
	if be != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 39788
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 29040
	b1 = m.G16
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_Format(m, b2, J+106044, b+32)
	a = m.M
	goto d
C:
	z = n + 2
	goto b
D:
	z = n + 3
	goto b
g:
	bw = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[28])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bx)+72))
	if ao == 0 {
		goto E
	}
	by = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, g, an)
	a = m.M
	c = by
F:
	if c != 0 {
		goto G
	}
	h = 1534
a:
	a8 = m.G1
	Fn6255(m, a8+39750, h, a8+2714)
	a = m.M
	u = 0
o:
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if H == 0 {
		goto i
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a9 {
		goto i
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ba
	if ba != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
i:
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if I == 0 {
		A = u
		goto f
	}
	bb = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bb {
		A = u
		goto f
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bc
	if bc != 0 {
		A = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	A = u
	goto f
p:
	ai = (2 - l2) & 3
	if ai == 0 {
		V = l2
		goto H
	}
	T = l2
	U = b + 72 + l2<<2
	aj = ai
I:
	br = *(*int32)(unsafe.Add(a, uint32(U)))
	if br == 0 {
		z = T
		goto b
	}
	ak = T + 1
	al = aj + -1
	if al != 0 {
		T = ak
		U = U + 4
		aj = al
		goto I
	}
	V = ak
H:
	if uint32(l2+1) < 3 {
		goto g
	}
	n = V
	o = b + 72 + V<<2
J:
	bs = *(*int32)(unsafe.Add(a, uint32(o)))
	if bs == 0 {
		z = n
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bt != 0 {
		goto K
	}
	z = n + 1
	goto b
z:
	S = 0
	bp = m.G1
	bq = Fn6687(m, l3, ad, b+56, S, b+72, l2, B, bp+39788, S)
	a = m.M
	if bq < S {
		goto d
	}
	goto p
m:
	if l2 != 2 {
		goto B
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ag {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ag + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ah {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ah + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	goto g
n:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < af {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = af + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	P = 0
	bk = m.G1
	bl = Fn6687(m, l3, ad, b+56, P, b+72, l2, B, bk+39788, P)
	a = m.M
	if bl < P {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto p
A:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ae {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ae + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	goto n
K:
	bu = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bu == 0 {
		goto C
	}
	bv = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bv == 0 {
		goto D
	}
	am = n + 4
	if am != 2 {
		n = am
		o = o + 16
		goto J
	}
	goto g
E:
	bz = m.Env.PyObject_GetAttr(m, g, an)
	a = m.M
	c = bz
	goto F
G:
	bA = m.G26
	if c == bA {
		goto q
	}
	bB = m.G14
	if c == bB {
		goto q
	}
	bC = m.G5
	if c != bC {
		goto P
	}
q:
	bD = m.G26
	ar = base.B2i32(c == bD)
Q:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto r
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if ar == 0 {
		goto R
	}
	au = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[29])))
	W = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[30])))
	bF = *(*int32)(unsafe.Add(a, uint32(W)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bE, W, bF)
	a = m.M
	if v == 0 {
		goto S
	}
	av = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < av {
		f = v
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = av + 1
	f = v
s:
	aM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aM {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aM + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	aN = 0
	x = m.Env.PyObject_VectorcallMethod(m, bY, b+56, int32(-2147483646), aN)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aO {
		goto t
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aP
	if aP != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	if x != 0 {
		goto U
	}
	E = f
	F = aN
	G = 1535
V:
	a4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a4 {
		k = F
		l = G
		goto j
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a5
	if a5 != 0 {
		k = F
		l = G
		goto j
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	k = F
	l = G
j:
	if k == 0 {
		h = l
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a6 {
		h = l
		goto a
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a7
	if a7 != 0 {
		h = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	h = l
	goto a
W:
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = Y
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = i
	u = w
	goto o
c:
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aK {
		goto u
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aL
	if aL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	if q == 0 {
		k = r
		l = s
		goto j
	}
	E = q
	F = r
	G = s
	goto V
P:
	ap = 0
	aq = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if ap <= aq {
		ar = aq
		goto Q
	}
	q = ap
	j = c
	r = 0
	s = 1534
	goto c
R:
	bJ = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[32])))
	bK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bK)+72))
	if az == 0 {
		goto X
	}
	bL = m.T0[az].(func(*base.Module, int32, int32) int32)(m, e, ay)
	a = m.M
	i = bL
Y:
	if i != 0 {
		goto Z
	}
	h = 1536
	goto a
S:
	aw = m.Env.PyErr_Occurred(m)
	a = m.M
	if aw == 0 {
		goto v
	}
	bG = m.G20
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_GivenExceptionMatches(m, aw, bH)
	a = m.M
	if bI != 0 {
		goto aa
	}
	h = 1535
	goto a
v:
	ax = Fn6258(m, W)
	a = m.M
	if ax != 0 {
		f = ax
		goto s
	}
	h = 1535
	goto a
aa:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
X:
	bM = m.Env.PyObject_GetAttr(m, e, ay)
	a = m.M
	i = bM
	goto Y
Z:
	bN = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[33])))
	bO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if aB == 0 {
		goto ab
	}
	bP = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, e, aA)
	a = m.M
	p = bP
ac:
	D = 1536
	aC = 0
	if p != 0 {
		goto ad
	}
	q = 0
	j = i
	r = aC
	s = D
	goto c
ab:
	bQ = m.Env.PyObject_GetAttr(m, e, aA)
	a = m.M
	p = bQ
	goto ac
ad:
	bR = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[34])))
	bS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(bS)+72))
	if aE == 0 {
		goto ae
	}
	bT = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, e, aD)
	a = m.M
	d = bT
af:
	if d == 0 {
		q = p
		j = i
		r = aC
		s = D
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aF + 1
ag:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	bV = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	Y = m.Env.PyObject_VectorcallMethod(m, bW, b+56, int32(-2147483647), X)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		goto k
	}
	Z = aG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		aI = Z
		goto ah
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aH {
		goto k
	}
	aI = aH
ah:
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if Y == 0 {
		q = p
		j = i
		r = X
		s = D
		goto c
	}
	w = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if w != 0 {
		goto W
	}
	q = p
	j = i
	r = Y
	s = D
	goto c
ae:
	bU = m.Env.PyObject_GetAttr(m, e, aD)
	a = m.M
	d = bU
	goto af
U:
	bZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b0 = m.G32
	if bZ == b0 {
		goto ai
	}
	y = f
	t = 0
	aU = b + 60
	aV = -2147483647
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	aW = 0
	aX = Fn6235(m, y, aU, aV, aW)
	a = m.M
	if t == aW {
		goto l
	}
	aY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aY {
		goto l
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aZ
	if aZ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
l:
	a0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a0 {
		goto w
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a1
	if a1 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
w:
	a2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a2 {
		goto x
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a3
	if a3 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
x:
	if aX != 0 {
		u = aX
		goto o
	}
	h = 1535
	goto a
ai:
	aa = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aQ {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aQ + 1
ak:
	aR = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aR {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aR + 1
al:
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aS {
		goto y
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aT
	if aT != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	y = aa
	t = ab
	aU = b + 56
	aV = 2
	goto aj
}
func Fn6915(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, a3, b, S, t, T, B, U, C, V, D, W, E, a4, a5, F int32
	var X, G, Y, H, Z, u, a6, a7, a8, I, a9, ba, aa, ab, J, K int32
	var bb, L, N, g, h, bc, bd, be, bf, ac, bg, c, d, ad, bh, bi int32
	var bj, bk, l, O, ae, af, bl, ag, bm, bn, bo, bp, bq, ah, br, ai int32
	var bs, n, bt, aj, ak, al, bu, bv, am, an, ao, ap, bw, P, aq, bx int32
	var by, bz, bA, i, ar, bB, bC, e, as, at, bD, bE, bF, bG, au, av int32
	var aw, ax, o, ay, az, Q, bH, p, aA, q, aB, aC, bI, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, bJ, bK, bL, bM, bN, j, aM, k, aN, aO int32
	var v, aP, f, w, aQ, aR, aS, aT, aU, aV, r, x, bO, bP, bQ, y int32
	var aW, aX, z, aY, aZ, A, a0, a1, a2, s int32
	var bR, bS int64
	_, _, _ = a8, bN, bQ
	R = 0
	a3 = m.G0
	b = a3 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	S = m.G1
	bR = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bS
	if l3 == R {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto d
	}
	if t == 0 {
		goto p
	}
	T = l1 + l2<<2
	switch l2 {
	case 0:
		goto C
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u + 56564
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u + 29040
	a6 = m.G16
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, u+106044, b+16)
	a = m.M
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if z == 0 {
		goto j
	}
	aY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aY {
		goto j
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aZ
	if aZ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	A = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if A == 0 {
		goto k
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a0 {
		goto k
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a1
	if a1 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	a2 = m.G1
	Fn6255(m, a2+56533, 2461, a2+2714)
	a = m.M
	s = 0
f:
	m.G0 = b + 112
	return s
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if y == 0 {
		goto e
	}
	aW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aW {
		goto e
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aX
	if aX != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = x + 56564
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x + 29040
	bO = m.G16
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, x+106044, b+48)
	a = m.M
	goto d
F:
	r = h + 2
	goto b
G:
	r = h + 3
	goto b
H:
	r = l2 + K
	goto b
g:
	bg = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+104))
	d = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ad = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[38])))
	if d == ad {
		goto s
	}
	bh = m.G5
	if d == bh {
		goto h
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bj = m.G33
	if bi != bj {
		goto I
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bk != 1 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+16))
	O = l & 32
	ae = int32(uint32(l)>>2) & 7
	if ae == 1 {
		goto J
	}
	if ae != 2 {
		goto K
	}
	if O == 0 {
		goto L
	}
	if l&64 != 0 {
		goto M
	}
	af = 28
N:
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(d+af))))
	n = bl
i:
	if n != 47 {
		goto h
	}
s:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ak + 1
O:
	al = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	am = m.Env.PyObject_VectorcallMethod(m, bv, b+80, int32(-2147483646), int32(0))
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto t
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if am != 0 {
		f = am
		goto a
	}
	v = 2463
l:
	aP = m.G1
	Fn6255(m, aP+56533, v, aP+2714)
	a = m.M
	f = 0
a:
	w = *(*int32)(unsafe.Add(a, uint32(b)+96))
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
	if d == 0 {
		goto n
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aS {
		goto n
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	if aT != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if c == 0 {
		s = f
		goto f
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		s = f
		goto f
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV != 0 {
		s = f
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	s = f
	goto f
u:
	aa = 3
	ab = l2 & aa
	if ab == aa {
		N = l2
		goto P
	}
	J = b + 96 + l2<<2
	K = 0
Q:
	bb = *(*int32)(unsafe.Add(a, uint32(J)))
	if bb == 0 {
		goto H
	}
	L = K + 1
	if ab^L != 3 {
		J = J + 4
		K = L
		goto Q
	}
	N = l2 + L
P:
	if uint32(l2) < 3 {
		goto g
	}
	g = b + 96 + N<<2
	h = N
R:
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	if bc == 0 {
		r = h
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if bd != 0 {
		goto S
	}
	r = h + 1
	goto b
C:
	I = 0
	a9 = m.G1
	ba = Fn6687(m, l3, T, b+80, I, b+96, l2, t, a9+56564, I)
	a = m.M
	if ba < I {
		goto d
	}
	goto u
p:
	if l2 != 3 {
		goto E
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	goto g
q:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < W {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = W + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	E = 0
	a4 = m.G1
	a5 = Fn6687(m, l3, T, b+80, E, b+96, l2, t, a4+56564, E)
	a = m.M
	if a5 < E {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto u
r:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto q
D:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < U {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = U + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto r
S:
	be = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if be == 0 {
		goto F
	}
	bf = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if bf == 0 {
		goto G
	}
	ac = h + 4
	if ac != 3 {
		g = g + 16
		h = ac
		goto R
	}
	goto g
h:
	ap = Fn6847(m, c, d)
	a = m.M
	if 0 <= ap {
		goto Z
	}
	v = 2464
	goto l
I:
	bt = m.Env.PyObject_RichCompare(m, d, ad, int32(2))
	a = m.M
	aj = Fn6765(m, bt)
	a = m.M
	if 0 <= aj {
		goto aa
	}
	v = 2462
	goto l
K:
	if O == 0 {
		goto ab
	}
	if l&64 != 0 {
		goto ac
	}
	ah = 28
ad:
	ai = d + ah
ae:
	bs = *(*int32)(unsafe.Add(a, uint32(ai)))
	n = bs
	goto i
L:
	bp = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(bp))))
	n = bq
	goto i
J:
	if O == 0 {
		goto af
	}
	if l&64 != 0 {
		goto ag
	}
	ag = 28
ah:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(d+ag))))
	n = bm
	goto i
M:
	af = 20
	goto N
af:
	bn = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	n = bo
	goto i
ag:
	ag = 20
	goto ah
ab:
	br = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ai = br
	goto ae
ac:
	ah = 20
	goto ad
aa:
	if aj == 0 {
		goto h
	}
	goto s
Z:
	if ap == 0 {
		goto ai
	}
	bw = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[40])))
	aq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aq {
		f = P
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aq + 1
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[40])))
	f = by
	goto a
ai:
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[38])))
	i = m.Env.PyNumber_Add(m, d, bA)
	a = m.M
	if i == 0 {
		v = 2466
		goto l
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ar + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	bB = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	e = m.Env.PyObject_VectorcallMethod(m, bC, b+80, int32(-2147483646), int32(0))
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto v
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	if e != 0 {
		goto ak
	}
	j = 2467
c:
	aM = m.G1
	Fn6255(m, aM+56533, j, aM+2714)
	a = m.M
al:
	k = 0
o:
	aN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aN {
		f = k
		goto a
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aO
	if aO != 0 {
		f = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	f = k
	goto a
ak:
	bD = m.G26
	if e == bD {
		goto w
	}
	bE = m.G14
	if e == bE {
		goto w
	}
	bF = m.G5
	if e != bF {
		goto am
	}
w:
	bG = m.G26
	av = base.B2i32(e == bG)
an:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto x
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	if av == 0 {
		goto ao
	}
	o = 2468
	ay = m.Env.PyObject_Size(m, i)
	a = m.M
	if ay == -1 {
		j = o
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(az)+56))
	if Q == 0 {
		goto y
	}
	bH = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if bH == 0 {
		goto y
	}
	p = m.Env.PyLong_FromSsize_t(m, ay)
	a = m.M
	if p == 0 {
		j = o
		goto c
	}
	aA = m.G5
	q = m.Env.PySlice_New(m, p, aA, aA)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aB {
		goto z
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aC
	if aC != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
z:
	if q == 0 {
		j = o
		goto c
	}
	bI = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	aD = m.T0[bI].(func(*base.Module, int32, int32) int32)(m, c, q)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aE {
		goto A
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aF
	if aF != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
A:
	if aD == 0 {
		j = o
		goto c
	}
	k = aD
	goto o
y:
	bJ = *(*int32)(unsafe.Add(a, uint32(az)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = bJ
	bK = m.G1
	bL = m.G16
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, bK+71107, b)
	a = m.M
	j = o
	goto c
ap:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		goto B
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	if aK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	aL = m.G1
	Fn6255(m, aL+56533, 2467, aL+2714)
	a = m.M
	goto al
am:
	au = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if au < 0 {
		goto ap
	}
	av = au
	goto an
ao:
	aG = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < aH {
		k = aG
		goto o
	}
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(aI))) = aH + 1
	k = aI
	goto o
}
func Fn6928(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, be, b, j, k, ab, J, ac, K, ad, L, ae, N, af, O, bf int32
	var bg, P, bh, bi, bj, bk, l, bl, bm, bn, Q, bo, bp, ag, ah, ai int32
	var R, S, bq, aj, ak, T, e, f, br, bs, bt, bu, al, am, n, g int32
	var o, bv, bw, bx, p, q, an, r, U, V, W, X, ao, by, ap, aq int32
	var s, bz, bA, ar, as, at, au, c, av, aw, ax, ay, az, aA, aB, bB int32
	var t, bC, bD, bE, bF, u, aC, aD, h, aE, aF, aG, aH, aI, aJ, d int32
	var v, aK, aL, w, aM, aN, x, aO, aP, y, aQ, aR, z, aS, aT, A int32
	var aU, aV, B, aW, aX, Y, aY, bG, bH, bI, bJ, bK, C, aZ, a0, D int32
	var a1, a2, E, a3, a4, F, a5, a6, G, a7, a8, H, a9, ba, I, bb int32
	var bc, bd, i int32
	var Z, bL, bM, bN, bO int64
	_, _, _, _, _ = bk, bn, bx, bz, bK
	aa = 0
	be = m.G0
	b = be - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aa
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Z
	j = m.G1
	bL = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bO
	if l3 == aa {
		goto u
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto a
	}
	if k == 0 {
		goto u
	}
	ab = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto x
	case 4:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l + 26855
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l + 29040
	bl = m.G16
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, l+106044, b+16)
	a = m.M
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if D == 0 {
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a1 {
		goto f
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a2
	if a2 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
f:
	E = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if E == 0 {
		goto g
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a3 {
		goto g
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a4
	if a4 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
g:
	F = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if F == 0 {
		goto h
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a5 {
		goto h
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a6
	if a6 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)+144))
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
	H = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if H == 0 {
		goto j
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a9 {
		goto j
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ba
	if ba != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
j:
	I = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if I == 0 {
		goto k
	}
	bb = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bb {
		goto k
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bc
	if bc != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
k:
	bd = m.G1
	Fn6255(m, bd+26819, 2595, bd+2714)
	a = m.M
	i = 0
d:
	m.G0 = b + 160
	return i
a:
	C = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if C == 0 {
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aZ {
		goto c
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a0
	if a0 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto c
l:
	aY = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(Y)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aY + 26855
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bH
	bI = m.G16
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, aY+96156, b+48)
	a = m.M
	goto a
E:
	p = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if p != 0 {
		goto F
	}
	Y = b + 116
	goto l
b:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 4
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o + 26855
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o + 29040
	bv = m.G16
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, o+106044, b+64)
	a = m.M
	goto a
G:
	g = e + 3
	goto b
H:
	g = e + 2
	goto b
I:
	g = e + 1
	goto b
m:
	n = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if n != 0 {
		goto E
	}
	Y = b + 112
	goto l
y:
	ag = 0
	ah = (ag - l2) & 3
	if ah == ag {
		T = l2
		goto J
	}
	ai = ah
	R = l2
	S = b + 128 + l2<<2
K:
	bq = *(*int32)(unsafe.Add(a, uint32(S)))
	if bq == 0 {
		g = R
		goto b
	}
	aj = R + 1
	ak = ai + -1
	if ak != 0 {
		ai = ak
		R = aj
		S = S + 4
		goto K
	}
	T = aj
J:
	if uint32(l2+-1) < 3 {
		goto m
	}
	e = T
	f = b + 128 + T<<2
L:
	br = *(*int32)(unsafe.Add(a, uint32(f)))
	if br == 0 {
		g = e
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if bs == 0 {
		goto I
	}
	bt = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if bt == 0 {
		goto H
	}
	bu = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if bu == 0 {
		goto G
	}
	al = 4
	am = e + al
	if am != al {
		e = am
		f = f + 16
		goto L
	}
	goto m
B:
	Q = 0
	bo = m.G1
	bp = Fn6687(m, l3, ab, b+96, Q, b+128, l2, k, bo+26855, Q)
	a = m.M
	if bp < Q {
		goto a
	}
	goto y
u:
	if l2 != 4 {
		goto D
	}
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 26855
	bh = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bh
	bi = m.G16
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, P+96156, b)
	a = m.M
	goto a
v:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < af {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = af + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = N
	O = 0
	bf = m.G1
	bg = Fn6687(m, l3, ab, b+96, O, b+128, l2, k, bf+26855, O)
	a = m.M
	if bg < O {
		goto a
	}
	if 3 < uint32(l2) {
		goto m
	}
	goto y
w:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ae {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ae + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = L
	goto v
x:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ad {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ad + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = K
	goto w
C:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ac {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ac + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = J
	goto x
F:
	q = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if q == 0 {
		Y = b + 120
		goto l
	}
	an = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[47])))
	U = *(*int32)(unsafe.Add(a, uint32(b)+140))
	V = *(*int32)(unsafe.Add(a, uint32(b)+136))
	W = *(*int32)(unsafe.Add(a, uint32(b)+132))
	X = *(*int32)(unsafe.Add(a, uint32(b)+128))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[48])))
	if ao < 1 {
		goto z
	}
	by = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if by != 108 {
		goto z
	}
	ap = m.G1
	aq = ao + -1
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[48]))) = aq
	s = *(*int32)(unsafe.Add(a, uint32(ap+957284+aq<<2)+uint32(_consts[49])))
	base.MemoryFill(m, s, int32(0), int32(108))
	bz = m.Env.PyObject_Init(m, s, r)
	a = m.M
	m.Env.PyObject_GC_Track(m, s)
	a = m.M
	c = s
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = X
	av = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < av {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = av + 1
R:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = W
	aw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aw {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aw + 1
S:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = V
	ax = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ax {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ax + 1
T:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = U
	ay = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ay {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ay + 1
U:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < az {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = az + 1
V:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aA {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aA + 1
W:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = q
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aB {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aB + 1
X:
	bB = m.G2
	t = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[50])))
	bD = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[51])))
	bE = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[52])))
	bF = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[53])))
	u = Fn6723(m, bB+3544, bC, c, bD, bE, bF)
	a = m.M
	if u == 0 {
		h = c
		goto n
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		d = u
		goto e
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD == 0 {
		aI = u
		aJ = c
		goto A
	}
	d = u
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if v == 0 {
		goto o
	}
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aK {
		goto o
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aL
	if aL != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
o:
	w = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if w == 0 {
		goto p
	}
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aM {
		goto p
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aN
	if aN != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
p:
	x = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if x == 0 {
		goto q
	}
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aO {
		goto q
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aP
	if aP != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
q:
	y = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if y == 0 {
		goto r
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aQ {
		goto r
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aR
	if aR != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
r:
	z = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if z == 0 {
		goto s
	}
	aS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aS {
		goto s
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aT
	if aT != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
s:
	A = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if A == 0 {
		goto t
	}
	aU = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aU {
		goto t
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aV
	if aV != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
t:
	B = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if B == 0 {
		i = d
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aW {
		i = d
		goto d
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aX
	if aX != 0 {
		i = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	i = d
	goto d
A:
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	d = aI
	goto e
n:
	aE = m.G1
	Fn6255(m, aE+26819, 2595, aE+2714)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aF {
		d = 0
		goto e
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aG
	aH = 0
	if aG != 0 {
		d = aH
		goto e
	}
	aI = aH
	aJ = h
	goto A
z:
	bA = *(*int32)(unsafe.Add(a, uint32(r)+152))
	ar = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, r, 0)
	a = m.M
	if ar != 0 {
		c = ar
		goto Q
	}
	as = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < at {
		h = as
		goto n
	}
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(au))) = at + 1
	h = au
	goto n
}
func Fn6975(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ad, bw, c, d, bx, by, ae, bz, bA, bB, bC, af, L, bD, ag, bE int32
	var bF, g, ah, bG, bH, ai, aj, ak, al, D, bI, am, bJ, N, E, F int32
	var G, an, ao, ap, bK, bL, t, n, b, O, h, bM, bN, aq, bO, P int32
	var ar, Q, as, R, at, S, au, av, bP, bQ, bR, aw, ax, ay, az, bS int32
	var aA, p, H, aB, aC, aD, bT, T, bU, u, aE, aF, bV, bW, bX, aG int32
	var j, bY, bZ, U, V, aH, aI, aJ, aK, v, aL, aM, q, b0, aN, i int32
	var aO, aP, aQ, aR, b1, b2, b3, b4, aS, aT, aU, aV, w, I, b5, k int32
	var b6, b7, W, X, aW, aX, aY, aZ, a0, x, a1, r, Y, y, a2, a3 int32
	var a4, a5, a6, a7, a8, a9, Z, ba, bb, J, bc, bd, b8, l, b9, ca int32
	var aa, ab, be, bf, bg, bh, s, z, bi, bj, ac, K, bk, bl, bm, bn int32
	var bo, bp, A, B, C, bq, br, e, f, bs, bt, o, cb, bu, cc, bv int32
	ad = 0
	bw = m.G0
	c = bw - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ad
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bx {
	case 0:
		goto D
	case 1:
		goto E
	default:
		bv = ad
	}
F:
	m.G0 = c + 16
	return bv
m:
	cc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bv = cc
	goto F
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6268(m, l0)
	a = m.M
	goto m
b:
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cb == 0 {
		goto d
	}
	Fn6696(m, 0)
	a = m.M
	bu = m.G1
	Fn6255(m, bu+44800, o, bu+2714)
	a = m.M
	goto d
a:
	if f == 0 {
		o = e
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bs {
		o = e
		goto b
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bt
	if bt != 0 {
		o = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	o = e
	goto b
g:
	bq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bq {
		e = B
		f = C
		goto a
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = br
	if br != 0 {
		e = B
		f = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	e = B
	f = C
	goto a
c:
	O = c + 8
	h = t
e:
	if n != 0 {
		goto G
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bN = m.G11
	aq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bM != bN {
		goto H
	}
	if aq <= h {
		goto f
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	P = *(*int32)(unsafe.Add(a, uint32(bO+h<<2)))
	ar = *(*int32)(unsafe.Add(a, uint32(P)))
	if ar < 1073741824 {
		R = P
		at = ar
		goto n
	}
	S = P
o:
	aA = S
	p = h + 1
I:
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aA
	if H == 0 {
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aB {
		goto h
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aC
	if aC != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
h:
	aD = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[29])))
	T = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[54])))
	bU = *(*int32)(unsafe.Add(a, uint32(T)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bT, T, bU)
	a = m.M
	if u == 0 {
		goto J
	}
	aE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aE {
		j = u
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aE + 1
	j = u
p:
	bY = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bZ = m.G32
	if bY == bZ {
		goto K
	}
	v = j
	aL = -2147483647
	aM = O
	q = 0
L:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b0
	aN = 0
	i = Fn6235(m, v, aM, aL, aN)
	a = m.M
	if q == aN {
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aO {
		goto i
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aP
	if aP != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aQ {
		goto q
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aR
	if aR != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	if i != 0 {
		goto M
	}
	e = 7176
	f = b
	goto a
E:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ap
	if l2 == ap {
		goto N
	}
	bK = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bL = *(*int32)(unsafe.Add(a, uint32(d)+20))
	t = bL
	n = bK
	b = ao
	goto c
D:
	by = m.G5
	if l2 == by {
		goto O
	}
	ae = 7166
	if l2 == 0 {
		o = ae
		goto b
	}
	bz = m.G1
	bA = m.G16
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	m.Env.PyErr_SetString(m, bB, bz+67737)
	a = m.M
	o = ae
	goto b
O:
	bC = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[55])))
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(bD)+72))
	if ag == 0 {
		goto P
	}
	bE = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, L, af)
	a = m.M
	g = bE
Q:
	if g != 0 {
		goto R
	}
	o = 7175
	goto b
P:
	bF = m.Env.PyObject_GetAttr(m, L, af)
	a = m.M
	g = bF
	goto Q
R:
	ah = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bG = m.G11
	if ah == bG {
		goto S
	}
	bH = m.G13
	if ah != bH {
		goto T
	}
S:
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if ai <= 1073741823 {
		goto U
	}
	t = 0
	n = 0
	b = g
	goto c
r:
	if 1073741823 < N {
		t = E
		n = F
		b = G
		goto c
	}
	an = N + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	if an != 0 {
		t = E
		n = F
		b = G
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	t = E
	n = F
	b = G
	goto c
T:
	al = 7175
	D = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if D != 0 {
		goto V
	}
	A = g
	B = al
	C = 0
	goto g
U:
	aj = ai + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = aj
	ak = 0
	N = aj
	E = ak
	F = ak
	G = g
	goto r
V:
	bI = *(*int32)(unsafe.Add(a, uint32(D)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bI)+112))
	if am == 0 {
		A = g
		B = al
		C = D
		goto g
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(g)))
	N = bJ
	E = -1
	F = am
	G = D
	goto r
N:
	e = 7177
	f = ao
	goto a
f:
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
s:
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < az {
		goto d
	}
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(bS))) = az + 1
	goto d
G:
	au = m.T0[n].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if au != 0 {
		aA = au
		p = h
		goto I
	}
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		goto f
	}
	bP = m.G15
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = Fn6292(m, av, bQ)
	a = m.M
	if bR != 0 {
		goto W
	}
	e = 7175
	f = b
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(R))) = at + 1
	S = R
	goto o
H:
	if aq <= h {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b+16+h<<2)))
	as = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < as {
		S = Q
		goto o
	}
	R = Q
	at = as
	goto n
W:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
J:
	aF = m.Env.PyErr_Occurred(m)
	a = m.M
	if aF == 0 {
		goto t
	}
	bV = m.G20
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_GivenExceptionMatches(m, aF, bW)
	a = m.M
	if bX != 0 {
		goto X
	}
	e = 7176
	f = b
	goto a
t:
	aG = Fn6258(m, T)
	a = m.M
	if aG != 0 {
		j = aG
		goto p
	}
	e = 7176
	f = b
	goto a
X:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
K:
	U = *(*int32)(unsafe.Add(a, uint32(j)+8))
	V = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aH {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aH + 1
Y:
	aI = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aI {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aI + 1
Z:
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aJ {
		goto u
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aK
	if aK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	v = U
	aL = 2
	aM = c + 4
	q = V
	goto L
M:
	b1 = m.G26
	if i == b1 {
		goto v
	}
	b2 = m.G14
	if i == b2 {
		goto v
	}
	b3 = m.G5
	if i != b3 {
		goto aa
	}
v:
	b4 = m.G26
	aT = base.B2i32(i == b4)
ab:
	aU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aU {
		goto w
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aV
	if aV != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if aT == 0 {
		goto ac
	}
	if 1073741823 < I {
		k = w
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	k = b5
ad:
	b6 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b7 = m.G32
	if b6 == b7 {
		goto ae
	}
	a0 = -2147483648
	x = k
	a1 = O
	r = 0
af:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	y = Fn6235(m, x, a1, a0, Y)
	a = m.M
	if r == Y {
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a2 {
		goto j
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a3
	if a3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	a4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a4 {
		goto x
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a5
	if a5 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
x:
	a6 = 7177
	if y == 0 {
		e = a6
		f = b
		goto a
	}
	a7 = Fn6701(m, l0, y, c+12)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a8 {
		goto y
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a9
	if a9 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
y:
	if a7 == 1 {
		goto ag
	}
	if a7 != 0 {
		e = a6
		f = b
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ba {
		goto z
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bb
	if bb != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	h = p
	goto e
aa:
	aS = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= aS {
		aT = aS
		goto ab
	}
	A = i
	B = 7176
	C = b
	goto g
ac:
	if 1073741823 < I {
		l = w
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	l = b8
ah:
	b9 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ca = m.G32
	if b9 == ca {
		goto ai
	}
	s = 0
	z = l
	bi = O
	bj = -2147483648
aj:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s
	K = Fn6235(m, z, bi, bj, ac)
	a = m.M
	if s == ac {
		goto k
	}
	bk = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bk {
		goto k
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bl
	if bl != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	bm = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bm {
		goto A
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bn
	if bn != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
A:
	if K != 0 {
		goto ak
	}
	e = 7179
	f = b
	goto a
ae:
	W = *(*int32)(unsafe.Add(a, uint32(k)+8))
	X = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aW {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aW + 1
al:
	aX = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aX {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aX + 1
am:
	aY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aY {
		goto B
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aZ
	if aZ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
B:
	a0 = 1
	x = W
	a1 = c + 4
	r = X
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = p
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if J == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bc = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bc {
		goto l
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bd
	if bd != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto m
ai:
	aa = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(l)+12))
	be = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < be {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = be + 1
an:
	bf = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bf {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bf + 1
ao:
	bg = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bg {
		goto C
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bh
	if bh != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	s = ab
	z = aa
	bi = c + 4
	bj = 1
	goto aj
ak:
	bo = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bo {
		h = p
		goto e
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bp
	if bp != 0 {
		h = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	h = p
	goto e
}
func Fn6977(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ad, bw, c, d, bx, by, ae, bz, bA, bB, bC, af, L, bD, ag, bE int32
	var bF, g, ah, bG, bH, ai, aj, ak, al, D, bI, am, bJ, N, E, F int32
	var G, an, ao, ap, bK, bL, t, n, b, O, h, bM, bN, aq, bO, P int32
	var ar, Q, as, R, at, S, au, av, bP, bQ, bR, aw, ax, ay, az, bS int32
	var aA, p, H, aB, aC, aD, bT, T, bU, u, aE, aF, bV, bW, bX, aG int32
	var j, bY, bZ, U, V, aH, aI, aJ, aK, v, aL, aM, q, b0, aN, i int32
	var aO, aP, aQ, aR, b1, b2, b3, b4, aS, aT, aU, aV, w, I, b5, k int32
	var b6, b7, W, X, aW, aX, aY, aZ, a0, x, a1, r, Y, y, a2, a3 int32
	var a4, a5, a6, a7, a8, a9, Z, ba, bb, J, bc, bd, b8, l, b9, ca int32
	var aa, ab, be, bf, bg, bh, s, z, bi, bj, ac, K, bk, bl, bm, bn int32
	var bo, bp, A, B, C, bq, br, e, f, bs, bt, o, cb, bu, cc, bv int32
	ad = 0
	bw = m.G0
	c = bw - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ad
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bx {
	case 0:
		goto D
	case 1:
		goto E
	default:
		bv = ad
	}
F:
	m.G0 = c + 16
	return bv
m:
	cc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bv = cc
	goto F
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6268(m, l0)
	a = m.M
	goto m
b:
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cb == 0 {
		goto d
	}
	Fn6696(m, 0)
	a = m.M
	bu = m.G1
	Fn6255(m, bu+47204, o, bu+2714)
	a = m.M
	goto d
a:
	if f == 0 {
		o = e
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bs {
		o = e
		goto b
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bt
	if bt != 0 {
		o = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	o = e
	goto b
g:
	bq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bq {
		e = B
		f = C
		goto a
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = br
	if br != 0 {
		e = B
		f = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	e = B
	f = C
	goto a
c:
	O = c + 8
	h = t
e:
	if n != 0 {
		goto G
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bN = m.G11
	aq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bM != bN {
		goto H
	}
	if aq <= h {
		goto f
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	P = *(*int32)(unsafe.Add(a, uint32(bO+h<<2)))
	ar = *(*int32)(unsafe.Add(a, uint32(P)))
	if ar < 1073741824 {
		R = P
		at = ar
		goto n
	}
	S = P
o:
	aA = S
	p = h + 1
I:
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aA
	if H == 0 {
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aB {
		goto h
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aC
	if aC != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
h:
	aD = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[29])))
	T = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[54])))
	bU = *(*int32)(unsafe.Add(a, uint32(T)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bT, T, bU)
	a = m.M
	if u == 0 {
		goto J
	}
	aE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aE {
		j = u
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aE + 1
	j = u
p:
	bY = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bZ = m.G32
	if bY == bZ {
		goto K
	}
	v = j
	aL = -2147483647
	aM = O
	q = 0
L:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b0
	aN = 0
	i = Fn6235(m, v, aM, aL, aN)
	a = m.M
	if q == aN {
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aO {
		goto i
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aP
	if aP != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aQ {
		goto q
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aR
	if aR != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	if i != 0 {
		goto M
	}
	e = 7192
	f = b
	goto a
E:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ap
	if l2 == ap {
		goto N
	}
	bK = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bL = *(*int32)(unsafe.Add(a, uint32(d)+20))
	t = bL
	n = bK
	b = ao
	goto c
D:
	by = m.G5
	if l2 == by {
		goto O
	}
	ae = 7182
	if l2 == 0 {
		o = ae
		goto b
	}
	bz = m.G1
	bA = m.G16
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	m.Env.PyErr_SetString(m, bB, bz+67737)
	a = m.M
	o = ae
	goto b
O:
	bC = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[56])))
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(bD)+72))
	if ag == 0 {
		goto P
	}
	bE = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, L, af)
	a = m.M
	g = bE
Q:
	if g != 0 {
		goto R
	}
	o = 7191
	goto b
P:
	bF = m.Env.PyObject_GetAttr(m, L, af)
	a = m.M
	g = bF
	goto Q
R:
	ah = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bG = m.G11
	if ah == bG {
		goto S
	}
	bH = m.G13
	if ah != bH {
		goto T
	}
S:
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if ai <= 1073741823 {
		goto U
	}
	t = 0
	n = 0
	b = g
	goto c
r:
	if 1073741823 < N {
		t = E
		n = F
		b = G
		goto c
	}
	an = N + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	if an != 0 {
		t = E
		n = F
		b = G
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	t = E
	n = F
	b = G
	goto c
T:
	al = 7191
	D = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if D != 0 {
		goto V
	}
	A = g
	B = al
	C = 0
	goto g
U:
	aj = ai + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = aj
	ak = 0
	N = aj
	E = ak
	F = ak
	G = g
	goto r
V:
	bI = *(*int32)(unsafe.Add(a, uint32(D)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bI)+112))
	if am == 0 {
		A = g
		B = al
		C = D
		goto g
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(g)))
	N = bJ
	E = -1
	F = am
	G = D
	goto r
N:
	e = 7193
	f = ao
	goto a
f:
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
s:
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < az {
		goto d
	}
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(bS))) = az + 1
	goto d
G:
	au = m.T0[n].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if au != 0 {
		aA = au
		p = h
		goto I
	}
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		goto f
	}
	bP = m.G15
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = Fn6292(m, av, bQ)
	a = m.M
	if bR != 0 {
		goto W
	}
	e = 7191
	f = b
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(R))) = at + 1
	S = R
	goto o
H:
	if aq <= h {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b+16+h<<2)))
	as = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < as {
		S = Q
		goto o
	}
	R = Q
	at = as
	goto n
W:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
J:
	aF = m.Env.PyErr_Occurred(m)
	a = m.M
	if aF == 0 {
		goto t
	}
	bV = m.G20
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_GivenExceptionMatches(m, aF, bW)
	a = m.M
	if bX != 0 {
		goto X
	}
	e = 7192
	f = b
	goto a
t:
	aG = Fn6258(m, T)
	a = m.M
	if aG != 0 {
		j = aG
		goto p
	}
	e = 7192
	f = b
	goto a
X:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
K:
	U = *(*int32)(unsafe.Add(a, uint32(j)+8))
	V = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aH {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aH + 1
Y:
	aI = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aI {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aI + 1
Z:
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aJ {
		goto u
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aK
	if aK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	v = U
	aL = 2
	aM = c + 4
	q = V
	goto L
M:
	b1 = m.G26
	if i == b1 {
		goto v
	}
	b2 = m.G14
	if i == b2 {
		goto v
	}
	b3 = m.G5
	if i != b3 {
		goto aa
	}
v:
	b4 = m.G26
	aT = base.B2i32(i == b4)
ab:
	aU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aU {
		goto w
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aV
	if aV != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if aT == 0 {
		goto ac
	}
	if 1073741823 < I {
		k = w
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	k = b5
ad:
	b6 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b7 = m.G32
	if b6 == b7 {
		goto ae
	}
	a0 = -2147483648
	x = k
	a1 = O
	r = 0
af:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	y = Fn6235(m, x, a1, a0, Y)
	a = m.M
	if r == Y {
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a2 {
		goto j
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a3
	if a3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	a4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a4 {
		goto x
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a5
	if a5 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
x:
	a6 = 7193
	if y == 0 {
		e = a6
		f = b
		goto a
	}
	a7 = Fn6701(m, l0, y, c+12)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a8 {
		goto y
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a9
	if a9 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
y:
	if a7 == 1 {
		goto ag
	}
	if a7 != 0 {
		e = a6
		f = b
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ba {
		goto z
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bb
	if bb != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	h = p
	goto e
aa:
	aS = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= aS {
		aT = aS
		goto ab
	}
	A = i
	B = 7192
	C = b
	goto g
ac:
	if 1073741823 < I {
		l = w
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	l = b8
ah:
	b9 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ca = m.G32
	if b9 == ca {
		goto ai
	}
	s = 0
	z = l
	bi = O
	bj = -2147483648
aj:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s
	K = Fn6235(m, z, bi, bj, ac)
	a = m.M
	if s == ac {
		goto k
	}
	bk = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bk {
		goto k
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bl
	if bl != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	bm = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bm {
		goto A
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bn
	if bn != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
A:
	if K != 0 {
		goto ak
	}
	e = 7195
	f = b
	goto a
ae:
	W = *(*int32)(unsafe.Add(a, uint32(k)+8))
	X = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aW {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aW + 1
al:
	aX = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aX {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aX + 1
am:
	aY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aY {
		goto B
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aZ
	if aZ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
B:
	a0 = 1
	x = W
	a1 = c + 4
	r = X
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = p
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if J == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bc = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bc {
		goto l
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bd
	if bd != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto m
ai:
	aa = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(l)+12))
	be = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < be {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = be + 1
an:
	bf = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bf {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bf + 1
ao:
	bg = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bg {
		goto C
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bh
	if bh != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	s = ab
	z = aa
	bi = c + 4
	bj = 1
	goto aj
ak:
	bo = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bo {
		h = p
		goto e
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bp
	if bp != 0 {
		h = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	h = p
	goto e
}
func Fn7811(m *base.Module) int32 {
	a := m.M
	var ab, b, y, d, r, ac, ad, ae, af, ag, z, g, ah, ai, aj, ak int32
	var al, am, an, ao, ap, A, s, aq, ar, as, at, au, B, c, av, aw int32
	var ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, C, D, E int32
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, F, t, ba, bb, bc, bd int32
	var be, G, u, bf, bg, bh, bi, bj, H, h, bk, bl, bm, bn, bo, bp int32
	var bq, br, I, i, bs, bt, bu, bv, bw, bx, by, bz, J, l, bA, bB int32
	var bC, bD, bE, bF, K, n, bG, bH, bI, bJ, bK, bL, L, e, bM, bN int32
	var bO, bP, bQ, N, bR, bS, bT, bU, O, f, bV, bW, bX, bY, bZ, b0 int32
	var b1, b2, b3, b4, P, o, b5, b6, b7, b8, b9, ca, Q, j, cb, cc int32
	var cd, R, ce, cf, cg, ch, S, p, ci, cj, ck, cl, cm, cn, T, k int32
	var co, cp, cq, cr, cs, ct, cu, U, q, cv, cw, cx, cy, cz, cA, V int32
	var W, X, w, Y, x, Z, aa, v int32
	ab = m.G0
	b = ab - 256
	m.G0 = b
	y = -1
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		v = y
		goto b
	}
	r = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[59])))
	af = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[60])))
	ag = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[61])))
	z = Fn7831(m, b+76, b+80, ae, af, ag, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[62]))) = z
	if z == 0 {
		goto a
	}
	g = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = al
	am = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	an = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[59])))
	ao = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[69])))
	ap = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[70])))
	A = Fn7831(m, b+72, b+80, an, ao, ap, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[71]))) = A
	if A == 0 {
		goto a
	}
	s = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[59])))
	at = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[60])))
	au = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[61])))
	B = Fn7831(m, b+68, b+80, as, at, au, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[74]))) = B
	if B == 0 {
		goto a
	}
	c = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aZ
	C = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = C
	D = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = D
	E = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = E
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[109])))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[69])))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[59])))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a9
	F = Fn7831(m, b+64, b+80, a8, a7, a6, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[111]))) = F
	if F == 0 {
		goto a
	}
	t = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[59])))
	bd = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[102])))
	be = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[114])))
	G = Fn7831(m, b+60, b+80, bc, bd, be, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[115]))) = G
	if G == 0 {
		goto a
	}
	u = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[59])))
	bi = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[103])))
	bj = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[117])))
	H = Fn7831(m, b+56, b+80, bh, bi, bj, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[118]))) = H
	if H == 0 {
		goto a
	}
	h = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[59])))
	bq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[101])))
	br = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[124])))
	I = Fn7831(m, b+52, b+80, bp, bq, br, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[125]))) = I
	if I == 0 {
		goto a
	}
	i = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[59])))
	by = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[129])))
	bz = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[130])))
	J = Fn7831(m, b+48, b+80, bx, by, bz, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[131]))) = J
	if J == 0 {
		goto a
	}
	l = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[59])))
	bE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[133])))
	bF = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[134])))
	K = Fn7831(m, b+44, b+80, bD, bE, bF, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[135]))) = K
	if K == 0 {
		goto a
	}
	n = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[59])))
	bK = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[139])))
	bL = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[140])))
	L = Fn7831(m, b+40, b+80, bJ, bK, bL, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[141]))) = L
	if L == 0 {
		goto a
	}
	e = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bQ
	N = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = N
	bR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[59])))
	bT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[143])))
	bU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[144])))
	O = Fn7831(m, b+36, b+80, bS, bT, bU, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[145]))) = O
	if O == 0 {
		goto a
	}
	f = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[59])))
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[151])))
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[152])))
	P = Fn7831(m, b+32, b+80, b2, b3, b4, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[153]))) = P
	if P == 0 {
		goto a
	}
	o = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[59])))
	b9 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[155])))
	ca = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[156])))
	Q = Fn7831(m, b+28, b+80, b8, b9, ca, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[157]))) = Q
	if Q == 0 {
		goto a
	}
	j = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cd
	R = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = R
	ce = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[59])))
	cg = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[155])))
	ch = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[160])))
	S = Fn7831(m, b+24, b+80, cf, cg, ch, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[161]))) = S
	if S == 0 {
		goto a
	}
	p = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[59])))
	cm = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[163])))
	cn = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[164])))
	T = Fn7831(m, b+20, b+80, cl, cm, cn, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[165]))) = T
	if T == 0 {
		goto a
	}
	k = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[59])))
	ct = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[168])))
	cu = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[169])))
	U = Fn7831(m, b+16, b+80, cs, ct, cu, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[170]))) = U
	if U == 0 {
		goto a
	}
	q = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[59])))
	cz = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[172])))
	cA = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[173])))
	V = Fn7831(m, b+12, b+80, cy, cz, cA, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[174]))) = V
	if V == 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		v = 0
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	w = 0
	if X == w {
		aa = w
		goto c
	}
	v = w
b:
	m.G0 = b + 256
	return v
c:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	v = aa
	goto b
a:
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		v = y
		goto b
	}
	x = -1
	Z = Y + x
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		v = x
		goto b
	}
	aa = x
	goto c
}
func Fn8349(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var L, a3, b, k, a4, a5, N, a6, a7, a8, z, a9, t, O, ba, bb int32
	var bc, bd, P, be, Q, bf, bg, e, R, S, T, bh, bi, i, U, A int32
	var V, W, X, bj, bk, bl, bm, Y, Z, aa, ab, ac, ad, u, ae, bn int32
	var bo, bp, bq, af, br, ag, bs, bt, f, B, ah, ai, bu, bv, n, aj int32
	var C, ak, al, am, an, ao, ap, D, aq, ar, v, w, as, at, au, bw int32
	var bx, by, av, x, aw, bz, bA, bB, bC, ax, bD, ay, bE, bF, g, E int32
	var az, aA, bG, bH, o, aB, F, aC, aD, aE, aF, aG, aH, bI, y, aI int32
	var aJ, l, aK, bJ, bK, aL, bL, bM, bN, d, aM, bO, p, bP, bQ, G int32
	var bR, bS, bT, j, bU, bV, bW, bX, bY, H, aN, aO, bZ, q, aP, aQ int32
	var I, aR, b0, b1, aS, b2, b3, b4, h, b5, b6, b7, b8, aT, J, r int32
	var s, aU, aV, c, b9, aW, aX, aY, aZ, ca, K, a0, cb, a1, cc, a2 int32
	_, _, _ = bc, bp, bB
	L = 0
	a3 = m.G0
	b = a3 - 48
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch a4 {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	default:
		a2 = L
	}
F:
	m.G0 = b + 48
	return a2
e:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+44))
	a2 = cc
	goto F
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8168(m, l0)
	a = m.M
	goto e
f:
	K = *(*int32)(unsafe.Add(a, uint32(k)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a0 {
		a1 = K
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = a0 + 1
	cb = *(*int32)(unsafe.Add(a, uint32(k)+12))
	a1 = cb
G:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a1
	goto b
o:
	aY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aY {
		goto p
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aZ
	if aZ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	if aX != 0 {
		goto f
	}
	ca = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(ca)+8)) = 1
	goto f
a:
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if b9 == 0 {
		goto b
	}
	aW = m.G1
	Fn8336(m)
	a = m.M
	Fn8157(m, aW+59950, c, aW+1010)
	a = m.M
	goto b
g:
	aU = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aU {
		c = s
		goto a
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aV
	if aV != 0 {
		c = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	c = s
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = l
	aK = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bJ = m.G9
	bK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[177])))
	if aK == bJ {
		goto H
	}
	bL = m.G10
	if aK != bL {
		goto I
	}
H:
	bM = Fn8343(m, l, aL)
	a = m.M
	d = bM
J:
	aM = 146
	if d == 0 {
		c = aM
		goto a
	}
	bO = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[178])))
	bP = m.G5
	if p != bP {
		goto K
	}
	bQ = m.G5
	if d != bQ {
		goto c
	}
	q = 1
d:
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		goto q
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	if q == 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(I)+4))
	b0 = m.G9
	b1 = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[179])))
	if aR == b0 {
		goto L
	}
	b2 = m.G10
	if aR != b2 {
		goto M
	}
L:
	b3 = Fn8343(m, I, aS)
	a = m.M
	h = b3
N:
	if h == 0 {
		c = aM
		goto a
	}
	b5 = m.G26
	if h == b5 {
		goto r
	}
	b6 = m.G14
	if h == b6 {
		goto r
	}
	b7 = m.G5
	if h != b7 {
		goto O
	}
r:
	b8 = m.G26
	aX = base.B2i32(h == b8)
	goto o
s:
	x = *(*int32)(unsafe.Add(a, uint32(av)+32))
	if x != 0 {
		goto P
	}
	aw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aw + 44636
	bz = m.G17
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, aw+67147, b)
	a = m.M
	c = 145
	goto a
Q:
	au = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[177])))
	bx = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[180])))
	by = m.Env.PyDict_SetItem(m, v, bw, bx)
	a = m.M
	if 0 <= by {
		goto R
	}
	r = v
	s = 144
	goto g
S:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if w == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	as = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < as {
		goto i
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = at
	if at != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto e
t:
	v = m.Env.PyDict_New(m)
	a = m.M
	if v != 0 {
		goto Q
	}
	c = 144
	goto a
u:
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		goto v
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	ad = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if aa == 0 {
		av = ad
		goto s
	}
	u = *(*int32)(unsafe.Add(a, uint32(ad)+32))
	if u != 0 {
		goto T
	}
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ae + 44636
	bn = m.G17
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, ae+67147, b+32)
	a = m.M
	c = 143
	goto a
E:
	if l2 != 0 {
		goto U
	}
	c = 145
	goto a
D:
	if l2 != 0 {
		goto t
	}
	c = 143
	goto a
C:
	a5 = m.G5
	if l2 == a5 {
		goto V
	}
	N = 140
	if l2 == 0 {
		c = N
		goto a
	}
	a6 = m.G1
	a7 = m.G16
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	m.Env.PyErr_SetString(m, a8, a6+67737)
	a = m.M
	c = N
	goto a
V:
	z = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if a9 == 0 {
		av = z
		goto s
	}
	t = *(*int32)(unsafe.Add(a, uint32(z)+32))
	if t == 0 {
		O = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = O + 44636
		ba = m.G17
		bb = *(*int32)(unsafe.Add(a, uint32(ba)))
		bc = m.Env.PyErr_Format(m, bb, O+67147, b+16)
		a = m.M
		c = 142
		goto a
	}
	bd = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[175])))
	be = *(*int32)(unsafe.Add(a, uint32(t)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(be)+72))
	if Q == 0 {
		goto W
	}
	bf = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, t, P)
	a = m.M
	e = bf
X:
	R = 142
	if e == 0 {
		c = R
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < S {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = S + 1
Y:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = T
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	i = m.Env.PyObject_VectorcallMethod(m, bi, b+36, int32(-2147483647), T)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		goto j
	}
	A = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		W = A
		goto Z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < V {
		goto j
	}
	W = V
Z:
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	if i == 0 {
		c = R
		goto a
	}
	bj = m.G26
	if i == bj {
		goto w
	}
	bk = m.G14
	if i == bk {
		goto w
	}
	bl = m.G5
	if i != bl {
		goto aa
	}
w:
	bm = m.G26
	aa = base.B2i32(i == bm)
	goto u
W:
	bg = m.Env.PyObject_GetAttr(m, t, P)
	a = m.M
	e = bg
	goto X
aa:
	Y = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= Y {
		aa = Y
		goto u
	}
	r = i
	s = 142
	goto g
U:
	Z = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < Z {
		l = l2
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = Z + 1
	l = l2
	goto h
T:
	bq = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[182])))
	br = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(br)+72))
	if ag == 0 {
		goto ab
	}
	bs = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, u, af)
	a = m.M
	f = bs
ac:
	B = 143
	if f == 0 {
		c = B
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ah + 1
ad:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ai
	bu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	n = m.Env.PyObject_VectorcallMethod(m, bv, b+36, int32(-2147483647), ai)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		goto k
	}
	C = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	if C != 0 {
		al = C
		goto ae
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto k
	}
	al = ak
ae:
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	if n == 0 {
		c = B
		goto a
	}
	an = Fn8335(m, l0, n, b+44)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ao {
		goto x
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ap
	if ap != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	if an == 1 {
		goto S
	}
	if an != 0 {
		c = B
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aq = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aq {
		goto y
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ar
	if ar != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	goto t
ab:
	bt = m.Env.PyObject_GetAttr(m, u, af)
	a = m.M
	f = bt
	goto ac
R:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v
	goto b
P:
	bC = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[175])))
	bD = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bD)+72))
	if ay == 0 {
		goto af
	}
	bE = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, x, ax)
	a = m.M
	g = bE
ag:
	E = 145
	if g == 0 {
		c = E
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = az + 1
ah:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aA
	bG = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	o = m.Env.PyObject_VectorcallMethod(m, bH, b+36, int32(-2147483647), aA)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aB {
		goto l
	}
	F = aB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	if F != 0 {
		aD = F
		goto ai
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aC {
		goto l
	}
	aD = aC
ai:
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aE
	if aE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	if o == 0 {
		c = E
		goto a
	}
	aF = Fn8335(m, l0, o, b+44)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aG {
		goto z
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aH
	if aH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
z:
	if aF == 1 {
		goto aj
	}
	if aF != 0 {
		c = E
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	l = bI
	goto h
af:
	bF = m.Env.PyObject_GetAttr(m, x, ax)
	a = m.M
	g = bF
	goto ag
aj:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if y == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aI {
		goto m
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aJ
	if aJ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto e
I:
	bN = m.Env.PyObject_GetItem(m, l, aL)
	a = m.M
	d = bN
	goto J
n:
	r = J
	s = 146
	goto g
ak:
	bZ = m.Env.PyUnicode_Equal(m, d, p)
	a = m.M
	q = base.B2i32(bZ != 0)
	goto d
c:
	j = m.Env.PyObject_RichCompare(m, d, p, int32(2))
	a = m.M
	if j == 0 {
		J = d
		goto n
	}
	bU = m.G26
	if j == bU {
		goto A
	}
	bV = m.G14
	if j == bV {
		goto A
	}
	bW = m.G5
	if j != bW {
		goto al
	}
A:
	bX = m.G26
	H = base.B2i32(j == bX)
am:
	aN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aN {
		goto B
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aO
	if aO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	if 0 <= H {
		q = H
		goto d
	}
	J = d
	goto n
K:
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bR = m.G25
	if G == bR {
		goto c
	}
	bS = m.G27
	if G != bS {
		goto an
	}
	if d != p {
		goto c
	}
	q = 1
	goto d
an:
	bT = m.G33
	if G != bT {
		goto c
	}
	if d != p {
		goto ak
	}
	q = 1
	goto d
al:
	bY = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	H = bY
	goto am
M:
	b4 = m.Env.PyObject_GetItem(m, I, aS)
	a = m.M
	h = b4
	goto N
O:
	aT = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= aT {
		aX = aT
		goto o
	}
	J = h
	goto n
}
func Fn8743(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bh, b, V, bi, z, W, J, X, K, Y, bj, bk, L, Z, N, aa int32
	var A, bl, bm, bn, bo, bp, ab, O, P, ac, bq, ad, ae, Q, j, k int32
	var br, bs, bt, bu, af, bv, ag, l, n, bw, ah, bx, by, d, bz, ai int32
	var bA, aj, bB, bC, f, ak, bD, R, bE, u, al, am, bF, bG, bH, an int32
	var c, bI, ao, bJ, ap, bK, bL, g, aq, ar, e, as, at, bM, au, bN int32
	var av, bO, bP, h, aw, o, ax, ay, p, az, aA, aB, aC, S, v, bQ int32
	var bR, T, U, aD, aE, aF, aG, w, q, aH, aI, aJ, aK, aL, aM, aN int32
	var aO, aP, aQ, aR, aS, aT, aU, B, C, r, s, t, aV, aW, aX, aY int32
	var aZ, a0, a1, a2, a3, D, a4, a5, a6, a7, i, E, a8, a9, F, ba int32
	var bb, x, G, bS, bT, bU, H, bc, bd, I, be, bf, bg, y int32
	var bV int64
	_, _ = bn, bU
	bh = m.G0
	b = bh - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	V = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bi
	bV = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bV
	if l3 == 0 {
		goto o
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto c
	}
	if z == 0 {
		goto o
	}
	W = l1 + l2<<2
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
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 74198
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 29040
	bl = m.G16
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, A+106044, b)
	a = m.M
d:
	I = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if I == 0 {
		goto h
	}
	be = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < be {
		goto h
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bf
	if bf != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
h:
	bg = m.G1
	Fn8548(m, bg+74179, 878, bg+1614)
	a = m.M
	y = 0
e:
	m.G0 = b + 80
	return y
c:
	H = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if H == 0 {
		goto d
	}
	bc = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bc {
		goto d
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bd
	if bd != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 74198
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 29040
	bS = m.G16
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, G+106044, b+32)
	a = m.M
	goto c
G:
	x = j + 2
	goto b
H:
	x = j + 3
	goto b
f:
	bv = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[186])))
	l = *(*int32)(unsafe.Add(a, uint32(b)+60))
	n = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bw = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bw)+72))
	if ah == 0 {
		goto I
	}
	bx = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, n, ag)
	a = m.M
	d = bx
J:
	if d == 0 {
		goto g
	}
	bz = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[186])))
	bA = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bA)+72))
	if aj == 0 {
		goto K
	}
	bB = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, l, ai)
	a = m.M
	f = bB
L:
	if f == 0 {
		goto M
	}
	ak = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[187])))
	R = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[188])))
	bE = *(*int32)(unsafe.Add(a, uint32(R)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bD, R, bE)
	a = m.M
	if u == 0 {
		goto N
	}
	al = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < al {
		c = u
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = al + 1
	c = u
q:
	bI = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[189])))
	bJ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	if ap == 0 {
		goto O
	}
	bK = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, n, ao)
	a = m.M
	g = bK
P:
	if g != 0 {
		goto Q
	}
	aq = 0
	B = aq
	C = aq
i:
	r = B
	s = 0
	t = C
r:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		goto s
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if r == 0 {
		goto j
	}
	aX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aX {
		goto j
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aY
	if aY != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	if t == 0 {
		goto k
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aZ {
		goto k
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a0
	if a0 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	if s == 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a1 {
		goto a
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a2
	if a2 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
a:
	a3 = m.G1
	Fn8548(m, a3+74179, 881, a3+1614)
	a = m.M
	D = 0
R:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a4 {
		goto t
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a5
	if a5 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a6 {
		i = D
		goto l
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a7
	if a7 != 0 {
		i = D
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = D
l:
	E = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if E == 0 {
		goto m
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a8 {
		goto m
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a9
	if a9 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
m:
	F = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if F == 0 {
		y = i
		goto e
	}
	ba = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ba {
		y = i
		goto e
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bb
	if bb != 0 {
		y = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	y = i
	goto e
u:
	ab = (2 - l2) & 3
	if ab == 0 {
		Q = l2
		goto S
	}
	O = l2
	P = b + 56 + l2<<2
	ac = ab
T:
	bq = *(*int32)(unsafe.Add(a, uint32(P)))
	if bq == 0 {
		x = O
		goto b
	}
	ad = O + 1
	ae = ac + -1
	if ae != 0 {
		O = ad
		P = P + 4
		ac = ae
		goto T
	}
	Q = ad
S:
	if uint32(l2+1) < 3 {
		goto f
	}
	j = Q
	k = b + 56 + Q<<2
U:
	br = *(*int32)(unsafe.Add(a, uint32(k)))
	if br == 0 {
		x = j
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bs != 0 {
		goto V
	}
	x = j + 1
	goto b
D:
	bo = m.G1
	bp = Fn8649(m, l3, W, b+64, b+56, l2, z, bo+74198)
	a = m.M
	if bp < 0 {
		goto c
	}
	goto u
o:
	if l2 != 2 {
		goto F
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < Z {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = Z + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aa {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aa + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	goto f
p:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Y {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Y + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	bj = m.G1
	bk = Fn8649(m, l3, W, b+64, b+56, l2, z, bj+74198)
	a = m.M
	if bk < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto u
E:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < X {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = X + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	goto p
V:
	bt = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if bt == 0 {
		goto G
	}
	bu = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if bu == 0 {
		goto H
	}
	af = j + 4
	if af != 2 {
		j = af
		k = k + 16
		goto U
	}
	goto f
I:
	by = m.Env.PyObject_GetAttr(m, n, ag)
	a = m.M
	d = by
	goto J
g:
	aU = m.G1
	Fn8548(m, aU+74179, 880, aU+1614)
	a = m.M
	i = 0
	goto l
K:
	bC = m.Env.PyObject_GetAttr(m, l, ai)
	a = m.M
	f = bC
	goto L
M:
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aS {
		goto g
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	if aT != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto g
N:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto aa
	}
	bF = m.G20
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_GivenExceptionMatches(m, am, bG)
	a = m.M
	if bH == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aa:
	an = Fn8544(m, R)
	a = m.M
	if an == 0 {
		goto a
	}
	c = an
	goto q
O:
	bL = m.Env.PyObject_GetAttr(m, n, ao)
	a = m.M
	g = bL
	goto P
Q:
	ar = 0
	e = Fn8665(m, g, f, ar)
	a = m.M
	if e == 0 {
		r = g
		s = ar
		t = 0
		goto r
	}
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < as {
		goto v
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = at
	if at != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	bM = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[189])))
	bN = *(*int32)(unsafe.Add(a, uint32(l)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	if av == 0 {
		goto ab
	}
	bO = m.T0[av].(func(*base.Module, int32, int32) int32)(m, l, au)
	a = m.M
	h = bO
ac:
	if h != 0 {
		goto ad
	}
	B = 0
	C = e
	goto i
ab:
	bP = m.Env.PyObject_GetAttr(m, l, au)
	a = m.M
	h = bP
	goto ac
ad:
	aw = 0
	o = Fn8665(m, h, d, aw)
	a = m.M
	if o == aw {
		B = h
		C = e
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ax {
		goto w
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ay
	if ay != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	p = m.Env.PyNumber_Remainder(m, e, o)
	a = m.M
	if p == 0 {
		r = 0
		s = o
		t = e
		goto r
	}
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
	aB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aB {
		goto y
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aC
	if aC != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
y:
	S = 0
	v = Fn8665(m, d, f, S)
	a = m.M
	if v == S {
		B = p
		C = S
		goto i
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bR = m.G32
	if bQ == bR {
		goto ae
	}
	w = c
	q = 0
	aH = b + 68
	aI = -2147483646
af:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	aJ = Fn8534(m, w, aH, aI)
	a = m.M
	if q == 0 {
		goto n
	}
	aK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aK {
		goto n
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aL
	if aL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	aM = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aM {
		goto z
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aN
	if aN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
z:
	aO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aO {
		goto A
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aP
	if aP != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
A:
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aQ {
		goto B
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aR
	if aR != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
B:
	if aJ != 0 {
		D = aJ
		goto R
	}
	goto a
ae:
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aD {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aD + 1
ag:
	aE = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aE {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aE + 1
ah:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto C
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	w = T
	q = U
	aH = b + 64
	aI = 3
	goto af
}
func Fn9032(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a9, b, Y, ba, v, Z, D, aa, E, ab, F, bb, bc, G, ac, H int32
	var ad, w, bd, be, bf, I, bg, bh, ae, J, K, af, bi, ag, ah, L int32
	var j, k, bj, bk, bl, bm, ai, aj, x, ak, bn, bo, bp, N, al, bq int32
	var d, O, br, am, bs, an, bt, bu, f, bv, ao, bw, ap, bx, by, l int32
	var bz, bA, P, Q, aq, ar, as, at, n, au, p, av, c, aw, ax, ay int32
	var az, aA, aB, aC, aD, bB, g, bC, bD, aE, bE, R, bF, bG, bH, aF int32
	var bI, bJ, bK, bL, q, S, bM, aG, T, aH, aI, aJ, aK, r, bN, aL int32
	var U, V, W, bO, bP, X, aM, aN, aO, aP, aQ, bQ, bR, s, bS, aR int32
	var aS, bT, bU, h, aT, aU, aV, aW, e, aX, aY, aZ, i, y, a0, a1 int32
	var z, a2, a3, t, A, bV, bW, bX, B, a4, a5, C, a6, a7, a8, u int32
	var bY int64
	var o float64
	_, _, _ = bf, bp, bX
	a9 = m.G0
	b = a9 - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	Y = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ba
	bY = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bY
	if l3 == 0 {
		goto q
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto e
	}
	if v == 0 {
		goto q
	}
	Z = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto r
	case 2:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w + 95053
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w + 29040
	bd = m.G16
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, w+106044, b+16)
	a = m.M
f:
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == 0 {
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a6 {
		goto k
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a7
	if a7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
k:
	a8 = m.G1
	Fn8824(m, a8+95030, 218, a8+1770)
	a = m.M
	u = 0
g:
	m.G0 = b + 96
	return u
e:
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if B == 0 {
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a4 {
		goto f
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a5
	if a5 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = A + 95053
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A + 29040
	bV = m.G16
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, A+106044, b+48)
	a = m.M
	goto e
D:
	t = j + 2
	goto c
E:
	t = j + 3
	goto c
h:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	x = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if x != 0 {
		goto F
	}
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ak + 45992
	bn = m.G17
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, ak+67147, b)
	a = m.M
a:
	aZ = m.G1
	Fn8824(m, aZ+95030, 219, aZ+1770)
	a = m.M
	i = 0
l:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		goto m
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a0 {
		goto m
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a1
	if a1 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		u = i
		goto g
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a2 {
		u = i
		goto g
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a3
	if a3 != 0 {
		u = i
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	u = i
	goto g
s:
	ae = (2 - l2) & 3
	if ae == 0 {
		L = l2
		goto G
	}
	J = l2
	K = b + 72 + l2<<2
	af = ae
H:
	bi = *(*int32)(unsafe.Add(a, uint32(K)))
	if bi == 0 {
		t = J
		goto c
	}
	ag = J + 1
	ah = af + -1
	if ah != 0 {
		J = ag
		K = K + 4
		af = ah
		goto H
	}
	L = ag
G:
	if uint32(l2+1) < 3 {
		goto h
	}
	j = L
	k = b + 72 + L<<2
I:
	bj = *(*int32)(unsafe.Add(a, uint32(k)))
	if bj == 0 {
		t = j
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bk != 0 {
		goto J
	}
	t = j + 1
	goto c
A:
	I = 0
	bg = m.G1
	bh = Fn8985(m, l3, Z, b+80, I, b+72, l2, v, bg+95053, I)
	a = m.M
	if bh < I {
		goto e
	}
	goto s
q:
	if l2 != 2 {
		goto C
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ac {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ac + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ad {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ad + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	goto h
r:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ab {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ab + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	F = 0
	bb = m.G1
	bc = Fn8985(m, l3, Z, b+80, F, b+72, l2, v, bb+95053, F)
	a = m.M
	if bc < F {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto s
B:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto r
J:
	bl = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if bl == 0 {
		goto D
	}
	bm = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if bm == 0 {
		goto E
	}
	ai = j + 4
	if ai != 2 {
		j = ai
		k = k + 16
		goto I
	}
	goto h
F:
	N = *(*int32)(unsafe.Add(a, uint32(b)+72))
	al = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < al {
		d = x
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = al + 1
	bq = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	d = bq
O:
	O = *(*int32)(unsafe.Add(a, uint32(b)+76))
	br = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[192])))
	bs = *(*int32)(unsafe.Add(a, uint32(N)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bs)+72))
	if an == 0 {
		goto P
	}
	bt = m.T0[an].(func(*base.Module, int32, int32) int32)(m, N, am)
	a = m.M
	f = bt
Q:
	if f == 0 {
		goto t
	}
	bv = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[192])))
	bw = *(*int32)(unsafe.Add(a, uint32(O)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bw)+72))
	if ap == 0 {
		goto R
	}
	bx = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, O, ao)
	a = m.M
	l = bx
S:
	if l == 0 {
		goto t
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bA = m.G32
	if bz == bA {
		goto T
	}
	n = 0
	au = b + 84
	p = d
	av = -2147483646
U:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
	c = Fn8812(m, p, au, av)
	a = m.M
	if n == 0 {
		goto n
	}
	aw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aw {
		goto n
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ax
	if ax != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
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
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aA {
		goto v
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aB
	if aB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	aC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aC {
		goto w
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aD
	if aD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	if c == 0 {
		goto a
	}
	bB = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[193])))
	bC = m.G5
	if g == bC {
		goto i
	}
	bD = m.G26
	if c == g {
		e = bD
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bE = m.G25
	if aE != bE {
		goto V
	}
	o = *(*float64)(unsafe.Add(a, uint32(c)+8))
	R = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 15 < uint32(R) {
		goto W
	}
	bF = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bG = m.G26
	if base.F64_le(o, base.F64_convert_i32_s(bF*(1-R&3))) == 0 {
		goto j
	}
	e = bG
b:
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aX {
		i = e
		goto l
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aY
	if aY != 0 {
		i = e
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto l
P:
	bu = m.Env.PyObject_GetAttr(m, N, am)
	a = m.M
	f = bu
	goto Q
i:
	aU = m.Env.PyObject_RichCompare(m, c, g, int32(1))
	a = m.M
	if aU != 0 {
		e = aU
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		goto a
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
d:
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aT {
		e = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aT + 1
	e = h
	goto b
x:
	bU = m.G14
	h = bU
	goto d
y:
	bT = m.G26
	if aS < 1 {
		h = bT
		goto d
	}
	goto x
o:
	bS = m.G26
	if s == 0 {
		h = bS
		goto d
	}
	if q&2 != 0 {
		goto X
	}
	aR = s
Y:
	aS = aR
	goto y
Z:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(g)+12))
	s = bQ - bR
	goto o
t:
	if d == 0 {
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
	if f == 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aP {
		goto a
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	if aQ != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
R:
	by = m.Env.PyObject_GetAttr(m, O, ao)
	a = m.M
	l = by
	goto S
T:
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aq {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aq + 1
aa:
	ar = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ar {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ar + 1
ab:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto z
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	n = Q
	au = b + 80
	p = P
	av = 3
	goto U
V:
	bL = m.G27
	if aE != bL {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	S = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if q != S {
		goto ac
	}
	r = int32(uint32(q) >> 3)
ad:
	bN = m.G26
	if r == 0 {
		h = bN
		goto d
	}
	if r == 1 {
		goto Z
	}
	aL = r<<2 + 8
	U = c + aL
	V = r
	W = g + aL
ae:
	bO = *(*int32)(unsafe.Add(a, uint32(U)))
	bP = *(*int32)(unsafe.Add(a, uint32(W)))
	X = bO - bP
	if uint32(V) < 2 {
		s = X
		goto o
	}
	aM = -4
	if X == 0 {
		U = U + aM
		V = V + -1
		W = W + aM
		goto ae
	}
	s = X
	goto o
j:
	bK = m.G14
	e = bK
	goto b
W:
	if uint64(base.I64_reinterpret_f64(o)<<1) < 18437736874454810624 {
		goto af
	}
	bH = m.G26
	if base.F64_le(o, float64(0)) == 0 {
		goto j
	}
	e = bH
	goto b
af:
	aF = R & 3
	if base.F64_ge(o, float64(0)) == 0 {
		goto ag
	}
	if 1 < uint32(aF) {
		goto j
	}
	bI = m.G26
	if base.F64_lt(o, float64(1.073741824e+09)) != 0 {
		e = bI
		goto b
	}
	goto i
ag:
	bJ = m.G26
	if aF == 0 {
		e = bJ
		goto b
	}
	if base.F64_gt(o, float64(-1.073741824e+09)) == 0 {
		goto i
	}
	goto j
ac:
	bM = m.G26
	aG = 3
	T = q & aG
	aH = S & aG
	if uint32(aH) < uint32(T) {
		h = bM
		goto d
	}
	if uint32(T) < uint32(aH) {
		goto x
	}
	aI = 3
	aJ = int32(uint32(q) >> (uint(aI) % 32))
	aK = (aJ - int32(uint32(S)>>(uint(aI)%32))) * (1 - T)
	if aK != 0 {
		aS = aK
		goto y
	}
	r = aJ
	goto ad
X:
	aR = 0 - s
	goto Y
}
func Fn9130(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, bk, b, ae, u, af, L, ag, N, ah, O, ai, P, bl, bm, Q int32
	var aj, R, ak, S, al, v, bn, bo, bp, T, bq, br, am, an, U, V int32
	var bs, W, X, j, k, bt, bu, bv, bw, ao, bx, ap, w, d, by, aq int32
	var bz, bA, l, ar, as, bB, bC, x, at, au, bD, bE, av, aw, bF, bG int32
	var f, ax, ay, y, az, bH, aA, bI, aB, bJ, bK, g, bL, aC, z, bM int32
	var bN, bO, aD, e, aE, aF, bP, aG, A, bQ, bR, bS, aH, h, Y, bT int32
	var bU, bV, aI, bW, bX, aJ, aK, aL, aM, aN, n, o, B, C, aO, aP int32
	var p, q, aQ, aR, aS, aT, aU, aV, bY, bZ, r, aW, aX, aY, Z, aZ int32
	var a0, a1, b0, a2, b1, b2, a3, a4, aa, ab, c, a5, ac, a6, D, E int32
	var a7, a8, i, F, a9, ba, G, bb, bc, s, H, b3, b4, b5, I, bd int32
	var be, J, bf, bg, K, bh, bi, bj, t int32
	var b6, b7 int64
	_, _ = bp, b5
	ad = 0
	bk = m.G0
	b = bk - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ae = m.G1
	b6 = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[194])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[195])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b7
	if l3 == ad {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto c
	}
	if u == 0 {
		goto l
	}
	af = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 94962
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 29040
	bn = m.G16
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, v+106044, b)
	a = m.M
d:
	J = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if J == 0 {
		goto g
	}
	bf = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bf {
		goto g
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bg
	if bg != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
g:
	K = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if K == 0 {
		goto h
	}
	bh = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bh {
		goto h
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bi
	if bi != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
h:
	bj = m.G1
	Fn8824(m, bj+94936, 1144, bj+1770)
	a = m.M
	t = 0
e:
	m.G0 = b + 112
	return t
c:
	I = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if I == 0 {
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bd {
		goto d
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = be
	if be != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 94962
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 29040
	b3 = m.G16
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, H+106044, b+32)
	a = m.M
	goto c
D:
	s = k + 2
	goto b
E:
	s = k + 3
	goto b
F:
	s = l2 + V
	goto b
f:
	bx = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[196])))
	w = *(*int32)(unsafe.Add(a, uint32(b)+64))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	by = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(by)+72))
	if aq == 0 {
		goto G
	}
	bz = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, d, ap)
	a = m.M
	l = bz
H:
	if l != 0 {
		goto I
	}
	c = 1145
a:
	a5 = m.G1
	Fn8824(m, a5+94936, c, a5+1770)
	a = m.M
	ac = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if a6 == ac {
		i = ac
		goto i
	}
	D = a6
	E = ac
J:
	a7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a7 {
		i = E
		goto i
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a8
	if a8 != 0 {
		i = E
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	i = E
i:
	F = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if F == 0 {
		goto j
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a9 {
		goto j
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ba
	if ba != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
j:
	G = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if G == 0 {
		t = i
		goto e
	}
	bb = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bb {
		t = i
		goto e
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bc
	if bc != 0 {
		t = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	t = i
	goto e
o:
	am = 3
	an = l2 & am
	if an == am {
		X = l2
		goto K
	}
	U = b + 56 + l2<<2
	V = 0
L:
	bs = *(*int32)(unsafe.Add(a, uint32(U)))
	if bs == 0 {
		goto F
	}
	W = V + 1
	if an^W != 3 {
		U = U + 4
		V = W
		goto L
	}
	X = l2 + W
K:
	if uint32(l2) < 3 {
		goto f
	}
	j = b + 56 + X<<2
	k = X
M:
	bt = *(*int32)(unsafe.Add(a, uint32(j)))
	if bt == 0 {
		s = k
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bu != 0 {
		goto N
	}
	s = k + 1
	goto b
A:
	T = 0
	bq = m.G1
	br = Fn8985(m, l3, af, b+80, T, b+56, l2, u, bq+94962, T)
	a = m.M
	if br < T {
		goto c
	}
	goto o
l:
	if l2 != 3 {
		goto C
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aj {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aj + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ak {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ak + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	al = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < al {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = al + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	goto f
m:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ai {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ai + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = O
	P = 0
	bl = m.G1
	bm = Fn8985(m, l3, af, b+80, P, b+56, l2, u, bl+94962, P)
	a = m.M
	if bm < P {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto o
n:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ah {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ah + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	goto m
B:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ag {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ag + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	goto n
N:
	bv = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bv == 0 {
		goto D
	}
	bw = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bw == 0 {
		goto E
	}
	ao = k + 4
	if ao != 3 {
		j = j + 16
		k = ao
		goto M
	}
	goto f
G:
	bA = m.Env.PyObject_GetAttr(m, d, ap)
	a = m.M
	l = bA
	goto H
I:
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ar {
		goto p
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = as
	if as != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	bB = m.G5
	bC = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[196])))
	at = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if l != bB {
		goto U
	}
	au = *(*int32)(unsafe.Add(a, uint32(at)+76))
	if au == 0 {
		goto V
	}
	bD = m.T0[au].(func(*base.Module, int32, int32, int32) int32)(m, d, x, w)
	a = m.M
	av = bD
W:
	if 0 <= av {
		goto q
	}
	c = 1146
	goto a
k:
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	c = ab
	goto a
X:
	if 1073741823 < y {
		c = ax
		goto a
	}
	a3 = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a3
	a4 = 1147
	if a3 != 0 {
		c = a4
		goto a
	}
	aa = f
	ab = a4
	goto k
q:
	b0 = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < a2 {
		goto Y
	}
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b1))) = a2 + 1
Y:
	b2 = m.G5
	D = d
	E = b2
	goto J
U:
	aw = *(*int32)(unsafe.Add(a, uint32(at)+72))
	if aw == 0 {
		goto Z
	}
	bF = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, d, x)
	a = m.M
	f = bF
aa:
	ax = 1147
	if f == 0 {
		c = ax
		goto a
	}
	ay = Fn9098(m, w, f)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if ay < 0 {
		goto X
	}
	if 1073741823 < y {
		goto r
	}
	az = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = az
	if az != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	if ay == 0 {
		goto q
	}
	bH = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[196])))
	bI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(bI)+72))
	if aB == 0 {
		goto ab
	}
	bJ = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, d, aA)
	a = m.M
	g = bJ
ac:
	if g != 0 {
		goto ad
	}
	c = 1150
	goto a
V:
	bE = m.Env.PyObject_SetAttr(m, d, x, w)
	a = m.M
	av = bE
	goto W
Z:
	bG = m.Env.PyObject_GetAttr(m, d, x)
	a = m.M
	f = bG
	goto aa
ab:
	bK = m.Env.PyObject_GetAttr(m, d, aA)
	a = m.M
	g = bK
	goto ac
ad:
	bL = m.G1
	aC = 1150
	z = m.Env.PyObject_Repr(m, g)
	a = m.M
	if z != 0 {
		goto ae
	}
	o = g
	B = 0
	C = aC
s:
	aO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aO {
		goto t
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aP
	if aP != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
t:
	if B == 0 {
		c = C
		goto a
	}
	p = B
	q = C
u:
	aQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aQ {
		c = q
		goto a
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aR
	if aR == 0 {
		aa = p
		ab = q
		goto k
	}
	c = q
	goto a
af:
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aS {
		goto v
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aT
	if aT != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aU {
		goto w
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aV
	if aV != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	bY = m.G16
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	r = Fn8812(m, bZ, b+76, -2147483647)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aW {
		goto x
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aX
	if aX != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	aY = 1148
	if r == 0 {
		c = aY
		goto a
	}
	Z = 0
	Fn8857(m, r, Z, Z, Z)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aZ {
		c = aY
		goto a
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a0
	a1 = 1148
	if a0 == 0 {
		aa = r
		ab = a1
		goto k
	}
	c = a1
	goto a
ae:
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[197])))
	bN = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bO = m.G33
	if bN == bO {
		e = z
		goto y
	}
	aD = Fn9047(m, z, bM)
	a = m.M
	if aD != 0 {
		e = aD
		goto y
	}
	o = g
	B = 0
	C = aC
	goto s
y:
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aE {
		goto z
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	if aF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	bP = m.G1
	aG = 1150
	A = m.Env.PyObject_Repr(m, w)
	a = m.M
	if A == 0 {
		p = e
		q = aG
		goto u
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[197])))
	bR = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bS = m.G33
	if bR == bS {
		h = A
		goto ag
	}
	aH = Fn9047(m, A, bQ)
	a = m.M
	if aH == 0 {
		p = e
		q = aG
		goto u
	}
	h = aH
ag:
	Y = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	aI = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h
	bW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aK = 25
	aL = 31
	aM = 2
	aN = 7
	n = Fn9039(m, b+80, 5, bW+bX+70, aJ<<(uint(aK)%32)>>(uint(aL)%32)+int32(uint32(aJ)>>(uint(aM)%32))&aN|(aI<<(uint(aK)%32)>>(uint(aL)%32)+int32(uint32(aI)>>(uint(aM)%32))&aN))
	a = m.M
	if n != 0 {
		goto af
	}
	o = h
	B = e
	C = 1149
	goto s
}
func Fn9329(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bh, b, k, bi, E, F, ac, G, ad, H, ae, I, af, J, ag, K int32
	var ah, bj, bk, ai, bl, aj, bm, ak, f, bn, L, bo, N, bp, O, bq int32
	var P, br, l, al, Q, R, am, S, an, T, ao, U, ap, V, aq, bs int32
	var ar, bt, as, g, bu, at, au, bv, bw, bx, d, av, n, W, X, Y int32
	var Z, aa, aw, by, ax, ay, o, bz, bA, az, aA, aB, aC, c, aD, aE int32
	var aF, aG, aH, aI, bB, p, bC, bD, aJ, bE, q, aK, aL, h, aM, aN int32
	var aO, aP, aQ, aR, e, r, aS, aT, s, aU, aV, t, aW, aX, u, aY int32
	var aZ, v, a0, a1, w, a2, a3, i, x, bF, bG, bH, y, a4, a5, z int32
	var a6, a7, A, a8, a9, B, ba, bb, C, bc, bd, D, be, bf, bg, j int32
	var ab, bI, bJ, bK int64
	_, _, _, _ = bu, bx, bz, bH
	bh = m.G0
	b = bh - 128
	m.G0 = b
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ab
	k = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bi
	bI = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[202])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[204])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bK
	if l3 == 0 {
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto f
	}
	if E == 0 {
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
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 79714
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 29040
	bu = base.B2i32(l2 < 5)
	if l2 < 5 {
		goto D
	}
	at = g + 7696
E:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = at
	if l2 < 5 {
		goto F
	}
	au = 6
G:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = au
	bv = m.G16
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, g+106044, b)
	a = m.M
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if z == 0 {
		goto g
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a6 {
		goto g
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a7
	if a7 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if A == 0 {
		goto h
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a8 {
		goto h
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a9
	if a9 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if B == 0 {
		goto i
	}
	ba = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ba {
		goto i
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bb
	if bb != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	C = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if C == 0 {
		goto j
	}
	bc = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bc {
		goto j
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bd
	if bd != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	D = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if D == 0 {
		goto k
	}
	be = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < be {
		goto k
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bf
	if bf != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
k:
	bg = m.G1
	Fn9168(m, bg+79709, 90, bg+3054)
	a = m.M
	j = 0
d:
	m.G0 = b + 128
	return j
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if y == 0 {
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a4 {
		goto c
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a5
	if a5 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto c
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 5
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 79714
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 29040
	bF = m.G16
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, x+106044, b+32)
	a = m.M
	goto f
a:
	av = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[205])))
	W = *(*int32)(unsafe.Add(a, uint32(b)+112))
	X = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[206])))
	if aw < 1 {
		goto y
	}
	by = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if by != 76 {
		goto y
	}
	ax = m.G1
	ay = aw + -1
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[206]))) = ay
	o = *(*int32)(unsafe.Add(a, uint32(ax+984068+ay<<2)+1520))
	base.MemoryFill(m, o, int32(0), int32(76))
	bz = m.Env.PyObject_Init(m, o, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, o)
	a = m.M
	c = o
H:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aa
	aD = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aD {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aD + 1
I:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = Z
	aE = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aE {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aE + 1
J:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Y
	aF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aF {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aF + 1
K:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = X
	aG = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aG {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aG + 1
L:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = W
	aH = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aH {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aH + 1
M:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aI + 1
N:
	bB = m.G2
	p = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[207])))
	bD = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[208])))
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[209])))
	bE = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[210])))
	q = Fn9331(m, bC, bB+5242, bD, c, aJ, aJ, bE)
	a = m.M
	if q == 0 {
		h = c
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		e = q
		goto e
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	if aL == 0 {
		aQ = c
		aR = q
		goto z
	}
	e = q
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if r == 0 {
		goto m
	}
	aS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aS {
		goto m
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aT
	if aT != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if s == 0 {
		goto n
	}
	aU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aU {
		goto n
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aV
	if aV != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	t = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if t == 0 {
		goto o
	}
	aW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aW {
		goto o
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aX
	if aX != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	u = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if u == 0 {
		goto p
	}
	aY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aY {
		goto p
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aZ
	if aZ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
p:
	v = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if v == 0 {
		goto q
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a0 {
		goto q
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a1
	if a1 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	w = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if w == 0 {
		j = e
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a2 {
		j = e
		goto d
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a3
	if a3 != 0 {
		j = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	j = e
	goto d
r:
	switch l2 + -5 {
	case 0:
		Q = 0
		goto A
	case 1:
		goto O
	default:
		goto C
	}
s:
	bj = m.G1
	bk = Fn9319(m, l3, l1+l2<<2, b+64, b+96, l2, E, bj+79714)
	a = m.M
	if bk < 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ai != 0 {
		f = ai
		goto P
	}
	bl = m.G14
	aj = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < aj {
		goto Q
	}
	bm = m.G14
	*(*int32)(unsafe.Add(a, uint32(bm))) = aj + 1
Q:
	ak = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ak
	f = ak
P:
	if 4 < uint32(l2) {
		d = f
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bn != 0 {
		goto R
	}
	i = l2
	goto b
t:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ah {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ah + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	goto s
u:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ag {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ag + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	goto t
v:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < af {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = af + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = I
	goto u
w:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ae {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ae + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H
	goto v
x:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ad {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ad + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = G
	goto w
B:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ac {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ac + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = F
	goto x
R:
	L = l2 + 1
	if L == 5 {
		d = f
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b+96+L<<2)))
	if bo == 0 {
		i = L
		goto b
	}
	N = l2 + 2
	if N == 5 {
		d = f
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b+96+N<<2)))
	if bp == 0 {
		i = N
		goto b
	}
	O = l2 + 3
	if O == 5 {
		d = f
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b+96+O<<2)))
	if bq == 0 {
		i = O
		goto b
	}
	P = l2 + 4
	if P == 5 {
		d = f
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(b+96+P<<2)))
	if br == 0 {
		i = P
		goto b
	}
	d = f
	goto a
A:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < am {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = am + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	an = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < an {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = an + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ao {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ao + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ap {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ap + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aq {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aq + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = V
	if Q != 0 {
		d = Q
		goto a
	}
	bs = m.G14
	ar = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ar {
		goto ad
	}
	bt = m.G14
	*(*int32)(unsafe.Add(a, uint32(bt))) = ar + 1
ad:
	as = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = as
	d = as
	goto a
O:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < al {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = al + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l
	Q = l
	goto A
D:
	at = g + 8377
	goto E
F:
	au = 5
	goto G
z:
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	e = aR
	goto e
l:
	aM = m.G1
	Fn9168(m, aM+79709, 90, aM+3054)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aN {
		e = 0
		goto e
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aO
	aP = 0
	if aO != 0 {
		e = aP
		goto e
	}
	aQ = h
	aR = aP
	goto z
y:
	bA = *(*int32)(unsafe.Add(a, uint32(n)+152))
	az = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if az != 0 {
		c = az
		goto H
	}
	aA = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aB {
		h = aA
		goto l
	}
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB + 1
	h = aC
	goto l
}
func Fn9655(m *base.Module) int32 {
	a := m.M
	var ag, b, D, c, v, ah, ai, aj, ak, al, E, w, am, an, ao, ap int32
	var aq, F, o, ar, as, at, au, av, aw, G, x, ax, ay, az, aA, aB int32
	var H, k, aC, aD, aE, aF, aG, aH, aI, I, p, aJ, A, aK, aL, aM int32
	var aN, J, f, aO, aP, aQ, aR, aS, aT, aU, aV, aW, K, g, aX, aY int32
	var aZ, a0, a1, a2, a3, a4, L, h, a5, a6, a7, a8, a9, ba, bb, bc int32
	var N, i, bd, be, bf, bg, bh, bi, bj, bk, O, j, bl, bm, bn, bo int32
	var bp, bq, br, bs, P, d, bt, bu, bv, bw, bx, by, bz, bA, bB, bC int32
	var Q, y, bD, bE, bF, bG, bH, R, l, bI, bJ, bK, bL, bM, bN, bO int32
	var S, q, bP, bQ, bR, bS, bT, bU, T, r, bV, bW, bX, bY, bZ, b0 int32
	var U, s, b1, b2, b3, b4, b5, b6, V, t, b7, b8, b9, ca, cb, cc int32
	var W, n, cd, ce, cf, cg, ch, ci, cj, X, u, ck, cl, Y, cm, cn int32
	var co, Z, e, cp, cq, cr, cs, ct, cu, cv, cw, cx, aa, ab, ac, B int32
	var ad, C, ae, af, z int32
	var cy int64
	ag = m.G0
	b = ag - 128
	m.G0 = b
	D = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		z = D
		goto b
	}
	v = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[213])))
	ak = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[214])))
	al = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[215])))
	E = Fn9674(m, b+92, b+96, aj, ak, al, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[216]))) = E
	if E == 0 {
		goto a
	}
	w = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = am
	an = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[213])))
	ap = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[214])))
	aq = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[215])))
	F = Fn9674(m, b+88, b+96, ao, ap, aq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[218]))) = F
	if F == 0 {
		goto a
	}
	o = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = as
	at = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = at
	au = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[213])))
	av = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[222])))
	aw = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[223])))
	G = Fn9674(m, b+84, b+96, au, av, aw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[224]))) = G
	if G == 0 {
		goto a
	}
	x = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[213])))
	aA = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[222])))
	aB = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[226])))
	H = Fn9674(m, b+80, b+96, az, aA, aB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[227]))) = H
	if H == 0 {
		goto a
	}
	k = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[213])))
	aH = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[232])))
	aI = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[233])))
	I = Fn9674(m, b+76, b+96, aG, aH, aI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[234]))) = I
	if I == 0 {
		goto a
	}
	p = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aJ
	A = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = A
	aK = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[213])))
	aM = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[236])))
	aN = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[237])))
	J = Fn9674(m, b+72, b+96, aL, aM, aN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[238]))) = J
	if J == 0 {
		goto a
	}
	f = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[213])))
	aV = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[245])))
	aW = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[246])))
	K = Fn9674(m, b+68, b+96, aU, aV, aW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[247]))) = K
	if K == 0 {
		goto a
	}
	g = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[213])))
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[253])))
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[254])))
	L = Fn9674(m, b+64, b+96, a2, a3, a4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[255]))) = L
	if L == 0 {
		goto a
	}
	h = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[213])))
	bb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[257])))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[258])))
	N = Fn9674(m, b+60, b+96, ba, bb, bc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[259]))) = N
	if N == 0 {
		goto a
	}
	i = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[213])))
	bj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[261])))
	bk = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[262])))
	O = Fn9674(m, b+56, b+96, bi, bj, bk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[263]))) = O
	if O == 0 {
		goto a
	}
	j = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[213])))
	br = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[265])))
	bs = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[266])))
	P = Fn9674(m, b+52, b+96, bq, br, bs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[267]))) = P
	if P == 0 {
		goto a
	}
	d = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[213])))
	bB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[270])))
	bC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[271])))
	Q = Fn9674(m, b+48, b+96, bA, bB, bC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[272]))) = Q
	if Q == 0 {
		goto a
	}
	y = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[213])))
	bG = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[229])))
	bH = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[274])))
	R = Fn9674(m, b+44, b+96, bF, bG, bH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[275]))) = R
	if R == 0 {
		goto a
	}
	l = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[213])))
	bN = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[278])))
	bO = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[279])))
	S = Fn9674(m, b+40, b+96, bM, bN, bO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[280]))) = S
	if S == 0 {
		goto a
	}
	q = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[213])))
	bT = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[283])))
	bU = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[284])))
	T = Fn9674(m, b+36, b+96, bS, bT, bU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[285]))) = T
	if T == 0 {
		goto a
	}
	r = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[213])))
	bZ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[287])))
	b0 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[288])))
	U = Fn9674(m, b+32, b+96, bY, bZ, b0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[289]))) = U
	if U == 0 {
		goto a
	}
	s = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[213])))
	b5 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[291])))
	b6 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[292])))
	V = Fn9674(m, b+28, b+96, b4, b5, b6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[293]))) = V
	if V == 0 {
		goto a
	}
	t = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[213])))
	cb = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[295])))
	cc = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[296])))
	W = Fn9674(m, b+24, b+96, ca, cb, cc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[297]))) = W
	if W == 0 {
		goto a
	}
	n = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[213])))
	ci = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[299])))
	cj = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[300])))
	X = Fn9674(m, b+20, b+96, ch, ci, cj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[301]))) = X
	if X == 0 {
		goto a
	}
	u = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cl
	Y = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Y
	cm = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[213])))
	co = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[303])))
	Z = Fn9674(m, b+16, b+96, cn, Y, co, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[304]))) = Z
	if Z == 0 {
		goto a
	}
	e = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cq
	cy = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cy
	cr = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[213])))
	cw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[308])))
	cx = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[309])))
	aa = Fn9674(m, b+12, b+96, cv, cw, cx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[310]))) = aa
	if aa == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		z = 0
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	B = 0
	if ac == B {
		af = B
		goto c
	}
	z = B
b:
	m.G0 = b + 128
	return z
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	z = af
	goto b
a:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		z = D
		goto b
	}
	C = -1
	ae = ad + C
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		z = C
		goto b
	}
	af = C
	goto c
}
func Fn10190(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, a7, b, T, D, E, U, F, V, G, W, H, a8, a9, X, ba int32
	var Y, bb, Z, s, bc, I, bd, t, aa, J, K, ab, L, ac, be, ad int32
	var bf, ae, n, bg, af, ag, bh, bi, bj, f, bk, ah, bl, k, bm, ai int32
	var bn, bo, l, aj, ak, bp, o, bq, br, g, bs, bt, N, O, al, am int32
	var an, ao, P, ap, aq, p, ar, q, as, at, Q, au, av, bu, aw, bv int32
	var ax, bw, bx, e, ay, az, by, bz, c, aA, R, aB, aC, aD, bA, bB int32
	var bC, bD, aE, aF, j, aG, aH, d, bE, bF, bG, bH, bI, aI, aJ, bJ int32
	var bK, aK, aL, aM, aN, bL, aO, aP, aQ, S, u, aR, h, aS, i, v int32
	var aT, aU, w, aV, aW, x, aX, aY, aZ, y, bM, bN, bO, z, a0, a1 int32
	var A, a2, a3, B, a4, a5, a6, r int32
	var bP, bQ int64
	_, _, _ = bg, bj, bO
	C = 0
	a7 = m.G0
	b = a7 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	T = m.G1
	bP = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[311])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[312])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bQ
	if l3 == C {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto f
	}
	if D == 0 {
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
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 43603
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29040
	bg = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto C
	}
	af = n + 7696
D:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af
	if l2 < 2 {
		goto E
	}
	ag = 3
F:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ag
	bh = m.G16
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, n+106044, b)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if A == 0 {
		goto g
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a2 {
		goto g
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a3
	if a3 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if B == 0 {
		goto h
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a4 {
		goto h
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a5
	if a5 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	a6 = m.G1
	Fn9992(m, a6+43578, 780, a6+1036)
	a = m.M
	r = 0
d:
	m.G0 = b + 96
	return r
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if z == 0 {
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a0 {
		goto c
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a1
	if a1 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 43603
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 29040
	bM = m.G16
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, y+106044, b+32)
	a = m.M
	goto f
b:
	bk = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[313])))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+84))
	k = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bm = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if ai == 0 {
		goto G
	}
	bn = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, k, ah)
	a = m.M
	l = bn
H:
	if l != 0 {
		goto I
	}
	h = 792
a:
	aS = m.G1
	Fn9992(m, aS+43578, h, aS+1036)
	a = m.M
J:
	i = 0
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		goto i
	}
	aT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aT {
		goto i
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aU
	if aU != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if w == 0 {
		goto j
	}
	aV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aV {
		goto j
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aW
	if aW != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x == 0 {
		r = i
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aX {
		r = i
		goto d
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aY
	if aY != 0 {
		r = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	r = i
	goto d
m:
	switch l2 + -2 {
	case 0:
		J = C
		goto r
	case 1:
		goto K
	default:
		goto B
	}
n:
	H = 0
	a8 = m.G1
	a9 = Fn10093(m, l3, l1+l2<<2, b+64, H, b+80, l2, D, a8+43603, H)
	a = m.M
	if a9 < H {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if X != 0 {
		s = X
		goto L
	}
	ba = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < Y {
		goto M
	}
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(bb))) = Y + 1
M:
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Z
	s = Z
L:
	if 1 < uint32(l2) {
		f = s
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if bc == 0 {
		aZ = l2
		goto q
	}
	I = l2 + 1
	if I == 2 {
		f = s
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b+80+I<<2)))
	if bd == 0 {
		aZ = I
		goto q
	}
	f = s
	goto b
o:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < W {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = W + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	goto n
p:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	goto o
A:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < U {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = U + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	goto p
r:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ab {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ab + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ac {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ac + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	if J != 0 {
		f = J
		goto b
	}
	be = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ad {
		goto S
	}
	bf = m.G5
	*(*int32)(unsafe.Add(a, uint32(bf))) = ad + 1
S:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ae
	f = ae
	goto b
K:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aa {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aa + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	J = t
	goto r
C:
	af = n + 8377
	goto D
E:
	ag = 2
	goto F
G:
	bo = m.Env.PyObject_GetAttr(m, k, ah)
	a = m.M
	l = bo
	goto H
I:
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aj {
		goto s
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ak
	if ak != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	bp = m.G5
	if l != bp {
		goto U
	}
	o = 793
	bq = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[315])))
	g = Fn9973(m, br)
	a = m.M
	if g == 0 {
		h = o
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bt = m.G32
	if bs == bt {
		goto V
	}
	P = 0
	ap = b + 68
	aq = -2147483648
	p = g
W:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	q = Fn9976(m, p, ap, aq, ar)
	a = m.M
	Fn9959(m, P)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < as {
		goto t
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = at
	if at != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	if q == 0 {
		h = o
		goto a
	}
	Q = 0
	Fn10029(m, q, Q, Q, Q)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < au {
		h = o
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = av
	if av != 0 {
		h = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	h = o
	goto a
U:
	bu = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[313])))
	bv = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bv)+72))
	if ax == 0 {
		goto X
	}
	bw = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, k, aw)
	a = m.M
	e = bw
Y:
	ay = 794
	if e == 0 {
		h = ay
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = az + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bl
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	c = m.Env.PyObject_VectorcallMethod(m, bz, b+64, int32(-2147483646), int32(0))
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aA {
		goto k
	}
	R = aA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		aC = R
		goto aa
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto k
	}
	aC = aB
aa:
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	if aD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	if c == 0 {
		h = ay
		goto a
	}
	bA = m.G26
	if c == bA {
		goto u
	}
	bB = m.G14
	if c == bB {
		goto u
	}
	bC = m.G5
	if c != bC {
		goto ab
	}
u:
	bD = m.G26
	aF = base.B2i32(c == bD)
ac:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if aF != 0 {
		goto ad
	}
	if 1073741823 < j {
		goto v
	}
	aG = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		d = f
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aH + 1
	d = f
w:
	bE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+87)))
	if bF&16 != 0 {
		goto x
	}
	bG = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[316])))
	bI = m.Env.PyObject_HasAttrWithError(m, d, bH)
	a = m.M
	switch bI + 1 {
	case 0:
		aL = 795
		goto ae
	case 1:
		goto x
	default:
	}
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[317])))
	aK = m.Env.PyUnicode_Join(m, bK, d)
	a = m.M
	if aK != 0 {
		aN = aK
		goto af
	}
	aL = 798
ae:
	aM = m.G1
	Fn9992(m, aM+43578, aL, aM+1036)
	a = m.M
	aN = 0
af:
	bL = *(*int32)(unsafe.Add(a, uint32(d)))
	S = bL
	u = aN
ag:
	if 1073741823 < S {
		i = u
		goto e
	}
	aR = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	if aR != 0 {
		i = u
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = u
	goto e
V:
	N = *(*int32)(unsafe.Add(a, uint32(g)+8))
	O = *(*int32)(unsafe.Add(a, uint32(g)+12))
	al = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < al {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = al + 1
ah:
	am = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < am {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = am + 1
ai:
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		goto y
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ao
	if ao != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	P = O
	ap = b + 64
	aq = 1
	p = N
	goto W
X:
	bx = m.Env.PyObject_GetAttr(m, k, aw)
	a = m.M
	e = bx
	goto Y
aj:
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
	aQ = m.G1
	Fn9992(m, aQ+43578, 794, aQ+1036)
	a = m.M
	goto J
ab:
	aE = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if aE < 0 {
		goto aj
	}
	aF = aE
	goto ac
ad:
	if 1073741823 < j {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
	if j == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	d = c
	goto w
x:
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if !(aI <= 1073741823) {
		i = d
		goto e
	}
	aJ = aI + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	S = aJ
	u = d
	goto ag
}
func Fn10238(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, a4, b, a5, A, B, L, C, a6, a7, i, s, a8, a9, ba, t int32
	var N, c, j, bb, bc, bd, u, be, bf, bg, O, P, Q, R, S, v int32
	var D, bh, bi, bj, T, U, bk, bl, e, V, W, X, Y, Z, bm, bn int32
	var w, aa, E, ab, ac, ad, ae, af, bo, ag, bp, ah, bq, br, f, bs int32
	var bt, bu, bv, ai, aj, ak, al, am, bw, x, bx, an, by, bz, F, bA int32
	var ao, bB, bC, G, n, bD, ap, bE, aq, bF, bG, d, ar, as, bH, at int32
	var bI, au, bJ, bK, g, bL, k, av, bM, bN, l, aw, ax, ay, az, aA int32
	var aB, aC, aD, aE, bO, aF, bP, aG, bQ, bR, aH, aI, aJ, aK, aL, aM int32
	var aN, H, aO, aP, aQ, aR, aS, aT, I, y, aU, aV, aW, aX, J, o int32
	var p, aY, aZ, a0, q, a1, h, z, a2, a3, r int32
	var bS int64
	_, _ = ba, bg
	K = 0
	a4 = m.G0
	b = a4 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	a5 = m.G1
	bS = *(*int64)(unsafe.Add(a, uint32(a5)+uint32(_consts[318])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bS
	if l3 == K {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto a
	}
	if A == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 13781
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 106664
	be = m.G16
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, u+106044, b)
	a = m.M
a:
	a0 = m.G1
	Fn9992(m, a0+13718, 1533, a0+1036)
	a = m.M
	r = 0
d:
	m.G0 = b + 80
	return r
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		r = h
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a2 {
		r = h
		goto d
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a3
	if a3 != 0 {
		r = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	r = h
	goto d
b:
	a1 = m.G1
	Fn9992(m, a1+13718, q, a1+1036)
	a = m.M
	h = 0
	goto c
C:
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = Q + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	R = b + 68
	S = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[319])))
	D = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[320])))
	if D != bh {
		goto E
	}
	T = 24
F:
	U = *(*int32)(unsafe.Add(a, uint32(v+T)))
	if U == 0 {
		goto l
	}
	bk = m.T0[U].(func(*base.Module, int32, int32, int32, int32) int32)(m, v, R, -2147483646, 0)
	a = m.M
	e = bk
G:
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < V {
		goto m
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = W
	if W != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	X = 1536
	if e == 0 {
		q = X
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = Y + 1
H:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	bm = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	w = m.Env.PyObject_VectorcallMethod(m, bn, b+64, int32(-2147483647), Z)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto f
	}
	E = aa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		ac = E
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab
I:
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if w == 0 {
		q = X
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ae {
		goto n
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = af
	if af != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
n:
	bo = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[322])))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bp)+72))
	if ah == 0 {
		goto J
	}
	bq = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, c, ag)
	a = m.M
	f = bq
K:
	if f != 0 {
		goto L
	}
	q = 1538
	goto b
M:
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
g:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto C
	}
	bb = m.G1
	bc = m.G6
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	m.Env.PyErr_SetString(m, bd, bb+52746)
	a = m.M
	q = 1536
	goto b
j:
	if l2 != 1 {
		goto B
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < N {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = N + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	c = t
	goto g
k:
	C = 0
	a6 = m.G1
	a7 = Fn10093(m, l3, l1+l2<<2, b+64, C, b+60, l2, A, a6+13781, C)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a7 < C {
		goto M
	}
	if l2 != 0 {
		c = i
		goto g
	}
	if i != 0 {
		c = i
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 13781
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 106664
	a8 = m.G16
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, s+106044, b+32)
	a = m.M
	goto a
A:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < L {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = L + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	goto k
l:
	bl = m.Env.PyObject_VectorcallDict(m, v, R, int32(-2147483646), int32(0))
	a = m.M
	e = bl
	goto G
E:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(D)+85)))
	if bi&8 == 0 {
		goto l
	}
	bj = *(*int32)(unsafe.Add(a, uint32(D)+28))
	T = bj
	goto F
J:
	br = m.Env.PyObject_GetAttr(m, c, ag)
	a = m.M
	f = br
	goto K
L:
	bs = m.G26
	if f == bs {
		goto o
	}
	bt = m.G14
	if f == bt {
		goto o
	}
	bu = m.G5
	if f != bu {
		goto P
	}
o:
	bv = m.G26
	ak = base.B2i32(f == bv)
Q:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto p
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	bw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = *(*int32)(unsafe.Add(a, uint32(bw)+72))
	if ak == 0 {
		goto R
	}
	bx = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[322])))
	if x == 0 {
		goto S
	}
	by = m.T0[x].(func(*base.Module, int32, int32) int32)(m, c, an)
	a = m.M
	F = by
T:
	if F != 0 {
		n = F
		goto q
	}
	q = 1539
	goto b
e:
	aY = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aY {
		h = p
		goto c
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aZ
	if aZ != 0 {
		h = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	h = p
	goto c
r:
	aV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aV {
		goto s
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aW
	if aW != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
s:
	aX = m.G1
	Fn9992(m, aX+13718, aU, aX+1036)
	a = m.M
	J = 0
	if I == J {
		h = J
		goto c
	}
	o = I
	p = J
	goto e
P:
	ai = 0
	aj = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if ai <= aj {
		ak = aj
		goto Q
	}
	I = ai
	y = f
	aU = 1538
	goto r
q:
	bD = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[323])))
	bE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bE)+72))
	if aq == 0 {
		goto U
	}
	bF = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, c, ap)
	a = m.M
	d = bF
V:
	if d != 0 {
		goto W
	}
	ar = m.G1
	Fn9992(m, ar+13718, 1543, ar+1036)
	a = m.M
t:
	o = n
	p = 0
	goto e
R:
	bA = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[324])))
	if x == 0 {
		goto X
	}
	bB = m.T0[x].(func(*base.Module, int32, int32) int32)(m, c, ao)
	a = m.M
	G = bB
Y:
	if G != 0 {
		n = G
		goto q
	}
	q = 1541
	goto b
S:
	bz = m.Env.PyObject_GetAttr(m, c, an)
	a = m.M
	F = bz
	goto T
X:
	bC = m.Env.PyObject_GetAttr(m, c, ao)
	a = m.M
	G = bC
	goto Y
U:
	bG = m.Env.PyObject_GetAttr(m, c, ap)
	a = m.M
	d = bG
	goto V
W:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = as + 1
Z:
	bH = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[325])))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bI)+72))
	if au == 0 {
		goto aa
	}
	bJ = m.T0[au].(func(*base.Module, int32, int32) int32)(m, c, at)
	a = m.M
	g = bJ
ab:
	if g == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bL = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[326])))
	if k == 0 {
		goto u
	}
	av = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < av {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = av + 1
ac:
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[327])))
	l = m.Env.PyObject_VectorcallMethod(m, bN, b+64, int32(-2147483646), k)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto v
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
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
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aA {
		goto x
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aB
	if aB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto y
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	if l != 0 {
		goto ad
	}
	aE = m.G1
	Fn9992(m, aE+13718, 1543, aE+1036)
	a = m.M
	goto t
aa:
	bK = m.Env.PyObject_GetAttr(m, c, at)
	a = m.M
	g = bK
	goto ab
u:
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto h
	}
	H = aN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H != 0 {
		aP = H
		goto ae
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		goto h
	}
	aP = aO
ae:
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	if g == 0 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aR {
		goto i
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aS
	if aS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	aT = m.G1
	Fn9992(m, aT+13718, 1543, aT+1036)
	a = m.M
	goto t
ad:
	bO = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[325])))
	bP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(bP)+76))
	if aG == 0 {
		goto af
	}
	bQ = m.T0[aG].(func(*base.Module, int32, int32, int32) int32)(m, c, aF, l)
	a = m.M
	aH = bQ
ag:
	if 0 <= aH {
		goto ah
	}
	I = n
	y = l
	aU = 1543
	goto r
af:
	bR = m.Env.PyObject_SetAttr(m, c, aF, l)
	a = m.M
	aH = bR
	goto ag
ah:
	aI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aI {
		goto z
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aJ
	if aJ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	aK = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < aL {
		o = n
		p = aK
		goto e
	}
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(aM))) = aL + 1
	o = n
	p = aM
	goto e
}
func Fn10924(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aW, b, R, aX, u, S, z, T, A, U, B, aY, aZ, C, V, D int32
	var W, v, a0, a1, a2, E, a3, a4, X, F, G, Y, a5, Z, aa, H int32
	var i, j, a6, a7, a8, a9, ab, g, ac, f, ad, ba, bb, d, ae, af int32
	var ag, ah, bc, bd, c, ai, aj, o, be, ak, bf, bg, bh, I, bi, bj int32
	var bk, al, bl, bm, bn, am, bo, p, J, bp, an, K, ao, ap, aq, ar int32
	var q, as, L, N, O, bq, br, P, at, bs, Q, bt, bu, bv, au, bw int32
	var bx, by, bz, bA, av, bB, bC, bD, aw, bE, ax, bF, bG, bH, bI, bJ int32
	var ay, bK, bL, bM, bN, bO, bP, az, aA, bQ, r, aB, aC, bR, bS, k int32
	var aD, e, aE, aF, aG, aH, aI, aJ, aK, aL, aM, h, aN, aO, aP, aQ int32
	var s, w, bT, bU, bV, x, aR, aS, y, aT, aU, aV, t int32
	var bW int64
	var bX, bY, l, n float64
	_, _ = a2, bV
	aW = m.G0
	b = aW - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	R = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aX
	bW = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bW
	if l3 == 0 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto f
	}
	if u == 0 {
		goto p
	}
	S = l1 + l2<<2
	switch l2 {
	case 0:
		goto y
	case 1:
		goto q
	case 2:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 81716
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 29040
	a0 = m.G16
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, v+106044, b)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aT {
		goto k
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aU
	if aU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
k:
	aV = m.G1
	Fn10704(m, aV+81465, 298, aV+3421)
	a = m.M
	t = 0
h:
	m.G0 = b + 80
	return t
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x == 0 {
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aR {
		goto g
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aS
	if aS != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 81716
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 29040
	bT = m.G16
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, w+106044, b+32)
	a = m.M
	goto f
B:
	s = i + 2
	goto d
C:
	s = i + 3
	goto d
i:
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ac + 1
D:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	d = m.Env.PyObject_VectorcallMethod(m, bb, b+56, int32(-2147483647), ad)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		goto r
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	if d == 0 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ag {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ag + 1
E:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ah
	bc = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	c = m.Env.PyObject_VectorcallMethod(m, bd, b+56, int32(-2147483647), ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto s
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	if c == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	be = m.G25
	if o != be {
		goto F
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bf = m.G25
	if ak != bf {
		goto G
	}
	bX = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bY = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bg = m.G26
	if base.F64_lt(bY, bX) == 0 {
		goto b
	}
	e = bg
a:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		goto t
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		h = e
		goto m
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		h = e
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = e
m:
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aN {
		goto u
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aO
	if aO != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if f == 0 {
		t = h
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aP {
		t = h
		goto h
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	if aQ != 0 {
		t = h
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	t = h
	goto h
v:
	X = (2 - l2) & 3
	if X == 0 {
		H = l2
		goto H
	}
	F = l2
	G = b + 72 + l2<<2
	Y = X
I:
	a5 = *(*int32)(unsafe.Add(a, uint32(G)))
	if a5 == 0 {
		s = F
		goto d
	}
	Z = F + 1
	aa = Y + -1
	if aa != 0 {
		F = Z
		G = G + 4
		Y = aa
		goto I
	}
	H = Z
H:
	if uint32(l2+1) < 3 {
		goto i
	}
	i = H
	j = b + 72 + H<<2
J:
	a6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a6 == 0 {
		s = i
		goto d
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if a7 != 0 {
		goto K
	}
	s = i + 1
	goto d
y:
	E = 0
	a3 = m.G1
	a4 = Fn10893(m, l3, S, b+56, E, b+72, l2, u, a3+81716, E)
	a = m.M
	if a4 < E {
		goto f
	}
	goto v
p:
	if l2 != 2 {
		goto A
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < W {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = W + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto i
q:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < U {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = U + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = 0
	aY = m.G1
	aZ = Fn10893(m, l3, S, b+56, B, b+72, l2, u, aY+81716, B)
	a = m.M
	if aZ < B {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto v
z:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < T {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = T + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto q
K:
	a8 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if a8 == 0 {
		goto B
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if a9 == 0 {
		goto C
	}
	ab = i + 4
	if ab != 2 {
		i = ab
		j = j + 16
		goto J
	}
	goto i
e:
	aM = m.G1
	Fn10704(m, aM+81465, 299, aM+3421)
	a = m.M
	h = 0
	goto m
l:
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		goto w
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	if c == 0 {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		goto e
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	if aL != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
n:
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aD {
		e = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aD + 1
	e = k
	goto a
j:
	bS = m.G14
	k = bS
	goto n
x:
	bR = m.G26
	if aC < 0 {
		k = bR
		goto n
	}
	goto j
o:
	if r == 0 {
		goto j
	}
	if p&2 != 0 {
		goto P
	}
	aB = r
Q:
	aC = aB
	goto x
b:
	bQ = m.G14
	e = bQ
	goto a
c:
	az = 0
	aA = m.Env.PyObject_RichCompare(m, d, c, az)
	a = m.M
	if aA == az {
		goto l
	}
	e = aA
	goto a
F:
	bn = m.G27
	if o != bn {
		goto R
	}
	if d == c {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bo = m.G27
	if am != bo {
		goto S
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if p != J {
		goto T
	}
	q = int32(uint32(p) >> 3)
U:
	if q == 0 {
		goto j
	}
	if q == 1 {
		goto V
	}
	as = q<<2 + 8
	L = q
	N = d + as
	O = c + as
W:
	bq = *(*int32)(unsafe.Add(a, uint32(N)))
	br = *(*int32)(unsafe.Add(a, uint32(O)))
	P = bq - br
	if uint32(L) < 2 {
		r = P
		goto o
	}
	at = -4
	if P == 0 {
		L = L + -1
		N = N + at
		O = O + at
		goto W
	}
	r = P
	goto o
G:
	bh = m.G27
	if ak != bh {
		goto c
	}
	l = *(*float64)(unsafe.Add(a, uint32(d)+8))
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(I) {
		goto X
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bj = m.G26
	if base.F64_lt(l, base.F64_convert_i32_s(bi*(1-I&3))) == 0 {
		goto b
	}
	e = bj
	goto a
X:
	if uint64(base.I64_reinterpret_f64(l)<<1) < 18437736874454810624 {
		goto Y
	}
	bk = m.G26
	if base.F64_lt(l, float64(0)) == 0 {
		goto b
	}
	e = bk
	goto a
Y:
	al = I & 3
	if base.F64_ge(l, float64(0)) == 0 {
		goto Z
	}
	if 1 < uint32(al) {
		goto b
	}
	bl = m.G26
	if base.F64_lt(l, float64(1.073741824e+09)) == 0 {
		goto c
	}
	e = bl
	goto a
Z:
	bm = m.G26
	if al == 0 {
		e = bm
		goto a
	}
	if base.F64_gt(l, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto c
V:
	bO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = bO - bP
	goto o
R:
	by = m.G33
	if o != by {
		goto aa
	}
	if d == c {
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bA = m.G33
	if bz != bA {
		goto c
	}
	av = m.Env.PyUnicode_Compare(m, d, c)
	a = m.M
	if av != -1 {
		goto ab
	}
	bB = m.Env.PyErr_Occurred(m)
	a = m.M
	if bB != 0 {
		goto l
	}
ab:
	bC = m.G14
	bD = m.G26
	if av < 0 {
		goto ac
	}
	aw = bC
ad:
	e = aw
	goto a
S:
	bs = m.G25
	if am != bs {
		goto c
	}
	n = *(*float64)(unsafe.Add(a, uint32(c)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(Q) {
		goto ae
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bu = m.G26
	if base.F64_gt(n, base.F64_convert_i32_s(bt*(1-Q&3))) != 0 {
		e = bu
		goto a
	}
	goto b
T:
	bp = m.G26
	an = 3
	K = p & an
	ao = J & an
	if uint32(ao) < uint32(K) {
		k = bp
		goto n
	}
	if uint32(K) < uint32(ao) {
		goto j
	}
	ap = 3
	aq = int32(uint32(p) >> (uint(ap) % 32))
	ar = (aq - int32(uint32(J)>>(uint(ap)%32))) * (1 - K)
	if ar != 0 {
		aC = ar
		goto x
	}
	q = aq
	goto U
ae:
	if uint64(base.I64_reinterpret_f64(n)<<1) < 18437736874454810624 {
		goto af
	}
	bv = m.G26
	if base.F64_gt(n, float64(0)) == 0 {
		goto b
	}
	e = bv
	goto a
af:
	au = Q & 3
	if base.F64_ge(n, float64(0)) == 0 {
		goto ag
	}
	bw = m.G26
	if 1 < uint32(au) {
		e = bw
		goto a
	}
	if base.F64_lt(n, float64(1.073741824e+09)) != 0 {
		goto b
	}
	goto c
ag:
	if au == 0 {
		goto b
	}
	bx = m.G26
	if base.F64_gt(n, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	e = bx
	goto a
aa:
	bE = m.G42
	if o != bE {
		goto ah
	}
	if d == c {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bF = m.G42
	if ax != bF {
		goto ai
	}
	bG = Fn10925(m, d, c)
	a = m.M
	e = bG
	goto a
ac:
	aw = bD
	goto ad
ah:
	bJ = m.G38
	if o != bJ {
		goto c
	}
	if d == c {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bK = m.G38
	if ay != bK {
		goto aj
	}
	bL = Fn10927(m, d, c)
	a = m.M
	e = bL
	goto a
ai:
	bH = m.G38
	if ax != bH {
		goto c
	}
	bI = Fn10926(m, d, c)
	a = m.M
	e = bI
	goto a
aj:
	bM = m.G42
	if ay != bM {
		goto c
	}
	bN = Fn10928(m, d, c)
	a = m.M
	e = bN
	goto a
P:
	aB = 0 - r
	goto Q
}
func Fn11307(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, bk, b, ab, ac, L, N, ad, O, ae, bl, bm, af, y, ag, z int32
	var bn, P, bo, Q, ah, R, ai, A, aj, B, bp, bq, br, l, ak, C int32
	var S, T, al, bs, am, an, n, bt, bu, ao, ap, aq, ar, as, c, at int32
	var au, av, aw, bv, U, bw, q, ax, ay, bx, by, bz, az, g, bA, aA int32
	var bB, aB, bC, bD, h, D, aC, bE, bF, V, W, aD, aE, aF, aG, o int32
	var r, aH, aI, bG, f, aJ, aK, aL, aM, s, t, bH, bI, bJ, bK, u int32
	var bL, bM, X, Y, aN, aO, aP, aQ, p, aR, v, aS, i, aT, aU, aV int32
	var aW, aX, aY, w, aZ, a0, Z, a1, d, e, a2, j, k, a3, a4, E int32
	var a5, a6, F, a7, a8, G, a9, ba, bb, H, bN, bO, bP, I, bc, bd int32
	var J, be, bf, K, bg, bh, bi, x int32
	var bQ, bR, bj int64
	_, _, _ = br, bt, bP
	aa = 0
	bk = m.G0
	b = bk - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ab = m.G1
	bQ = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[331])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[332])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bR
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == aa {
		goto m
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto f
	}
	if L == 0 {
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
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 25257
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 29040
	bp = m.G16
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, B+106044, b)
	a = m.M
b:
	J = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if J == 0 {
		goto g
	}
	be = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < be {
		goto g
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bf
	if bf != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
g:
	K = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if K == 0 {
		goto h
	}
	bg = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bg {
		goto h
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bh
	if bh != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
h:
	bi = m.G1
	Fn11237(m, bi+25215, 72, bi+896)
	a = m.M
	x = 0
c:
	m.G0 = b + 96
	return x
f:
	I = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if I == 0 {
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bc {
		goto b
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bd
	if bd != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 25257
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 29040
	bN = m.G16
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, H+106044, b+32)
	a = m.M
	goto f
d:
	ak = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[333])))
	S = *(*int32)(unsafe.Add(a, uint32(b)+84))
	T = *(*int32)(unsafe.Add(a, uint32(b)+80))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[334])))
	if al < 1 {
		goto q
	}
	bs = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if bs != 20 {
		goto q
	}
	am = m.G1
	an = al + -1
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[334]))) = an
	n = *(*int32)(unsafe.Add(a, uint32(am+1019780+an<<2)+448))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 0
	bj = 0
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = bj
	*(*int64)(unsafe.Add(a, uint32(n))) = bj
	bt = m.Env.PyObject_Init(m, n, C)
	a = m.M
	m.Env.PyObject_GC_Track(m, n)
	a = m.M
	c = n
C:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = T
	at = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < at {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = at + 1
D:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = S
	au = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < au {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = au + 1
E:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < av {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = av + 1
F:
	aw = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[335])))
	U = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[336])))
	bw = *(*int32)(unsafe.Add(a, uint32(U)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bv, U, bw)
	a = m.M
	if q == 0 {
		goto G
	}
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ax {
		g = q
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ax + 1
	g = q
r:
	bA = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[337])))
	bB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(bB)+72))
	if aB == 0 {
		goto H
	}
	bC = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, g, aA)
	a = m.M
	h = bC
I:
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		goto J
	}
	if 1073741823 < D {
		goto s
	}
	aC = D + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aC
	if aC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	bE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bF = m.G32
	if bE == bF {
		goto K
	}
	o = 0
	r = h
	aH = b + 68
	aI = -2147483647
L:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	bG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bG
	f = Fn11234(m, r, aH, aI)
	a = m.M
	if o == 0 {
		goto i
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aJ {
		goto i
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aK
	if aK != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
i:
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aL {
		goto t
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aM
	if aM != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
t:
	s = 91
	if f == 0 {
		d = c
		e = s
		goto a
	}
	t = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[338])))
	bI = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[339])))
	bJ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[335])))
	bK = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[340])))
	u = Fn11232(m, t+885248, bH, c, bI, bJ, bK)
	a = m.M
	if u == 0 {
		goto M
	}
	bL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bM = m.G32
	if bL == bM {
		goto N
	}
	p = 0
	aR = b + 68
	v = f
	aS = -2147483647
O:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	i = Fn11234(m, v, aR, aS)
	a = m.M
	if p == 0 {
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aT {
		goto j
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aU
	if aU != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	aV = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aV {
		goto u
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aW
	if aW != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
u:
	aX = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aX {
		goto v
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aY
	if aY != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
v:
	if i == 0 {
		d = c
		e = s
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741824 <= w {
		j = i
		k = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = w + 1
	if w == 1073741823 {
		j = i
		k = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = w
	if w != 0 {
		j = i
		k = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = i
	k = c
e:
	a3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a3 {
		goto w
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a4
	if a4 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	E = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if E == 0 {
		goto k
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a5 {
		goto k
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a6
	if a6 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
k:
	F = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if F == 0 {
		goto l
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a7 {
		goto l
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a8
	if a8 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
l:
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G == 0 {
		x = j
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a9 {
		x = j
		goto c
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ba
	if ba != 0 {
		x = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	x = j
	goto c
m:
	if l2 != 2 {
		goto B
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ah {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ah + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ai {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ai + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R
	A = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aj {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aj + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	l = A
	goto d
n:
	bl = m.G1
	bm = Fn11292(m, l3, l1+l2<<2, b+64, b+80, l2, L, bl+25257)
	a = m.M
	if bm < 0 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if af != 0 {
		z = af
		goto S
	}
	y = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ag {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ag + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	z = y
S:
	if 1 < uint32(l2) {
		l = z
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if bn == 0 {
		bb = l2
		goto p
	}
	P = l2 + 1
	if P == 2 {
		l = z
		goto d
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b+80+P<<2)))
	if bo == 0 {
		bb = P
		goto p
	}
	l = z
	goto d
o:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ae {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ae + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = O
	goto n
A:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ad {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ad + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	goto o
a:
	a2 = m.G1
	Fn11237(m, a2+25215, e, a2+896)
	a = m.M
	j = 0
	k = d
	goto e
q:
	bu = *(*int32)(unsafe.Add(a, uint32(C)+152))
	ao = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, C, 0)
	a = m.M
	if ao != 0 {
		c = ao
		goto C
	}
	ap = 72
	aq = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ar {
		d = aq
		e = ap
		goto a
	}
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(as))) = ar + 1
	d = as
	e = ap
	goto a
G:
	ay = m.Env.PyErr_Occurred(m)
	a = m.M
	if ay == 0 {
		goto x
	}
	bx = m.G20
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_GivenExceptionMatches(m, ay, by)
	a = m.M
	if bz != 0 {
		goto W
	}
	d = c
	e = 91
	goto a
x:
	az = Fn11246(m, U)
	a = m.M
	if az != 0 {
		g = az
		goto r
	}
	d = c
	e = 91
	goto a
W:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
H:
	bD = m.Env.PyObject_GetAttr(m, g, aA)
	a = m.M
	h = bD
	goto I
J:
	Z = 91
	if 1073741823 < D {
		d = c
		e = Z
		goto a
	}
	a1 = D + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a1
	if a1 != 0 {
		d = c
		e = Z
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d = c
	e = Z
	goto a
K:
	V = *(*int32)(unsafe.Add(a, uint32(h)+8))
	W = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aD {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aD + 1
X:
	aE = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aE {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aE + 1
Y:
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aF {
		goto y
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aG
	if aG != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	o = W
	r = V
	aH = b + 64
	aI = 2
	goto L
M:
	aZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aZ {
		d = c
		e = s
		goto a
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a0
	if a0 != 0 {
		d = c
		e = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = c
	e = s
	goto a
N:
	X = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aN {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aN + 1
Z:
	aO = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aO {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aO + 1
aa:
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aP {
		goto z
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	if aQ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	p = Y
	aR = b + 64
	v = X
	aS = 2
	goto O
}
func Fn11678(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aU, b, P, aV, u, Q, z, R, A, S, aW, aX, B, T, C, U int32
	var v, aY, aZ, a0, a1, a2, V, D, E, W, a3, X, Y, F, i, j int32
	var a4, a5, a6, a7, Z, g, aa, f, ab, a8, a9, d, ac, ad, ae, af int32
	var ba, bb, c, ag, ah, o, bc, ai, bd, be, bf, G, bg, bh, bi, aj int32
	var bj, bk, bl, ak, bm, p, H, bn, al, I, am, an, ao, ap, q, aq int32
	var J, K, L, bo, bp, N, ar, bq, O, br, bs, bt, as, bu, bv, bw int32
	var bx, by, at, bz, bA, bB, au, bC, av, bD, bE, bF, bG, bH, aw, bI int32
	var bJ, bK, bL, bM, bN, ax, ay, bO, r, az, aA, bP, bQ, k, aB, e int32
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, h, aL, aM, aN, aO, s, w int32
	var bR, bS, bT, x, aP, aQ, y, aR, aS, aT, t int32
	var bU int64
	var bV, bW, l, n float64
	_, _ = a0, bT
	aU = m.G0
	b = aU - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	P = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aV
	bU = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[342])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bU
	if l3 == 0 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto f
	}
	if u == 0 {
		goto p
	}
	Q = l1 + l2<<2
	switch l2 {
	case 0:
		goto y
	case 1:
		goto q
	case 2:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 81716
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 29040
	aY = m.G16
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, v+106044, b)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		goto k
	}
	aR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aR {
		goto k
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aS
	if aS != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
k:
	aT = m.G1
	Fn11639(m, aT+81588, 67, aT+934)
	a = m.M
	t = 0
h:
	m.G0 = b + 80
	return t
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x == 0 {
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aP {
		goto g
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aQ
	if aQ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 81716
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 29040
	bR = m.G16
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, w+106044, b+32)
	a = m.M
	goto f
B:
	s = i + 2
	goto d
C:
	s = i + 3
	goto d
i:
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aa + 1
D:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	d = m.Env.PyObject_VectorcallMethod(m, a9, b+56, int32(-2147483647), ab)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		goto r
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	if ad != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	if d == 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ae + 1
E:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	c = m.Env.PyObject_VectorcallMethod(m, bb, b+56, int32(-2147483647), af)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ag {
		goto s
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	if ah != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	if c == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bc = m.G25
	if o != bc {
		goto F
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bd = m.G25
	if ai != bd {
		goto G
	}
	bV = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bW = *(*float64)(unsafe.Add(a, uint32(d)+8))
	be = m.G26
	if base.F64_lt(bW, bV) == 0 {
		goto b
	}
	e = be
a:
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto t
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		h = e
		goto m
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		h = e
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = e
m:
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aL {
		goto u
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aM
	if aM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if f == 0 {
		t = h
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aN {
		t = h
		goto h
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aO
	if aO != 0 {
		t = h
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	t = h
	goto h
v:
	V = (2 - l2) & 3
	if V == 0 {
		F = l2
		goto H
	}
	D = l2
	E = b + 72 + l2<<2
	W = V
I:
	a3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if a3 == 0 {
		s = D
		goto d
	}
	X = D + 1
	Y = W + -1
	if Y != 0 {
		D = X
		E = E + 4
		W = Y
		goto I
	}
	F = X
H:
	if uint32(l2+1) < 3 {
		goto i
	}
	i = F
	j = b + 72 + F<<2
J:
	a4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a4 == 0 {
		s = i
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if a5 != 0 {
		goto K
	}
	s = i + 1
	goto d
y:
	a1 = m.G1
	a2 = Fn11679(m, l3, Q, b+56, b+72, l2, u, a1+81716)
	a = m.M
	if a2 < 0 {
		goto f
	}
	goto v
p:
	if l2 != 2 {
		goto A
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto i
q:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < S {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	aW = m.G1
	aX = Fn11679(m, l3, Q, b+56, b+72, l2, u, aW+81716)
	a = m.M
	if aX < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto v
z:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto q
K:
	a6 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if a6 == 0 {
		goto B
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if a7 == 0 {
		goto C
	}
	Z = i + 4
	if Z != 2 {
		i = Z
		j = j + 16
		goto J
	}
	goto i
e:
	aK = m.G1
	Fn11639(m, aK+81588, 68, aK+934)
	a = m.M
	h = 0
	goto m
l:
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		goto w
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	if aH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	if c == 0 {
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto e
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
n:
	aB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aB {
		e = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aB + 1
	e = k
	goto a
j:
	bQ = m.G14
	k = bQ
	goto n
x:
	bP = m.G26
	if aA < 0 {
		k = bP
		goto n
	}
	goto j
o:
	if r == 0 {
		goto j
	}
	if p&2 != 0 {
		goto P
	}
	az = r
Q:
	aA = az
	goto x
b:
	bO = m.G14
	e = bO
	goto a
c:
	ax = 0
	ay = m.Env.PyObject_RichCompare(m, d, c, ax)
	a = m.M
	if ay == ax {
		goto l
	}
	e = ay
	goto a
F:
	bl = m.G27
	if o != bl {
		goto R
	}
	if d == c {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bm = m.G27
	if ak != bm {
		goto S
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if p != H {
		goto T
	}
	q = int32(uint32(p) >> 3)
U:
	if q == 0 {
		goto j
	}
	if q == 1 {
		goto V
	}
	aq = q<<2 + 8
	J = q
	K = d + aq
	L = c + aq
W:
	bo = *(*int32)(unsafe.Add(a, uint32(K)))
	bp = *(*int32)(unsafe.Add(a, uint32(L)))
	N = bo - bp
	if uint32(J) < 2 {
		r = N
		goto o
	}
	ar = -4
	if N == 0 {
		J = J + -1
		K = K + ar
		L = L + ar
		goto W
	}
	r = N
	goto o
G:
	bf = m.G27
	if ai != bf {
		goto c
	}
	l = *(*float64)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(G) {
		goto X
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bh = m.G26
	if base.F64_lt(l, base.F64_convert_i32_s(bg*(1-G&3))) == 0 {
		goto b
	}
	e = bh
	goto a
X:
	if uint64(base.I64_reinterpret_f64(l)<<1) < 18437736874454810624 {
		goto Y
	}
	bi = m.G26
	if base.F64_lt(l, float64(0)) == 0 {
		goto b
	}
	e = bi
	goto a
Y:
	aj = G & 3
	if base.F64_ge(l, float64(0)) == 0 {
		goto Z
	}
	if 1 < uint32(aj) {
		goto b
	}
	bj = m.G26
	if base.F64_lt(l, float64(1.073741824e+09)) == 0 {
		goto c
	}
	e = bj
	goto a
Z:
	bk = m.G26
	if aj == 0 {
		e = bk
		goto a
	}
	if base.F64_gt(l, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto c
V:
	bM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = bM - bN
	goto o
R:
	bw = m.G33
	if o != bw {
		goto aa
	}
	if d == c {
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	by = m.G33
	if bx != by {
		goto c
	}
	at = m.Env.PyUnicode_Compare(m, d, c)
	a = m.M
	if at != -1 {
		goto ab
	}
	bz = m.Env.PyErr_Occurred(m)
	a = m.M
	if bz != 0 {
		goto l
	}
ab:
	bA = m.G14
	bB = m.G26
	if at < 0 {
		goto ac
	}
	au = bA
ad:
	e = au
	goto a
S:
	bq = m.G25
	if ak != bq {
		goto c
	}
	n = *(*float64)(unsafe.Add(a, uint32(c)+8))
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(O) {
		goto ae
	}
	br = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bs = m.G26
	if base.F64_gt(n, base.F64_convert_i32_s(br*(1-O&3))) != 0 {
		e = bs
		goto a
	}
	goto b
T:
	bn = m.G26
	al = 3
	I = p & al
	am = H & al
	if uint32(am) < uint32(I) {
		k = bn
		goto n
	}
	if uint32(I) < uint32(am) {
		goto j
	}
	an = 3
	ao = int32(uint32(p) >> (uint(an) % 32))
	ap = (ao - int32(uint32(H)>>(uint(an)%32))) * (1 - I)
	if ap != 0 {
		aA = ap
		goto x
	}
	q = ao
	goto U
ae:
	if uint64(base.I64_reinterpret_f64(n)<<1) < 18437736874454810624 {
		goto af
	}
	bt = m.G26
	if base.F64_gt(n, float64(0)) == 0 {
		goto b
	}
	e = bt
	goto a
af:
	as = O & 3
	if base.F64_ge(n, float64(0)) == 0 {
		goto ag
	}
	bu = m.G26
	if 1 < uint32(as) {
		e = bu
		goto a
	}
	if base.F64_lt(n, float64(1.073741824e+09)) != 0 {
		goto b
	}
	goto c
ag:
	if as == 0 {
		goto b
	}
	bv = m.G26
	if base.F64_gt(n, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	e = bv
	goto a
aa:
	bC = m.G42
	if o != bC {
		goto ah
	}
	if d == c {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bD = m.G42
	if av != bD {
		goto ai
	}
	bE = Fn11680(m, d, c)
	a = m.M
	e = bE
	goto a
ac:
	au = bB
	goto ad
ah:
	bH = m.G38
	if o != bH {
		goto c
	}
	if d == c {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bI = m.G38
	if aw != bI {
		goto aj
	}
	bJ = Fn11682(m, d, c)
	a = m.M
	e = bJ
	goto a
ai:
	bF = m.G38
	if av != bF {
		goto c
	}
	bG = Fn11681(m, d, c)
	a = m.M
	e = bG
	goto a
aj:
	bK = m.G42
	if aw != bK {
		goto c
	}
	bL = Fn11683(m, d, c)
	a = m.M
	e = bL
	goto a
P:
	az = 0 - r
	goto Q
}
func Fn11688(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, b, P, aU, u, Q, z, R, A, S, aV, aW, B, T, C, U int32
	var v, aX, aY, aZ, a0, a1, V, D, E, W, a2, X, Y, F, i, j int32
	var a3, a4, a5, a6, Z, g, aa, f, ab, a7, a8, d, ac, ad, ae, af int32
	var a9, ba, c, ag, ah, o, bb, ai, bc, bd, be, G, bf, bg, bh, aj int32
	var bi, bj, bk, ak, bl, p, H, al, I, am, bm, an, ao, ap, q, aq int32
	var J, K, L, bn, bo, N, ar, bp, O, bq, br, bs, as, bt, bu, bv int32
	var bw, bx, at, by, bz, bA, au, bB, av, bC, bD, bE, bF, bG, aw, bH int32
	var bI, bJ, bK, bL, bM, bN, ax, r, ay, az, bO, bP, k, aA, e, aB int32
	var aC, aD, aE, aF, aG, aH, aI, aJ, h, aK, aL, aM, aN, s, w, bQ int32
	var bR, bS, x, aO, aP, y, aQ, aR, aS, t int32
	var bT int64
	var bU, bV, l, n float64
	_, _ = aZ, bS
	aT = m.G0
	b = aT - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	P = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aU
	bT = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[342])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bT
	if l3 == 0 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto f
	}
	if u == 0 {
		goto p
	}
	Q = l1 + l2<<2
	switch l2 {
	case 0:
		goto y
	case 1:
		goto q
	case 2:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 86632
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 29040
	aX = m.G16
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, v+106044, b)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		goto k
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aQ {
		goto k
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aR
	if aR != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
k:
	aS = m.G1
	Fn11639(m, aS+86566, 70, aS+934)
	a = m.M
	t = 0
h:
	m.G0 = b + 80
	return t
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x == 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aO {
		goto g
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aP
	if aP != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 86632
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 29040
	bQ = m.G16
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, w+106044, b+32)
	a = m.M
	goto f
B:
	s = i + 2
	goto d
C:
	s = i + 3
	goto d
i:
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aa + 1
D:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	a7 = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	d = m.Env.PyObject_VectorcallMethod(m, a8, b+56, int32(-2147483647), ab)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		goto r
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	if ad != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	if d == 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ae + 1
E:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	c = m.Env.PyObject_VectorcallMethod(m, ba, b+56, int32(-2147483647), af)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ag {
		goto s
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	if ah != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	if c == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bb = m.G25
	if o != bb {
		goto F
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bc = m.G25
	if ai != bc {
		goto G
	}
	bU = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bV = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bd = m.G26
	if base.F64_gt(bV, bU) == 0 {
		goto b
	}
	e = bd
a:
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aB {
		goto t
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	if aC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		h = e
		goto m
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		h = e
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = e
m:
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aK {
		goto u
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aL
	if aL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if f == 0 {
		t = h
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aM {
		t = h
		goto h
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		t = h
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	t = h
	goto h
v:
	V = (2 - l2) & 3
	if V == 0 {
		F = l2
		goto H
	}
	D = l2
	E = b + 72 + l2<<2
	W = V
I:
	a2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if a2 == 0 {
		s = D
		goto d
	}
	X = D + 1
	Y = W + -1
	if Y != 0 {
		D = X
		E = E + 4
		W = Y
		goto I
	}
	F = X
H:
	if uint32(l2+1) < 3 {
		goto i
	}
	i = F
	j = b + 72 + F<<2
J:
	a3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a3 == 0 {
		s = i
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if a4 != 0 {
		goto K
	}
	s = i + 1
	goto d
y:
	a0 = m.G1
	a1 = Fn11679(m, l3, Q, b+56, b+72, l2, u, a0+86632)
	a = m.M
	if a1 < 0 {
		goto f
	}
	goto v
p:
	if l2 != 2 {
		goto A
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto i
q:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < S {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	aV = m.G1
	aW = Fn11679(m, l3, Q, b+56, b+72, l2, u, aV+86632)
	a = m.M
	if aW < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto v
z:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto q
K:
	a5 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if a5 == 0 {
		goto B
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if a6 == 0 {
		goto C
	}
	Z = i + 4
	if Z != 2 {
		i = Z
		j = j + 16
		goto J
	}
	goto i
e:
	aJ = m.G1
	Fn11639(m, aJ+86566, 71, aJ+934)
	a = m.M
	h = 0
	goto m
l:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto w
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	if aG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	if c == 0 {
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aH {
		goto e
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
n:
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aA {
		e = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aA + 1
	e = k
	goto a
j:
	bP = m.G14
	k = bP
	goto n
x:
	bO = m.G26
	if 0 < az {
		k = bO
		goto n
	}
	goto j
o:
	if r == 0 {
		goto j
	}
	if p&2 != 0 {
		goto P
	}
	ay = r
Q:
	az = ay
	goto x
c:
	ax = m.Env.PyObject_RichCompare(m, d, c, int32(4))
	a = m.M
	if ax == 0 {
		goto l
	}
	e = ax
	goto a
b:
	bN = m.G14
	e = bN
	goto a
F:
	bk = m.G27
	if o != bk {
		goto R
	}
	if d == c {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bl = m.G27
	if ak != bl {
		goto S
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if p != H {
		goto T
	}
	q = int32(uint32(p) >> 3)
U:
	if q == 0 {
		goto j
	}
	if q == 1 {
		goto V
	}
	aq = q<<2 + 8
	J = q
	K = d + aq
	L = c + aq
W:
	bn = *(*int32)(unsafe.Add(a, uint32(K)))
	bo = *(*int32)(unsafe.Add(a, uint32(L)))
	N = bn - bo
	if uint32(J) < 2 {
		r = N
		goto o
	}
	ar = -4
	if N == 0 {
		J = J + -1
		K = K + ar
		L = L + ar
		goto W
	}
	r = N
	goto o
G:
	be = m.G27
	if ai != be {
		goto c
	}
	l = *(*float64)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(G) {
		goto X
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bg = m.G26
	if base.F64_gt(l, base.F64_convert_i32_s(bf*(1-G&3))) == 0 {
		goto b
	}
	e = bg
	goto a
X:
	if uint64(base.I64_reinterpret_f64(l)<<1) < 18437736874454810624 {
		goto Y
	}
	bh = m.G26
	if base.F64_gt(l, float64(0)) == 0 {
		goto b
	}
	e = bh
	goto a
Y:
	aj = G & 3
	if base.F64_ge(l, float64(0)) == 0 {
		goto Z
	}
	bi = m.G26
	if 1 < uint32(aj) {
		e = bi
		goto a
	}
	if base.F64_lt(l, float64(1.073741824e+09)) == 0 {
		goto c
	}
	goto b
Z:
	if aj == 0 {
		goto b
	}
	bj = m.G26
	if base.F64_gt(l, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	e = bj
	goto a
V:
	bL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = bL - bM
	goto o
R:
	bv = m.G33
	if o != bv {
		goto aa
	}
	if d == c {
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bx = m.G33
	if bw != bx {
		goto c
	}
	at = m.Env.PyUnicode_Compare(m, d, c)
	a = m.M
	if at != -1 {
		goto ab
	}
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by != 0 {
		goto l
	}
ab:
	bz = m.G14
	bA = m.G26
	if 0 < at {
		goto ac
	}
	au = bz
ad:
	e = au
	goto a
S:
	bp = m.G25
	if ak != bp {
		goto c
	}
	n = *(*float64)(unsafe.Add(a, uint32(c)+8))
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(O) {
		goto ae
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	br = m.G26
	if base.F64_lt(n, base.F64_convert_i32_s(bq*(1-O&3))) == 0 {
		goto b
	}
	e = br
	goto a
T:
	al = 3
	I = p & al
	am = H & al
	if uint32(am) < uint32(I) {
		goto j
	}
	bm = m.G26
	if uint32(I) < uint32(am) {
		k = bm
		goto n
	}
	an = 3
	ao = int32(uint32(p) >> (uint(an) % 32))
	ap = (ao - int32(uint32(H)>>(uint(an)%32))) * (1 - I)
	if ap != 0 {
		az = ap
		goto x
	}
	q = ao
	goto U
ae:
	if uint64(base.I64_reinterpret_f64(n)<<1) < 18437736874454810624 {
		goto af
	}
	bs = m.G26
	if base.F64_lt(n, float64(0)) == 0 {
		goto b
	}
	e = bs
	goto a
af:
	as = O & 3
	if base.F64_ge(n, float64(0)) == 0 {
		goto ag
	}
	if 1 < uint32(as) {
		goto b
	}
	bt = m.G26
	if base.F64_lt(n, float64(1.073741824e+09)) != 0 {
		e = bt
		goto a
	}
	goto c
ag:
	bu = m.G26
	if as == 0 {
		e = bu
		goto a
	}
	if base.F64_gt(n, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto b
aa:
	bB = m.G42
	if o != bB {
		goto ah
	}
	if d == c {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bC = m.G42
	if av != bC {
		goto ai
	}
	bD = Fn11689(m, d, c)
	a = m.M
	e = bD
	goto a
ac:
	au = bA
	goto ad
ah:
	bG = m.G38
	if o != bG {
		goto c
	}
	if d == c {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bH = m.G38
	if aw != bH {
		goto aj
	}
	bI = Fn11691(m, d, c)
	a = m.M
	e = bI
	goto a
ai:
	bE = m.G38
	if av != bE {
		goto c
	}
	bF = Fn11690(m, d, c)
	a = m.M
	e = bF
	goto a
aj:
	bJ = m.G42
	if aw != bJ {
		goto c
	}
	bK = Fn11692(m, d, c)
	a = m.M
	e = bK
	goto a
P:
	ay = 0 - r
	goto Q
}
func Fn12048(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var be, b, ag, bf, B, ah, L, ai, N, aj, bg, bh, O, ak, P, al int32
	var C, bi, bj, bk, bl, bm, am, Q, R, an, bn, ao, ap, S, t, u int32
	var bo, bp, bq, br, aq, v, w, T, x, bs, U, j, bt, ar, V, as int32
	var W, at, bu, D, k, l, bv, au, bw, av, bx, by, g, E, X, aw int32
	var bz, ax, bA, ay, bB, bC, n, c, az, aA, aB, aC, bD, bE, bF, bG int32
	var aD, aE, aF, o, aG, bH, aH, bI, aI, bJ, bK, h, Y, Z, aJ, bL int32
	var aK, bM, aL, bN, bO, p, e, aM, aN, aO, aP, y, aa, d, aQ, F int32
	var aR, aS, aT, aU, aV, aW, q, r, s, i, bP, bQ, bR, ab, ac, aX int32
	var ad, aY, aZ, ae, a0, a1, af, a2, a3, a4, f, G, a5, a6, H, a7 int32
	var a8, z, I, bS, bT, bU, J, a9, ba, K, bb, bc, bd, A int32
	var bV int64
	_, _ = bk, bU
	be = m.G0
	b = be - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ag = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bf
	bV = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bV
	if l3 == 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto e
	}
	if B == 0 {
		goto m
	}
	ah = l1 + l2<<2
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
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 91308
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 29040
	bi = m.G16
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, C+106044, b)
	a = m.M
f:
	K = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if K == 0 {
		goto i
	}
	bb = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bb {
		goto i
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bc
	if bc != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
i:
	bd = m.G1
	Fn11761(m, bd+90892, 569, bd+1278)
	a = m.M
	A = 0
g:
	m.G0 = b + 96
	return A
e:
	J = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if J == 0 {
		goto f
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a9 {
		goto f
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ba
	if ba != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 91308
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 29040
	bS = m.G16
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, I+106044, b+32)
	a = m.M
	goto e
C:
	z = t + 2
	goto c
D:
	z = t + 3
	goto c
h:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	w = *(*int32)(unsafe.Add(a, uint32(b)+80))
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = T
	x = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(x)+92))
	U = bs
E:
	j = *(*int32)(unsafe.Add(a, uint32(U)))
	if j == 0 {
		goto F
	}
	bt = m.G5
	if j != bt {
		goto G
	}
F:
	ar = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if ar != 0 {
		U = ar
		goto E
	}
	V = 0
	D = V
	k = V
	l = V
H:
	bv = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[346])))
	bw = *(*int32)(unsafe.Add(a, uint32(w)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bw)+72))
	if av == 0 {
		goto I
	}
	bx = m.T0[av].(func(*base.Module, int32, int32) int32)(m, w, au)
	a = m.M
	g = bx
J:
	E = 571
	X = 0
	if g != 0 {
		goto K
	}
	aw = 0
	q = aw
	r = aw
	s = X
	i = E
b:
	Fn11720(m, q)
	a = m.M
	Fn11720(m, r)
	a = m.M
	Fn11720(m, s)
	a = m.M
	bP = m.G4
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = Fn11961(m, x, bQ)
	a = m.M
	if bR == 0 {
		goto L
	}
	ab = m.G1
	Fn11761(m, ab+90892, i, ab+1278)
	a = m.M
	Fn11960(m, x, b+64, b+92, b+88)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[347])))
	aX = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aX {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aX + 1
M:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aY = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aY {
		goto o
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = aZ
	if aZ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
o:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+92))
	a0 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < a0 {
		goto p
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = a1
	if a1 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
p:
	af = *(*int32)(unsafe.Add(a, uint32(b)+88))
	a2 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < a2 {
		goto q
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = a3
	if a3 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
q:
	Fn11955(m, x, k, D, l)
	a = m.M
	f = ac
d:
	G = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if G == 0 {
		goto j
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a5 {
		goto j
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a6
	if a6 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
j:
	H = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if H == 0 {
		A = f
		goto g
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a7 {
		A = f
		goto g
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a8
	if a8 != 0 {
		A = f
		goto g
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	A = f
	goto g
r:
	am = (2 - l2) & 3
	if am == 0 {
		S = l2
		goto N
	}
	Q = l2
	R = b + 80 + l2<<2
	an = am
O:
	bn = *(*int32)(unsafe.Add(a, uint32(R)))
	if bn == 0 {
		z = Q
		goto c
	}
	ao = Q + 1
	ap = an + -1
	if ap != 0 {
		Q = ao
		R = R + 4
		an = ap
		goto O
	}
	S = ao
N:
	if uint32(l2+1) < 3 {
		goto h
	}
	t = S
	u = b + 80 + S<<2
P:
	bo = *(*int32)(unsafe.Add(a, uint32(u)))
	if bo == 0 {
		z = t
		goto c
	}
	bp = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if bp != 0 {
		goto Q
	}
	z = t + 1
	goto c
z:
	bl = m.G1
	bm = Fn11947(m, l3, ah, b+64, b+80, l2, B, bl+91308)
	a = m.M
	if bm < 0 {
		goto e
	}
	goto r
m:
	if l2 != 2 {
		goto B
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ak {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ak + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < al {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = al + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P
	goto h
n:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aj {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aj + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N
	bg = m.G1
	bh = Fn11947(m, l3, ah, b+64, b+80, l2, B, bg+91308)
	a = m.M
	if bh < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto r
A:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ai {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ai + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L
	goto n
Q:
	bq = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if bq == 0 {
		goto C
	}
	br = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if br == 0 {
		goto D
	}
	aq = t + 4
	if aq != 2 {
		t = aq
		u = u + 16
		goto P
	}
	goto h
G:
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < as {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = as + 1
V:
	W = *(*int32)(unsafe.Add(a, uint32(j)+4))
	at = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < at {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = at + 1
W:
	bu = m.Env.PyException_GetTraceback(m, j)
	a = m.M
	D = j
	k = W
	l = bu
	goto H
I:
	by = m.Env.PyObject_GetAttr(m, w, au)
	a = m.M
	g = by
	goto J
K:
	bz = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[346])))
	bA = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bA)+72))
	if ay == 0 {
		goto X
	}
	bB = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, v, ax)
	a = m.M
	n = bB
Y:
	if n != 0 {
		goto Z
	}
	q = g
	r = 0
	s = X
	i = E
	goto b
X:
	bC = m.Env.PyObject_GetAttr(m, v, ax)
	a = m.M
	n = bC
	goto Y
Z:
	c = Fn12049(m, g, n)
	a = m.M
	if c == 0 {
		q = g
		r = n
		s = X
		i = E
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto s
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aB {
		goto t
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aC
	if aC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bD = m.G26
	if c == bD {
		goto u
	}
	bE = m.G14
	if c == bE {
		goto u
	}
	bF = m.G5
	if c != bF {
		goto aa
	}
u:
	bG = m.G26
	aF = base.B2i32(c == bG)
ab:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if aF == 0 {
		goto ac
	}
	if 1073741823 < o {
		goto v
	}
	aG = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	bH = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[348])))
	bI = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(bI)+72))
	if aI == 0 {
		goto ad
	}
	bJ = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, w, aH)
	a = m.M
	h = bJ
ae:
	Y = 572
	Z = 0
	if h != 0 {
		goto af
	}
	aJ = 0
	q = Z
	r = aJ
	s = aJ
	i = Y
	goto b
aa:
	aD = 0
	aE = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if aD <= aE {
		aF = aE
		goto ab
	}
	q = 0
	r = aD
	s = c
	i = E
	goto b
a:
	aQ = *(*int32)(unsafe.Add(a, uint32(x)+92))
	F = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = D
	if F == 0 {
		goto k
	}
	aR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aR {
		goto k
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aS
	if aS != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
k:
	if k == 0 {
		goto l
	}
	aT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aT {
		goto l
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aU
	if aU != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	if l == 0 {
		f = d
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aV {
		f = d
		goto d
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aW
	if aW != 0 {
		f = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	f = d
	goto d
w:
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	d = aa
	goto a
af:
	bL = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[348])))
	bM = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(bM)+72))
	if aL == 0 {
		goto ag
	}
	bN = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, v, aK)
	a = m.M
	p = bN
ah:
	if p != 0 {
		goto ai
	}
	q = Z
	r = 0
	s = h
	i = Y
	goto b
ac:
	if 1073741823 < o {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o + 1
	if o == 1073741823 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o == 0 {
		aa = c
		goto w
	}
	d = c
	goto a
ad:
	bK = m.Env.PyObject_GetAttr(m, w, aH)
	a = m.M
	h = bK
	goto ae
ag:
	bO = m.Env.PyObject_GetAttr(m, v, aK)
	a = m.M
	p = bO
	goto ah
ai:
	e = Fn12049(m, h, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
	if e == 0 {
		q = Z
		r = p
		s = h
		i = Y
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aM {
		goto x
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aN
	if aN != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	aO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aO {
		goto y
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aP
	if aP != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
y:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
	if y == 1073741823 {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		d = e
		goto a
	}
	aa = e
	goto w
L:
	Fn11955(m, x, k, D, l)
	a = m.M
	a4 = m.G1
	Fn11761(m, a4+90892, i, a4+1278)
	a = m.M
	f = 0
	goto d
}
func Fn12413(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bq, b, j, br, o, Q, R, an, S, ao, T, ap, U, aq, V, ar int32
	var W, as, X, at, Y, au, bs, bt, av, bu, aw, bv, ax, f, ay, p int32
	var az, g, aA, q, aB, h, bw, Z, bx, aa, by, ab, bz, ac, bA, i int32
	var r, aC, aD, s, aE, aF, aG, t, aH, ad, ae, af, ag, aI, ah, aJ int32
	var ai, aK, aj, aL, ak, aM, bB, aN, bC, aO, al, u, aP, am, v, aQ int32
	var k, bD, aR, aS, bE, bF, bG, c, d, e, bH, bI, bJ, bK, bL, w int32
	var x, aT, aU, y, aV, aW, z, aX, aY, A, aZ, a0, B, a1, a2, C int32
	var a3, a4, D, a5, a6, E, a7, a8, l, F, bM, bN, bO, G, a9, ba int32
	var H, bb, bc, I, bd, be, J, bf, bg, K, bh, bi, L, bj, bk, N int32
	var bl, bm, O, bn, bo, bp, n int32
	var P, bP, bQ, bR, bS int64
	_, _, _ = bD, bG, bO
	bq = m.G0
	b = bq - 144
	m.G0 = b
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = P
	j = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = br
	bP = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[350])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bS
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto t
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto e
	}
	if Q == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto x
	case 4:
		goto y
	case 5:
		goto z
	case 6:
		goto A
	case 7:
		goto B
	case 8:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 14282
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 29040
	bD = base.B2i32(l2 < 5)
	if l2 < 5 {
		goto H
	}
	aR = k + 7696
I:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aR
	if l2 < 5 {
		goto J
	}
	aS = 8
K:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aS
	bE = m.G16
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_Format(m, bF, k+106044, b)
	a = m.M
c:
	H = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if H == 0 {
		goto f
	}
	bb = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bb {
		goto f
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bc
	if bc != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
f:
	I = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if I == 0 {
		goto g
	}
	bd = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bd {
		goto g
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = be
	if be != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
g:
	J = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if J == 0 {
		goto h
	}
	bf = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bf {
		goto h
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bg
	if bg != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
h:
	K = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if K == 0 {
		goto i
	}
	bh = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bh {
		goto i
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bi
	if bi != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
i:
	L = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if L == 0 {
		goto j
	}
	bj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bj {
		goto j
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bk
	if bk != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
j:
	N = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if N == 0 {
		goto k
	}
	bl = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bl {
		goto k
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bm
	if bm != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
k:
	O = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if O == 0 {
		goto l
	}
	bn = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bn {
		goto l
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bo
	if bo != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
l:
	bp = m.G1
	Fn12309(m, bp+14269, 137, bp+2383)
	a = m.M
	n = 0
d:
	m.G0 = b + 144
	return n
e:
	G = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if G == 0 {
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a9 {
		goto c
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ba
	if ba != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto c
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 5
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 14282
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 29040
	bM = m.G16
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, F+106044, b+32)
	a = m.M
	goto e
a:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bI = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bK = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+128))
	w = Fn12414(m, bH, bI, bJ, bK, bL, e, d, c)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if x == 0 {
		goto m
	}
	aT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aT {
		goto m
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aU
	if aU != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
m:
	y = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if y == 0 {
		goto n
	}
	aV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aV {
		goto n
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aW
	if aW != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
n:
	z = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if z == 0 {
		goto o
	}
	aX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aX {
		goto o
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aY
	if aY != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
o:
	A = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if A == 0 {
		goto p
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aZ {
		goto p
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a0
	if a0 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
p:
	B = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if B == 0 {
		goto q
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a1 {
		goto q
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a2
	if a2 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
q:
	C = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if C == 0 {
		goto r
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a3 {
		goto r
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a4
	if a4 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
r:
	D = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if D == 0 {
		goto s
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a5 {
		goto s
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a6
	if a6 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
s:
	E = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if E == 0 {
		n = w
		goto d
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a7 {
		n = w
		goto d
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a8
	if a8 != 0 {
		n = w
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	n = w
	goto d
t:
	i = 0
	switch l2 + -5 {
	case 0:
		ad = i
		ae = i
		af = i
		goto C
	case 1:
		aF = i
		aG = i
		goto D
	case 2:
		aD = i
		goto E
	case 3:
		goto L
	default:
		goto G
	}
u:
	bs = m.G1
	bt = Fn12387(m, l3, l1+l2<<2, b+64, b+112, l2, Q, bs+14282)
	a = m.M
	if bt < 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if av != 0 {
		f = av
		goto M
	}
	bu = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < aw {
		goto N
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = aw + 1
N:
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ax
	f = ax
M:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ay != 0 {
		g = ay
		goto O
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	az = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < az {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = az + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = p
	g = p
O:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aA != 0 {
		h = aA
		goto Q
	}
	q = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aB {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aB + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = q
	h = q
Q:
	if 4 < uint32(l2) {
		c = h
		d = g
		e = f
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if bw != 0 {
		goto S
	}
	l = l2
	goto b
v:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < au {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = au + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Y
	goto u
w:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < at {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = at + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = X
	goto v
x:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	as = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < as {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = as + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = W
	goto w
y:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ar {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ar + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = V
	goto x
z:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aq {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aq + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = U
	goto y
A:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ap {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ap + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = T
	goto z
B:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ao = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ao {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ao + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = S
	goto A
F:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	an = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < an {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = an + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = R
	goto B
S:
	Z = l2 + 1
	if Z == 5 {
		c = h
		d = g
		e = f
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b+112+Z<<2)))
	if bx == 0 {
		l = Z
		goto b
	}
	aa = l2 + 2
	if aa == 5 {
		c = h
		d = g
		e = f
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(b+112+aa<<2)))
	if by == 0 {
		l = aa
		goto b
	}
	ab = l2 + 3
	if ab == 5 {
		c = h
		d = g
		e = f
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b+112+ab<<2)))
	if bz == 0 {
		l = ab
		goto b
	}
	ac = l2 + 4
	if ac == 5 {
		c = h
		d = g
		e = f
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b+112+ac<<2)))
	if bA == 0 {
		l = ac
		goto b
	}
	c = h
	d = g
	e = f
	goto a
C:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aI {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aI + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aJ {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aJ + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aK {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aK + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aL {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aL + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aM {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aM + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ak
	if af != 0 {
		al = af
		goto ag
	}
	bB = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < aN {
		goto ah
	}
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(bC))) = aN + 1
ah:
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aO
	al = aO
ag:
	if ae != 0 {
		am = ae
		goto ai
	}
	u = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aP {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aP + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = u
	am = u
ai:
	if ad != 0 {
		c = ad
		d = am
		e = al
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aQ {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aQ + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = v
	c = v
	d = am
	e = al
	goto a
D:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aH {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aH + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = t
	ad = aF
	ae = aG
	af = t
	goto C
E:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aE {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aE + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = s
	aF = aD
	aG = s
	goto D
L:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aC {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aC + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = r
	aD = r
	goto E
H:
	aR = k + 8377
	goto I
J:
	aS = 5
	goto K
}
