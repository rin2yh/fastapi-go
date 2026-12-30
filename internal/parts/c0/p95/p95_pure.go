//go:build !arm64 && !amd64

package p95

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p94"
	"unsafe"
)

func Fn242(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, k, d, l, n, o, e, p, q, r, s, f, g, h int32
	var t, i int32
	_ = r
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	t = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, k, h, g, l3)
	a = m.M
	i = t
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10902
		p = m.G10
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+30134, b)
		a = m.M
		i = 0
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = s
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn784(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a3, b, y, a4, z, A, P, B, Q, C, R, D, S, E, a5, a6 int32
	var T, a7, U, a8, V, h, a9, F, ba, G, bb, l, W, H, I, X int32
	var J, Y, K, Z, bc, aa, bd, ab, i, be, ac, ad, bf, bg, bh, f int32
	var bi, d, ae, af, ag, ah, ai, bj, L, bk, j, aj, ak, bl, bm, bn int32
	var al, g, bo, bp, c, am, an, ao, ap, bq, aq, br, ar, bs, bt, as int32
	var at, bu, au, bv, av, bw, bx, aw, by, ax, bz, ay, bA, bB, az, bC int32
	var aA, bD, aB, bE, bF, aC, aD, aE, aF, aG, aH, aI, n, aJ, bG, o int32
	var N, aK, e, p, aL, aM, q, aN, aO, r, aP, aQ, s, aR, aS, O int32
	var t, bH, bI, bJ, u, aT, aU, v, aV, aW, w, aX, aY, x, aZ, a0 int32
	var a1, k int32
	var a2, bK, bL int64
	_, _, _ = be, bh, bJ
	a3 = m.G0
	b = a3 - 112
	m.G0 = b
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a2
	y = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a4
	bK = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bL
	if l3 == 0 {
		goto n
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto e
	}
	if z == 0 {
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
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 79180
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 30144
	be = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto A
	}
	ac = i + 6181
B:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac
	if l2 < 3 {
		goto C
	}
	ad = 4
D:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ad
	bf = m.G10
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, i+122397, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if v == 0 {
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aV {
		goto f
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aW
	if aW != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if w == 0 {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aX {
		goto g
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aY
	if aY != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if x == 0 {
		goto h
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aZ {
		goto h
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a0
	if a0 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	a1 = m.G1
	Fn388(m, a1+79169, 3911, a1+2351)
	a = m.M
	k = 0
d:
	m.G0 = b + 112
	return k
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if u == 0 {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aT {
		goto c
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aU
	if aU != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 79180
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 30144
	bH = m.G10
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_Format(m, bI, t+122397, b+32)
	a = m.M
	goto e
a:
	bi = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[3])))
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ae + 1
E:
	af = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ai = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[4])))
	L = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[5])))
	bk = *(*int32)(unsafe.Add(a, uint32(L)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, bj, L, bk)
	a = m.M
	if j == 0 {
		goto F
	}
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aj {
		g = j
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aj + 1
	g = j
s:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	c = m.Env.PyObject_VectorcallMethod(m, bp, b+64, int32(-2147483646), int32(0))
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto t
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto u
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ap
	if ap != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if c == 0 {
		goto G
	}
	bq = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[7])))
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(br)+76))
	if ar == 0 {
		goto H
	}
	bs = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, c, aq, ah)
	a = m.M
	as = bs
I:
	at = 0
	if at <= as {
		goto J
	}
	n = 3920
j:
	aJ = m.G1
	Fn388(m, aJ+79169, n, aJ+2351)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	o = at
	N = bG
K:
	if 1073741823 < N {
		e = o
		goto b
	}
	aK = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		e = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = o
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if p == 0 {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aL {
		goto k
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aM
	if aM != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if q == 0 {
		goto l
	}
	aN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aN {
		goto l
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aO
	if aO != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if r == 0 {
		goto m
	}
	aP = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aP {
		goto m
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aQ
	if aQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if s == 0 {
		k = e
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aR {
		k = e
		goto d
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aS
	if aS != 0 {
		k = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	k = e
	goto d
n:
	switch l2 + -3 {
	case 0:
		H = 0
		goto v
	case 1:
		goto L
	default:
		goto z
	}
o:
	E = 0
	a5 = m.G1
	a6 = Fn524(m, l3, l1+l2<<2, b+64, E, b+96, l2, z, a5+79180, E)
	a = m.M
	if a6 < E {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if T != 0 {
		h = T
		goto M
	}
	a7 = m.G30
	U = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < U {
		goto N
	}
	a8 = m.G30
	*(*int32)(unsafe.Add(a, uint32(a8))) = U + 1
N:
	V = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = V
	h = V
M:
	if 2 < uint32(l2) {
		f = h
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if a9 != 0 {
		goto O
	}
	O = l2
	goto i
p:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < S {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = S + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	goto o
q:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto p
r:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto q
y:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < P {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = P + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto r
O:
	F = l2 + 1
	if F == 3 {
		f = h
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b+96+F<<2)))
	if ba == 0 {
		O = F
		goto i
	}
	G = l2 + 2
	if G == 3 {
		f = h
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b+96+G<<2)))
	if bb == 0 {
		O = G
		goto i
	}
	f = h
	goto a
v:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < X {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = X + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Y {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Y + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Z {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Z + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	if H != 0 {
		f = H
		goto a
	}
	bc = m.G30
	aa = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < aa {
		goto W
	}
	bd = m.G30
	*(*int32)(unsafe.Add(a, uint32(bd))) = aa + 1
W:
	ab = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ab
	f = ab
	goto a
L:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < W {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = W + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l
	H = l
	goto v
A:
	ac = i + 7131
	goto B
C:
	ad = 3
	goto D
Y:
	aI = aD + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	o = c
	N = aI
	goto K
G:
	aH = m.G1
	Fn388(m, aH+79169, 3919, aH+2351)
	a = m.M
	e = 0
	goto b
w:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		goto x
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	aG = m.G1
	Fn388(m, aG+79169, 3919, aG+2351)
	a = m.M
	e = 0
	goto b
F:
	ak = m.Env.PyErr_Occurred(m)
	a = m.M
	if ak == 0 {
		goto Z
	}
	bl = m.G11
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_GivenExceptionMatches(m, ak, bm)
	a = m.M
	if bn == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Z:
	al = Fn410(m, L)
	a = m.M
	if al == 0 {
		goto w
	}
	g = al
	goto s
H:
	bt = m.Env.PyObject_SetAttr(m, c, aq, ah)
	a = m.M
	as = bt
	goto I
J:
	bu = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[8])))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bv)+76))
	if av == 0 {
		goto aa
	}
	bw = m.T0[av].(func(*base.Module, int32, int32, int32) int32)(m, c, au, ag)
	a = m.M
	aw = bw
ab:
	if 0 <= aw {
		goto ac
	}
	n = 3921
	goto j
aa:
	bx = m.Env.PyObject_SetAttr(m, c, au, ag)
	a = m.M
	aw = bx
	goto ab
ac:
	by = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[9])))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bz)+76))
	if ay == 0 {
		goto ad
	}
	bA = m.T0[ay].(func(*base.Module, int32, int32, int32) int32)(m, c, ax, af)
	a = m.M
	az = bA
ae:
	if 0 <= az {
		goto af
	}
	n = 3922
	goto j
ad:
	bB = m.Env.PyObject_SetAttr(m, c, ax, af)
	a = m.M
	az = bB
	goto ae
af:
	bC = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[10])))
	bD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(bD)+76))
	if aB == 0 {
		goto ag
	}
	bE = m.T0[aB].(func(*base.Module, int32, int32, int32) int32)(m, c, aA, f)
	a = m.M
	aC = bE
ah:
	if 0 <= aC {
		goto ai
	}
	n = 3923
	goto j
ag:
	bF = m.Env.PyObject_SetAttr(m, c, aA, f)
	a = m.M
	aC = bF
	goto ah
ai:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if aD <= 1073741823 {
		goto Y
	}
	e = c
	goto b
}
func Fn853(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, a6, b, Y, x, Z, H, aa, I, ab, J, ac, K, a7, a8, L int32
	var ad, N, ae, O, af, y, a9, ba, bb, P, bc, bd, ag, ah, Q, R int32
	var be, S, T, o, p, bf, bg, bh, bi, ai, c, aj, bj, bk, ak, bl int32
	var U, bm, r, al, am, bn, bo, bp, an, e, bq, br, q, f, ao, ap int32
	var aq, ar, bs, bt, as, bu, V, bv, at, g, s, t, au, av, aw, d int32
	var ax, ay, az, aA, aB, aC, aD, aE, aF, bw, h, aG, bx, by, aH, aI int32
	var aJ, aK, aL, W, aM, aN, i, j, k, aO, aP, l, n, aQ, u, z int32
	var aR, aS, A, aT, aU, B, aV, aW, C, aX, aY, v, D, bz, bA, bB int32
	var E, aZ, a0, F, a1, a2, G, a3, a4, a5, w int32
	var bC, bD int64
	_, _ = bb, bB
	X = 0
	a6 = m.G0
	b = a6 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	Y = m.G1
	bC = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bD
	if l3 == X {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
		goto m
	}
	Z = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 64361
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 30144
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, y+122397, b)
	a = m.M
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if F == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G == 0 {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a3 {
		goto i
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a4
	if a4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	a5 = m.G1
	Fn388(m, a5+64315, 4948, a5+2351)
	a = m.M
	w = 0
f:
	m.G0 = b + 96
	return w
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if E == 0 {
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aZ {
		goto e
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a0
	if a0 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 64361
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 30144
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, D+122397, b+32)
	a = m.M
	goto d
C:
	v = p + 2
	goto b
D:
	v = p + 3
	goto b
E:
	v = l2 + R
	goto b
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
F:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ak = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[4])))
	U = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[13])))
	bm = *(*int32)(unsafe.Add(a, uint32(U)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bl, U, bm)
	a = m.M
	if r == 0 {
		goto G
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		e = r
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = al + 1
	e = r
p:
	bq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	br = m.G43
	if bq != br {
		goto H
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ao + 1
I:
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ap + 1
J:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	bs = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bt = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[14])))
	if as == 0 {
		goto K
	}
	g = as
	s = q
	t = f
	au = b + 64
	av = 2
L:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aw + 1
M:
	d = m.Env.PyObject_Vectorcall(m, s, au, av, g)
	a = m.M
	if t == 0 {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		goto j
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto r
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aB {
		goto s
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aC
	if aC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	if d != 0 {
		goto N
	}
	l = 4962
	n = c
a:
	aQ = m.G1
	Fn388(m, aQ+64315, l, aQ+2351)
	a = m.M
	u = 0
	z = n
O:
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aR {
		goto t
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aS
	if aS != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
t:
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if A == 0 {
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aT {
		goto k
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aU
	if aU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	B = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if B == 0 {
		goto l
	}
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aV {
		goto l
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aW
	if aW != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	C = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if C == 0 {
		w = u
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aX {
		w = u
		goto f
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aY
	if aY != 0 {
		w = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	w = u
	goto f
u:
	ag = 3
	ah = l2 & ag
	if ah == ag {
		T = l2
		goto P
	}
	Q = b + 80 + l2<<2
	R = 0
Q:
	be = *(*int32)(unsafe.Add(a, uint32(Q)))
	if be == 0 {
		goto E
	}
	S = R + 1
	if ah^S != 3 {
		Q = Q + 4
		R = S
		goto Q
	}
	T = l2 + S
P:
	if uint32(l2) < 3 {
		goto g
	}
	o = b + 80 + T<<2
	p = T
R:
	bf = *(*int32)(unsafe.Add(a, uint32(o)))
	if bf == 0 {
		v = p
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bg != 0 {
		goto S
	}
	v = p + 1
	goto b
z:
	P = 0
	bc = m.G1
	bd = Fn524(m, l3, Z, b+64, P, b+80, l2, x, bc+64361, P)
	a = m.M
	if bd < P {
		goto d
	}
	goto u
m:
	if l2 != 3 {
		goto B
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ad {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ad + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ae {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ae + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < af {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = af + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	goto g
n:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ac {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ac + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	K = 0
	a7 = m.G1
	a8 = Fn524(m, l3, Z, b+64, K, b+80, l2, x, a7+64361, K)
	a = m.M
	if a8 < K {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto u
o:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	goto n
A:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	goto o
S:
	bh = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bh == 0 {
		goto C
	}
	bi = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bi == 0 {
		goto D
	}
	ai = p + 4
	if ai != 3 {
		o = o + 16
		p = ai
		goto R
	}
	goto g
G:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto v
	}
	bn = m.G11
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_GivenExceptionMatches(m, am, bo)
	a = m.M
	if bp != 0 {
		goto Z
	}
	l = 4962
	n = c
	goto a
v:
	an = Fn410(m, U)
	a = m.M
	if an != 0 {
		e = an
		goto p
	}
	l = 4962
	n = c
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
c:
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aO {
		l = j
		n = k
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	if aP != 0 {
		l = j
		n = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	l = j
	n = k
	goto a
aa:
	i = e
	j = 4962
	k = c
	goto c
ab:
	i = d
	j = 4963
	k = d
	goto c
K:
	W = 4962
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if aM <= 1073741823 {
		goto ac
	}
	i = q
	j = W
	k = c
	goto c
H:
	bu = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	bv = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[14])))
	if at == V {
		goto aa
	}
	g = at
	s = e
	t = V
	au = b + 68
	av = -2147483647
	goto L
N:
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
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aF + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bw = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[15])))
	if h == 0 {
		goto ab
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aG + 1
ae:
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[16])))
	aH = m.Env.PyObject_VectorcallMethod(m, by, b+64, int32(-2147483646), h)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		goto x
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		goto y
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	if aH != 0 {
		u = aH
		z = d
		goto O
	}
	l = 4963
	n = d
	goto a
ac:
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		i = q
		j = W
		k = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = q
	j = W
	k = c
	goto c
}
func Fn854(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, a6, b, Y, x, Z, H, aa, I, ab, J, ac, K, a7, a8, L int32
	var ad, N, ae, O, af, y, a9, ba, bb, P, bc, bd, ag, ah, Q, R int32
	var be, S, T, o, p, bf, bg, bh, bi, ai, c, aj, bj, bk, ak, bl int32
	var U, bm, r, al, am, bn, bo, bp, an, e, bq, br, q, f, ao, ap int32
	var aq, ar, bs, bt, as, bu, V, bv, at, g, s, t, au, av, aw, d int32
	var ax, ay, az, aA, aB, aC, aD, aE, aF, bw, h, aG, bx, by, aH, aI int32
	var aJ, aK, aL, W, aM, aN, i, j, k, aO, aP, l, n, aQ, u, z int32
	var aR, aS, A, aT, aU, B, aV, aW, C, aX, aY, v, D, bz, bA, bB int32
	var E, aZ, a0, F, a1, a2, G, a3, a4, a5, w int32
	var bC, bD int64
	_, _ = bb, bB
	X = 0
	a6 = m.G0
	b = a6 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	Y = m.G1
	bC = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bD
	if l3 == X {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
		goto m
	}
	Z = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 50702
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 30144
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, y+122397, b)
	a = m.M
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if F == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G == 0 {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a3 {
		goto i
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a4
	if a4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	a5 = m.G1
	Fn388(m, a5+50660, 4965, a5+2351)
	a = m.M
	w = 0
f:
	m.G0 = b + 96
	return w
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if E == 0 {
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aZ {
		goto e
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a0
	if a0 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 50702
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 30144
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, D+122397, b+32)
	a = m.M
	goto d
C:
	v = p + 2
	goto b
D:
	v = p + 3
	goto b
E:
	v = l2 + R
	goto b
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
F:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ak = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[4])))
	U = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[13])))
	bm = *(*int32)(unsafe.Add(a, uint32(U)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bl, U, bm)
	a = m.M
	if r == 0 {
		goto G
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		e = r
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = al + 1
	e = r
p:
	bq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	br = m.G43
	if bq != br {
		goto H
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ao + 1
I:
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ap + 1
J:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	bs = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bt = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[14])))
	if as == 0 {
		goto K
	}
	g = as
	s = q
	t = f
	au = b + 64
	av = 2
L:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aw + 1
M:
	d = m.Env.PyObject_Vectorcall(m, s, au, av, g)
	a = m.M
	if t == 0 {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		goto j
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto r
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aB {
		goto s
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aC
	if aC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	if d != 0 {
		goto N
	}
	l = 4989
	n = c
a:
	aQ = m.G1
	Fn388(m, aQ+50660, l, aQ+2351)
	a = m.M
	u = 0
	z = n
O:
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aR {
		goto t
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aS
	if aS != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
t:
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if A == 0 {
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aT {
		goto k
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aU
	if aU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	B = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if B == 0 {
		goto l
	}
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aV {
		goto l
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aW
	if aW != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	C = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if C == 0 {
		w = u
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aX {
		w = u
		goto f
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aY
	if aY != 0 {
		w = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	w = u
	goto f
u:
	ag = 3
	ah = l2 & ag
	if ah == ag {
		T = l2
		goto P
	}
	Q = b + 80 + l2<<2
	R = 0
Q:
	be = *(*int32)(unsafe.Add(a, uint32(Q)))
	if be == 0 {
		goto E
	}
	S = R + 1
	if ah^S != 3 {
		Q = Q + 4
		R = S
		goto Q
	}
	T = l2 + S
P:
	if uint32(l2) < 3 {
		goto g
	}
	o = b + 80 + T<<2
	p = T
R:
	bf = *(*int32)(unsafe.Add(a, uint32(o)))
	if bf == 0 {
		v = p
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bg != 0 {
		goto S
	}
	v = p + 1
	goto b
z:
	P = 0
	bc = m.G1
	bd = Fn524(m, l3, Z, b+64, P, b+80, l2, x, bc+50702, P)
	a = m.M
	if bd < P {
		goto d
	}
	goto u
m:
	if l2 != 3 {
		goto B
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ad {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ad + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ae {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ae + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < af {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = af + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	goto g
n:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ac {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ac + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	K = 0
	a7 = m.G1
	a8 = Fn524(m, l3, Z, b+64, K, b+80, l2, x, a7+50702, K)
	a = m.M
	if a8 < K {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto u
o:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	goto n
A:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	goto o
S:
	bh = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bh == 0 {
		goto C
	}
	bi = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bi == 0 {
		goto D
	}
	ai = p + 4
	if ai != 3 {
		o = o + 16
		p = ai
		goto R
	}
	goto g
G:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto v
	}
	bn = m.G11
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_GivenExceptionMatches(m, am, bo)
	a = m.M
	if bp != 0 {
		goto Z
	}
	l = 4989
	n = c
	goto a
v:
	an = Fn410(m, U)
	a = m.M
	if an != 0 {
		e = an
		goto p
	}
	l = 4989
	n = c
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
c:
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aO {
		l = j
		n = k
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	if aP != 0 {
		l = j
		n = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	l = j
	n = k
	goto a
aa:
	i = e
	j = 4989
	k = c
	goto c
ab:
	i = d
	j = 4990
	k = d
	goto c
K:
	W = 4989
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if aM <= 1073741823 {
		goto ac
	}
	i = q
	j = W
	k = c
	goto c
H:
	bu = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	bv = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[14])))
	if at == V {
		goto aa
	}
	g = at
	s = e
	t = V
	au = b + 68
	av = -2147483647
	goto L
N:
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
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aF + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bw = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[15])))
	if h == 0 {
		goto ab
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aG + 1
ae:
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[17])))
	aH = m.Env.PyObject_VectorcallMethod(m, by, b+64, int32(-2147483646), h)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		goto x
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		goto y
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	if aH != 0 {
		u = aH
		z = d
		goto O
	}
	l = 4990
	n = d
	goto a
ac:
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		i = q
		j = W
		k = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = q
	j = W
	k = c
	goto c
}
func Fn855(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, a6, b, Y, x, Z, H, aa, I, ab, J, ac, K, a7, a8, L int32
	var ad, N, ae, O, af, y, a9, ba, bb, P, bc, bd, ag, ah, Q, R int32
	var be, S, T, o, p, bf, bg, bh, bi, ai, c, aj, bj, bk, ak, bl int32
	var U, bm, r, al, am, bn, bo, bp, an, e, bq, br, q, f, ao, ap int32
	var aq, ar, bs, bt, as, bu, V, bv, at, g, s, t, au, av, aw, d int32
	var ax, ay, az, aA, aB, aC, aD, aE, aF, bw, h, aG, bx, by, aH, aI int32
	var aJ, aK, aL, W, aM, aN, i, j, k, aO, aP, l, n, aQ, u, z int32
	var aR, aS, A, aT, aU, B, aV, aW, C, aX, aY, v, D, bz, bA, bB int32
	var E, aZ, a0, F, a1, a2, G, a3, a4, a5, w int32
	var bC, bD int64
	_, _ = bb, bB
	X = 0
	a6 = m.G0
	b = a6 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	Y = m.G1
	bC = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bD
	if l3 == X {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
		goto m
	}
	Z = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 64415
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 30144
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, y+122397, b)
	a = m.M
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if F == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G == 0 {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a3 {
		goto i
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a4
	if a4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	a5 = m.G1
	Fn388(m, a5+64369, 4992, a5+2351)
	a = m.M
	w = 0
f:
	m.G0 = b + 96
	return w
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if E == 0 {
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aZ {
		goto e
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a0
	if a0 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 64415
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 30144
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, D+122397, b+32)
	a = m.M
	goto d
C:
	v = p + 2
	goto b
D:
	v = p + 3
	goto b
E:
	v = l2 + R
	goto b
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
F:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ak = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[4])))
	U = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[13])))
	bm = *(*int32)(unsafe.Add(a, uint32(U)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bl, U, bm)
	a = m.M
	if r == 0 {
		goto G
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		e = r
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = al + 1
	e = r
p:
	bq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	br = m.G43
	if bq != br {
		goto H
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ao + 1
I:
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ap + 1
J:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	bs = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bt = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[14])))
	if as == 0 {
		goto K
	}
	g = as
	s = q
	t = f
	au = b + 64
	av = 2
L:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aw + 1
M:
	d = m.Env.PyObject_Vectorcall(m, s, au, av, g)
	a = m.M
	if t == 0 {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		goto j
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto r
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aB {
		goto s
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aC
	if aC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	if d != 0 {
		goto N
	}
	l = 5006
	n = c
a:
	aQ = m.G1
	Fn388(m, aQ+64369, l, aQ+2351)
	a = m.M
	u = 0
	z = n
O:
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aR {
		goto t
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aS
	if aS != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
t:
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if A == 0 {
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aT {
		goto k
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aU
	if aU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	B = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if B == 0 {
		goto l
	}
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aV {
		goto l
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aW
	if aW != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	C = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if C == 0 {
		w = u
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aX {
		w = u
		goto f
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aY
	if aY != 0 {
		w = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	w = u
	goto f
u:
	ag = 3
	ah = l2 & ag
	if ah == ag {
		T = l2
		goto P
	}
	Q = b + 80 + l2<<2
	R = 0
Q:
	be = *(*int32)(unsafe.Add(a, uint32(Q)))
	if be == 0 {
		goto E
	}
	S = R + 1
	if ah^S != 3 {
		Q = Q + 4
		R = S
		goto Q
	}
	T = l2 + S
P:
	if uint32(l2) < 3 {
		goto g
	}
	o = b + 80 + T<<2
	p = T
R:
	bf = *(*int32)(unsafe.Add(a, uint32(o)))
	if bf == 0 {
		v = p
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bg != 0 {
		goto S
	}
	v = p + 1
	goto b
z:
	P = 0
	bc = m.G1
	bd = Fn524(m, l3, Z, b+64, P, b+80, l2, x, bc+64415, P)
	a = m.M
	if bd < P {
		goto d
	}
	goto u
m:
	if l2 != 3 {
		goto B
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ad {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ad + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ae {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ae + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < af {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = af + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	goto g
n:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ac {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ac + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	K = 0
	a7 = m.G1
	a8 = Fn524(m, l3, Z, b+64, K, b+80, l2, x, a7+64415, K)
	a = m.M
	if a8 < K {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto u
o:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	goto n
A:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	goto o
S:
	bh = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bh == 0 {
		goto C
	}
	bi = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bi == 0 {
		goto D
	}
	ai = p + 4
	if ai != 3 {
		o = o + 16
		p = ai
		goto R
	}
	goto g
G:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto v
	}
	bn = m.G11
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_GivenExceptionMatches(m, am, bo)
	a = m.M
	if bp != 0 {
		goto Z
	}
	l = 5006
	n = c
	goto a
v:
	an = Fn410(m, U)
	a = m.M
	if an != 0 {
		e = an
		goto p
	}
	l = 5006
	n = c
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
c:
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aO {
		l = j
		n = k
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	if aP != 0 {
		l = j
		n = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	l = j
	n = k
	goto a
aa:
	i = e
	j = 5006
	k = c
	goto c
ab:
	i = d
	j = 5007
	k = d
	goto c
K:
	W = 5006
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if aM <= 1073741823 {
		goto ac
	}
	i = q
	j = W
	k = c
	goto c
H:
	bu = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	bv = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[14])))
	if at == V {
		goto aa
	}
	g = at
	s = e
	t = V
	au = b + 68
	av = -2147483647
	goto L
N:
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
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aF + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bw = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[15])))
	if h == 0 {
		goto ab
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aG + 1
ae:
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[18])))
	aH = m.Env.PyObject_VectorcallMethod(m, by, b+64, int32(-2147483646), h)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		goto x
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		goto y
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	if aH != 0 {
		u = aH
		z = d
		goto O
	}
	l = 5007
	n = d
	goto a
ac:
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		i = q
		j = W
		k = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = q
	j = W
	k = c
	goto c
}
func Fn860(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, a6, b, Y, x, Z, H, aa, I, ab, J, ac, K, a7, a8, L int32
	var ad, N, ae, O, af, y, a9, ba, bb, P, bc, bd, ag, ah, Q, R int32
	var be, S, T, o, p, bf, bg, bh, bi, ai, c, aj, bj, bk, ak, bl int32
	var U, bm, r, al, am, bn, bo, bp, an, e, bq, br, q, f, ao, ap int32
	var aq, ar, bs, bt, as, bu, V, bv, at, g, s, t, au, av, aw, d int32
	var ax, ay, az, aA, aB, aC, aD, aE, aF, bw, h, aG, bx, by, aH, aI int32
	var aJ, aK, aL, W, aM, aN, i, j, k, aO, aP, l, n, aQ, u, z int32
	var aR, aS, A, aT, aU, B, aV, aW, C, aX, aY, v, D, bz, bA, bB int32
	var E, aZ, a0, F, a1, a2, G, a3, a4, a5, w int32
	var bC, bD int64
	_, _ = bb, bB
	X = 0
	a6 = m.G0
	b = a6 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	Y = m.G1
	bC = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bD
	if l3 == X {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
		goto m
	}
	Z = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 83941
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 30144
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, y+122397, b)
	a = m.M
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if F == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G == 0 {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a3 {
		goto i
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a4
	if a4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	a5 = m.G1
	Fn388(m, a5+83891, 5098, a5+2351)
	a = m.M
	w = 0
f:
	m.G0 = b + 96
	return w
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if E == 0 {
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aZ {
		goto e
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a0
	if a0 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 83941
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 30144
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, D+122397, b+32)
	a = m.M
	goto d
C:
	v = p + 2
	goto b
D:
	v = p + 3
	goto b
E:
	v = l2 + R
	goto b
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
F:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ak = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[4])))
	U = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[13])))
	bm = *(*int32)(unsafe.Add(a, uint32(U)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bl, U, bm)
	a = m.M
	if r == 0 {
		goto G
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		e = r
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = al + 1
	e = r
p:
	bq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	br = m.G43
	if bq != br {
		goto H
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ao + 1
I:
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ap + 1
J:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	bs = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bt = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[14])))
	if as == 0 {
		goto K
	}
	g = as
	s = q
	t = f
	au = b + 64
	av = 2
L:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aw + 1
M:
	d = m.Env.PyObject_Vectorcall(m, s, au, av, g)
	a = m.M
	if t == 0 {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		goto j
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto r
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aB {
		goto s
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aC
	if aC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	if d != 0 {
		goto N
	}
	l = 5130
	n = c
a:
	aQ = m.G1
	Fn388(m, aQ+83891, l, aQ+2351)
	a = m.M
	u = 0
	z = n
O:
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aR {
		goto t
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aS
	if aS != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
t:
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if A == 0 {
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aT {
		goto k
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aU
	if aU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	B = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if B == 0 {
		goto l
	}
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aV {
		goto l
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aW
	if aW != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	C = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if C == 0 {
		w = u
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aX {
		w = u
		goto f
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aY
	if aY != 0 {
		w = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	w = u
	goto f
u:
	ag = 3
	ah = l2 & ag
	if ah == ag {
		T = l2
		goto P
	}
	Q = b + 80 + l2<<2
	R = 0
Q:
	be = *(*int32)(unsafe.Add(a, uint32(Q)))
	if be == 0 {
		goto E
	}
	S = R + 1
	if ah^S != 3 {
		Q = Q + 4
		R = S
		goto Q
	}
	T = l2 + S
P:
	if uint32(l2) < 3 {
		goto g
	}
	o = b + 80 + T<<2
	p = T
R:
	bf = *(*int32)(unsafe.Add(a, uint32(o)))
	if bf == 0 {
		v = p
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bg != 0 {
		goto S
	}
	v = p + 1
	goto b
z:
	P = 0
	bc = m.G1
	bd = Fn524(m, l3, Z, b+64, P, b+80, l2, x, bc+83941, P)
	a = m.M
	if bd < P {
		goto d
	}
	goto u
m:
	if l2 != 3 {
		goto B
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ad {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ad + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ae {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ae + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < af {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = af + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	goto g
n:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ac {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ac + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	K = 0
	a7 = m.G1
	a8 = Fn524(m, l3, Z, b+64, K, b+80, l2, x, a7+83941, K)
	a = m.M
	if a8 < K {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto u
o:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	goto n
A:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	goto o
S:
	bh = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bh == 0 {
		goto C
	}
	bi = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bi == 0 {
		goto D
	}
	ai = p + 4
	if ai != 3 {
		o = o + 16
		p = ai
		goto R
	}
	goto g
G:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto v
	}
	bn = m.G11
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_GivenExceptionMatches(m, am, bo)
	a = m.M
	if bp != 0 {
		goto Z
	}
	l = 5130
	n = c
	goto a
v:
	an = Fn410(m, U)
	a = m.M
	if an != 0 {
		e = an
		goto p
	}
	l = 5130
	n = c
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
c:
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aO {
		l = j
		n = k
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	if aP != 0 {
		l = j
		n = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	l = j
	n = k
	goto a
aa:
	i = e
	j = 5130
	k = c
	goto c
ab:
	i = d
	j = 5131
	k = d
	goto c
K:
	W = 5130
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if aM <= 1073741823 {
		goto ac
	}
	i = q
	j = W
	k = c
	goto c
H:
	bu = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	bv = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[14])))
	if at == V {
		goto aa
	}
	g = at
	s = e
	t = V
	au = b + 68
	av = -2147483647
	goto L
N:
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
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aF + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bw = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[15])))
	if h == 0 {
		goto ab
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aG + 1
ae:
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[19])))
	aH = m.Env.PyObject_VectorcallMethod(m, by, b+64, int32(-2147483646), h)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		goto x
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		goto y
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	if aH != 0 {
		u = aH
		z = d
		goto O
	}
	l = 5131
	n = d
	goto a
ac:
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		i = q
		j = W
		k = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = q
	j = W
	k = c
	goto c
}
func Fn865(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, a6, b, Y, x, Z, H, aa, I, ab, J, ac, K, a7, a8, L int32
	var ad, N, ae, O, af, y, a9, ba, bb, P, bc, bd, ag, ah, Q, R int32
	var be, S, T, o, p, bf, bg, bh, bi, ai, c, aj, bj, bk, ak, bl int32
	var U, bm, r, al, am, bn, bo, bp, an, e, bq, br, q, f, ao, ap int32
	var aq, ar, bs, bt, as, bu, V, bv, at, g, s, t, au, av, aw, d int32
	var ax, ay, az, aA, aB, aC, aD, aE, aF, bw, h, aG, bx, by, aH, aI int32
	var aJ, aK, aL, W, aM, aN, i, j, k, aO, aP, l, n, aQ, u, z int32
	var aR, aS, A, aT, aU, B, aV, aW, C, aX, aY, v, D, bz, bA, bB int32
	var E, aZ, a0, F, a1, a2, G, a3, a4, a5, w int32
	var bC, bD int64
	_, _ = bb, bB
	X = 0
	a6 = m.G0
	b = a6 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	Y = m.G1
	bC = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bD
	if l3 == X {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
		goto m
	}
	Z = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 66289
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 30144
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, y+122397, b)
	a = m.M
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if F == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G == 0 {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a3 {
		goto i
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a4
	if a4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	a5 = m.G1
	Fn388(m, a5+66242, 5304, a5+2351)
	a = m.M
	w = 0
f:
	m.G0 = b + 96
	return w
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if E == 0 {
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aZ {
		goto e
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a0
	if a0 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 66289
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 30144
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, D+122397, b+32)
	a = m.M
	goto d
C:
	v = p + 2
	goto b
D:
	v = p + 3
	goto b
E:
	v = l2 + R
	goto b
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
F:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ak = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[4])))
	U = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[13])))
	bm = *(*int32)(unsafe.Add(a, uint32(U)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bl, U, bm)
	a = m.M
	if r == 0 {
		goto G
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		e = r
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = al + 1
	e = r
p:
	bq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	br = m.G43
	if bq != br {
		goto H
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ao + 1
I:
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ap + 1
J:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	bs = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bt = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[14])))
	if as == 0 {
		goto K
	}
	g = as
	s = q
	t = f
	au = b + 64
	av = 2
L:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aw + 1
M:
	d = m.Env.PyObject_Vectorcall(m, s, au, av, g)
	a = m.M
	if t == 0 {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		goto j
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto r
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aB {
		goto s
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aC
	if aC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	if d != 0 {
		goto N
	}
	l = 5359
	n = c
a:
	aQ = m.G1
	Fn388(m, aQ+66242, l, aQ+2351)
	a = m.M
	u = 0
	z = n
O:
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aR {
		goto t
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aS
	if aS != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
t:
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if A == 0 {
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aT {
		goto k
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aU
	if aU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	B = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if B == 0 {
		goto l
	}
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aV {
		goto l
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aW
	if aW != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	C = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if C == 0 {
		w = u
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aX {
		w = u
		goto f
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aY
	if aY != 0 {
		w = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	w = u
	goto f
u:
	ag = 3
	ah = l2 & ag
	if ah == ag {
		T = l2
		goto P
	}
	Q = b + 80 + l2<<2
	R = 0
Q:
	be = *(*int32)(unsafe.Add(a, uint32(Q)))
	if be == 0 {
		goto E
	}
	S = R + 1
	if ah^S != 3 {
		Q = Q + 4
		R = S
		goto Q
	}
	T = l2 + S
P:
	if uint32(l2) < 3 {
		goto g
	}
	o = b + 80 + T<<2
	p = T
R:
	bf = *(*int32)(unsafe.Add(a, uint32(o)))
	if bf == 0 {
		v = p
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bg != 0 {
		goto S
	}
	v = p + 1
	goto b
z:
	P = 0
	bc = m.G1
	bd = Fn524(m, l3, Z, b+64, P, b+80, l2, x, bc+66289, P)
	a = m.M
	if bd < P {
		goto d
	}
	goto u
m:
	if l2 != 3 {
		goto B
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ad {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ad + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ae {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ae + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < af {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = af + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	goto g
n:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ac {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ac + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	K = 0
	a7 = m.G1
	a8 = Fn524(m, l3, Z, b+64, K, b+80, l2, x, a7+66289, K)
	a = m.M
	if a8 < K {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto u
o:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	goto n
A:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	goto o
S:
	bh = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bh == 0 {
		goto C
	}
	bi = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bi == 0 {
		goto D
	}
	ai = p + 4
	if ai != 3 {
		o = o + 16
		p = ai
		goto R
	}
	goto g
G:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto v
	}
	bn = m.G11
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_GivenExceptionMatches(m, am, bo)
	a = m.M
	if bp != 0 {
		goto Z
	}
	l = 5359
	n = c
	goto a
v:
	an = Fn410(m, U)
	a = m.M
	if an != 0 {
		e = an
		goto p
	}
	l = 5359
	n = c
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
c:
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aO {
		l = j
		n = k
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	if aP != 0 {
		l = j
		n = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	l = j
	n = k
	goto a
aa:
	i = e
	j = 5359
	k = c
	goto c
ab:
	i = d
	j = 5360
	k = d
	goto c
K:
	W = 5359
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if aM <= 1073741823 {
		goto ac
	}
	i = q
	j = W
	k = c
	goto c
H:
	bu = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	bv = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[14])))
	if at == V {
		goto aa
	}
	g = at
	s = e
	t = V
	au = b + 68
	av = -2147483647
	goto L
N:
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
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aF + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bw = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[15])))
	if h == 0 {
		goto ab
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aG + 1
ae:
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[20])))
	aH = m.Env.PyObject_VectorcallMethod(m, by, b+64, int32(-2147483646), h)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		goto x
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		goto y
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	if aH != 0 {
		u = aH
		z = d
		goto O
	}
	l = 5360
	n = d
	goto a
ac:
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		i = q
		j = W
		k = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = q
	j = W
	k = c
	goto c
}
func Fn868(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, a6, b, Y, x, Z, H, aa, I, ab, J, ac, K, a7, a8, L int32
	var ad, N, ae, O, af, y, a9, ba, bb, P, bc, bd, ag, ah, Q, R int32
	var be, S, T, o, p, bf, bg, bh, bi, ai, c, aj, bj, bk, ak, bl int32
	var U, bm, r, al, am, bn, bo, bp, an, e, bq, br, q, f, ao, ap int32
	var aq, ar, bs, bt, as, bu, V, bv, at, g, s, t, au, av, aw, d int32
	var ax, ay, az, aA, aB, aC, aD, aE, aF, bw, h, aG, bx, by, aH, aI int32
	var aJ, aK, aL, W, aM, aN, i, j, k, aO, aP, l, n, aQ, u, z int32
	var aR, aS, A, aT, aU, B, aV, aW, C, aX, aY, v, D, bz, bA, bB int32
	var E, aZ, a0, F, a1, a2, G, a3, a4, a5, w int32
	var bC, bD int64
	_, _ = bb, bB
	X = 0
	a6 = m.G0
	b = a6 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	Y = m.G1
	bC = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bD
	if l3 == X {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
		goto m
	}
	Z = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 41586
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 30144
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, y+122397, b)
	a = m.M
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if F == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G == 0 {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a3 {
		goto i
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a4
	if a4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	a5 = m.G1
	Fn388(m, a5+41533, 5408, a5+2351)
	a = m.M
	w = 0
f:
	m.G0 = b + 96
	return w
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if E == 0 {
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aZ {
		goto e
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a0
	if a0 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 41586
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 30144
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, D+122397, b+32)
	a = m.M
	goto d
C:
	v = p + 2
	goto b
D:
	v = p + 3
	goto b
E:
	v = l2 + R
	goto b
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
F:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ak = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[4])))
	U = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[13])))
	bm = *(*int32)(unsafe.Add(a, uint32(U)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bl, U, bm)
	a = m.M
	if r == 0 {
		goto G
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		e = r
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = al + 1
	e = r
p:
	bq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	br = m.G43
	if bq != br {
		goto H
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ao + 1
I:
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ap + 1
J:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	bs = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bt = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[14])))
	if as == 0 {
		goto K
	}
	g = as
	s = q
	t = f
	au = b + 64
	av = 2
L:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aw + 1
M:
	d = m.Env.PyObject_Vectorcall(m, s, au, av, g)
	a = m.M
	if t == 0 {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		goto j
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto r
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aB {
		goto s
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aC
	if aC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	if d != 0 {
		goto N
	}
	l = 5439
	n = c
a:
	aQ = m.G1
	Fn388(m, aQ+41533, l, aQ+2351)
	a = m.M
	u = 0
	z = n
O:
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aR {
		goto t
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aS
	if aS != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
t:
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if A == 0 {
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aT {
		goto k
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aU
	if aU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	B = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if B == 0 {
		goto l
	}
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aV {
		goto l
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aW
	if aW != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	C = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if C == 0 {
		w = u
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aX {
		w = u
		goto f
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aY
	if aY != 0 {
		w = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	w = u
	goto f
u:
	ag = 3
	ah = l2 & ag
	if ah == ag {
		T = l2
		goto P
	}
	Q = b + 80 + l2<<2
	R = 0
Q:
	be = *(*int32)(unsafe.Add(a, uint32(Q)))
	if be == 0 {
		goto E
	}
	S = R + 1
	if ah^S != 3 {
		Q = Q + 4
		R = S
		goto Q
	}
	T = l2 + S
P:
	if uint32(l2) < 3 {
		goto g
	}
	o = b + 80 + T<<2
	p = T
R:
	bf = *(*int32)(unsafe.Add(a, uint32(o)))
	if bf == 0 {
		v = p
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bg != 0 {
		goto S
	}
	v = p + 1
	goto b
z:
	P = 0
	bc = m.G1
	bd = Fn524(m, l3, Z, b+64, P, b+80, l2, x, bc+41586, P)
	a = m.M
	if bd < P {
		goto d
	}
	goto u
m:
	if l2 != 3 {
		goto B
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ad {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ad + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ae {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ae + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < af {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = af + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	goto g
n:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ac {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ac + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	K = 0
	a7 = m.G1
	a8 = Fn524(m, l3, Z, b+64, K, b+80, l2, x, a7+41586, K)
	a = m.M
	if a8 < K {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto u
o:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	goto n
A:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	goto o
S:
	bh = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bh == 0 {
		goto C
	}
	bi = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bi == 0 {
		goto D
	}
	ai = p + 4
	if ai != 3 {
		o = o + 16
		p = ai
		goto R
	}
	goto g
G:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto v
	}
	bn = m.G11
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_GivenExceptionMatches(m, am, bo)
	a = m.M
	if bp != 0 {
		goto Z
	}
	l = 5439
	n = c
	goto a
v:
	an = Fn410(m, U)
	a = m.M
	if an != 0 {
		e = an
		goto p
	}
	l = 5439
	n = c
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
c:
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aO {
		l = j
		n = k
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	if aP != 0 {
		l = j
		n = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	l = j
	n = k
	goto a
aa:
	i = e
	j = 5439
	k = c
	goto c
ab:
	i = d
	j = 5440
	k = d
	goto c
K:
	W = 5439
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if aM <= 1073741823 {
		goto ac
	}
	i = q
	j = W
	k = c
	goto c
H:
	bu = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	bv = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[14])))
	if at == V {
		goto aa
	}
	g = at
	s = e
	t = V
	au = b + 68
	av = -2147483647
	goto L
N:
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
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aF + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bw = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[15])))
	if h == 0 {
		goto ab
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aG + 1
ae:
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[21])))
	aH = m.Env.PyObject_VectorcallMethod(m, by, b+64, int32(-2147483646), h)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		goto x
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		goto y
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	if aH != 0 {
		u = aH
		z = d
		goto O
	}
	l = 5440
	n = d
	goto a
ac:
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		i = q
		j = W
		k = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = q
	j = W
	k = c
	goto c
}
func Fn869(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, a6, b, Y, x, Z, H, aa, I, ab, J, ac, K, a7, a8, L int32
	var ad, N, ae, O, af, y, a9, ba, bb, P, bc, bd, ag, ah, Q, R int32
	var be, S, T, o, p, bf, bg, bh, bi, ai, c, aj, bj, bk, ak, bl int32
	var U, bm, r, al, am, bn, bo, bp, an, e, bq, br, q, f, ao, ap int32
	var aq, ar, bs, bt, as, bu, V, bv, at, g, s, t, au, av, aw, d int32
	var ax, ay, az, aA, aB, aC, aD, aE, aF, bw, h, aG, bx, by, aH, aI int32
	var aJ, aK, aL, W, aM, aN, i, j, k, aO, aP, l, n, aQ, u, z int32
	var aR, aS, A, aT, aU, B, aV, aW, C, aX, aY, v, D, bz, bA, bB int32
	var E, aZ, a0, F, a1, a2, G, a3, a4, a5, w int32
	var bC, bD int64
	_, _ = bb, bB
	X = 0
	a6 = m.G0
	b = a6 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	Y = m.G1
	bC = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bD
	if l3 == X {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
		goto m
	}
	Z = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 70595
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 30144
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, y+122397, b)
	a = m.M
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if F == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G == 0 {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a3 {
		goto i
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a4
	if a4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	a5 = m.G1
	Fn388(m, a5+70550, 5442, a5+2351)
	a = m.M
	w = 0
f:
	m.G0 = b + 96
	return w
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if E == 0 {
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aZ {
		goto e
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a0
	if a0 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 70595
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 30144
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, D+122397, b+32)
	a = m.M
	goto d
C:
	v = p + 2
	goto b
D:
	v = p + 3
	goto b
E:
	v = l2 + R
	goto b
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
F:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ak = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[4])))
	U = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[13])))
	bm = *(*int32)(unsafe.Add(a, uint32(U)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bl, U, bm)
	a = m.M
	if r == 0 {
		goto G
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		e = r
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = al + 1
	e = r
p:
	bq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	br = m.G43
	if bq != br {
		goto H
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ao + 1
I:
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ap + 1
J:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	bs = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bt = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[14])))
	if as == 0 {
		goto K
	}
	g = as
	s = q
	t = f
	au = b + 64
	av = 2
L:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aw + 1
M:
	d = m.Env.PyObject_Vectorcall(m, s, au, av, g)
	a = m.M
	if t == 0 {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		goto j
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto r
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aB {
		goto s
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aC
	if aC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	if d != 0 {
		goto N
	}
	l = 5468
	n = c
a:
	aQ = m.G1
	Fn388(m, aQ+70550, l, aQ+2351)
	a = m.M
	u = 0
	z = n
O:
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aR {
		goto t
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aS
	if aS != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
t:
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if A == 0 {
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aT {
		goto k
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aU
	if aU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	B = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if B == 0 {
		goto l
	}
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aV {
		goto l
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aW
	if aW != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	C = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if C == 0 {
		w = u
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aX {
		w = u
		goto f
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aY
	if aY != 0 {
		w = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	w = u
	goto f
u:
	ag = 3
	ah = l2 & ag
	if ah == ag {
		T = l2
		goto P
	}
	Q = b + 80 + l2<<2
	R = 0
Q:
	be = *(*int32)(unsafe.Add(a, uint32(Q)))
	if be == 0 {
		goto E
	}
	S = R + 1
	if ah^S != 3 {
		Q = Q + 4
		R = S
		goto Q
	}
	T = l2 + S
P:
	if uint32(l2) < 3 {
		goto g
	}
	o = b + 80 + T<<2
	p = T
R:
	bf = *(*int32)(unsafe.Add(a, uint32(o)))
	if bf == 0 {
		v = p
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bg != 0 {
		goto S
	}
	v = p + 1
	goto b
z:
	P = 0
	bc = m.G1
	bd = Fn524(m, l3, Z, b+64, P, b+80, l2, x, bc+70595, P)
	a = m.M
	if bd < P {
		goto d
	}
	goto u
m:
	if l2 != 3 {
		goto B
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ad {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ad + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ae {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ae + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < af {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = af + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	goto g
n:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ac {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ac + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	K = 0
	a7 = m.G1
	a8 = Fn524(m, l3, Z, b+64, K, b+80, l2, x, a7+70595, K)
	a = m.M
	if a8 < K {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto u
o:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	goto n
A:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	goto o
S:
	bh = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bh == 0 {
		goto C
	}
	bi = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bi == 0 {
		goto D
	}
	ai = p + 4
	if ai != 3 {
		o = o + 16
		p = ai
		goto R
	}
	goto g
G:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto v
	}
	bn = m.G11
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_GivenExceptionMatches(m, am, bo)
	a = m.M
	if bp != 0 {
		goto Z
	}
	l = 5468
	n = c
	goto a
v:
	an = Fn410(m, U)
	a = m.M
	if an != 0 {
		e = an
		goto p
	}
	l = 5468
	n = c
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
c:
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aO {
		l = j
		n = k
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	if aP != 0 {
		l = j
		n = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	l = j
	n = k
	goto a
aa:
	i = e
	j = 5468
	k = c
	goto c
ab:
	i = d
	j = 5469
	k = d
	goto c
K:
	W = 5468
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if aM <= 1073741823 {
		goto ac
	}
	i = q
	j = W
	k = c
	goto c
H:
	bu = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	bv = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[14])))
	if at == V {
		goto aa
	}
	g = at
	s = e
	t = V
	au = b + 68
	av = -2147483647
	goto L
N:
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
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aF + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bw = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[15])))
	if h == 0 {
		goto ab
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aG + 1
ae:
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[22])))
	aH = m.Env.PyObject_VectorcallMethod(m, by, b+64, int32(-2147483646), h)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		goto x
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		goto y
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	if aH != 0 {
		u = aH
		z = d
		goto O
	}
	l = 5469
	n = d
	goto a
ac:
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		i = q
		j = W
		k = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = q
	j = W
	k = c
	goto c
}
func Fn871(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, a6, b, Y, x, Z, H, aa, I, ab, J, ac, K, a7, a8, L int32
	var ad, N, ae, O, af, y, a9, ba, bb, P, bc, bd, ag, ah, Q, R int32
	var be, S, T, o, p, bf, bg, bh, bi, ai, c, aj, bj, bk, ak, bl int32
	var U, bm, r, al, am, bn, bo, bp, an, e, bq, br, q, f, ao, ap int32
	var aq, ar, bs, bt, as, bu, V, bv, at, g, s, t, au, av, aw, d int32
	var ax, ay, az, aA, aB, aC, aD, aE, aF, bw, h, aG, bx, by, aH, aI int32
	var aJ, aK, aL, W, aM, aN, i, j, k, aO, aP, l, n, aQ, u, z int32
	var aR, aS, A, aT, aU, B, aV, aW, C, aX, aY, v, D, bz, bA, bB int32
	var E, aZ, a0, F, a1, a2, G, a3, a4, a5, w int32
	var bC, bD int64
	_, _ = bb, bB
	X = 0
	a6 = m.G0
	b = a6 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	Y = m.G1
	bC = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bD
	if l3 == X {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
		goto m
	}
	Z = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 92315
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 30144
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, y+122397, b)
	a = m.M
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if F == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G == 0 {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a3 {
		goto i
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a4
	if a4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	a5 = m.G1
	Fn388(m, a5+92270, 5495, a5+2351)
	a = m.M
	w = 0
f:
	m.G0 = b + 96
	return w
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if E == 0 {
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aZ {
		goto e
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a0
	if a0 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 92315
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 30144
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, D+122397, b+32)
	a = m.M
	goto d
C:
	v = p + 2
	goto b
D:
	v = p + 3
	goto b
E:
	v = l2 + R
	goto b
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
F:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ak = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[4])))
	U = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[13])))
	bm = *(*int32)(unsafe.Add(a, uint32(U)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bl, U, bm)
	a = m.M
	if r == 0 {
		goto G
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		e = r
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = al + 1
	e = r
p:
	bq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	br = m.G43
	if bq != br {
		goto H
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ao + 1
I:
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ap + 1
J:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	bs = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bt = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[14])))
	if as == 0 {
		goto K
	}
	g = as
	s = q
	t = f
	au = b + 64
	av = 2
L:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aw + 1
M:
	d = m.Env.PyObject_Vectorcall(m, s, au, av, g)
	a = m.M
	if t == 0 {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		goto j
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto r
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aB {
		goto s
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aC
	if aC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	if d != 0 {
		goto N
	}
	l = 5511
	n = c
a:
	aQ = m.G1
	Fn388(m, aQ+92270, l, aQ+2351)
	a = m.M
	u = 0
	z = n
O:
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aR {
		goto t
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aS
	if aS != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
t:
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if A == 0 {
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aT {
		goto k
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aU
	if aU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	B = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if B == 0 {
		goto l
	}
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aV {
		goto l
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aW
	if aW != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	C = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if C == 0 {
		w = u
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aX {
		w = u
		goto f
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aY
	if aY != 0 {
		w = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	w = u
	goto f
u:
	ag = 3
	ah = l2 & ag
	if ah == ag {
		T = l2
		goto P
	}
	Q = b + 80 + l2<<2
	R = 0
Q:
	be = *(*int32)(unsafe.Add(a, uint32(Q)))
	if be == 0 {
		goto E
	}
	S = R + 1
	if ah^S != 3 {
		Q = Q + 4
		R = S
		goto Q
	}
	T = l2 + S
P:
	if uint32(l2) < 3 {
		goto g
	}
	o = b + 80 + T<<2
	p = T
R:
	bf = *(*int32)(unsafe.Add(a, uint32(o)))
	if bf == 0 {
		v = p
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bg != 0 {
		goto S
	}
	v = p + 1
	goto b
z:
	P = 0
	bc = m.G1
	bd = Fn524(m, l3, Z, b+64, P, b+80, l2, x, bc+92315, P)
	a = m.M
	if bd < P {
		goto d
	}
	goto u
m:
	if l2 != 3 {
		goto B
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ad {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ad + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ae {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ae + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < af {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = af + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	goto g
n:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ac {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ac + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	K = 0
	a7 = m.G1
	a8 = Fn524(m, l3, Z, b+64, K, b+80, l2, x, a7+92315, K)
	a = m.M
	if a8 < K {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto u
o:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	goto n
A:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	goto o
S:
	bh = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bh == 0 {
		goto C
	}
	bi = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bi == 0 {
		goto D
	}
	ai = p + 4
	if ai != 3 {
		o = o + 16
		p = ai
		goto R
	}
	goto g
G:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto v
	}
	bn = m.G11
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_GivenExceptionMatches(m, am, bo)
	a = m.M
	if bp != 0 {
		goto Z
	}
	l = 5511
	n = c
	goto a
v:
	an = Fn410(m, U)
	a = m.M
	if an != 0 {
		e = an
		goto p
	}
	l = 5511
	n = c
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
c:
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aO {
		l = j
		n = k
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	if aP != 0 {
		l = j
		n = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	l = j
	n = k
	goto a
aa:
	i = e
	j = 5511
	k = c
	goto c
ab:
	i = d
	j = 5512
	k = d
	goto c
K:
	W = 5511
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if aM <= 1073741823 {
		goto ac
	}
	i = q
	j = W
	k = c
	goto c
H:
	bu = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	bv = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[14])))
	if at == V {
		goto aa
	}
	g = at
	s = e
	t = V
	au = b + 68
	av = -2147483647
	goto L
N:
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
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aF + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bw = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[15])))
	if h == 0 {
		goto ab
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aG + 1
ae:
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[23])))
	aH = m.Env.PyObject_VectorcallMethod(m, by, b+64, int32(-2147483646), h)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		goto x
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		goto y
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	if aH != 0 {
		u = aH
		z = d
		goto O
	}
	l = 5512
	n = d
	goto a
ac:
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		i = q
		j = W
		k = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = q
	j = W
	k = c
	goto c
}
func Fn872(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, a6, b, Y, x, Z, H, aa, I, ab, J, ac, K, a7, a8, L int32
	var ad, N, ae, O, af, y, a9, ba, bb, P, bc, bd, ag, ah, Q, R int32
	var be, S, T, o, p, bf, bg, bh, bi, ai, c, aj, bj, bk, ak, bl int32
	var U, bm, r, al, am, bn, bo, bp, an, e, bq, br, q, f, ao, ap int32
	var aq, ar, bs, bt, as, bu, V, bv, at, g, s, t, au, av, aw, d int32
	var ax, ay, az, aA, aB, aC, aD, aE, aF, bw, h, aG, bx, by, aH, aI int32
	var aJ, aK, aL, W, aM, aN, i, j, k, aO, aP, l, n, aQ, u, z int32
	var aR, aS, A, aT, aU, B, aV, aW, C, aX, aY, v, D, bz, bA, bB int32
	var E, aZ, a0, F, a1, a2, G, a3, a4, a5, w int32
	var bC, bD int64
	_, _ = bb, bB
	X = 0
	a6 = m.G0
	b = a6 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	Y = m.G1
	bC = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bD
	if l3 == X {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
		goto m
	}
	Z = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 14325
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 30144
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, y+122397, b)
	a = m.M
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if F == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G == 0 {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a3 {
		goto i
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a4
	if a4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	a5 = m.G1
	Fn388(m, a5+14281, 5514, a5+2351)
	a = m.M
	w = 0
f:
	m.G0 = b + 96
	return w
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if E == 0 {
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aZ {
		goto e
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a0
	if a0 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 14325
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 30144
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, D+122397, b+32)
	a = m.M
	goto d
C:
	v = p + 2
	goto b
D:
	v = p + 3
	goto b
E:
	v = l2 + R
	goto b
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
F:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ak = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[4])))
	U = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[13])))
	bm = *(*int32)(unsafe.Add(a, uint32(U)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bl, U, bm)
	a = m.M
	if r == 0 {
		goto G
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		e = r
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = al + 1
	e = r
p:
	bq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	br = m.G43
	if bq != br {
		goto H
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ao + 1
I:
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ap + 1
J:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	bs = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bt = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[14])))
	if as == 0 {
		goto K
	}
	g = as
	s = q
	t = f
	au = b + 64
	av = 2
L:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aw + 1
M:
	d = m.Env.PyObject_Vectorcall(m, s, au, av, g)
	a = m.M
	if t == 0 {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		goto j
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto r
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aB {
		goto s
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aC
	if aC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	if d != 0 {
		goto N
	}
	l = 5541
	n = c
a:
	aQ = m.G1
	Fn388(m, aQ+14281, l, aQ+2351)
	a = m.M
	u = 0
	z = n
O:
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aR {
		goto t
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aS
	if aS != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
t:
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if A == 0 {
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aT {
		goto k
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aU
	if aU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	B = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if B == 0 {
		goto l
	}
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aV {
		goto l
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aW
	if aW != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	C = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if C == 0 {
		w = u
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aX {
		w = u
		goto f
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aY
	if aY != 0 {
		w = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	w = u
	goto f
u:
	ag = 3
	ah = l2 & ag
	if ah == ag {
		T = l2
		goto P
	}
	Q = b + 80 + l2<<2
	R = 0
Q:
	be = *(*int32)(unsafe.Add(a, uint32(Q)))
	if be == 0 {
		goto E
	}
	S = R + 1
	if ah^S != 3 {
		Q = Q + 4
		R = S
		goto Q
	}
	T = l2 + S
P:
	if uint32(l2) < 3 {
		goto g
	}
	o = b + 80 + T<<2
	p = T
R:
	bf = *(*int32)(unsafe.Add(a, uint32(o)))
	if bf == 0 {
		v = p
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bg != 0 {
		goto S
	}
	v = p + 1
	goto b
z:
	P = 0
	bc = m.G1
	bd = Fn524(m, l3, Z, b+64, P, b+80, l2, x, bc+14325, P)
	a = m.M
	if bd < P {
		goto d
	}
	goto u
m:
	if l2 != 3 {
		goto B
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ad {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ad + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ae {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ae + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < af {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = af + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	goto g
n:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ac {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ac + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	K = 0
	a7 = m.G1
	a8 = Fn524(m, l3, Z, b+64, K, b+80, l2, x, a7+14325, K)
	a = m.M
	if a8 < K {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto u
o:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	goto n
A:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	goto o
S:
	bh = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bh == 0 {
		goto C
	}
	bi = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bi == 0 {
		goto D
	}
	ai = p + 4
	if ai != 3 {
		o = o + 16
		p = ai
		goto R
	}
	goto g
G:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto v
	}
	bn = m.G11
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_GivenExceptionMatches(m, am, bo)
	a = m.M
	if bp != 0 {
		goto Z
	}
	l = 5541
	n = c
	goto a
v:
	an = Fn410(m, U)
	a = m.M
	if an != 0 {
		e = an
		goto p
	}
	l = 5541
	n = c
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
c:
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aO {
		l = j
		n = k
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	if aP != 0 {
		l = j
		n = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	l = j
	n = k
	goto a
aa:
	i = e
	j = 5541
	k = c
	goto c
ab:
	i = d
	j = 5542
	k = d
	goto c
K:
	W = 5541
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if aM <= 1073741823 {
		goto ac
	}
	i = q
	j = W
	k = c
	goto c
H:
	bu = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	bv = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[14])))
	if at == V {
		goto aa
	}
	g = at
	s = e
	t = V
	au = b + 68
	av = -2147483647
	goto L
N:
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
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aF + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bw = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[15])))
	if h == 0 {
		goto ab
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aG + 1
ae:
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[24])))
	aH = m.Env.PyObject_VectorcallMethod(m, by, b+64, int32(-2147483646), h)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		goto x
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		goto y
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	if aH != 0 {
		u = aH
		z = d
		goto O
	}
	l = 5542
	n = d
	goto a
ac:
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		i = q
		j = W
		k = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = q
	j = W
	k = c
	goto c
}
func Fn2867(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, a7, b, T, G, H, U, I, V, a8, a9, W, ba, X, bb, Y int32
	var i, bc, J, bd, Z, aa, ab, ac, be, K, bf, k, ad, L, ae, N int32
	var af, bg, ag, bh, ah, bi, bj, p, bk, bl, bm, ai, bn, bo, bp, aj int32
	var f, ak, q, al, r, g, s, bq, am, br, an, bs, bt, ao, bu, ap int32
	var bv, bw, e, bx, aq, by, ar, bz, bA, c, as, at, O, bB, au, av int32
	var bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, t, P, u, Q, aw int32
	var h, bN, bO, l, ax, ay, bP, bQ, n, az, aA, aB, R, aC, aD, aE int32
	var bR, aF, bS, aG, bT, aH, bU, bV, aI, aJ, aK, aL, aM, aN, aO, aP int32
	var v, w, aQ, aR, x, y, d, aS, j, z, aT, aU, A, aV, aW, B int32
	var aX, aY, aZ, C, bW, bX, bY, D, a0, a1, E, a2, a3, F, a4, a5 int32
	var a6, o int32
	var bZ, b0 int64
	_, _ = bm, bY
	S = 0
	a7 = m.G0
	b = a7 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	T = m.G1
	bZ = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b0
	if l3 == S {
		goto n
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto e
	}
	if G == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 102489
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 30144
	bk = m.G10
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, p+122397, b)
	a = m.M
b:
	E = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if E == 0 {
		goto f
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a2 {
		goto f
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a3
	if a3 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
f:
	F = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if F == 0 {
		goto g
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a4 {
		goto g
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a5
	if a5 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
g:
	a6 = m.G1
	Fn2373(m, a6+102133, 84, a6+2228)
	a = m.M
	o = 0
c:
	m.G0 = b + 96
	return o
e:
	D = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if D == 0 {
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a0 {
		goto b
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a1
	if a1 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 102489
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 30144
	bW = m.G10
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_Format(m, bX, C+122397, b+32)
	a = m.M
	goto e
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if z == 0 {
		goto i
	}
	aT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aT {
		goto i
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aU
	if aU != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if A == 0 {
		goto j
	}
	aV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aV {
		goto j
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aW
	if aW != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if B == 0 {
		o = j
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aX {
		o = j
		goto c
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aY
	if aY != 0 {
		o = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	o = j
	goto c
a:
	aS = m.G1
	Fn2373(m, aS+102133, d, aS+2228)
	a = m.M
	j = 0
	goto h
d:
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	d = x
	goto a
r:
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aQ {
		d = v
		goto a
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aR
	if aR != 0 {
		d = v
		goto a
	}
	x = v
	y = w
	goto d
D:
	if P <= 1073741823 {
		goto E
	}
	d = 90
	goto a
F:
	if q <= 1073741823 {
		goto G
	}
	d = 87
	goto a
s:
	if 0 <= aF {
		goto H
	}
	d = 93
	goto a
I:
	bR = m.Env.PyObject_SetAttr(m, g, am, r)
	a = m.M
	aF = bR
	goto s
J:
	bt = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[29])))
	bu = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bu)+72))
	if ap == 0 {
		goto K
	}
	bv = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, i, ao)
	a = m.M
	e = bv
L:
	if e != 0 {
		goto M
	}
	d = 90
	goto a
k:
	bq = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[27])))
	br = *(*int32)(unsafe.Add(a, uint32(g)+4))
	an = *(*int32)(unsafe.Add(a, uint32(br)+76))
	if an == 0 {
		goto I
	}
	bs = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, g, am, r)
	a = m.M
	aF = bs
	goto s
l:
	ak = m.Env.PyObject_IsInstance(m, i, f)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if ak == -1 {
		goto F
	}
	if 1073741823 < q {
		goto t
	}
	al = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	if ak == 0 {
		goto J
	}
	r = aa
	g = ab
	s = i
	goto k
N:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto u
	}
	bn = m.G11
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_GivenExceptionMatches(m, ai, bo)
	a = m.M
	if bp != 0 {
		goto O
	}
	d = 87
	goto a
n:
	if l2 != 2 {
		goto C
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ae {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ae + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < af {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = af + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	bg = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ag {
		goto R
	}
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(bh))) = ag + 1
R:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ah
	bi = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+84))
	r = bj
	g = bi
	s = ah
	goto k
o:
	a8 = m.G1
	a9 = Fn2868(m, l3, l1+l2<<2, b+64, b+80, l2, G, a8+102489)
	a = m.M
	if a9 < 0 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if W != 0 {
		i = W
		goto S
	}
	ba = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < X {
		goto T
	}
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(bb))) = X + 1
T:
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Y
	i = Y
S:
	if 1 < uint32(l2) {
		goto v
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if bc == 0 {
		aZ = l2
		goto q
	}
	J = l2 + 1
	if J == 2 {
		goto v
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b+80+J<<2)))
	if bd == 0 {
		aZ = J
		goto q
	}
v:
	Z = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if i == Z {
		r = aa
		g = ab
		s = Z
		goto k
	}
	ac = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[30])))
	K = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[31])))
	bf = *(*int32)(unsafe.Add(a, uint32(K)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, be, K, bf)
	a = m.M
	if k == 0 {
		goto N
	}
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ad {
		f = k
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ad + 1
	f = k
	goto l
p:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < V {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = V + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	goto o
B:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < U {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = U + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	goto p
u:
	aj = Fn2376(m, K)
	a = m.M
	if aj != 0 {
		f = aj
		goto l
	}
	d = 87
	goto a
O:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
K:
	bw = m.Env.PyObject_GetAttr(m, i, ao)
	a = m.M
	e = bw
	goto L
M:
	bx = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[32])))
	by = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(by)+72))
	if ar == 0 {
		goto W
	}
	bz = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, e, aq)
	a = m.M
	c = bz
X:
	if c != 0 {
		goto Y
	}
	v = 90
	w = e
	goto r
W:
	bA = m.Env.PyObject_GetAttr(m, e, aq)
	a = m.M
	c = bA
	goto X
Y:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto w
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bB = m.G17
	if O != bB {
		goto Z
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if au <= 1073741823 {
		goto aa
	}
	h = c
m:
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[33])))
	l = m.Env.PyUnicode_Concat(m, bO, h)
	a = m.M
	if l != 0 {
		goto ab
	}
	v = 89
	w = h
	goto r
x:
	if 1073741823 < Q {
		h = u
		goto m
	}
	aw = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		h = u
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = u
	goto m
Z:
	bC = m.G36
	if O != bC {
		goto ac
	}
	bD = m.G36
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+44))
	bF = m.T0[bE].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	t = bF
y:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if t == 0 {
		goto D
	}
	u = t
	Q = P
	goto x
aa:
	av = au + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	u = c
	Q = av
	goto x
ac:
	bG = m.G35
	if O == bG {
		bH = m.G35
		bI = *(*int32)(unsafe.Add(a, uint32(bH)+44))
		bJ = m.T0[bI].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		t = bJ
		goto y
	}
	bK = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[34])))
	bM = m.Env.PyObject_Format(m, c, bL)
	a = m.M
	t = bM
	goto y
ab:
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ax {
		goto z
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ay
	if ay != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	bP = m.G10
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	n = Fn2369(m, bQ, b+68, -2147483647)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < az {
		goto A
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aA
	if aA != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
A:
	aB = 88
	if n == 0 {
		d = aB
		goto a
	}
	R = 0
	Fn2408(m, n, R, R, R)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aC {
		d = aB
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aD
	aE = 88
	if aD == 0 {
		x = aE
		y = n
		goto d
	}
	d = aE
	goto a
H:
	bS = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[28])))
	bT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bT)+76))
	if aH == 0 {
		goto ad
	}
	bU = m.T0[aH].(func(*base.Module, int32, int32, int32) int32)(m, g, aG, s)
	a = m.M
	aI = bU
ae:
	if 0 <= aI {
		goto af
	}
	d = 94
	goto a
ad:
	bV = m.Env.PyObject_SetAttr(m, g, aG, s)
	a = m.M
	aI = bV
	goto ae
af:
	aJ = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < aK {
		j = aJ
		goto h
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = aK + 1
	j = aL
	goto h
G:
	aM = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aM
	aN = 87
	if aM == 0 {
		x = aN
		y = f
		goto d
	}
	d = aN
	goto a
E:
	aO = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	aP = 90
	if aO != 0 {
		d = aP
		goto a
	}
	x = aP
	y = c
	goto d
}
func Fn2972(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a2, b, T, a3, r, U, E, V, F, W, a4, a5, G, X, H, Y int32
	var s, a6, a7, a8, a9, ba, Z, I, J, aa, bb, ab, ac, K, j, k int32
	var bc, bd, be, bf, ad, bg, l, f, bh, L, h, bi, ae, N, af, O int32
	var ag, bj, t, c, d, ah, bk, bl, n, ai, aj, bm, ak, al, bn, am int32
	var bo, an, u, ao, ap, aq, ar, bp, as, bq, at, br, bs, o, bt, i int32
	var g, bu, au, bv, bw, bx, by, bz, P, av, Q, aw, bA, ax, R, ay int32
	var bB, bC, S, bD, v, az, w, aA, aB, bE, aC, bF, aD, x, aE, aF int32
	var aG, aH, bG, aI, bH, aJ, bI, bJ, aK, y, aL, aM, aN, aO, aP, aQ int32
	var aR, aS, bK, e, z, aT, aU, A, aV, aW, p, B, bL, bM, bN, C int32
	var aX, aY, D, aZ, a0, a1, q int32
	var bO int64
	_, _ = a8, bN
	a2 = m.G0
	b = a2 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	T = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a3
	bO = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bO
	if l3 == 0 {
		goto s
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto c
	}
	if r == 0 {
		goto s
	}
	U = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto t
	case 2:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 46554
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 30144
	a6 = m.G10
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, s+122397, b)
	a = m.M
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aZ {
		goto i
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a0
	if a0 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
i:
	a1 = m.G1
	Fn2373(m, a1+46529, 564, a1+2228)
	a = m.M
	q = 0
e:
	m.G0 = b + 80
	return q
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if C == 0 {
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aX {
		goto d
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aY
	if aY != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 46554
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 30144
	bL = m.G10
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, B+122397, b+32)
	a = m.M
	goto c
C:
	p = j + 2
	goto b
D:
	p = j + 3
	goto b
f:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+76))
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(f)+92))
	L = bh
E:
	h = *(*int32)(unsafe.Add(a, uint32(L)))
	if h == 0 {
		goto F
	}
	bi = m.G5
	if h != bi {
		goto G
	}
F:
	ae = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if ae != 0 {
		L = ae
		goto E
	}
	N = 0
	t = N
	c = N
	d = N
H:
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ah {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ah + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bg
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	n = m.Env.PyObject_VectorcallMethod(m, bl, b+56, int32(-2147483646), int32(0))
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ai {
		goto u
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aj
	if aj != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	bm = m.G1
	if n == 0 {
		goto J
	}
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ak {
		goto v
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = al
	if al != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
v:
	bn = m.G31
	am = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < am {
		goto K
	}
	bo = m.G31
	*(*int32)(unsafe.Add(a, uint32(bo))) = am + 1
K:
	an = *(*int32)(unsafe.Add(a, uint32(f)+92))
	u = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = t
	if u == 0 {
		goto j
	}
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		goto j
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	if c == 0 {
		goto k
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto k
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	bp = m.G31
	if d == 0 {
		e = bp
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	bq = m.G31
	if 1073741823 < as {
		e = bq
		goto a
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	br = m.G31
	if at != 0 {
		e = br
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	bs = m.G31
	e = bs
a:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto l
	}
	aT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aT {
		goto l
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aU
	if aU != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
l:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		q = e
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aV {
		q = e
		goto e
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aW
	if aW != 0 {
		q = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	q = e
	goto e
w:
	Z = (2 - l2) & 3
	if Z == 0 {
		K = l2
		goto L
	}
	I = l2
	J = b + 72 + l2<<2
	aa = Z
M:
	bb = *(*int32)(unsafe.Add(a, uint32(J)))
	if bb == 0 {
		p = I
		goto b
	}
	ab = I + 1
	ac = aa + -1
	if ac != 0 {
		I = ab
		J = J + 4
		aa = ac
		goto M
	}
	K = ab
L:
	if uint32(l2+1) < 3 {
		goto f
	}
	j = K
	k = b + 72 + K<<2
N:
	bc = *(*int32)(unsafe.Add(a, uint32(k)))
	if bc == 0 {
		p = j
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bd != 0 {
		goto O
	}
	p = j + 1
	goto b
z:
	a9 = m.G1
	ba = Fn2868(m, l3, U, b+56, b+72, l2, r, a9+46554)
	a = m.M
	if ba < 0 {
		goto c
	}
	goto w
s:
	if l2 != 2 {
		goto B
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	goto f
t:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	a4 = m.G1
	a5 = Fn2868(m, l3, U, b+56, b+72, l2, r, a4+46554)
	a = m.M
	if a5 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto w
A:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	goto t
O:
	be = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if be == 0 {
		goto C
	}
	bf = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if bf == 0 {
		goto D
	}
	ad = j + 4
	if ad != 2 {
		j = ad
		k = k + 16
		goto N
	}
	goto f
G:
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < af {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = af + 1
T:
	O = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ag {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ag + 1
U:
	bj = m.Env.PyException_GetTraceback(m, h)
	a = m.M
	t = h
	c = O
	d = bj
	goto H
J:
	o = *(*int32)(unsafe.Add(a, uint32(f)+88))
	bt = m.G25
	if o == 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(o)+4))
	g = *(*int32)(unsafe.Add(a, uint32(bt)))
	if i != g {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = 0
	w = o
W:
	aA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aA {
		goto m
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aB
	if aB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
m:
	bE = m.G30
	aC = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < aC {
		goto X
	}
	bF = m.G30
	*(*int32)(unsafe.Add(a, uint32(bF))) = aC + 1
X:
	aD = *(*int32)(unsafe.Add(a, uint32(f)+92))
	x = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = t
	if x == 0 {
		goto n
	}
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aE {
		goto n
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aF
	if aF != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
n:
	if c == 0 {
		goto o
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto o
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	bG = m.G30
	if d == 0 {
		e = bG
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	bH = m.G30
	if 1073741823 < aI {
		e = bH
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	bI = m.G30
	if aJ != 0 {
		e = bI
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	bJ = m.G30
	e = bJ
	goto a
g:
	aK = *(*int32)(unsafe.Add(a, uint32(f)+92))
	y = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = t
	if y == 0 {
		goto p
	}
	aL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aL {
		goto p
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aM
	if aM != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
p:
	if c == 0 {
		goto q
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto q
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if n != 0 {
		goto Y
	}
	aP = 566
Z:
	if n != 0 {
		goto aa
	}
	aQ = bm + 2228
ab:
	if d == 0 {
		goto r
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aR {
		goto r
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aS
	if aS != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	bK = m.G1
	Fn2373(m, bK+46529, aP, aQ)
	a = m.M
	e = 0
	goto a
V:
	bu = *(*int32)(unsafe.Add(a, uint32(g)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bu)+84))
	if au&67108864 == 0 {
		goto ac
	}
	bv = Fn2973(m, i, g)
	a = m.M
	S = bv
x:
	if S == 0 {
		goto g
	}
	bD = *(*int32)(unsafe.Add(a, uint32(f)+88))
	v = bD
y:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = az
	if v == az {
		goto m
	}
	w = v
	goto W
ac:
	bw = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+84))
	if -1 < bx {
		goto h
	}
	if -1 < au {
		goto h
	}
	by = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if by&1073741824 == 0 {
		goto h
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if bz&64 == 0 {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if P == 0 {
		goto ad
	}
	av = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if av < 1 {
		goto g
	}
	Q = P + 16
	aw = av
ae:
	bA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bA == g {
		v = o
		goto y
	}
	ax = aw + -1
	if ax == 0 {
		goto g
	}
	Q = Q + 4
	aw = ax
	goto ae
h:
	bC = m.Env.PyErr_GivenExceptionMatches(m, i, g)
	a = m.M
	S = bC
	goto x
ad:
	R = i
af:
	if R == 0 {
		goto ag
	}
	ay = *(*int32)(unsafe.Add(a, uint32(R)+128))
	if ay != g {
		R = ay
		goto af
	}
	v = o
	goto y
ag:
	bB = m.G14
	S = base.B2i32(g == bB)
	goto x
Y:
	aP = 0
	goto Z
aa:
	aQ = 0
	goto ab
}
func Fn3686(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var be, b, n, bf, X, O, P, Y, Q, Z, bg, bh, aa, o, ab, p int32
	var ac, bi, ad, bj, ae, q, af, bk, r, ag, s, ah, bl, ai, bm, aj int32
	var t, bn, R, bo, S, ak, T, al, u, am, bp, an, bq, br, bs, v int32
	var ao, bt, ap, bu, aq, bv, w, bw, bx, by, f, g, h, i, ar, x int32
	var U, V, as, bz, at, au, d, bA, bB, av, aw, ax, ay, c, az, aA int32
	var aB, aC, aD, aE, bC, y, bD, bE, aF, bF, z, aG, aH, k, aI, aJ int32
	var aK, aL, aM, aN, e, A, aO, aP, B, aQ, aR, C, aS, aT, D, aU int32
	var aV, E, aW, aX, F, aY, aZ, a0, G, bG, bH, bI, H, a1, a2, I int32
	var a3, a4, J, a5, a6, K, a7, a8, L, a9, ba, N, bb, bc, bd, l int32
	var W, bJ, bK, bL, j int64
	_, _, _ = by, bA, bI
	be = m.G0
	b = be - 128
	m.G0 = b
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = W
	n = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bf
	bJ = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bL
	X = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto q
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto e
	}
	if O == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 15650
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 30144
	bw = m.G10
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, w+122397, b)
	a = m.M
a:
	I = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if I == 0 {
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a3 {
		goto f
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a4
	if a4 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
f:
	J = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if J == 0 {
		goto g
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a5 {
		goto g
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a6
	if a6 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
g:
	K = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if K == 0 {
		goto h
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a7 {
		goto h
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a8
	if a8 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
h:
	L = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if L == 0 {
		goto i
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a9 {
		goto i
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ba
	if ba != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
i:
	N = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if N == 0 {
		goto j
	}
	bb = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bb {
		goto j
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bc
	if bc != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
j:
	bd = m.G1
	Fn3437(m, bd+15629, 530, bd+976)
	a = m.M
	l = 0
b:
	m.G0 = b + 128
	return l
e:
	H = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if H == 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a1 {
		goto a
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a2
	if a2 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 15650
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 30144
	bG = m.G10
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, G+122397, b+32)
	a = m.M
	goto e
c:
	ar = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[43])))
	U = *(*int32)(unsafe.Add(a, uint32(b)+100))
	V = *(*int32)(unsafe.Add(a, uint32(b)+96))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[44])))
	if as < 1 {
		goto u
	}
	bz = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if bz != 48 {
		goto u
	}
	at = m.G1
	au = as + -1
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[44]))) = au
	d = *(*int32)(unsafe.Add(a, uint32(at+914116+au<<2)+2312))
	j = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(d))) = j
	bA = m.Env.PyObject_Init(m, d, x)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	c = d
y:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = V
	az = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < az {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = az + 1
z:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = U
	aA = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aA {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aA + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aB {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aB + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aC {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aC + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aD {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aD + 1
D:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = i
	aE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aE {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aE + 1
E:
	bC = m.G2
	y = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[45])))
	bE = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[46])))
	aF = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[47])))
	bF = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[48])))
	z = Fn3643(m, bD, bC+2107, bE, c, aF, aF, bF)
	a = m.M
	if z == 0 {
		k = c
		goto k
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		e = z
		goto d
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH == 0 {
		aM = z
		aN = c
		goto v
	}
	e = z
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if A == 0 {
		goto l
	}
	aO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aO {
		goto l
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aP
	if aP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
l:
	B = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if B == 0 {
		goto m
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aQ {
		goto m
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aR
	if aR != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
m:
	C = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if C == 0 {
		goto n
	}
	aS = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aS {
		goto n
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aT
	if aT != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
n:
	D = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if D == 0 {
		goto o
	}
	aU = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aU {
		goto o
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aV
	if aV != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
o:
	E = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if E == 0 {
		goto p
	}
	aW = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aW {
		goto p
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aX
	if aX != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
p:
	F = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if F == 0 {
		l = e
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aY {
		l = e
		goto b
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aZ
	if aZ != 0 {
		l = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	l = e
	goto b
q:
	if l2 != 2 {
		goto x
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ak {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ak + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < al {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = al + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = T
	u = *(*int32)(unsafe.Add(a, uint32(X)+8))
	am = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < am {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = am + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = u
	bp = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < an {
		goto I
	}
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(bq))) = an + 1
I:
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = br
	bs = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[42])))
	ao = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ao {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ao + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = v
	bt = m.G30
	ap = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ap {
		goto K
	}
	bu = m.G30
	*(*int32)(unsafe.Add(a, uint32(bu))) = ap + 1
K:
	aq = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aq
	bv = m.G5
	f = bv
	g = v
	h = u
	i = aq
	goto c
r:
	bg = m.G1
	bh = Fn3632(m, l3, l1+l2<<2, b+64, b+96, l2, O, bg+15650)
	a = m.M
	if bh < 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aa != 0 {
		p = aa
		goto L
	}
	o = *(*int32)(unsafe.Add(a, uint32(X)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ab {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ab + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = o
	p = o
L:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ac != 0 {
		q = ac
		goto N
	}
	bi = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ad {
		goto O
	}
	bj = m.G5
	*(*int32)(unsafe.Add(a, uint32(bj))) = ad + 1
O:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ae
	q = ae
N:
	af = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if af != 0 {
		s = af
		goto P
	}
	bk = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[42])))
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ag + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = r
	s = r
P:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ah != 0 {
		t = ah
		goto R
	}
	bl = m.G30
	ai = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ai {
		goto S
	}
	bm = m.G30
	*(*int32)(unsafe.Add(a, uint32(bm))) = ai + 1
S:
	aj = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aj
	t = aj
R:
	if 1 < uint32(l2) {
		f = q
		g = s
		h = p
		i = t
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bn == 0 {
		a0 = l2
		goto t
	}
	R = l2 + 1
	if R == 2 {
		f = q
		g = s
		h = p
		i = t
		goto c
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b+96+R<<2)))
	if bo == 0 {
		a0 = R
		goto t
	}
	f = q
	g = s
	h = p
	i = t
	goto c
s:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < Z {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = Z + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Q
	goto r
w:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Y {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = Y + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = P
	goto s
v:
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	e = aM
	goto d
k:
	aI = m.G1
	Fn3437(m, aI+15629, 530, aI+976)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aJ {
		e = 0
		goto d
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aK
	aL = 0
	if aK != 0 {
		e = aL
		goto d
	}
	aM = aL
	aN = k
	goto v
u:
	bB = *(*int32)(unsafe.Add(a, uint32(x)+152))
	av = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, x, 0)
	a = m.M
	if av != 0 {
		c = av
		goto y
	}
	aw = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ax {
		k = aw
		goto k
	}
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(ay))) = ax + 1
	k = ay
	goto k
}
func Fn3708(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ag, be, b, bf, K, L, ah, bg, bh, n, D, bi, bj, bk, E, ai int32
	var e, bl, aj, bm, ak, bn, F, bo, bp, bq, al, am, br, c, N, bs int32
	var h, bt, O, an, bu, P, ao, bv, ap, aq, ar, i, bw, bx, by, bz int32
	var bA, G, as, at, bB, r, Q, au, R, av, aw, ax, ay, s, az, S int32
	var T, U, bC, bD, V, aA, bE, bF, t, bG, bH, u, aB, H, f, aC int32
	var aD, bI, aE, bJ, aF, bK, bL, d, bM, j, bN, W, aG, bO, X, aH int32
	var bP, aI, aJ, bQ, v, Y, aK, Z, aL, aM, aN, aO, w, aP, aa, ab int32
	var ac, bR, bS, ad, aQ, bT, bU, bV, bW, x, aR, I, k, bX, bY, bZ int32
	var b0, b1, J, aS, aT, y, o, aU, aV, aW, g, aX, aY, aZ, b2, b3 int32
	var a0, b4, b5, z, ae, a1, a2, a3, a4, a5, a6, a7, a8, l, a9, af int32
	var ba, A, B, bb, bc, bd, C int32
	var b6 int64
	var p, q float64
	_, _ = bk, bq
	ag = 0
	be = m.G0
	b = be - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ag
	bf = m.G1
	b6 = *(*int64)(unsafe.Add(a, uint32(bf)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b6
	if l3 == ag {
		goto p
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto d
	}
	if K == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 98296
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F + 122975
	bo = m.G10
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, F+122397, b)
	a = m.M
d:
	bd = m.G1
	Fn3437(m, bd+98260, 943, bd+976)
	a = m.M
	C = 0
e:
	m.G0 = b + 64
	return C
r:
	N = 944
	if c == 0 {
		l = N
		goto c
	}
	bs = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[50])))
	bt = m.G5
	if h == bt {
		goto s
	}
	O = 0
	if c == h {
		f = O
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bu = m.G35
	if an != bu {
		goto D
	}
	p = *(*float64)(unsafe.Add(a, uint32(c)+8))
	P = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 15 < uint32(P) {
		goto E
	}
	ao = 1
	bv = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if base.F64_lt(p, base.F64_convert_i32_s(bv*(ao-P&3))) != 0 {
		f = ao
		goto a
	}
k:
	f = 0
a:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto t
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if f != 0 {
		goto F
	}
	bI = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[51])))
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	if aF == 0 {
		goto G
	}
	bK = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, e, aE)
	a = m.M
	d = bK
H:
	if d == 0 {
		l = N
		goto c
	}
	bM = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[52])))
	bN = m.G5
	if j == bN {
		goto u
	}
	W = 0
	if d == j {
		g = W
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bO = m.G35
	if aG != bO {
		goto I
	}
	q = *(*float64)(unsafe.Add(a, uint32(d)+8))
	X = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 15 < uint32(X) {
		goto J
	}
	aH = 1
	bP = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if base.F64_gt(q, base.F64_convert_i32_s(bP*(aH-X&3))) != 0 {
		g = aH
		goto b
	}
l:
	g = 0
b:
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aX {
		goto v
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aY
	if aY != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	if g == 0 {
		goto K
	}
F:
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aZ
	b2 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b3
	a0 = 945
	b4 = m.G25
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	z = Fn3427(m, b5, b+60, -2147483647)
	a = m.M
	if z == aZ {
		l = a0
		goto c
	}
	ae = 0
	Fn3472(m, z, ae, ae, ae)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a1 {
		l = a0
		goto c
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a2
	a3 = 945
	if a2 == 0 {
		a7 = z
		a8 = a3
		goto w
	}
	l = a3
c:
	a9 = m.G1
	Fn3437(m, a9+98260, l, a9+976)
	a = m.M
	af = 0
	ba = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ba == af {
		C = af
		goto e
	}
	A = ba
	B = af
x:
	bb = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bb {
		C = B
		goto e
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bc
	if bc != 0 {
		C = B
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	C = B
	goto e
L:
	br = m.Env.PyObject_GetAttr(m, e, aj)
	a = m.M
	c = br
	goto r
M:
	if n == 0 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = am
	if am != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
m:
	bl = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[51])))
	bm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if ak == 0 {
		goto L
	}
	bn = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, e, aj)
	a = m.M
	c = bn
	goto r
p:
	if l2 != 1 {
		goto C
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ai {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ai + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	e = E
	goto m
q:
	bg = m.G1
	bh = Fn3632(m, l3, l1+l2<<2, b+56, b+52, l2, K, bg+98296)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bh < 0 {
		goto M
	}
	if l2 != 0 {
		e = n
		goto m
	}
	if n != 0 {
		e = n
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 98296
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 122975
	bi = m.G10
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, D+122397, b+32)
	a = m.M
	goto d
B:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ah {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ah + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
	goto q
w:
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	l = a8
	goto c
K:
	a4 = m.G5
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < a5 {
		A = e
		B = a4
		goto x
	}
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a6))) = a5 + 1
	A = e
	B = a6
	goto x
f:
	aU = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aU {
		l = N
		goto c
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aV
	aW = 944
	if aV != 0 {
		l = aW
		goto c
	}
	a7 = o
	a8 = aW
	goto w
g:
	f = int32(uint32(H) >> 31)
	goto a
n:
	if u == 0 {
		f = O
		goto a
	}
	if r&2 != 0 {
		goto P
	}
	aB = u
Q:
	H = aB
	goto g
R:
	bG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(h)+12))
	u = bG - bH
	goto n
h:
	if t < 0 {
		o = c
		goto f
	}
	f = t
	goto a
s:
	bE = m.Env.PyObject_RichCompare(m, c, h, int32(0))
	a = m.M
	bF = Fn3423(m, bE)
	a = m.M
	t = bF
	goto h
D:
	bB = m.G36
	if an != bB {
		goto s
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if r != Q {
		goto S
	}
	s = int32(uint32(r) >> 3)
T:
	if s == 0 {
		f = O
		goto a
	}
	if s == 1 {
		goto R
	}
	az = s<<2 + 8
	S = s
	T = c + az
	U = h + az
U:
	bC = *(*int32)(unsafe.Add(a, uint32(T)))
	bD = *(*int32)(unsafe.Add(a, uint32(U)))
	V = bC - bD
	if uint32(S) < 2 {
		u = V
		goto n
	}
	aA = -4
	if V == 0 {
		S = S + -1
		T = T + aA
		U = U + aA
		goto U
	}
	u = V
	goto n
E:
	if uint64(base.I64_reinterpret_f64(p)<<1) < 18437736874454810624 {
		goto V
	}
	if base.F64_lt(p, float64(0)) == 0 {
		goto k
	}
	f = 1
	goto a
V:
	ap = P & 3
	if base.F64_ge(p, float64(0)) == 0 {
		goto W
	}
	aq = 1
	if uint32(aq) < uint32(ap) {
		goto k
	}
	if base.F64_lt(p, float64(1.073741824e+09)) != 0 {
		f = aq
		goto a
	}
X:
	ar = 0
	i = m.Env.PyObject_RichCompare(m, c, h, ar)
	a = m.M
	if i == ar {
		o = c
		goto f
	}
	bw = m.G31
	if i == bw {
		goto y
	}
	bx = m.G30
	if i == bx {
		goto y
	}
	by = m.G5
	if i != by {
		goto Y
	}
y:
	bz = m.G31
	G = base.B2i32(i == bz)
Z:
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < as {
		t = G
		goto h
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = at
	if at != 0 {
		t = G
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	t = G
	goto h
W:
	if ap == 0 {
		f = 1
		goto a
	}
	if base.F64_gt(p, float64(-1.073741824e+09)) != 0 {
		goto k
	}
	goto X
Y:
	bA = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	G = bA
	goto Z
S:
	au = 3
	R = r & au
	av = Q & au
	if !(uint32(R) <= uint32(av)) {
		H = -1
		goto g
	}
	if !(uint32(av) <= uint32(R)) {
		H = 1
		goto g
	}
	aw = 3
	ax = int32(uint32(r) >> (uint(aw) % 32))
	ay = (ax - int32(uint32(Q)>>(uint(aw)%32))) * (1 - R)
	if ay != 0 {
		H = ay
		goto g
	}
	s = ax
	goto T
P:
	aB = 0 - u
	goto Q
G:
	bL = m.Env.PyObject_GetAttr(m, e, aE)
	a = m.M
	d = bL
	goto H
i:
	if 0 <= y {
		g = y
		goto b
	}
	o = d
	goto f
z:
	k = m.Env.PyObject_RichCompare(m, d, j, int32(4))
	a = m.M
	if k == 0 {
		o = d
		goto f
	}
	bX = m.G31
	if k == bX {
		goto A
	}
	bY = m.G30
	if k == bY {
		goto A
	}
	bZ = m.G5
	if k != bZ {
		goto aa
	}
A:
	b0 = m.G31
	J = base.B2i32(k == b0)
ab:
	aS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aS {
		y = J
		goto i
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aT
	if aT != 0 {
		y = J
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	y = J
	goto i
j:
	g = base.B2i32(0 < I)
	goto b
o:
	if x == 0 {
		g = W
		goto b
	}
	if v&2 != 0 {
		goto ac
	}
	aR = x
ad:
	I = aR
	goto j
ae:
	bV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(j)+12))
	x = bV - bW
	goto o
u:
	bT = m.Env.PyObject_RichCompare(m, d, j, int32(4))
	a = m.M
	bU = Fn3423(m, bT)
	a = m.M
	y = bU
	goto i
I:
	bQ = m.G36
	if aG != bQ {
		goto u
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if v != Y {
		goto af
	}
	w = int32(uint32(v) >> 3)
ag:
	if w == 0 {
		g = W
		goto b
	}
	if w == 1 {
		goto ae
	}
	aP = w<<2 + 8
	aa = w
	ab = d + aP
	ac = j + aP
ah:
	bR = *(*int32)(unsafe.Add(a, uint32(ab)))
	bS = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = bR - bS
	if uint32(aa) < 2 {
		x = ad
		goto o
	}
	aQ = -4
	if ad == 0 {
		aa = aa + -1
		ab = ab + aQ
		ac = ac + aQ
		goto ah
	}
	x = ad
	goto o
J:
	if uint64(base.I64_reinterpret_f64(q)<<1) < 18437736874454810624 {
		goto ai
	}
	if base.F64_gt(q, float64(0)) == 0 {
		goto l
	}
	g = 1
	goto b
ai:
	aI = X & 3
	if base.F64_ge(q, float64(0)) == 0 {
		goto aj
	}
	aJ = 1
	if uint32(aJ) < uint32(aI) {
		g = aJ
		goto b
	}
	if base.F64_lt(q, float64(1.073741824e+09)) != 0 {
		goto l
	}
	goto z
aj:
	if aI == 0 {
		goto l
	}
	if base.F64_gt(q, float64(-1.073741824e+09)) == 0 {
		goto z
	}
	g = 1
	goto b
af:
	aK = 3
	Z = v & aK
	aL = Y & aK
	if !(uint32(Z) <= uint32(aL)) {
		I = -1
		goto j
	}
	if !(uint32(aL) <= uint32(Z)) {
		I = 1
		goto j
	}
	aM = 3
	aN = int32(uint32(v) >> (uint(aM) % 32))
	aO = (aN - int32(uint32(Y)>>(uint(aM)%32))) * (1 - Z)
	if aO != 0 {
		I = aO
		goto j
	}
	w = aN
	goto ag
ac:
	aR = 0 - x
	goto ad
aa:
	b1 = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	J = b1
	goto ab
}
func Fn4302(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a1, b, B, a2, C, D, O, E, P, a3, a4, Q, a5, R, a6, S int32
	var l, T, a7, U, a8, V, n, a9, F, ba, G, W, H, X, bb, Y int32
	var bc, bd, be, Z, bf, aa, bg, o, bh, bi, bj, p, h, f, bk, bl int32
	var bm, d, ab, I, ac, ad, q, J, bn, bo, bp, ae, af, bq, br, c int32
	var ag, ah, i, K, ai, L, bs, g, aj, bt, bu, r, ak, al, am, an int32
	var ao, ap, aq, ar, bv, as, bw, at, bx, by, bz, bA, au, bB, av, bC int32
	var aw, bD, bE, ax, bF, ay, bG, az, bH, bI, aA, aB, aC, aD, N, aE int32
	var aF, aG, e, aH, j, s, aI, aJ, t, aK, aL, u, aM, aN, v, aO int32
	var aP, aQ, w, bJ, bK, bL, x, aR, aS, y, aT, aU, z, aV, aW, A int32
	var aX, aY, aZ, k int32
	var a0, bM, bN int64
	_, _ = bj, bL
	a1 = m.G0
	b = a1 - 112
	m.G0 = b
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a0
	B = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a2
	bM = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bN
	if l3 == 0 {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto e
	}
	if C == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 102489
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 30144
	bh = m.G10
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, o+122397, b)
	a = m.M
b:
	y = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if y == 0 {
		goto f
	}
	aT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aT {
		goto f
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aU
	if aU != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if z == 0 {
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aV {
		goto g
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aW
	if aW != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if A == 0 {
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aX {
		goto h
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aY
	if aY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	aZ = m.G1
	Fn3995(m, aZ+99823, 486, aZ+2258)
	a = m.M
	k = 0
c:
	m.G0 = b + 112
	return k
e:
	x = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if x == 0 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aR {
		goto b
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aS
	if aS != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 102489
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 30144
	bJ = m.G10
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, w+122397, b+32)
	a = m.M
	goto e
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto y
	}
	bk = m.G1
	bl = m.G6
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	m.Env.PyErr_SetString(m, bm, bk+54429)
	a = m.M
	e = 493
a:
	aH = m.G1
	Fn3995(m, aH+99823, e, aH+2258)
	a = m.M
	j = 0
p:
	s = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if s == 0 {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aI {
		goto i
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aJ
	if aJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	t = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if t == 0 {
		goto j
	}
	aK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aK {
		goto j
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aL
	if aL != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	u = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if u == 0 {
		goto k
	}
	aM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aM {
		goto k
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aN
	if aN != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
k:
	v = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if v == 0 {
		k = j
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aO {
		k = j
		goto c
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aP
	if aP != 0 {
		k = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	k = j
	goto c
l:
	if l2 != 2 {
		goto x
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < W {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = W + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	bb = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < Y {
		goto B
	}
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(bc))) = Y + 1
B:
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bd
	be = m.G30
	Z = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < Z {
		goto C
	}
	bf = m.G30
	*(*int32)(unsafe.Add(a, uint32(bf))) = Z + 1
C:
	aa = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aa
	bg = m.G5
	p = aa
	h = bg
	goto d
m:
	a3 = m.G1
	a4 = Fn4207(m, l3, l1+l2<<2, b+64, b+96, l2, C, a3+102489)
	a = m.M
	if a4 < 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if Q != 0 {
		l = Q
		goto D
	}
	a5 = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < R {
		goto E
	}
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a6))) = R + 1
E:
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = S
	l = S
D:
	T = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if T != 0 {
		n = T
		goto F
	}
	a7 = m.G30
	U = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < U {
		goto G
	}
	a8 = m.G30
	*(*int32)(unsafe.Add(a, uint32(a8))) = U + 1
G:
	V = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = V
	n = V
F:
	if 1 < uint32(l2) {
		p = n
		h = l
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if a9 == 0 {
		aQ = l2
		goto o
	}
	F = l2 + 1
	if F == 2 {
		p = n
		h = l
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b+96+F<<2)))
	if ba == 0 {
		aQ = F
		goto o
	}
	p = n
	h = l
	goto d
n:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < P {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = P + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	goto m
w:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < O {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = O + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	goto n
y:
	d = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ab {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ab + 1
J:
	I = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ac = b + 68
	ad = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[57])))
	J = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[58])))
	if J != bn {
		goto K
	}
	ae = 24
L:
	af = *(*int32)(unsafe.Add(a, uint32(q+ae)))
	if af == 0 {
		goto q
	}
	bq = m.T0[af].(func(*base.Module, int32, int32, int32, int32) int32)(m, q, ac, -2147483646, 0)
	a = m.M
	c = bq
M:
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ag {
		goto r
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	if ah != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	i = 493
	if c == 0 {
		e = i
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		L = K
		goto N
	}
	ai = K + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	L = ai
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bs = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[59])))
	if g == 0 {
		goto O
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aj {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aj + 1
P:
	bt = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[60])))
	r = m.Env.PyObject_VectorcallMethod(m, bu, b+64, int32(-2147483646), g)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto s
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < am {
		goto t
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	if an != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto u
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if r == 0 {
		e = i
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aq {
		goto v
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ar
	if ar != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
v:
	bv = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[61])))
	bw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bw)+76))
	if at == 0 {
		goto Q
	}
	bx = m.G5
	by = m.T0[at].(func(*base.Module, int32, int32, int32) int32)(m, d, as, bx)
	a = m.M
	au = by
R:
	if 0 <= au {
		goto S
	}
	e = 494
	goto a
q:
	br = m.Env.PyObject_VectorcallDict(m, q, ac, int32(-2147483646), int32(0))
	a = m.M
	c = br
	goto M
K:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(J)+85)))
	if bo&8 == 0 {
		goto q
	}
	bp = *(*int32)(unsafe.Add(a, uint32(J)+28))
	ae = bp
	goto L
O:
	if 1073741823 < L {
		e = i
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		aF = N
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		e = i
		goto a
	}
	aF = aE
T:
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		e = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = i
	goto a
Q:
	bz = m.G5
	bA = m.Env.PyObject_SetAttr(m, d, as, bz)
	a = m.M
	au = bA
	goto R
S:
	bB = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[62])))
	bC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bC)+76))
	if aw == 0 {
		goto U
	}
	bD = m.T0[aw].(func(*base.Module, int32, int32, int32) int32)(m, d, av, I)
	a = m.M
	ax = bD
V:
	if 0 <= ax {
		goto W
	}
	e = 495
	goto a
U:
	bE = m.Env.PyObject_SetAttr(m, d, av, I)
	a = m.M
	ax = bE
	goto V
W:
	bF = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[63])))
	bG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bG)+76))
	if az == 0 {
		goto X
	}
	bH = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, d, ay, h)
	a = m.M
	aA = bH
Y:
	if 0 <= aA {
		goto Z
	}
	e = 496
	goto a
X:
	bI = m.Env.PyObject_SetAttr(m, d, ay, h)
	a = m.M
	aA = bI
	goto Y
Z:
	aB = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < aC {
		j = aB
		goto p
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = aC + 1
	j = aD
	goto p
}
func Fn4303(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, a1, b, a2, B, C, L, a3, a4, j, w, a5, a6, a7, x, N int32
	var c, a8, O, a9, P, ba, y, bb, bc, bd, Q, R, be, q, S, T int32
	var bf, U, bg, D, bh, s, V, W, bi, bj, bk, X, g, bl, bm, E int32
	var F, Y, Z, aa, ab, ac, t, r, ad, ae, d, af, ag, ah, ai, G int32
	var aj, bn, ak, bo, al, bp, bq, f, H, br, am, bs, an, bt, bu, h int32
	var bv, ao, bw, ap, bx, by, k, bz, l, aq, bA, bB, i, ar, as, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, bC, aD, bD, aE, bE, bF, aF int32
	var z, aG, bG, aH, bH, aI, bI, bJ, I, aJ, aK, n, o, p, aL, J int32
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, e, aX, u, A, aY int32
	var aZ, a0, v int32
	var bK int64
	_, _ = a7, bd
	K = 0
	a1 = m.G0
	b = a1 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	a2 = m.G1
	bK = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bK
	if l3 == K {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto b
	}
	if B == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 74936
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 122975
	bb = m.G10
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, y+122397, b)
	a = m.M
b:
	a0 = m.G1
	Fn3995(m, a0+74890, 498, a0+2258)
	a = m.M
	v = 0
c:
	m.G0 = b + 80
	return v
m:
	if q != 0 {
		goto A
	}
	e = 500
a:
	aX = m.G1
	Fn3995(m, aX+74890, e, aX+2258)
	a = m.M
	u = 0
B:
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A == 0 {
		v = u
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aY {
		v = u
		goto c
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aZ
	if aZ != 0 {
		v = u
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	v = u
	goto c
C:
	be = m.Env.PyObject_GetAttr(m, c, O)
	a = m.M
	q = be
	goto m
D:
	if j == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
e:
	a8 = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[61])))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = *(*int32)(unsafe.Add(a, uint32(a9)+72))
	if P == 0 {
		goto C
	}
	ba = m.T0[P].(func(*base.Module, int32, int32) int32)(m, c, O)
	a = m.M
	q = ba
	goto m
k:
	if l2 != 1 {
		goto z
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < N {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = N + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	c = x
	goto e
l:
	a3 = m.G1
	a4 = Fn4207(m, l3, l1+l2<<2, b+64, b+60, l2, B, a3+74936)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a4 < 0 {
		goto D
	}
	if l2 != 0 {
		c = j
		goto e
	}
	if j != 0 {
		c = j
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 74936
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 122975
	a5 = m.G10
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, w+122397, b+32)
	a = m.M
	goto b
y:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < L {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = L + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto l
A:
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < S {
		goto n
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = T
	if T != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	bf = m.G5
	if q != bf {
		goto d
	}
	U = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[65])))
	D = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[66])))
	bh = *(*int32)(unsafe.Add(a, uint32(D)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bg, D, bh)
	a = m.M
	if s == 0 {
		goto G
	}
	V = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < V {
		g = s
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = V + 1
	g = s
o:
	bl = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bm = m.G43
	if bl == bm {
		goto H
	}
	ac = b + 68
	t = g
	r = 0
	ad = -2147483648
I:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	d = Fn3987(m, t, ac, ad)
	a = m.M
	if r == ae {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		goto f
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ag
	if ag != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	ah = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ah {
		goto p
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ai
	if ai != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
p:
	G = 501
	if d == 0 {
		e = G
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aj + 1
J:
	bn = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[62])))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if al == 0 {
		goto K
	}
	bp = m.T0[al].(func(*base.Module, int32, int32) int32)(m, c, ak)
	a = m.M
	f = bp
L:
	H = 0
	if f != 0 {
		goto M
	}
	n = H
	o = 0
	p = 502
g:
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aL {
		goto h
	}
	J = aL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		aN = J
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aM {
		goto h
	}
	aN = aM
N:
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	if o == 0 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aP {
		goto i
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aQ
	if aQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
i:
	if f == 0 {
		goto j
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aR {
		goto j
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aS
	if aS != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if n == 0 {
		e = p
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aT {
		e = p
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aU
	if aU != 0 {
		e = p
		goto a
	}
	aV = n
	aW = p
O:
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	e = aW
	goto a
P:
	n = k
	o = h
	p = 501
	goto g
Q:
	if 1073741823 < z {
		e = G
		goto a
	}
	aJ = z + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aJ
	aK = 501
	if aJ == 0 {
		aV = i
		aW = aK
		goto O
	}
	e = aK
	goto a
d:
	bG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[61])))
	bH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(bH)+72))
	if aI == 0 {
		goto R
	}
	bI = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, c, aH)
	a = m.M
	I = bI
S:
	if I != 0 {
		u = I
		goto B
	}
	e = 507
	goto a
G:
	W = m.Env.PyErr_Occurred(m)
	a = m.M
	if W == 0 {
		goto q
	}
	bi = m.G11
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_GivenExceptionMatches(m, W, bj)
	a = m.M
	if bk != 0 {
		goto T
	}
	e = 501
	goto a
q:
	X = Fn3998(m, D)
	a = m.M
	if X != 0 {
		g = X
		goto o
	}
	e = 501
	goto a
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
H:
	E = *(*int32)(unsafe.Add(a, uint32(g)+8))
	F = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
U:
	Z = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Z {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Z + 1
V:
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		goto r
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	ac = b + 64
	t = E
	r = F
	ad = 1
	goto I
K:
	bq = m.Env.PyObject_GetAttr(m, c, ak)
	a = m.M
	f = bq
	goto L
M:
	br = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[63])))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bs)+72))
	if an == 0 {
		goto W
	}
	bt = m.T0[an].(func(*base.Module, int32, int32) int32)(m, c, am)
	a = m.M
	h = bt
X:
	if h != 0 {
		goto Y
	}
	n = H
	o = 0
	p = 503
	goto g
W:
	bu = m.Env.PyObject_GetAttr(m, c, am)
	a = m.M
	h = bu
	goto X
Y:
	bv = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[67])))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bw)+72))
	if ap == 0 {
		goto Z
	}
	bx = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, c, ao)
	a = m.M
	k = bx
aa:
	if k != 0 {
		goto ab
	}
	n = H
	o = h
	p = 504
	goto g
Z:
	by = m.Env.PyObject_GetAttr(m, c, ao)
	a = m.M
	k = by
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bz = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[59])))
	if l == 0 {
		goto P
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aq {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aq + 1
ac:
	bA = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[68])))
	i = m.Env.PyObject_VectorcallMethod(m, bB, b+64, int32(-2147483646), l)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto s
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto t
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = au
	if au != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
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
	ax = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ax {
		goto v
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ay
	if ay != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	az = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < az {
		goto w
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aA
	if aA != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
w:
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aB {
		goto x
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	if aC != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	if i == 0 {
		e = G
		goto a
	}
	bC = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[61])))
	bD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(bD)+76))
	if aE == 0 {
		goto ad
	}
	bE = m.T0[aE].(func(*base.Module, int32, int32, int32) int32)(m, c, aD, i)
	a = m.M
	aF = bE
ae:
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if aF < 0 {
		goto Q
	}
	if 1073741823 < z {
		goto d
	}
	aG = z + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aG
	if aG != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto d
ad:
	bF = m.Env.PyObject_SetAttr(m, c, aD, i)
	a = m.M
	aF = bF
	goto ae
R:
	bJ = m.Env.PyObject_GetAttr(m, c, aH)
	a = m.M
	I = bJ
	goto S
}
func Fn7539(m *base.Module) int32 {
	a := m.M
	var ag, b, D, c, g, ah, ai, aj, ak, al, am, an, E, n, ao, ap int32
	var aq, ar, as, F, d, at, au, av, aw, ax, ay, az, aA, aB, G, o int32
	var aC, aD, aE, aF, aG, H, l, aH, aI, aJ, aK, aL, aM, I, p, aN int32
	var aO, aP, aQ, aR, J, q, aS, aT, aU, aV, aW, K, h, aX, aY, aZ int32
	var a0, a1, a2, a3, L, r, a4, a5, a6, a7, a8, N, i, a9, ba, bb int32
	var bc, bd, be, bf, O, s, bg, bh, bi, bj, bk, P, t, bl, bm, bn int32
	var bo, bp, Q, j, bq, br, bs, bt, bu, bv, R, u, bw, bx, by, bz int32
	var bA, S, v, bB, bC, bD, bE, bF, T, e, bG, bH, bI, bJ, bK, bL int32
	var bM, bN, U, w, bO, bP, bQ, bR, bS, V, f, bT, bU, bV, bW, bX int32
	var bY, bZ, b0, W, x, b1, b2, b3, b4, b5, X, y, b6, b7, b8, b9 int32
	var ca, Y, k, cb, cc, cd, ce, cf, cg, Z, z, ch, ci, cj, ck, cl int32
	var aa, ab, ac, B, ad, C, ae, af, A int32
	var cm, cn int64
	ag = m.G0
	b = ag - 128
	m.G0 = b
	D = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		A = D
		goto b
	}
	g = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[73])))
	am = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[74])))
	an = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[75])))
	E = Fn7556(m, b+92, b+96, al, am, an, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[76]))) = E
	if E == 0 {
		goto a
	}
	n = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[73])))
	ar = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[78])))
	as = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[79])))
	F = Fn7556(m, b+88, b+96, aq, ar, as, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[80]))) = F
	if F == 0 {
		goto a
	}
	d = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = at
	au = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = au
	av = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[73])))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[86])))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[87])))
	G = Fn7556(m, b+84, b+96, az, aA, aB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[88]))) = G
	if G == 0 {
		goto a
	}
	o = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[73])))
	aF = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[78])))
	aG = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[79])))
	H = Fn7556(m, b+80, b+96, aE, aF, aG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[90]))) = H
	if H == 0 {
		goto a
	}
	l = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[73])))
	aL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[92])))
	aM = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[93])))
	I = Fn7556(m, b+76, b+96, aK, aL, aM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[94]))) = I
	if I == 0 {
		goto a
	}
	p = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[73])))
	aQ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[96])))
	aR = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[97])))
	J = Fn7556(m, b+72, b+96, aP, aQ, aR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[98]))) = J
	if J == 0 {
		goto a
	}
	q = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[73])))
	aV = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[100])))
	aW = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[101])))
	K = Fn7556(m, b+68, b+96, aU, aV, aW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[102]))) = K
	if K == 0 {
		goto a
	}
	h = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[73])))
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[104])))
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[105])))
	L = Fn7556(m, b+64, b+96, a1, a2, a3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[106]))) = L
	if L == 0 {
		goto a
	}
	r = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[73])))
	a7 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[108])))
	a8 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[109])))
	N = Fn7556(m, b+60, b+96, a6, a7, a8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[110]))) = N
	if N == 0 {
		goto a
	}
	i = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[73])))
	be = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[114])))
	bf = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[115])))
	O = Fn7556(m, b+56, b+96, bd, be, bf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[116]))) = O
	if O == 0 {
		goto a
	}
	s = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[73])))
	bj = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[96])))
	bk = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[118])))
	P = Fn7556(m, b+52, b+96, bi, bj, bk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[119]))) = P
	if P == 0 {
		goto a
	}
	t = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[73])))
	bo = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[121])))
	bp = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[122])))
	Q = Fn7556(m, b+48, b+96, bn, bo, bp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[123]))) = Q
	if Q == 0 {
		goto a
	}
	j = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bq
	cm = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = cm
	br = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[73])))
	bu = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[127])))
	bv = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[128])))
	R = Fn7556(m, b+44, b+96, bt, bu, bv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[129]))) = R
	if R == 0 {
		goto a
	}
	u = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[73])))
	bz = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[131])))
	bA = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[132])))
	S = Fn7556(m, b+40, b+96, by, bz, bA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[133]))) = S
	if S == 0 {
		goto a
	}
	v = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[73])))
	bE = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[100])))
	bF = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[135])))
	T = Fn7556(m, b+36, b+96, bD, bE, bF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[136]))) = T
	if T == 0 {
		goto a
	}
	e = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[73])))
	bM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[138])))
	bN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[139])))
	U = Fn7556(m, b+32, b+96, bL, bM, bN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[140]))) = U
	if U == 0 {
		goto a
	}
	w = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[73])))
	bR = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[108])))
	bS = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[142])))
	V = Fn7556(m, b+28, b+96, bQ, bR, bS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[143]))) = V
	if V == 0 {
		goto a
	}
	f = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[73])))
	bZ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[114])))
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[146])))
	W = Fn7556(m, b+24, b+96, bY, bZ, b0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[147]))) = W
	if W == 0 {
		goto a
	}
	x = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[73])))
	b4 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[96])))
	b5 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[118])))
	X = Fn7556(m, b+20, b+96, b3, b4, b5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[149]))) = X
	if X == 0 {
		goto a
	}
	y = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[73])))
	b9 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[121])))
	ca = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[122])))
	Y = Fn7556(m, b+16, b+96, b8, b9, ca, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[151]))) = Y
	if Y == 0 {
		goto a
	}
	k = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cb
	cn = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = cn
	cc = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[73])))
	cf = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[127])))
	cg = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[128])))
	Z = Fn7556(m, b+12, b+96, ce, cf, cg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[153]))) = Z
	if Z == 0 {
		goto a
	}
	z = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[73])))
	ck = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[131])))
	cl = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[132])))
	aa = Fn7556(m, b+8, b+96, cj, ck, cl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[155]))) = aa
	if aa == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		A = 0
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	B = 0
	if ac == B {
		af = B
		goto c
	}
	A = B
b:
	m.G0 = b + 128
	return A
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	A = af
	goto b
a:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		A = D
		goto b
	}
	C = -1
	ae = ad + C
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		A = C
		goto b
	}
	af = C
	goto c
}
func Fn7913(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, bh, b, bi, S, T, ab, bj, bk, l, F, bl, bm, bn, G, ac int32
	var i, ad, g, ae, H, bo, bp, bq, af, ag, br, ah, bs, ai, bt, bu int32
	var e, aj, bv, bw, ak, al, am, an, ao, I, bx, ap, by, J, U, K int32
	var L, aq, N, d, z, h, f, bz, bA, ar, bB, V, as, W, at, X int32
	var au, Y, av, aw, bC, bD, bE, ax, ay, bF, az, bG, aA, bH, bI, aB int32
	var aC, aD, aE, y, c, aF, aG, aH, bJ, Z, bK, A, aI, aJ, bL, bM int32
	var bN, aK, n, aL, aM, aN, bO, aO, bP, aP, bQ, bR, o, bS, aQ, aR int32
	var bT, aS, bU, aT, bV, bW, j, aU, aV, aW, bX, bY, bZ, b0, b1, b2 int32
	var b3, aX, b4, aY, aZ, a0, O, a1, b5, b6, p, q, r, s, a2, a3 int32
	var B, C, D, t, u, v, a4, a5, P, Q, a6, a7, a8, a9, w, x int32
	var ba, bb, bc, bd, k, R, be, bf, bg, E int32
	var b7 int64
	_, _, _ = bn, bq, b1
	aa = 0
	bh = m.G0
	b = bh - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aa
	bi = m.G1
	b7 = *(*int64)(unsafe.Add(a, uint32(bi)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b7
	if l3 == aa {
		goto n
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S < 0 {
		goto a
	}
	if S == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H + 98296
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = H + 122975
	bo = m.G10
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, H+122397, b+16)
	a = m.M
a:
	bg = m.G1
	Fn7739(m, bg+98091, 130, bg+2604)
	a = m.M
	E = 0
e:
	m.G0 = b + 96
	return E
b:
	R = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if R == 0 {
		E = k
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < be {
		E = k
		goto e
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bf
	if bf != 0 {
		E = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	E = k
	goto e
D:
	br = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[157])))
	bs = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bs)+72))
	if ai == 0 {
		goto E
	}
	bt = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, i, ah)
	a = m.M
	e = bt
F:
	if e != 0 {
		goto G
	}
	a7 = 132
	a8 = 0
H:
	a9 = m.G1
	Fn7739(m, a9+98091, a7, a9+2604)
	a = m.M
	w = a8
	x = 0
h:
	ba = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ba {
		goto p
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bb
	if bb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	if w == 0 {
		k = x
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bc {
		k = x
		goto b
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bd
	if bd != 0 {
		k = x
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	k = x
	goto b
I:
	if l == 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	if ag != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto a
i:
	ad = 0
	g = m.Env.PyList_New(m, ad)
	a = m.M
	if g != 0 {
		goto D
	}
	ae = m.G1
	Fn7739(m, ae+98091, 131, ae+2604)
	a = m.M
	k = ad
	goto b
n:
	if l2 != 1 {
		goto C
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ac {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ac + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = G
	i = G
	goto i
o:
	bj = m.G1
	bk = Fn7877(m, l3, l1+l2<<2, b+80, b+92, l2, S, bj+98296)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bk < 0 {
		goto I
	}
	if l2 != 0 {
		i = l
		goto i
	}
	if l != 0 {
		i = l
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = F + 98296
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F + 122975
	bl = m.G10
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, F+122397, b+48)
	a = m.M
	goto a
B:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ab {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ab + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = T
	goto o
E:
	bu = m.Env.PyObject_GetAttr(m, i, ah)
	a = m.M
	e = bu
	goto F
G:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bv = m.G20
	if aj == bv {
		goto L
	}
	bw = m.G21
	if aj != bw {
		goto M
	}
L:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if ak <= 1073741823 {
		goto N
	}
	N = 0
	d = e
	z = 0
j:
	h = N
	f = 0
c:
	if z != 0 {
		goto O
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bA = m.G20
	ar = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bz != bA {
		goto P
	}
	if ar <= h {
		goto f
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	V = *(*int32)(unsafe.Add(a, uint32(bB+h<<2)))
	as = *(*int32)(unsafe.Add(a, uint32(V)))
	if as < 1073741824 {
		X = V
		au = as
		goto q
	}
	Y = V
r:
	y = h + 1
	c = Y
Q:
	if f == 0 {
		goto k
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aF {
		goto k
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	if aG != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	aH = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[158])))
	Z = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[159])))
	bK = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, bJ, Z, bK)
	a = m.M
	if A == 0 {
		goto R
	}
	aI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aI {
		n = A
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aI + 1
	n = A
s:
	aL = m.Env.PyObject_IsInstance(m, c, n)
	a = m.M
	if aL != -1 {
		goto S
	}
	p = 133
	q = c
	r = n
	s = d
g:
	a2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a2 {
		B = p
		C = q
		D = s
		goto l
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a3
	if a3 != 0 {
		B = p
		C = q
		D = s
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	B = p
	C = q
	D = s
l:
	if D != 0 {
		t = B
		u = C
		v = D
		goto d
	}
	P = B
	Q = C
m:
	a6 = m.G1
	Fn7739(m, a6+98091, P, a6+2604)
	a = m.M
	w = Q
	x = 0
	goto h
d:
	a4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a4 {
		P = t
		Q = u
		goto m
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a5
	if a5 != 0 {
		P = t
		Q = u
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	P = t
	Q = u
	goto m
t:
	t = 133
	u = c
	v = d
	goto d
u:
	if 1073741823 < U {
		N = J
		d = K
		z = L
		goto j
	}
	aq = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	if aq != 0 {
		N = J
		d = K
		z = L
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	N = J
	d = K
	z = L
	goto j
M:
	an = 132
	ao = 0
	I = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if I != 0 {
		goto T
	}
	p = an
	q = ao
	r = e
	s = 0
	goto g
N:
	al = ak + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	am = 0
	J = am
	U = al
	K = e
	L = am
	goto u
T:
	bx = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bx)+112))
	if ap == 0 {
		p = an
		q = ao
		r = e
		s = I
		goto g
	}
	by = *(*int32)(unsafe.Add(a, uint32(e)))
	J = -1
	U = by
	K = I
	L = ap
	goto u
v:
	p = 135
	q = c
	r = j
	s = d
	goto g
w:
	B = 137
	C = c
	D = d
	goto l
f:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		goto x
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	bF = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[157])))
	bG = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bG)+76))
	if aA == 0 {
		goto U
	}
	bH = m.T0[aA].(func(*base.Module, int32, int32, int32) int32)(m, i, az, g)
	a = m.M
	aB = bH
V:
	if 0 <= aB {
		goto W
	}
	a7 = 139
	a8 = f
	goto H
O:
	av = m.T0[z].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if av != 0 {
		y = h
		c = av
		goto Q
	}
	aw = m.Env.PyErr_Occurred(m)
	a = m.M
	if aw == 0 {
		goto f
	}
	bC = m.G22
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = Fn7775(m, aw, bD)
	a = m.M
	if bE != 0 {
		goto X
	}
	t = 132
	u = f
	v = d
	goto d
q:
	*(*int32)(unsafe.Add(a, uint32(X))) = au + 1
	Y = X
	goto r
P:
	if ar <= h {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(d+16+h<<2)))
	at = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < at {
		Y = W
		goto r
	}
	X = W
	au = at
	goto q
X:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
U:
	bI = m.Env.PyObject_SetAttr(m, i, az, g)
	a = m.M
	aB = bI
	goto V
W:
	aC = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < aD {
		w = f
		x = aC
		goto h
	}
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(aE))) = aD + 1
	w = f
	x = aE
	goto h
R:
	aJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aJ == 0 {
		goto Y
	}
	bL = m.G11
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_GivenExceptionMatches(m, aJ, bM)
	a = m.M
	if bN == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Y:
	aK = Fn7742(m, Z)
	a = m.M
	if aK == 0 {
		goto t
	}
	n = aK
	goto s
S:
	aM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aM {
		goto y
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aN
	if aN != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
y:
	if aL == 0 {
		goto Z
	}
	bO = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[157])))
	bP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(bP)+72))
	if aP == 0 {
		goto aa
	}
	bQ = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, c, aO)
	a = m.M
	o = bQ
ab:
	if o != 0 {
		goto ac
	}
	t = 134
	u = c
	v = d
	goto d
Z:
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	O = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if a0 <= O {
		goto z
	}
	if O <= a0>>1 {
		goto z
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a1 + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = O + 1
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b5+O<<2))) = c
	h = y
	f = c
	goto c
aa:
	bR = m.Env.PyObject_GetAttr(m, c, aO)
	a = m.M
	o = bR
	goto ab
ac:
	bS = m.Env.PyList_Extend(m, g, o)
	a = m.M
	if bS == -1 {
		p = 134
		q = c
		r = o
		s = d
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aQ {
		goto A
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aR
	if aR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
A:
	bT = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[157])))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(bU)+72))
	if aT == 0 {
		goto ae
	}
	bV = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, c, aS)
	a = m.M
	j = bV
af:
	if j != 0 {
		goto ag
	}
	t = 135
	u = c
	v = d
	goto d
ae:
	bW = m.Env.PyObject_GetAttr(m, c, aS)
	a = m.M
	j = bW
	goto af
ag:
	aU = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+56))
	if aV == 0 {
		goto ah
	}
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	if aW != 0 {
		goto ai
	}
ah:
	bX = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = bX
	bY = m.G1
	bZ = m.G10
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_Format(m, b0, bY+49538, b)
	a = m.M
	goto v
ai:
	b2 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[160])))
	aX = 0
	b4 = m.T0[aW].(func(*base.Module, int32, int32, int32) int32)(m, j, b3, aX)
	a = m.M
	if b4 < aX {
		goto v
	}
	aY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aY {
		h = y
		f = c
		goto c
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aZ
	if aZ != 0 {
		h = y
		f = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	h = y
	f = c
	goto c
z:
	b6 = m.Env.PyList_Append(m, g, c)
	a = m.M
	if b6 != -1 {
		h = y
		f = c
		goto c
	}
	goto w
	goto w
}
func Fn9164(m *base.Module, l0 int32) {
	a := m.M
	var bd, be, bf, bg, bh, bi, bj, b, P, Q, c, R, S, d, T, U int32
	var e, V, W, f, X, Y, g, Z, aa, h, ab, ac, i, ad, ae, j int32
	var af, ag, k, ah, ai, l, aj, ak, n, al, am, o, an, ao, p, ap int32
	var aq, q, ar, as, r, at, au, s, av, aw, t, ax, ay, u, az, aA int32
	var v, aB, aC, w, aD, aE, x, aF, aG, y, aH, aI, z, aJ, aK, A int32
	var aL, aM, B, aN, aO, C, aP, aQ, D, aR, aS, E, aT, aU, F, aV int32
	var aW, G, aX, aY, H, aZ, a0, I, a1, a2, J, a3, a4, K, a5, a6 int32
	var L, a7, a8, N, a9, ba, bk, bb, O, bl, bc, bm int32
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+196))
	if be == 0 {
		goto a
	}
	bf = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if bf != 0 {
		goto a
	}
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+24))
	if bi != bg+5583 {
		goto a
	}
	bj = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if bj != 0 {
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
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < P {
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	if Q != 0 {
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
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto c
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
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
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		goto d
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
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
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < V {
		goto e
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	if W != 0 {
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
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto f
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Y
	if Y != 0 {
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
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Z {
		goto g
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	if aa != 0 {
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
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto h
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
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
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		goto i
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	if ae != 0 {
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
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < af {
		goto j
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ag
	if ag != 0 {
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
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ah {
		goto k
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ai
	if ai != 0 {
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
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aj {
		goto l
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ak
	if ak != 0 {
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
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		goto m
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = am
	if am != 0 {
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
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < an {
		goto n
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ao
	if ao != 0 {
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
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ap {
		goto o
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aq
	if aq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if q == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ar {
		goto p
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = as
	if as != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if r == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < at {
		goto q
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = au
	if au != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if s == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto r
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if t == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		goto s
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if u == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 0
	az = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < az {
		goto t
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aA
	if aA != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if v == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aB {
		goto u
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aC
	if aC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if w == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 0
	aD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aD {
		goto v
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aE
	if aE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if x == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 0
	aF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aF {
		goto w
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aG
	if aG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
w:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if y == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 0
	aH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aH {
		goto x
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aI
	if aI != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
x:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if z == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aJ {
		goto y
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aK
	if aK != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
y:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if A == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = 0
	aL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aL {
		goto z
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aM
	if aM != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
z:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if B == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 0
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
	C = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if C == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 0
	aP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aP {
		goto B
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aQ
	if aQ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
B:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if D == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = 0
	aR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aR {
		goto C
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aS
	if aS != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
C:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if E == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 0
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aT {
		goto D
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aU
	if aU != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
D:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if F == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = 0
	aV = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aV {
		goto E
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aW
	if aW != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
E:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if G == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = 0
	aX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aX {
		goto F
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aY
	if aY != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
F:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if H == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aZ {
		goto G
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a0
	if a0 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
G:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if I == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a1 {
		goto H
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a2
	if a2 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
H:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if J == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a3 {
		goto I
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a4
	if a4 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
I:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if K == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a5 {
		goto J
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a6
	if a6 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
J:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if L == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a7 {
		goto K
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = a8
	if a8 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
K:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if N == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a9 {
		goto L
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ba
	if ba != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
L:
	bk = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[161])))
	if 7 < O {
		goto N
	}
	bl = *(*int32)(unsafe.Add(a, uint32(bb)+16))
	if bl != 168 {
		goto N
	}
	bc = m.G1
	*(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[161]))) = O + 1
	*(*int32)(unsafe.Add(a, uint32(bc+952004+O<<2)+uint32(_consts[162]))) = l0
	return
M:
	return
N:
	bm = *(*int32)(unsafe.Add(a, uint32(bb)+160))
	m.T0[bm].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto M
}
func Fn9446(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bb, b, r, bc, J, K, Z, L, aa, N, ab, O, bd, be, ac, bf int32
	var ad, bg, ae, j, af, bh, ag, bi, ah, k, ai, bj, aj, bk, ak, l int32
	var bl, P, bm, Q, bn, R, al, S, am, T, an, bo, i, bp, ao, bq int32
	var ap, br, s, t, bs, bt, bu, f, g, h, aq, u, U, V, W, ar int32
	var bv, as, at, d, bw, bx, au, av, aw, ax, c, ay, az, aA, aB, aC int32
	var aD, by, n, bz, bA, bB, bC, bD, v, aE, aF, o, aG, aH, aI, aJ int32
	var aK, aL, e, w, aM, aN, x, aO, aP, y, aQ, aR, z, aS, aT, A int32
	var aU, aV, B, aW, aX, X, C, bE, bF, bG, D, aY, aZ, E, a0, a1 int32
	var F, a2, a3, G, a4, a5, H, a6, a7, I, a8, a9, ba, p int32
	var Y, bH, bI, bJ, q int64
	_, _, _ = bu, bw, bG
	bb = m.G0
	b = bb - 128
	m.G0 = b
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Y
	r = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bc
	bH = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bJ
	if l3 == 0 {
		goto r
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto e
	}
	if J == 0 {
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
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 17721
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 30144
	bs = m.G10
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, t+122397, b)
	a = m.M
b:
	E = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if E == 0 {
		goto f
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a0 {
		goto f
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a1
	if a1 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
f:
	F = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if F == 0 {
		goto g
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a2 {
		goto g
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a3
	if a3 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
g:
	G = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if G == 0 {
		goto h
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a4 {
		goto h
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a5
	if a5 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
h:
	H = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if H == 0 {
		goto i
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a6 {
		goto i
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a7
	if a7 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
i:
	I = *(*int32)(unsafe.Add(a, uint32(b)+116))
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
	Fn8947(m, ba+17687, 1685, ba+918)
	a = m.M
	p = 0
c:
	m.G0 = b + 128
	return p
e:
	D = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if D == 0 {
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aY {
		goto b
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aZ
	if aZ != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 17721
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 30144
	bE = m.G10
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_Format(m, bF, C+122397, b+32)
	a = m.M
	goto e
a:
	aq = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[167])))
	U = *(*int32)(unsafe.Add(a, uint32(b)+104))
	V = *(*int32)(unsafe.Add(a, uint32(b)+100))
	W = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[168])))
	if ar < 1 {
		goto v
	}
	bv = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if bv != 40 {
		goto v
	}
	as = m.G1
	at = ar + -1
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[168]))) = at
	d = *(*int32)(unsafe.Add(a, uint32(as+952004+at<<2)+uint32(_consts[169])))
	q = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(d))) = q
	bw = m.Env.PyObject_Init(m, d, u)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	c = d
A:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = W
	ay = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ay {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ay + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = V
	az = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < az {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = az + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = U
	aA = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aA {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aA + 1
D:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aB {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aB + 1
E:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = h
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aC {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aC + 1
F:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aD {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aD + 1
G:
	by = m.G2
	n = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[170])))
	bA = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[171])))
	bB = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[172])))
	bC = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[173])))
	bD = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[174])))
	v = Fn9271(m, bz, by+5635, bA, c, bB, bC, bD)
	a = m.M
	if v == 0 {
		o = c
		goto l
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		e = v
		goto d
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF == 0 {
		aK = v
		aL = c
		goto w
	}
	e = v
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if w == 0 {
		goto m
	}
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aM {
		goto m
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aN
	if aN != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
m:
	x = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if x == 0 {
		goto n
	}
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aO {
		goto n
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aP
	if aP != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
n:
	y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if y == 0 {
		goto o
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aQ {
		goto o
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aR
	if aR != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if z == 0 {
		goto p
	}
	aS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aS {
		goto p
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aT
	if aT != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
p:
	A = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if A == 0 {
		goto q
	}
	aU = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aU {
		goto q
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aV
	if aV != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
q:
	B = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if B == 0 {
		p = e
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aW {
		p = e
		goto c
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aX
	if aX != 0 {
		p = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	p = e
	goto c
r:
	if l2 != 3 {
		goto z
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < al {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = al + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < am {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = am + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	an = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < an {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = an + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	bo = m.G5
	i = *(*int32)(unsafe.Add(a, uint32(bo)))
	if i < 1073741824 {
		goto K
	}
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bp
L:
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bq
x:
	s = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = s
	f = s
	g = s
	h = s
	goto a
s:
	O = 0
	bd = m.G1
	be = Fn9245(m, l3, l1+l2<<2, b+64, O, b+96, l2, J, bd+17721, O)
	a = m.M
	if be < O {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ac != 0 {
		j = ac
		goto M
	}
	bf = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ad {
		goto N
	}
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(bg))) = ad + 1
N:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ae
	j = ae
M:
	af = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if af != 0 {
		k = af
		goto O
	}
	bh = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ag {
		goto P
	}
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(bi))) = ag + 1
P:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ah
	k = ah
O:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ai != 0 {
		l = ai
		goto Q
	}
	bj = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < aj {
		goto R
	}
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(bk))) = aj + 1
R:
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ak
	l = ak
Q:
	if 2 < uint32(l2) {
		f = l
		g = j
		h = k
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bl != 0 {
		goto S
	}
	X = l2
	goto k
t:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ab {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ab + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = N
	goto s
u:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aa {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aa + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = L
	goto t
y:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Z {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Z + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = K
	goto u
S:
	P = l2 + 1
	if P == 3 {
		f = l
		g = j
		h = k
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b+96+P<<2)))
	if bm == 0 {
		X = P
		goto k
	}
	Q = l2 + 2
	if Q == 3 {
		f = l
		g = j
		h = k
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b+96+Q<<2)))
	if bn == 0 {
		X = Q
		goto k
	}
	f = l
	g = j
	h = k
	goto a
W:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(ap))) = i + 2
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ap
	if 1073741821 < i {
		goto x
	}
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(br))) = i + 3
	goto x
K:
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(ao))) = i + 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ao
	if i != 1073741823 {
		goto W
	}
	goto L
w:
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	e = aK
	goto d
l:
	aG = m.G1
	Fn8947(m, aG+17687, 1685, aG+918)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aH {
		e = 0
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aI
	aJ = 0
	if aI != 0 {
		e = aJ
		goto d
	}
	aK = aJ
	aL = o
	goto w
v:
	bx = *(*int32)(unsafe.Add(a, uint32(u)+152))
	au = m.T0[bx].(func(*base.Module, int32, int32) int32)(m, u, 0)
	a = m.M
	if au != 0 {
		c = au
		goto A
	}
	av = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aw {
		o = av
		goto l
	}
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(ax))) = aw + 1
	o = ax
	goto l
}
func Fn11210(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a6, b, Z, a7, t, aa, G, ab, H, ac, a8, a9, I, ad, J, ae int32
	var u, ba, bb, bc, bd, be, af, K, L, ag, bf, ah, ai, N, j, k int32
	var bg, bh, bi, bj, aj, h, f, O, bk, bl, bm, bn, v, bo, bp, bq int32
	var br, bs, bt, ak, bu, al, bv, bw, d, P, bx, am, an, by, bz, bA int32
	var bB, bC, bD, bE, bF, bG, bH, bI, w, bJ, x, Q, ao, g, bK, bL int32
	var n, y, ap, bM, bN, o, aq, ar, as, at, au, av, aw, ax, ay, az int32
	var aA, aB, aC, bO, aD, bP, aE, bQ, bR, c, R, aF, l, aG, bS, bT int32
	var z, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, S, T, U int32
	var aT, V, aU, W, aV, X, Y, e, aW, bU, A, B, p, q, aX, aY int32
	var i, C, aZ, a0, r, D, bV, bW, bX, E, a1, a2, F, a3, a4, a5 int32
	var s int32
	var bY int64
	_, _ = bc, bX
	a6 = m.G0
	b = a6 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	Z = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a7
	bY = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bY
	if l3 == 0 {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto c
	}
	if t == 0 {
		goto l
	}
	aa = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto m
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 70159
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 30144
	ba = m.G10
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, u+122397, b)
	a = m.M
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F == 0 {
		goto g
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a3 {
		goto g
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a4
	if a4 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
g:
	a5 = m.G1
	Fn11106(m, a5+69945, 211, a5+2201)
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
	a1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a1 {
		goto d
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a2
	if a2 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 70159
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 30144
	bV = m.G10
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, D+122397, b+32)
	a = m.M
	goto c
E:
	r = j + 2
	goto b
F:
	r = j + 3
	goto b
f:
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	O = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(O)+84))
	bl = m.G38
	if O == bl {
		goto h
	}
	if bk&134217728 != 0 {
		goto h
	}
	bm = m.G38
	bn = m.Env.PyType_IsSubtype(m, O, bm)
	a = m.M
	if bn != 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bo = m.G82
	if v != bo {
		goto G
	}
h:
	bp = m.G31
	if f == bp {
		goto n
	}
	bq = m.G30
	if f == bq {
		goto n
	}
	br = m.G5
	if f != br {
		goto H
	}
n:
	bs = m.G31
	az = base.B2i32(f == bs)
I:
	if az != 0 {
		goto J
	}
	aA = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aB {
		A = aA
		B = h
		goto o
	}
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB + 1
	A = aC
	B = h
o:
	if B == 0 {
		i = A
		goto i
	}
	p = A
	q = B
p:
	aX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aX {
		i = p
		goto i
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aY
	if aY != 0 {
		i = p
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	i = p
i:
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == 0 {
		s = i
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aZ {
		s = i
		goto e
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a0
	if a0 != 0 {
		s = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	s = i
	goto e
q:
	af = (2 - l2) & 3
	if af == 0 {
		N = l2
		goto K
	}
	K = l2
	L = b + 72 + l2<<2
	ag = af
L:
	bf = *(*int32)(unsafe.Add(a, uint32(L)))
	if bf == 0 {
		r = K
		goto b
	}
	ah = K + 1
	ai = ag + -1
	if ai != 0 {
		K = ah
		L = L + 4
		ag = ai
		goto L
	}
	N = ah
K:
	if uint32(l2+1) < 3 {
		goto f
	}
	j = N
	k = b + 72 + N<<2
M:
	bg = *(*int32)(unsafe.Add(a, uint32(k)))
	if bg == 0 {
		r = j
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bh != 0 {
		goto N
	}
	r = j + 1
	goto b
B:
	bd = m.G1
	be = Fn11177(m, l3, aa, b+56, b+72, l2, t, bd+70159)
	a = m.M
	if be < 0 {
		goto c
	}
	goto q
l:
	if l2 != 2 {
		goto D
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ad {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ad + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ae {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ae + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	goto f
m:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ac {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ac + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	a8 = m.G1
	a9 = Fn11177(m, l3, aa, b+56, b+72, l2, t, a8+70159)
	a = m.M
	if a9 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
C:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ab {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ab + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	goto m
N:
	bi = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if bi == 0 {
		goto E
	}
	bj = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if bj == 0 {
		goto F
	}
	aj = j + 4
	if aj != 2 {
		j = aj
		k = k + 16
		goto M
	}
	goto f
a:
	aW = m.G1
	Fn11106(m, aW+69945, e, aW+2201)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(b)+72))
	A = 0
	B = bU
	goto o
j:
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	e = Y
	goto a
r:
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = aV
	if aV != 0 {
		e = W
		goto a
	}
	X = V
	Y = W
	goto j
s:
	aT = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aT {
		e = U
		goto a
	}
	V = T
	aU = aT
	W = U
	goto r
S:
	if y <= 1073741823 {
		goto T
	}
	e = 218
	goto a
H:
	aw = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= aw {
		az = aw
		goto I
	}
	e = 220
	goto a
G:
	bt = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[177])))
	bu = *(*int32)(unsafe.Add(a, uint32(v)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bu)+72))
	if al == 0 {
		goto U
	}
	bv = m.T0[al].(func(*base.Module, int32, int32) int32)(m, v, ak)
	a = m.M
	d = bv
V:
	if d != 0 {
		goto W
	}
	e = 219
	goto a
U:
	bw = m.Env.PyObject_GetAttr(m, v, ak)
	a = m.M
	d = bw
	goto V
W:
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bx = m.G17
	if P != bx {
		goto X
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if am <= 1073741823 {
		goto Y
	}
	g = d
k:
	bK = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[178])))
	n = m.Env.PyUnicode_Concat(m, bL, g)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	if n == 0 {
		goto S
	}
	if 1073741823 < y {
		goto t
	}
	ap = y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ap
	if ap != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	bM = m.G10
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	o = Fn11117(m, bN, b+60, -2147483647)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aq {
		goto u
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ar
	if ar != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
u:
	as = 218
	if o == 0 {
		e = as
		goto a
	}
	Fn11178(m, o)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < at {
		e = as
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = au
	av = 218
	if au == 0 {
		X = o
		Y = av
		goto j
	}
	e = av
	goto a
v:
	if 1073741823 < Q {
		g = x
		goto k
	}
	ao = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		g = x
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = x
	goto k
X:
	by = m.G36
	if P != by {
		goto Z
	}
	bz = m.G36
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+44))
	bB = m.T0[bA].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	w = bB
w:
	if w != 0 {
		goto aa
	}
	T = d
	U = 219
	goto s
Y:
	an = am + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	x = d
	Q = an
	goto v
Z:
	bC = m.G35
	if P == bC {
		bD = m.G35
		bE = *(*int32)(unsafe.Add(a, uint32(bD)+44))
		bF = m.T0[bE].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		w = bF
		goto w
	}
	bG = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[179])))
	bI = m.Env.PyObject_Format(m, d, bH)
	a = m.M
	w = bI
	goto w
aa:
	bJ = *(*int32)(unsafe.Add(a, uint32(d)))
	x = w
	Q = bJ
	goto v
T:
	ax = y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ax
	ay = 218
	if ax != 0 {
		e = ay
		goto a
	}
	X = g
	Y = ay
	goto j
J:
	bO = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[180])))
	bP = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(bP)+72))
	if aE == 0 {
		goto ab
	}
	bQ = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, h, aD)
	a = m.M
	c = bQ
ac:
	R = 222
	if c == 0 {
		e = R
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aF + 1
ad:
	l = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if l == 0 {
		goto ae
	}
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aG {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aG + 1
af:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	bS = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	z = m.Env.PyObject_VectorcallMethod(m, bT, b+56, int32(-2147483646), int32(0))
	a = m.M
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
	if z == 0 {
		e = R
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aN {
		goto A
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aO
	if aO != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
A:
	aP = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < aQ {
		p = aP
		q = h
		goto p
	}
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(aR))) = aQ + 1
	p = aR
	q = h
	goto p
ab:
	bR = m.Env.PyObject_GetAttr(m, h, aD)
	a = m.M
	c = bR
	goto ac
ae:
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		e = R
		goto a
	}
	S = aS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		V = c
		aU = S
		W = 222
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	T = c
	U = 222
	goto s
}
func Fn11216(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a9, b, V, ba, A, W, K, X, L, Y, bb, bc, N, Z, O, aa int32
	var B, bd, be, bf, bg, bh, ab, P, Q, ac, bi, ad, ae, R, l, n int32
	var bj, bk, bl, bm, af, bn, ag, o, d, bo, ah, bp, bq, e, br, ai int32
	var bs, aj, bt, bu, c, ak, al, bv, bw, am, C, an, bx, ao, by, bz int32
	var bA, S, D, ap, aq, ar, as, bB, at, bC, au, bD, bE, f, bF, av int32
	var bG, aw, bH, bI, g, ax, ay, T, az, aA, p, i, aB, aC, aD, aE int32
	var bJ, aF, bK, aG, bL, bM, h, bN, aH, bO, aI, bP, bQ, aJ, aK, aL int32
	var aM, aN, aO, aP, aQ, aR, q, s, t, aS, aT, u, r, v, aU, aV int32
	var E, F, aW, aX, j, aY, U, aZ, w, x, a0, a1, k, G, a2, a3 int32
	var y, H, bR, bS, bT, I, a4, a5, J, a6, a7, a8, z int32
	var bU int64
	_, _ = bf, bT
	a9 = m.G0
	b = a9 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	V = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ba
	bU = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bU
	if l3 == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto c
	}
	if A == 0 {
		goto l
	}
	W = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto m
	case 2:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 60971
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 30144
	bd = m.G10
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, B+122397, b)
	a = m.M
d:
	J = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if J == 0 {
		goto h
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a6 {
		goto h
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a7
	if a7 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
h:
	a8 = m.G1
	Fn11106(m, a8+60932, 257, a8+2201)
	a = m.M
	z = 0
e:
	m.G0 = b + 80
	return z
c:
	I = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if I == 0 {
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a4 {
		goto d
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a5
	if a5 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 60971
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 30144
	bR = m.G10
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, H+122397, b+32)
	a = m.M
	goto c
D:
	y = l + 2
	goto b
E:
	y = l + 3
	goto b
f:
	bn = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[180])))
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bo = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if ah == 0 {
		goto F
	}
	bp = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, d, ag)
	a = m.M
	e = bp
G:
	if e != 0 {
		goto H
	}
	j = 259
a:
	aY = m.G1
	Fn11106(m, aY+60932, j, aY+2201)
	a = m.M
	U = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aZ == U {
		k = U
		goto i
	}
	w = U
	x = aZ
n:
	a0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a0 {
		k = w
		goto i
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a1
	if a1 != 0 {
		k = w
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	k = w
i:
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G == 0 {
		z = k
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a2 {
		z = k
		goto e
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a3
	if a3 != 0 {
		z = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	z = k
	goto e
o:
	ab = (2 - l2) & 3
	if ab == 0 {
		R = l2
		goto I
	}
	P = l2
	Q = b + 72 + l2<<2
	ac = ab
J:
	bi = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bi == 0 {
		y = P
		goto b
	}
	ad = P + 1
	ae = ac + -1
	if ae != 0 {
		P = ad
		Q = Q + 4
		ac = ae
		goto J
	}
	R = ad
I:
	if uint32(l2+1) < 3 {
		goto f
	}
	l = R
	n = b + 72 + R<<2
K:
	bj = *(*int32)(unsafe.Add(a, uint32(n)))
	if bj == 0 {
		y = l
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if bk != 0 {
		goto L
	}
	y = l + 1
	goto b
A:
	bg = m.G1
	bh = Fn11177(m, l3, W, b+56, b+72, l2, A, bg+60971)
	a = m.M
	if bh < 0 {
		goto c
	}
	goto o
l:
	if l2 != 2 {
		goto C
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < Z {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = Z + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aa {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aa + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	goto f
m:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < Y {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = Y + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	bb = m.G1
	bc = Fn11177(m, l3, W, b+56, b+72, l2, A, bb+60971)
	a = m.M
	if bc < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto o
B:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < X {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = X + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	goto m
L:
	bl = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if bl == 0 {
		goto D
	}
	bm = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if bm == 0 {
		goto E
	}
	af = l + 4
	if af != 2 {
		l = af
		n = n + 16
		goto K
	}
	goto f
F:
	bq = m.Env.PyObject_GetAttr(m, d, ag)
	a = m.M
	e = bq
	goto G
H:
	br = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[182])))
	bs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bs)+72))
	if aj == 0 {
		goto Q
	}
	bt = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, e, ai)
	a = m.M
	c = bt
R:
	if c != 0 {
		goto S
	}
	q = e
	s = 0
	t = 259
j:
	aS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aS {
		goto p
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aT
	if aT != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	if s == 0 {
		j = t
		goto a
	}
	u = 0
	r = s
	v = t
k:
	aU = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aU {
		goto q
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aV
	if aV != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	if u == 0 {
		j = v
		goto a
	}
	E = u
	F = v
T:
	aW = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aW {
		j = F
		goto a
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aX
	if aX != 0 {
		j = F
		goto a
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	j = F
	goto a
Q:
	bu = m.Env.PyObject_GetAttr(m, e, ai)
	a = m.M
	c = bu
	goto R
S:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	bv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bw = m.G20
	if bv != bw {
		goto U
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+16))
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if am <= C {
		goto s
	}
	if C <= am>>1 {
		goto s
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < an {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = an + 1
V:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C + 1
	bx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(bx+C<<2))) = o
g:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto t
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	bB = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[180])))
	bC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bC)+72))
	if au == 0 {
		goto W
	}
	bD = m.T0[au].(func(*base.Module, int32, int32) int32)(m, d, at)
	a = m.M
	f = bD
X:
	if f != 0 {
		goto Y
	}
	j = 260
	goto a
u:
	u = aR
	r = c
	v = 259
	goto k
U:
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	S = 0
	D = m.Env.PyObject_VectorcallMethod(m, bA, b+56, int32(-2147483646), S)
	a = m.M
	if D == S {
		aR = S
		goto u
	}
	ap = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ap {
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aq
	if aq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto g
s:
	ao = 0
	by = m.Env.PyList_Append(m, c, o)
	a = m.M
	if ao <= by {
		goto g
	}
	aR = ao
	goto u
W:
	bE = m.Env.PyObject_GetAttr(m, d, at)
	a = m.M
	f = bE
	goto X
Y:
	bF = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[184])))
	bG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bG)+72))
	if aw == 0 {
		goto Z
	}
	bH = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, f, av)
	a = m.M
	g = bH
aa:
	if g != 0 {
		goto ab
	}
	u = 0
	r = f
	v = 260
	goto k
Z:
	bI = m.Env.PyObject_GetAttr(m, f, av)
	a = m.M
	g = bI
	goto aa
ab:
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ax {
		goto v
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ay
	if ay != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	T = 260
	az = 0
	aA = m.Env.PyObject_Size(m, o)
	a = m.M
	if aA == -1 {
		q = g
		s = az
		t = T
		goto j
	}
	p = m.Env.PyLong_FromSsize_t(m, aA)
	a = m.M
	if p == 0 {
		q = g
		s = az
		t = T
		goto j
	}
	i = Fn11217(m, g, p)
	a = m.M
	if i == 0 {
		q = g
		s = p
		t = T
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aB {
		goto w
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aC
	if aC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	aD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aD {
		goto x
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aE
	if aE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	bJ = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[180])))
	bK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(bK)+72))
	if aG == 0 {
		goto ac
	}
	bL = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, d, aF)
	a = m.M
	h = bL
ad:
	if h != 0 {
		goto ae
	}
	E = i
	F = 260
	goto T
ac:
	bM = m.Env.PyObject_GetAttr(m, d, aF)
	a = m.M
	h = bM
	goto ad
ae:
	bN = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[184])))
	bO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(bO)+76))
	if aI == 0 {
		goto af
	}
	bP = m.T0[aI].(func(*base.Module, int32, int32, int32) int32)(m, h, aH, i)
	a = m.M
	aJ = bP
ag:
	if 0 <= aJ {
		goto ah
	}
	u = i
	r = h
	v = 260
	goto k
af:
	bQ = m.Env.PyObject_SetAttr(m, h, aH, i)
	a = m.M
	aJ = bQ
	goto ag
ah:
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aK {
		goto y
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aL
	if aL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aM {
		goto z
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aN
	if aN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	aO = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < aP {
		w = aO
		x = d
		goto n
	}
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aP + 1
	w = aQ
	x = d
	goto n
}
func Fn11644(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var O, a9, b, c, ba, bb, P, bc, bd, be, bf, Q, bg, z, bh, R int32
	var S, j, T, bi, bj, n, U, V, W, X, Y, bk, p, Z, aa, ab int32
	var A, ac, bl, ad, B, bm, ae, bn, bo, bp, bq, af, d, ag, g, C int32
	var br, ah, ai, D, aj, o, ak, E, bs, al, F, bt, am, bu, bv, bw int32
	var bx, an, by, ao, G, bz, ap, bA, bB, bC, bD, aq, bE, ar, bF, H int32
	var bG, as, at, au, h, i, I, bH, av, J, bI, aw, bJ, bK, bL, bM int32
	var ax, bN, ay, K, bO, az, bP, bQ, bR, bS, aA, bT, aB, L, bU, aC int32
	var bV, bW, bX, bY, aD, bZ, aE, b0, N, b1, aF, aG, aH, q, aI, aJ int32
	var aK, aL, aM, aN, k, r, s, b2, b3, t, aO, aP, aQ, aR, u, aS int32
	var aT, l, aU, v, aV, aW, aX, aY, aZ, a0, w, a1, a2, x, a3, a4 int32
	var y, a5, a6, e, f, b4, a7, b5, a8 int32
	var b6 int64
	_ = b3
	O = 0
	a9 = m.G0
	b = a9 - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = O
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ba {
	case 0:
		goto A
	case 1:
		goto B
	default:
		a8 = O
	}
C:
	m.G0 = b + 32
	return a8
q:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a8 = b5
	goto C
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn11537(m, l0)
	a = m.M
	goto q
a:
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if b4 == 0 {
		goto c
	}
	a7 = m.G1
	Fn11640(m)
	a = m.M
	Fn11527(m, a7+97209, f, a7+1191)
	a = m.M
	goto c
r:
	Fn11642(m, d, b+8, b+24, b+20)
	a = m.M
	bH = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[186])))
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(J)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bI)+76))
	if aw == 0 {
		goto D
	}
	bJ = m.G5
	bK = m.T0[aw].(func(*base.Module, int32, int32, int32) int32)(m, J, av, bJ)
	a = m.M
	ax = bK
E:
	if 0 <= ax {
		goto F
	}
	l = 81
s:
	aU = *(*int32)(unsafe.Add(a, uint32(d)+92))
	v = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = I
	if v == 0 {
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aV {
		goto d
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aW
	if aW != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
d:
	if i == 0 {
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aX {
		goto e
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aY
	if aY != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if h == 0 {
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aZ {
		goto f
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a0
	if a0 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if w == 0 {
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a1 {
		goto g
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a2
	if a2 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if x == 0 {
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a3 {
		goto h
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a4
	if a4 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if y == 0 {
		e = d
		f = l
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a5 {
		e = d
		f = l
		goto a
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a6
	if a6 != 0 {
		e = d
		f = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	e = d
	f = l
	goto a
b:
	au = 0
	h = au
	i = au
	I = C
	goto r
G:
	bs = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[187])))
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(F)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bt)+76))
	if am == 0 {
		goto H
	}
	bu = m.G5
	bv = m.T0[am].(func(*base.Module, int32, int32, int32) int32)(m, F, al, bu)
	a = m.M
	an = bv
I:
	if 0 <= an {
		goto J
	}
	e = l1
	f = 82
	goto a
i:
	d = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(d)+92))
	g = *(*int32)(unsafe.Add(a, uint32(ag)))
	C = 0
	*(*int32)(unsafe.Add(a, uint32(ag))) = C
	if g == C {
		goto K
	}
	br = m.G5
	if g != br {
		goto L
	}
K:
	if g == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
j:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ac
	bl = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[186])))
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(bm)+76))
	if ae == ac {
		goto M
	}
	bn = m.G5
	bo = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, B, ad, bn)
	a = m.M
	af = bo
N:
	if 0 <= af {
		goto G
	}
	e = l1
	f = 81
	goto a
B:
	if l2 == 0 {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ab {
		A = l2
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ab + 1
	A = l2
	goto j
A:
	bb = m.G5
	if l2 == bb {
		goto O
	}
	P = 72
	if l2 == 0 {
		e = l1
		f = P
		goto a
	}
	bc = m.G1
	bd = m.G10
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	m.Env.PyErr_SetString(m, be, bc+77816)
	a = m.M
	e = l1
	f = P
	goto a
O:
	bf = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < Q {
		goto P
	}
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(bg))) = Q + 1
P:
	z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bh
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto t
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = S
	if S != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
t:
	j = *(*int32)(unsafe.Add(a, uint32(c)+16))
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = T + 1
Q:
	b6 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = b6
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	n = m.Env.PyObject_VectorcallMethod(m, bj, b+8, int32(-2147483645), int32(0))
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		goto u
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	if V != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	if n == 0 {
		goto i
	}
	W = Fn11645(m, l0, n, b+28)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < X {
		goto v
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Y
	if Y != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
v:
	if W == 1 {
		goto R
	}
	if W != 0 {
		goto i
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+28))
	A = bk
	goto j
R:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Z {
		goto k
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aa
	if aa != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto q
M:
	bp = m.G5
	bq = m.Env.PyObject_SetAttr(m, B, ad, bp)
	a = m.M
	af = bq
	goto N
L:
	D = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aj {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aj + 1
S:
	o = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if o != 0 {
		goto T
	}
	E = 0
w:
	h = E
	i = D
	I = g
	goto r
T:
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		E = o
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ak + 1
	E = o
	goto w
H:
	bw = m.G5
	bx = m.Env.PyObject_SetAttr(m, F, al, bw)
	a = m.M
	an = bx
	goto I
J:
	by = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[188])))
	G = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bz)+76))
	if ap == 0 {
		goto U
	}
	bA = m.G5
	bB = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, G, ao, bA)
	a = m.M
	aq = bB
V:
	if 0 <= aq {
		goto W
	}
	e = l1
	f = 83
	goto a
U:
	bC = m.G5
	bD = m.Env.PyObject_SetAttr(m, G, ao, bC)
	a = m.M
	aq = bD
	goto V
W:
	bE = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < ar {
		goto X
	}
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(bF))) = ar + 1
X:
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bG
	as = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < as {
		goto x
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = at
	if at != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A
	goto c
D:
	bL = m.G5
	bM = m.Env.PyObject_SetAttr(m, J, av, bL)
	a = m.M
	ax = bM
	goto E
F:
	bN = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[187])))
	K = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(K)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bO)+76))
	if az == 0 {
		goto Y
	}
	bP = m.G5
	bQ = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, K, ay, bP)
	a = m.M
	aA = bQ
Z:
	if 0 <= aA {
		goto aa
	}
	l = 82
	goto s
Y:
	bR = m.G5
	bS = m.Env.PyObject_SetAttr(m, K, ay, bR)
	a = m.M
	aA = bS
	goto Z
aa:
	bT = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[188])))
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bU)+76))
	if aC == 0 {
		goto ab
	}
	bV = m.G5
	bW = m.T0[aC].(func(*base.Module, int32, int32, int32) int32)(m, L, aB, bV)
	a = m.M
	aD = bW
ac:
	if 0 <= aD {
		goto ad
	}
	l = 83
	goto s
ab:
	bX = m.G5
	bY = m.Env.PyObject_SetAttr(m, L, aB, bX)
	a = m.M
	aD = bY
	goto ac
ad:
	bZ = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < aE {
		goto ae
	}
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b0))) = aE + 1
ae:
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b1
	aF = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aF {
		goto y
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = aG
	if aG != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
y:
	aH = *(*int32)(unsafe.Add(a, uint32(d)+92))
	q = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = I
	if q == 0 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aI {
		goto l
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aJ
	if aJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	if i == 0 {
		goto m
	}
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aK {
		goto m
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aL
	if aL != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	if h == 0 {
		goto n
	}
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aM {
		goto n
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aN
	if aN != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	k = *(*int32)(unsafe.Add(a, uint32(b)+20))
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	s = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if s == 0 {
		goto z
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if b2 == k {
		goto z
	}
	b3 = m.Env.PyException_SetTraceback(m, s, k)
	a = m.M
z:
	t = *(*int32)(unsafe.Add(a, uint32(d)+88))
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = s
	if t == 0 {
		goto o
	}
	aO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aO {
		goto o
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aP
	if aP != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	if r == 0 {
		goto p
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aQ {
		goto p
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aR
	if aR != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	u = 75
	if k == 0 {
		e = d
		f = u
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aS {
		e = d
		f = u
		goto a
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aT
	if aT != 0 {
		e = d
		f = u
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	e = d
	f = u
	goto a
}
func Fn13344(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a1, b, L, a2, q, N, A, O, B, P, a3, Q, a4, C, R, D int32
	var S, r, a5, a6, a7, a8, T, a9, U, E, F, V, ba, W, X, G int32
	var j, k, bb, bc, bd, be, Y, n, c, g, bf, bg, bh, Z, aa, ab int32
	var s, H, bi, bj, bk, ac, ad, bl, bm, e, ae, af, ag, bn, bo, t int32
	var ah, I, ai, aj, ak, al, am, bp, an, bq, ao, br, bs, d, u, bt int32
	var bu, bv, bw, ap, aq, ar, as, bx, at, by, au, bz, bA, f, av, aw int32
	var ax, bB, bC, v, ay, J, az, aA, aB, aC, aD, aE, aF, bD, bE, w int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, h, aQ, aR, K, l, aS int32
	var aT, i, aU, aV, o, x, bF, bG, bH, y, aW, aX, z, aY, aZ, a0 int32
	var p int32
	var bI int64
	_, _ = a7, bH
	a1 = m.G0
	b = a1 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	L = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a2
	bI = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[190])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bI
	if l3 == 0 {
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto c
	}
	if q == 0 {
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
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 49248
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 30144
	a5 = m.G10
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, r+122397, b)
	a = m.M
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		goto h
	}
	aY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aY {
		goto h
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aZ
	if aZ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	a0 = m.G1
	Fn13203(m, a0+49156, 124, a0+2479)
	a = m.M
	p = 0
e:
	m.G0 = b + 80
	return p
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if y == 0 {
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aW {
		goto d
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aX
	if aX != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 49248
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 30144
	bF = m.G10
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, x+122397, b+32)
	a = m.M
	goto c
A:
	o = j + 2
	goto b
B:
	o = j + 3
	goto b
f:
	n = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto C
	}
	bf = m.G1
	bg = m.G6
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	m.Env.PyErr_SetString(m, bh, bf+54429)
	a = m.M
o:
	aR = m.G1
	Fn13203(m, aR+49156, 125, aR+2479)
	a = m.M
	K = 0
	if c == K {
		i = K
		goto i
	}
	l = K
j:
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		i = l
		goto i
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT != 0 {
		i = l
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = l
i:
	if n == 0 {
		p = i
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aU {
		p = i
		goto e
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aV
	if aV != 0 {
		p = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	p = i
	goto e
p:
	U = (2 - l2) & 3
	if U == 0 {
		G = l2
		goto D
	}
	E = l2
	F = b + 56 + l2<<2
	V = U
E:
	ba = *(*int32)(unsafe.Add(a, uint32(F)))
	if ba == 0 {
		o = E
		goto b
	}
	W = E + 1
	X = V + -1
	if X != 0 {
		E = W
		F = F + 4
		V = X
		goto E
	}
	G = W
D:
	if uint32(l2+1) < 3 {
		goto f
	}
	j = G
	k = b + 56 + G<<2
F:
	bb = *(*int32)(unsafe.Add(a, uint32(k)))
	if bb == 0 {
		o = j
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bc != 0 {
		goto G
	}
	o = j + 1
	goto b
x:
	a8 = m.G1
	T = 0
	a9 = Fn13324(m, l3, N, b+64, b+56, l2, q, a8+49248, T)
	a = m.M
	if a9 < T {
		goto c
	}
	goto p
m:
	if l2 != 2 {
		goto z
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < S {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = S + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	goto f
n:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	a3 = m.G1
	Q = 0
	a4 = Fn13324(m, l3, N, b+64, b+56, l2, q, a3+49248, Q)
	a = m.M
	if a4 < Q {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto p
y:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	goto n
G:
	bd = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if bd == 0 {
		goto A
	}
	be = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if be == 0 {
		goto B
	}
	Y = j + 4
	if Y != 2 {
		j = Y
		k = k + 16
		goto F
	}
	goto f
C:
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aa = b + 68
	ab = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[191])))
	H = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[192])))
	if H != bi {
		goto M
	}
	ac = 24
N:
	ad = *(*int32)(unsafe.Add(a, uint32(s+ac)))
	if ad == 0 {
		goto q
	}
	bl = m.T0[ad].(func(*base.Module, int32, int32, int32, int32) int32)(m, s, aa, -2147483646, 0)
	a = m.M
	e = bl
O:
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
	if e == 0 {
		goto o
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ag + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	t = m.Env.PyObject_VectorcallMethod(m, bo, b+64, int32(-2147483646), int32(0))
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		goto k
	}
	I = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	if I != 0 {
		aj = I
		goto Q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto k
	}
	aj = ai
Q:
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	if t == 0 {
		goto o
	}
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < al {
		goto s
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = am
	if am != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	bp = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[194])))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bq)+72))
	if ao == 0 {
		goto R
	}
	br = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, c, an)
	a = m.M
	d = br
S:
	u = 126
	if d == 0 {
		h = u
		goto a
	}
	bt = m.G31
	if d == bt {
		goto t
	}
	bu = m.G30
	if d == bu {
		goto t
	}
	bv = m.G5
	if d != bv {
		goto T
	}
t:
	bw = m.G31
	aq = base.B2i32(d == bw)
U:
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto u
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	if aq == 0 {
		goto V
	}
	bx = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[195])))
	by = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = *(*int32)(unsafe.Add(a, uint32(by)+72))
	if au == 0 {
		goto W
	}
	bz = m.T0[au].(func(*base.Module, int32, int32) int32)(m, c, at)
	a = m.M
	f = bz
X:
	av = 127
	if f == 0 {
		h = av
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aw + 1
Y:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	bB = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	v = m.Env.PyObject_VectorcallMethod(m, bC, b+64, int32(-2147483647), ax)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ay {
		goto l
	}
	J = ay + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = J
	if J != 0 {
		aA = J
		goto Z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < az {
		goto l
	}
	aA = az
Z:
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	if aB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if v == 0 {
		h = av
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aC {
		goto g
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aD
	if aD == 0 {
		aK = v
		goto v
	}
g:
	aL = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < aM {
		l = aL
		goto j
	}
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN))) = aM + 1
	l = aN
	goto j
q:
	bm = m.Env.PyObject_VectorcallDict(m, s, aa, int32(-2147483646), int32(0))
	a = m.M
	e = bm
	goto O
M:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(H)+85)))
	if bj&8 == 0 {
		goto q
	}
	bk = *(*int32)(unsafe.Add(a, uint32(H)+28))
	ac = bk
	goto N
R:
	bs = m.Env.PyObject_GetAttr(m, c, an)
	a = m.M
	d = bs
	goto S
a:
	aQ = m.G1
	Fn13203(m, aQ+49156, h, aQ+2479)
	a = m.M
	l = 0
	goto j
aa:
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		h = u
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP != 0 {
		h = u
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = u
	goto a
T:
	ap = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if ap < 0 {
		goto aa
	}
	aq = ap
	goto U
v:
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	goto g
V:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aE + 1
ab:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aF
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	w = m.Env.PyObject_VectorcallMethod(m, bE, b+64, int32(-2147483647), aF)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto w
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	if w != 0 {
		goto ac
	}
	h = 129
	goto a
W:
	bA = m.Env.PyObject_GetAttr(m, c, at)
	a = m.M
	f = bA
	goto X
ac:
	aI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aI {
		goto g
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aJ
	if aJ != 0 {
		goto g
	}
	aK = w
	goto v
}
func Fn13430(m *base.Module) int32 {
	a := m.M
	var ae, b, C, c, h, af, ag, ah, ai, aj, ak, al, D, n, am, an int32
	var ao, ap, aq, ar, E, q, as, at, au, av, aw, F, i, ax, ay, az int32
	var aA, aB, aC, aD, G, o, aE, aF, aG, aH, aI, aJ, H, p, aK, aL int32
	var aM, aN, aO, aP, I, e, aQ, aR, aS, aT, aU, aV, aW, aX, aY, J int32
	var r, aZ, a0, a1, a2, a3, K, s, a4, a5, a6, a7, a8, L, t, a9 int32
	var ba, bb, bc, bd, N, u, be, bf, bg, bh, bi, O, j, bj, bk, bl int32
	var bm, bn, bo, bp, P, v, bq, br, bs, bt, bu, Q, w, bv, bw, bx int32
	var by, bz, R, x, bA, bB, bC, bD, bE, S, y, bF, bG, bH, bI, bJ int32
	var T, k, bK, bL, bM, bN, bO, bP, bQ, U, l, bR, bS, bT, bU, bV int32
	var bW, bX, V, d, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, W, g int32
	var b8, b9, ca, cb, cc, cd, ce, cf, X, f, cg, ch, ci, cj, ck, cl int32
	var cm, cn, co, Y, Z, aa, A, ab, B, ac, ad, z int32
	ae = m.G0
	b = ae - 128
	m.G0 = b
	C = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		z = C
		goto b
	}
	h = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[202])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[203])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[204])))
	D = Fn13447(m, b+92, b+96, aj, ak, al, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[205]))) = D
	if D == 0 {
		goto a
	}
	n = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = am
	an = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[202])))
	aq = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[208])))
	ar = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[209])))
	E = Fn13447(m, b+88, b+96, ap, aq, ar, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[210]))) = E
	if E == 0 {
		goto a
	}
	q = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = as
	at = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = at
	au = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[202])))
	av = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[213])))
	aw = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[214])))
	F = Fn13447(m, b+84, b+96, au, av, aw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[215]))) = F
	if F == 0 {
		goto a
	}
	i = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[202])))
	aC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[219])))
	aD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[220])))
	G = Fn13447(m, b+80, b+96, aB, aC, aD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[221]))) = G
	if G == 0 {
		goto a
	}
	o = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[202])))
	aI = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[223])))
	aJ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[224])))
	H = Fn13447(m, b+76, b+96, aH, aI, aJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[225]))) = H
	if H == 0 {
		goto a
	}
	p = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[202])))
	aO = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[227])))
	aP = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[228])))
	I = Fn13447(m, b+72, b+96, aN, aO, aP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[229]))) = I
	if I == 0 {
		goto a
	}
	e = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[202])))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[234])))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[235])))
	J = Fn13447(m, b+68, b+96, aW, aX, aY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[236]))) = J
	if J == 0 {
		goto a
	}
	r = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[202])))
	a2 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[238])))
	a3 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[239])))
	K = Fn13447(m, b+64, b+96, a1, a2, a3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[240]))) = K
	if K == 0 {
		goto a
	}
	s = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[202])))
	a7 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[242])))
	a8 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[243])))
	L = Fn13447(m, b+60, b+96, a6, a7, a8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[244]))) = L
	if L == 0 {
		goto a
	}
	t = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[202])))
	bc = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[246])))
	bd = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[247])))
	N = Fn13447(m, b+56, b+96, bb, bc, bd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[248]))) = N
	if N == 0 {
		goto a
	}
	u = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[202])))
	bh = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[250])))
	bi = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[251])))
	O = Fn13447(m, b+52, b+96, bg, bh, bi, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[252]))) = O
	if O == 0 {
		goto a
	}
	j = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[202])))
	bo = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[256])))
	bp = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[257])))
	P = Fn13447(m, b+48, b+96, bn, bo, bp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[258]))) = P
	if P == 0 {
		goto a
	}
	v = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[202])))
	bt = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[211])))
	bu = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[260])))
	Q = Fn13447(m, b+44, b+96, bs, bt, bu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[261]))) = Q
	if Q == 0 {
		goto a
	}
	w = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[202])))
	by = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[217])))
	bz = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[263])))
	R = Fn13447(m, b+40, b+96, bx, by, bz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[264]))) = R
	if R == 0 {
		goto a
	}
	x = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[202])))
	bD = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[266])))
	bE = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[267])))
	S = Fn13447(m, b+36, b+96, bC, bD, bE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[268]))) = S
	if S == 0 {
		goto a
	}
	y = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[202])))
	bI = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[270])))
	bJ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[271])))
	T = Fn13447(m, b+32, b+96, bH, bI, bJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[272]))) = T
	if T == 0 {
		goto a
	}
	k = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[202])))
	bP = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[276])))
	bQ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[277])))
	U = Fn13447(m, b+28, b+96, bO, bP, bQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[278]))) = U
	if U == 0 {
		goto a
	}
	l = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[202])))
	bW = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[281])))
	bX = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[282])))
	V = Fn13447(m, b+24, b+96, bV, bW, bX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[283]))) = V
	if V == 0 {
		goto a
	}
	d = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[202])))
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[288])))
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[289])))
	W = Fn13447(m, b+20, b+96, b5, b6, b7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[290]))) = W
	if W == 0 {
		goto a
	}
	g = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[202])))
	ce = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[292])))
	cf = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[293])))
	X = Fn13447(m, b+16, b+96, cd, ce, cf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[294]))) = X
	if X == 0 {
		goto a
	}
	f = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[202])))
	cn = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[297])))
	co = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[298])))
	Y = Fn13447(m, b+12, b+96, cm, cn, co, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[299]))) = Y
	if Y == 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		z = 0
		goto b
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	A = 0
	if aa == A {
		ad = A
		goto c
	}
	z = A
b:
	m.G0 = b + 128
	return z
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	z = ad
	goto b
a:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		z = C
		goto b
	}
	B = -1
	ac = ab + B
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		z = B
		goto b
	}
	ad = B
	goto c
}
func Fn13639(m *base.Module) int32 {
	a := m.M
	var ac, b, B, c, o, ad, ae, af, ag, ah, C, n, ai, aj, ak, al int32
	var am, an, D, f, ao, ap, aq, ar, as, at, au, av, aw, ax, E, g int32
	var ay, az, aA, aB, aC, aD, aE, aF, aG, F, j, aH, aI, aJ, aK, aL int32
	var aM, aN, G, p, aO, aP, aQ, aR, aS, H, q, aT, aU, aV, aW, aX int32
	var I, r, aY, aZ, a0, a1, a2, J, s, a3, a4, a5, a6, a7, K, h int32
	var a8, a9, ba, bb, bc, bd, be, bf, L, t, bg, bh, bi, bj, bk, N int32
	var i, bl, bm, bn, bo, bp, bq, br, bs, O, u, bt, bu, bv, bw, bx int32
	var P, v, by, bz, bA, bB, bC, Q, w, bD, bE, bF, bG, bH, R, x int32
	var bI, bJ, bK, bL, bM, S, d, bN, bO, bP, bQ, bR, bS, bT, bU, bV int32
	var bW, bX, bY, T, k, bZ, b0, b1, b2, b3, b4, U, e, b5, b6, b7 int32
	var b8, b9, ca, cb, cc, cd, ce, cf, V, l, cg, ch, ci, cj, ck, cl int32
	var cm, W, X, Y, z, Z, A, aa, ab, y int32
	var cn int64
	ac = m.G0
	b = ac - 112
	m.G0 = b
	B = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		y = B
		goto b
	}
	o = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[302])))
	ag = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[303])))
	ah = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[304])))
	C = Fn13658(m, b+76, b+80, af, ag, ah, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[305]))) = C
	if C == 0 {
		goto a
	}
	n = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[302])))
	am = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[309])))
	an = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[310])))
	D = Fn13658(m, b+72, b+80, al, am, an, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[311]))) = D
	if D == 0 {
		goto a
	}
	f = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = as
	at = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = at
	au = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = au
	av = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[302])))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[318])))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[319])))
	E = Fn13658(m, b+68, b+80, av, aw, ax, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[320]))) = E
	if E == 0 {
		goto a
	}
	g = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[302])))
	aF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[324])))
	aG = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[325])))
	F = Fn13658(m, b+64, b+80, aE, aF, aG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[326]))) = F
	if F == 0 {
		goto a
	}
	j = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[302])))
	aM = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[330])))
	aN = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[331])))
	G = Fn13658(m, b+60, b+80, aL, aM, aN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[332]))) = G
	if G == 0 {
		goto a
	}
	p = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[302])))
	aR = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[334])))
	aS = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[335])))
	H = Fn13658(m, b+56, b+80, aQ, aR, aS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[336]))) = H
	if H == 0 {
		goto a
	}
	q = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[302])))
	aW = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[338])))
	aX = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[339])))
	I = Fn13658(m, b+52, b+80, aV, aW, aX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[340]))) = I
	if I == 0 {
		goto a
	}
	r = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[302])))
	a1 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[342])))
	a2 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[343])))
	J = Fn13658(m, b+48, b+80, a0, a1, a2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[344]))) = J
	if J == 0 {
		goto a
	}
	s = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[302])))
	a6 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[346])))
	a7 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[347])))
	K = Fn13658(m, b+44, b+80, a5, a6, a7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[348]))) = K
	if K == 0 {
		goto a
	}
	h = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[302])))
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[352])))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[353])))
	L = Fn13658(m, b+40, b+80, bd, be, bf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[354]))) = L
	if L == 0 {
		goto a
	}
	t = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[302])))
	bj = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[328])))
	bk = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[356])))
	N = Fn13658(m, b+36, b+80, bi, bj, bk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[357]))) = N
	if N == 0 {
		goto a
	}
	i = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[358])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[302])))
	br = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[313])))
	bs = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[359])))
	O = Fn13658(m, b+32, b+80, bq, br, bs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[360]))) = O
	if O == 0 {
		goto a
	}
	u = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[302])))
	bw = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[312])))
	bx = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[362])))
	P = Fn13658(m, b+28, b+80, bv, bw, bx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[363]))) = P
	if P == 0 {
		goto a
	}
	v = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[302])))
	bB = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[365])))
	bC = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[366])))
	Q = Fn13658(m, b+24, b+80, bA, bB, bC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[367]))) = Q
	if Q == 0 {
		goto a
	}
	w = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[302])))
	bG = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[369])))
	bH = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[370])))
	R = Fn13658(m, b+20, b+80, bF, bG, bH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[371]))) = R
	if R == 0 {
		goto a
	}
	x = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[302])))
	bL = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[373])))
	bM = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[374])))
	S = Fn13658(m, b+16, b+80, bK, bL, bM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[375]))) = S
	if S == 0 {
		goto a
	}
	d = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[302])))
	bW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[381])))
	bX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[382])))
	bY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bY
	T = Fn13658(m, b+12, b+80, bV, bW, bX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[384]))) = T
	if T == 0 {
		goto a
	}
	k = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b0
	cn = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[313])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cn
	b1 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[302])))
	b3 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[386])))
	b4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[387])))
	U = Fn13658(m, b+8, b+80, b2, b3, b4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[388]))) = U
	if U == 0 {
		goto a
	}
	e = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[302])))
	cd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[389])))
	ce = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[390])))
	cf = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[391])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cf
	V = Fn13658(m, b+4, b+80, cc, cd, ce, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[392]))) = V
	if V == 0 {
		goto a
	}
	l = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[393])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[302])))
	cl = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[394])))
	cm = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[395])))
	W = Fn13658(m, b, b+80, ck, cl, cm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[396]))) = W
	if W == 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		y = 0
		goto b
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	z = 0
	if Y == z {
		ab = z
		goto c
	}
	y = z
b:
	m.G0 = b + 112
	return y
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	y = ab
	goto b
a:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		y = B
		goto b
	}
	A = -1
	aa = Z + A
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		y = A
		goto b
	}
	ab = A
	goto c
}
func Fn13744(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, bg, b, bh, J, K, ac, bi, bj, l, A, bk, bl, bm, B, ad int32
	var c, ae, n, bn, L, o, bo, af, N, C, bp, bq, br, ag, ah, ai int32
	var O, aj, bs, w, f, g, bt, ak, bu, al, bv, bw, q, D, bx, by int32
	var bz, P, am, E, an, ao, ap, aq, ar, as, Q, R, bA, h, bB, at int32
	var bC, au, bD, bE, d, av, aw, bF, ax, bG, ay, bH, bI, r, bJ, bK int32
	var S, T, az, aA, aB, aC, x, aD, aE, U, p, aF, aG, aH, aI, bL int32
	var aJ, bM, aK, bN, bO, aL, aM, aN, aO, bP, aP, bQ, aQ, bR, bS, V int32
	var W, aR, aS, X, aT, aU, Y, aV, aW, aX, aY, aZ, Z, aa, s, t int32
	var u, v, F, a0, a1, i, j, k, y, G, a2, a3, H, a4, a5, a6 int32
	var a7, a8, a9, ba, bb, bc, e, I, bd, be, bf, z int32
	var bT int64
	_, _ = bm, br
	ab = 0
	bg = m.G0
	b = bg - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ab
	bh = m.G1
	bT = *(*int64)(unsafe.Add(a, uint32(bh)+uint32(_consts[397])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bT
	if l3 == ab {
		goto m
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto a
	}
	if J == 0 {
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
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 66365
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 122975
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, C+122397, b)
	a = m.M
a:
	bf = m.G1
	Fn13657(m, bf+66298, 156, bf+1691)
	a = m.M
	z = 0
c:
	m.G0 = b + 80
	return z
o:
	bt = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[398])))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bu)+72))
	if al == 0 {
		goto B
	}
	bv = m.T0[al].(func(*base.Module, int32, int32) int32)(m, c, ak)
	a = m.M
	q = bv
C:
	if q != 0 {
		goto D
	}
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	bx = m.G4
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = Fn13732(m, n, by)
	a = m.M
	if bz != 0 {
		goto E
	}
	Fn13734(m, n, f, w, g)
	a = m.M
	P = 0
	i = P
	j = P
	k = P
	y = 159
d:
	G = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if G == 0 {
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a2 {
		goto e
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a3
	if a3 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
e:
	H = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if H == 0 {
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a4 {
		goto f
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a5
	if a5 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
f:
	if k == 0 {
		goto g
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a6 {
		goto g
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a7
	if a7 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if j == 0 {
		goto h
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a8 {
		goto h
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a9
	if a9 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	if i == 0 {
		goto i
	}
	ba = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ba {
		goto i
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bb
	if bb != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	bc = m.G1
	Fn13657(m, bc+66298, y, bc+1691)
	a = m.M
	e = 0
b:
	I = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if I == 0 {
		z = e
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bd {
		z = e
		goto c
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = be
	if be != 0 {
		z = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	z = e
	goto c
F:
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ai {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ai + 1
G:
	O = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aj {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aj + 1
H:
	bs = m.Env.PyException_GetTraceback(m, o)
	a = m.M
	w = o
	f = O
	g = bs
	goto o
I:
	if l == 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ag {
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ah
	if ah != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto a
j:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
	n = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(n)+92))
	L = bn
J:
	o = *(*int32)(unsafe.Add(a, uint32(L)))
	if o == 0 {
		goto K
	}
	bo = m.G5
	if o != bo {
		goto F
	}
K:
	af = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if af != 0 {
		L = af
		goto J
	}
	N = 0
	w = N
	f = N
	g = N
	goto o
m:
	if l2 != 1 {
		goto A
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ad {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ad + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	c = B
	goto j
n:
	bi = m.G1
	bj = Fn13703(m, l3, l1+l2<<2, b+56, b+52, l2, J, bi+66365)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bj < 0 {
		goto I
	}
	if l2 != 0 {
		c = l
		goto j
	}
	if l != 0 {
		c = l
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 66365
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 122975
	bk = m.G10
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, A+122397, b+32)
	a = m.M
	goto a
z:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	goto n
B:
	bw = m.Env.PyObject_GetAttr(m, c, ak)
	a = m.M
	q = bw
	goto C
E:
	Q = m.G1
	Fn13657(m, Q+66298, 159, Q+1691)
	a = m.M
	Fn13733(m, n, b+76, b+72, b+68)
	a = m.M
	R = 161
	bA = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[399])))
	h = Fn13645(m, bA)
	a = m.M
	if h != 0 {
		goto N
	}
	Z = 0
	aa = D
p:
	s = Z
	t = 0
	u = aa
	v = R
q:
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn13734(m, n, f, w, g)
	a = m.M
	if F == 0 {
		i = s
		j = t
		k = u
		y = v
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a0 {
		i = s
		j = t
		k = u
		y = v
		goto d
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a1
	if a1 != 0 {
		i = s
		j = t
		k = u
		y = v
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	i = s
	j = t
	k = u
	y = v
	goto d
D:
	am = *(*int32)(unsafe.Add(a, uint32(n)+92))
	E = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = w
	if E == 0 {
		goto k
	}
	an = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < an {
		goto k
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ao
	if ao != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
k:
	if f == 0 {
		goto l
	}
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ap {
		goto l
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aq
	if aq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if g == 0 {
		e = q
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ar {
		e = q
		goto b
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	if as != 0 {
		e = q
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	e = q
	goto b
N:
	bB = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[400])))
	bC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bC)+72))
	if au == 0 {
		goto O
	}
	bD = m.T0[au].(func(*base.Module, int32, int32) int32)(m, h, at)
	a = m.M
	d = bD
P:
	if d != 0 {
		goto Q
	}
	s = 0
	t = h
	u = D
	v = R
	goto q
O:
	bE = m.Env.PyObject_GetAttr(m, h, at)
	a = m.M
	d = bE
	goto P
Q:
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < av {
		goto r
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aw
	if aw != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	bF = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[401])))
	bG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bG)+72))
	if ay == 0 {
		goto R
	}
	bH = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, c, ax)
	a = m.M
	r = bH
S:
	if r == 0 {
		Z = d
		aa = D
		goto p
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bK = m.G43
	if bJ == bK {
		goto T
	}
	x = d
	aD = b + 60
	aE = -2147483647
	U = 0
U:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	p = Fn13652(m, x, aD, aE)
	a = m.M
	Fn13634(m, U)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aF {
		goto s
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aG
	if aG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
s:
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aH {
		goto t
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aI
	if aI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
t:
	if p != 0 {
		goto V
	}
	aX = 0
	aY = R
W:
	aZ = 0
	s = aX
	t = aZ
	u = aZ
	v = aY
	goto q
R:
	bI = m.Env.PyObject_GetAttr(m, c, ax)
	a = m.M
	r = bI
	goto S
T:
	S = *(*int32)(unsafe.Add(a, uint32(d)+8))
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	az = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < az {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = az + 1
X:
	aA = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aA {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aA + 1
Y:
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aB {
		goto u
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	if aC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	x = S
	aD = b + 56
	aE = 2
	U = T
	goto U
V:
	bL = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[398])))
	bM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(bM)+76))
	if aK == 0 {
		goto Z
	}
	bN = m.T0[aK].(func(*base.Module, int32, int32, int32) int32)(m, c, aJ, p)
	a = m.M
	aL = bN
aa:
	aM = 0
	if aL < aM {
		Z = aM
		aa = p
		goto p
	}
	aN = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aN {
		goto v
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aO
	if aO != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
v:
	bP = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[398])))
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(bQ)+72))
	if aQ == 0 {
		goto ab
	}
	bR = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, c, aP)
	a = m.M
	V = bR
ac:
	if V != 0 {
		goto ad
	}
	aX = 0
	aY = 162
	goto W
Z:
	bO = m.Env.PyObject_SetAttr(m, c, aJ, p)
	a = m.M
	aL = bO
	goto aa
ab:
	bS = m.Env.PyObject_GetAttr(m, c, aP)
	a = m.M
	V = bS
	goto ac
ad:
	W = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aR = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aR {
		goto w
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = aS
	if aS != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
w:
	X = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aT = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aT {
		goto x
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = aU
	if aU != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
x:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aV = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aV {
		goto y
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = aW
	if aW != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
y:
	Fn13734(m, n, f, w, g)
	a = m.M
	e = V
	goto b
}
