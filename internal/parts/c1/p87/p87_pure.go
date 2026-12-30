//go:build !arm64 && !amd64

package p87

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p86"
	"unsafe"
)

func Fn429(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, aZ, b, d, a0, E, F, K, a1, a2, i, w, a3, a4, a5, x int32
	var L, y, N, a6, a7, O, z, a8, a9, ba, P, Q, bb, f, R, S int32
	var bc, G, bd, q, T, U, be, bf, bg, V, g, bh, bi, H, I, W int32
	var X, Y, Z, r, p, aa, ab, ac, s, ad, ae, af, ag, ah, bj, bk int32
	var A, ai, aj, ak, al, am, an, j, bl, bm, bn, ao, ap, aq, B, J int32
	var bo, bp, bq, ar, as, br, bs, h, at, au, bt, av, bu, aw, bv, bw int32
	var c, ax, ay, e, bx, az, by, aA, bz, bA, aB, bB, bC, bD, bE, aC int32
	var C, aD, aE, aF, aG, aH, aI, aJ, aK, aL, k, aM, aN, aO, l, n int32
	var aP, aQ, o, aR, t, D, aS, aT, aU, aV, aW, aX, aY, u int32
	var bF int64
	_, _ = a5, ba
	v = 0
	aZ = m.G0
	b = aZ - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == v {
		u = v
		goto d
	}
	a0 = m.G1
	bF = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bF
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
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 95378
	a8 = m.G10
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, z+94797, b)
	a = m.M
b:
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aW {
		goto m
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	if aX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	aY = m.G1
	Fn346(m, aY+69717, 99, aY+903)
	a = m.M
	u = v
d:
	m.G0 = b + 80
	return u
g:
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if D == 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aS {
		goto h
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aT
	if aT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
h:
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aU {
		u = t
		goto d
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aV
	if aV != 0 {
		u = t
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	u = t
	goto d
a:
	aR = m.G1
	Fn346(m, aR+69717, o, aR+903)
	a = m.M
	t = N
	goto g
E:
	if O != 0 {
		goto e
	}
	bb = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[4])))
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = R + 1
F:
	S = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[5])))
	G = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[6])))
	bd = *(*int32)(unsafe.Add(a, uint32(G)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bc, G, bd)
	a = m.M
	if q == 0 {
		goto G
	}
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < T {
		g = q
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = T + 1
	g = q
n:
	bh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bi = m.G21
	if bh == bi {
		goto H
	}
	r = g
	p = 0
	aa = b + 68
	ab = -2147483648
I:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	s = Fn339(m, r, aa, ab)
	a = m.M
	if p == ac {
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ad {
		goto i
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ae
	if ae != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		goto o
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ag
	if ag != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
o:
	if s != 0 {
		goto J
	}
	l = 103
	n = f
f:
	aP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aP {
		o = l
		goto a
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aQ
	if aQ != 0 {
		o = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	o = l
	goto a
K:
	if i == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
j:
	N = 0
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[1])))
	O = m.Env.PyDict_Contains(m, d, a7)
	a = m.M
	if N <= O {
		goto E
	}
	o = 102
	goto a
k:
	if l2 != 1 {
		goto D
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	y = x
	goto j
l:
	a1 = m.G1
	a2 = Fn430(m, l3, l1+l2<<2, b+64, d, b+60, l2, E, a1+74495, 1)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a2 < 0 {
		goto K
	}
	if l2 != 0 {
		y = i
		goto j
	}
	if i != 0 {
		y = i
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 95378
	a3 = m.G10
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, w+94797, b+32)
	a = m.M
	goto b
C:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < K {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = K + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto l
p:
	o = 104
	goto a
e:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto N
	}
	bl = m.G1
	bm = m.G6
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	m.Env.PyErr_SetString(m, bn, bl+45664)
	a = m.M
	goto p
G:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto q
	}
	be = m.G15
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_GivenExceptionMatches(m, U, bf)
	a = m.M
	if bg != 0 {
		goto O
	}
	l = 103
	n = f
	goto f
q:
	V = Fn349(m, G)
	a = m.M
	if V != 0 {
		g = V
		goto n
	}
	l = 103
	n = f
	goto f
O:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
H:
	H = *(*int32)(unsafe.Add(a, uint32(g)+8))
	I = *(*int32)(unsafe.Add(a, uint32(g)+12))
	W = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < W {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = W + 1
P:
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
Q:
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Y {
		goto r
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	if Z != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	r = H
	p = I
	aa = b + 64
	ab = 1
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	ah = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	A = m.Env.PyObject_VectorcallMethod(m, bk, b+64, int32(-2147483644), int32(0))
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
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ak {
		goto t
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = al
	if al != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
t:
	if A == 0 {
		o = 103
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < am {
		goto e
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = an
	if an != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto e
N:
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ao {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ao + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ap = b + 68
	aq = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[2])))
	J = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[3])))
	if J != bo {
		goto S
	}
	ar = 24
T:
	as = *(*int32)(unsafe.Add(a, uint32(B+ar)))
	if as == 0 {
		goto u
	}
	br = m.T0[as].(func(*base.Module, int32, int32, int32, int32) int32)(m, B, ap, -2147483646, 0)
	a = m.M
	h = br
U:
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < at {
		goto v
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = au
	if au != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	if h == 0 {
		goto p
	}
	bt = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[8])))
	bu = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bu)+72))
	if aw == 0 {
		goto V
	}
	bv = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, h, av)
	a = m.M
	c = bv
W:
	if c == 0 {
		k = h
		goto c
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
	e = m.Env.PyDict_Copy(m, d)
	a = m.M
	if e != 0 {
		goto X
	}
	l = 104
	n = c
	goto f
u:
	bs = m.Env.PyObject_VectorcallDict(m, B, ap, int32(-2147483646), int32(0))
	a = m.M
	h = bs
	goto U
S:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(J)+85)))
	if bp&8 == 0 {
		goto u
	}
	bq = *(*int32)(unsafe.Add(a, uint32(J)+28))
	ar = bq
	goto T
V:
	bw = m.Env.PyObject_GetAttr(m, h, av)
	a = m.M
	c = bw
	goto W
c:
	aM = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aM {
		goto x
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aN
	if aN != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	aO = 104
	if c == 0 {
		o = aO
		goto a
	}
	l = aO
	n = c
	goto f
X:
	bx = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[9])))
	by = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(by)+64))
	if aA == 0 {
		goto Y
	}
	bz = m.G1
	bA = m.Env.Py_EnterRecursiveCall(m, bz+12646)
	a = m.M
	if bA != 0 {
		k = e
		goto c
	}
	aB = m.T0[aA].(func(*base.Module, int32, int32, int32) int32)(m, c, az, e)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aB != 0 {
		C = aB
		goto y
	}
	bB = m.Env.PyErr_Occurred(m)
	a = m.M
	if bB != 0 {
		k = e
		goto c
	}
	bC = m.G1
	bD = m.G14
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	m.Env.PyErr_SetString(m, bE, bC+45831)
	a = m.M
	k = e
	goto c
y:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto z
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aF {
		goto A
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	if aG != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	aH = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aH {
		goto B
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aI
	if aI != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
B:
	aJ = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < aK {
		t = aJ
		goto g
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = aK + 1
	t = aL
	goto g
Y:
	aC = m.Env.PyObject_Call(m, c, az, e)
	a = m.M
	if aC == 0 {
		k = e
		goto c
	}
	C = aC
	goto y
}
func Fn774(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a6, b, U, a7, y, V, G, W, H, X, a8, a9, I, Y, J, Z int32
	var z, ba, bb, bc, bd, be, aa, K, L, ab, bf, ac, ad, N, j, k int32
	var bg, bh, bi, bj, ae, bk, p, O, af, ag, bl, P, bm, q, ah, ai int32
	var bn, bo, bp, aj, c, ak, bq, Q, br, r, al, am, bs, bt, bu, an int32
	var d, bv, bw, R, S, ao, ap, aq, ar, s, as, l, at, e, au, av int32
	var aw, ax, bx, by, A, f, ay, az, aA, aB, bz, aC, T, bA, aD, g int32
	var aE, t, aF, u, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int32
	var v, n, o, aS, aT, aU, aV, h, aW, i, B, aX, aY, C, aZ, a0 int32
	var w, D, bB, bC, bD, E, a1, a2, F, a3, a4, a5, x int32
	var bE int64
	_, _ = bc, bD
	a6 = m.G0
	b = a6 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	U = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a7
	bE = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bE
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
	V = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 10418
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 24961
	ba = m.G10
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, z+94797, b)
	a = m.M
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+60))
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
	Fn649(m, a5+10398, 53, a5+1288)
	a = m.M
	x = 0
e:
	m.G0 = b + 80
	return x
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)+56))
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 10418
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 24961
	bB = m.G10
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, D+94797, b+32)
	a = m.M
	goto c
E:
	w = j + 2
	goto b
F:
	w = j + 3
	goto b
f:
	bk = m.G5
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	O = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bk != O {
		goto G
	}
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < af {
		i = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = af + 1
	i = p
h:
	B = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if B == 0 {
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aX {
		goto i
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aY
	if aY != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	C = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if C == 0 {
		x = i
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aZ {
		x = i
		goto e
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a0
	if a0 != 0 {
		x = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	x = i
	goto e
p:
	aa = (2 - l2) & 3
	if aa == 0 {
		N = l2
		goto H
	}
	K = l2
	L = b + 56 + l2<<2
	ab = aa
I:
	bf = *(*int32)(unsafe.Add(a, uint32(L)))
	if bf == 0 {
		w = K
		goto b
	}
	ac = K + 1
	ad = ab + -1
	if ad != 0 {
		K = ac
		L = L + 4
		ab = ad
		goto I
	}
	N = ac
H:
	if uint32(l2+1) < 3 {
		goto f
	}
	j = N
	k = b + 56 + N<<2
J:
	bg = *(*int32)(unsafe.Add(a, uint32(k)))
	if bg == 0 {
		w = j
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bh != 0 {
		goto K
	}
	w = j + 1
	goto b
B:
	bd = m.G1
	be = Fn761(m, l3, V, b+64, b+56, l2, y, bd+10418)
	a = m.M
	if be < 0 {
		goto c
	}
	goto p
n:
	if l2 != 2 {
		goto D
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Z {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Z + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	goto f
o:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	a8 = m.G1
	a9 = Fn761(m, l3, V, b+64, b+56, l2, y, a8+10418)
	a = m.M
	if a9 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto p
C:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < W {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = W + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	goto o
K:
	bi = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if bi == 0 {
		goto E
	}
	bj = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if bj == 0 {
		goto F
	}
	ae = j + 4
	if ae != 2 {
		j = ae
		k = k + 16
		goto J
	}
	goto f
G:
	ag = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[12])))
	P = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[13])))
	bm = *(*int32)(unsafe.Add(a, uint32(P)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bl, P, bm)
	a = m.M
	if q == 0 {
		goto P
	}
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ah {
		c = q
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ah + 1
	c = q
q:
	ak = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[12])))
	Q = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[14])))
	br = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bq, Q, br)
	a = m.M
	if r == 0 {
		goto Q
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		d = r
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = al + 1
	d = r
r:
	bv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bw = m.G21
	if bv == bw {
		goto R
	}
	s = d
	as = b + 68
	l = 0
	at = -2147483647
S:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	e = Fn679(m, s, as, at)
	a = m.M
	if l == 0 {
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < au {
		goto j
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = av
	if av != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	aw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	if e == 0 {
		goto k
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	by = m.G21
	if bx != by {
		goto T
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ay {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ay + 1
U:
	az = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < az {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = az + 1
V:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto t
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bz = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[15])))
	if aC == 0 {
		goto W
	}
	g = aC
	aE = b + 64
	t = A
	aF = 2
	u = f
X:
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aG {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aG + 1
Y:
	aH = m.Env.PyObject_Vectorcall(m, t, aE, aF, g)
	a = m.M
	if u == 0 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aI {
		goto l
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aJ
	if aJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
l:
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
	aM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aM {
		goto v
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aN
	if aN != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	aO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aO {
		goto w
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aP
	if aP != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
w:
	if aH != 0 {
		i = aH
		goto h
	}
	h = 56
a:
	aW = m.G1
	Fn649(m, aW+10398, h, aW+1288)
	a = m.M
	i = 0
	goto h
P:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto x
	}
	bn = m.G15
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_GivenExceptionMatches(m, ai, bo)
	a = m.M
	if bp != 0 {
		goto Z
	}
	h = 56
	goto a
x:
	aj = Fn652(m, P)
	a = m.M
	if aj != 0 {
		c = aj
		goto q
	}
	h = 56
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
m:
	aS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aS {
		goto y
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aT
	if aT != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
y:
	if o == 0 {
		h = n
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aU {
		h = n
		goto a
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aV
	if aV != 0 {
		h = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	h = n
	goto a
k:
	v = c
	n = 57
	o = 0
	goto m
Q:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto aa
	}
	bs = m.G15
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_GivenExceptionMatches(m, am, bt)
	a = m.M
	if bu == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aa:
	an = Fn652(m, Q)
	a = m.M
	if an == 0 {
		goto k
	}
	d = an
	goto r
R:
	R = *(*int32)(unsafe.Add(a, uint32(d)+8))
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ao {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ao + 1
ab:
	ap = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ap {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ap + 1
ac:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto z
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	s = R
	as = b + 64
	l = S
	at = 2
	goto S
ad:
	v = c
	n = 56
	o = e
	goto m
W:
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aQ {
		goto A
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aR
	if aR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	v = A
	n = 56
	o = e
	goto m
T:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	bA = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[15])))
	if aD == T {
		goto ad
	}
	g = aD
	aE = b + 68
	t = c
	aF = -2147483647
	u = T
	goto X
}
func Fn781(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, aI, b, N, n, O, x, P, y, Q, z, R, aJ, aK, A, S int32
	var B, T, C, U, o, aL, aM, aN, aO, aP, V, W, D, E, aQ, F int32
	var G, e, f, aR, aS, aT, aU, X, Y, aV, aW, H, aX, I, aY, i int32
	var Z, aa, aZ, a0, a1, ab, c, a2, a3, J, K, ac, ad, ae, af, j int32
	var g, ag, ah, d, ai, aj, ak, al, a4, am, a5, an, a6, a7, ao, p int32
	var ap, aq, ar, as, at, au, h, q, av, aw, r, ax, ay, s, az, aA int32
	var k, t, a8, a9, ba, u, aB, aC, v, aD, aE, w, aF, aG, aH, l int32
	var bb, bc int64
	_, _ = aN, ba
	L = 0
	aI = m.G0
	b = aI - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	N = m.G1
	bb = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bc
	if l3 == L {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto c
	}
	if n == 0 {
		goto l
	}
	O = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 24961
	aL = m.G10
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, o+94797, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v == 0 {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		goto g
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aE
	if aE != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aF {
		goto h
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aG
	if aG != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	aH = m.G1
	Fn649(m, aH+73532, 75, aH+1288)
	a = m.M
	l = 0
e:
	m.G0 = b + 96
	return l
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if u == 0 {
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aB {
		goto d
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aC
	if aC != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 24961
	a8 = m.G10
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, t+94797, b+32)
	a = m.M
	goto c
x:
	k = f + 2
	goto b
y:
	k = f + 3
	goto b
z:
	k = l2 + E
	goto b
f:
	Y = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+84))
	H = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aX = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[12])))
	I = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[18])))
	aY = *(*int32)(unsafe.Add(a, uint32(I)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aX, I, aY)
	a = m.M
	if i == 0 {
		goto A
	}
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Z {
		c = i
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Z + 1
	c = i
o:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = m.G21
	if a2 == a3 {
		goto B
	}
	j = c
	g = 0
	ag = b + 68
	ah = -2147483646
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	d = Fn679(m, j, ag, ah)
	a = m.M
	if g == 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ak {
		goto p
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = al
	if al != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	if d == 0 {
		goto a
	}
	a4 = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[19])))
	a5 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	an = *(*int32)(unsafe.Add(a, uint32(a5)+76))
	if an == 0 {
		goto D
	}
	a6 = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, H, am, d)
	a = m.M
	ao = a6
E:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if ao < 0 {
		goto F
	}
	if 1073741823 < p {
		goto q
	}
	ap = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	aq = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ar {
		h = aq
		goto r
	}
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(as))) = ar + 1
	h = as
r:
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if q == 0 {
		goto j
	}
	av = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < av {
		goto j
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aw
	if aw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if r == 0 {
		goto k
	}
	ax = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ax {
		goto k
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ay
	if ay != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if s == 0 {
		l = h
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < az {
		l = h
		goto e
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aA
	if aA != 0 {
		l = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	l = h
	goto e
s:
	V = 3
	W = l2 & V
	if W == V {
		G = l2
		goto G
	}
	D = b + 80 + l2<<2
	E = 0
H:
	aQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if aQ == 0 {
		goto z
	}
	F = E + 1
	if W^F != 3 {
		D = D + 4
		E = F
		goto H
	}
	G = l2 + F
G:
	if uint32(l2) < 3 {
		goto f
	}
	e = b + 80 + G<<2
	f = G
I:
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	if aR == 0 {
		k = f
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aS != 0 {
		goto J
	}
	k = f + 1
	goto b
u:
	aO = m.G1
	aP = Fn761(m, l3, O, b+64, b+80, l2, n, aO+74495)
	a = m.M
	if aP < 0 {
		goto c
	}
	goto s
l:
	if l2 != 3 {
		goto w
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < S {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	goto f
m:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	aJ = m.G1
	aK = Fn761(m, l3, O, b+64, b+80, l2, n, aJ+74495)
	a = m.M
	if aK < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto s
n:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Q {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Q + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	goto m
v:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < P {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = P + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	goto n
J:
	aT = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if aT == 0 {
		goto x
	}
	aU = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aU == 0 {
		goto y
	}
	X = f + 4
	if X != 3 {
		e = e + 16
		f = X
		goto I
	}
	goto f
a:
	au = m.G1
	Fn649(m, au+73532, 76, au+1288)
	a = m.M
	h = 0
	goto r
A:
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto Q
	}
	aZ = m.G15
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_GivenExceptionMatches(m, aa, a0)
	a = m.M
	if a1 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Q:
	ab = Fn652(m, I)
	a = m.M
	if ab == 0 {
		goto a
	}
	c = ab
	goto o
B:
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
R:
	ad = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ad {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ad + 1
S:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto t
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	j = J
	g = K
	ag = b + 64
	ah = 3
	goto C
D:
	a7 = m.Env.PyObject_SetAttr(m, H, am, d)
	a = m.M
	ao = a7
	goto E
F:
	if 1073741823 < p {
		goto a
	}
	at = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
}
func Fn801(m *base.Module) int32 {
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
	ah = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[22])))
	ak = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[23])))
	al = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[24])))
	C = Fn815(m, b+76, b+80, aj, ak, al, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[25]))) = C
	if C == 0 {
		goto a
	}
	q = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = am
	an = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[22])))
	ap = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[23])))
	aq = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[28])))
	D = Fn815(m, b+72, b+80, ao, ap, aq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[29]))) = D
	if D == 0 {
		goto a
	}
	r = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = as
	at = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[22])))
	au = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[23])))
	av = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[32])))
	E = Fn815(m, b+68, b+80, at, au, av, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[33]))) = E
	if E == 0 {
		goto a
	}
	s = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[22])))
	az = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[23])))
	aA = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[35])))
	F = Fn815(m, b+64, b+80, ay, az, aA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[36]))) = F
	if F == 0 {
		goto a
	}
	t = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[22])))
	aE = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[23])))
	aF = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[38])))
	G = Fn815(m, b+60, b+80, aD, aE, aF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[39]))) = G
	if G == 0 {
		goto a
	}
	l = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[22])))
	aK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[43])))
	aL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[44])))
	H = Fn815(m, b+56, b+80, aJ, aK, aL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[45]))) = H
	if H == 0 {
		goto a
	}
	u = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[22])))
	aP = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[48])))
	aQ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[49])))
	I = Fn815(m, b+52, b+80, aO, aP, aQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[50]))) = I
	if I == 0 {
		goto a
	}
	h = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[22])))
	aW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[53])))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[54])))
	J = Fn815(m, b+48, b+80, aV, aW, aX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[55]))) = J
	if J == 0 {
		goto a
	}
	v = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[22])))
	a1 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[58])))
	a2 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[59])))
	K = Fn815(m, b+44, b+80, a0, a1, a2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[60]))) = K
	if K == 0 {
		goto a
	}
	w = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[22])))
	a6 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[62])))
	a7 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[63])))
	L = Fn815(m, b+40, b+80, a5, a6, a7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[64]))) = L
	if L == 0 {
		goto a
	}
	i = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a9
	N = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	ba = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[22])))
	bc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[66])))
	bd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[67])))
	O = Fn815(m, b+36, b+80, bb, bc, bd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[68]))) = O
	if O == 0 {
		goto a
	}
	x = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[22])))
	bh = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[70])))
	bi = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[71])))
	P = Fn815(m, b+32, b+80, bg, bh, bi, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[72]))) = P
	if P == 0 {
		goto a
	}
	d = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bm
	Q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Q
	bn = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[22])))
	bp = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[75])))
	bq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[76])))
	R = Fn815(m, b+28, b+80, bo, bp, bq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[77]))) = R
	if R == 0 {
		goto a
	}
	j = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[22])))
	bw = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[79])))
	bx = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[80])))
	S = Fn815(m, b+24, b+80, bv, bw, bx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[81]))) = S
	if S == 0 {
		goto a
	}
	k = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[22])))
	bD = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[83])))
	bE = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[84])))
	T = Fn815(m, b+20, b+80, bC, bD, bE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[85]))) = T
	if T == 0 {
		goto a
	}
	e = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bI
	U = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = U
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[22])))
	bL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[88])))
	bM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[89])))
	V = Fn815(m, b+16, b+80, bK, bL, bM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[90]))) = V
	if V == 0 {
		goto a
	}
	f = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bQ
	W = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = W
	bR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[22])))
	bT = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[92])))
	bU = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[93])))
	X = Fn815(m, b+12, b+80, bS, bT, bU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[94]))) = X
	if X == 0 {
		goto a
	}
	n = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[22])))
	bZ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[98])))
	b0 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[99])))
	Y = Fn815(m, b+8, b+80, bY, bZ, b0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[100]))) = Y
	if Y == 0 {
		goto a
	}
	o = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[22])))
	b5 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[102])))
	b6 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[103])))
	Z = Fn815(m, b+4, b+80, b4, b5, b6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[104]))) = Z
	if Z == 0 {
		goto a
	}
	g = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[22])))
	cd = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[106])))
	ce = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[107])))
	aa = Fn815(m, b, b+80, cc, cd, ce, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[108]))) = aa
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
func Fn1108(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bM = *(*int64)(unsafe.Add(a, uint32(a7)+uint32(_consts[109])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 33419
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 95378
	bf = m.G10
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, A+94797, b)
	a = m.M
b:
	af = m.G1
	Fn969(m, af+33400, 409, af+4316)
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
	Fn969(m, a3+33400, F, a3+4316)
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
	Fn969(m, aT+33400, 413, aT+4316)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(h)))
	V = bL
	C = aK
	goto p
a:
	aS = m.G1
	Fn969(m, aS+33400, f, aS+4316)
	a = m.M
	i = 0
	goto c
h:
	bl = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[112])))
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
	bi = m.G15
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
	bd = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[110])))
	K = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[111])))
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
	a9 = Fn1066(m, l3, l1+l2<<2, b+64, b+60, l2, H, a8+33419)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 33419
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 95378
	ba = m.G10
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, y+94797, b+32)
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
	ae = Fn972(m, K)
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
	bp = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[113])))
	bq = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[114])))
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
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[115])))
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
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[116])))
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
	bA = m.G21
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
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bC
	au = 0
	c = Fn965(m, w, as, at, au)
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
	bD = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bE = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[118])))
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
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[119])))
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
	h = Fn1067(m, l, S, S)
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
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[116])))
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
func Fn2194(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bu, c, bv, v, l, Z, bw, bx, by, aa, bz, bA, ab, ac, E, bB int32
	var ad, b, L, ae, af, h, bC, bD, ag, bE, N, ah, O, ai, P, aj int32
	var Q, ak, al, bF, bG, bH, am, an, ao, ap, aq, ar, R, F, as, at int32
	var au, bI, S, bJ, w, av, aw, bK, bL, bM, ax, f, bN, bO, T, U int32
	var ay, az, aA, aB, x, aC, n, aD, bP, aE, e, aF, aG, aH, aI, i int32
	var o, bQ, bR, bS, bT, aJ, aK, aL, aM, aN, aO, bU, V, bV, y, aP int32
	var aQ, bW, bX, bY, aR, d, bZ, aS, W, b0, aT, b1, b2, g, b3, aU int32
	var b4, aV, b5, b6, p, aW, aX, b7, b8, X, Y, aY, aZ, a0, a1, z int32
	var q, a2, a3, a4, r, a5, a6, a7, a8, a9, ba, bb, b9, ca, bc, bd int32
	var be, cb, bf, cc, bg, cd, bh, ce, cf, bi, s, t, u, G, H, I int32
	var J, A, B, C, K, D, bj, bk, bl, bm, bn, bo, bp, bq, j, cg int32
	var br, bs, k, bt int32
	_ = by
	bu = m.G0
	c = bu - 16
	m.G0 = c
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if bv != 0 {
		bt = 0
		goto C
	}
	if l2 != 0 {
		goto D
	}
	j = 1497
a:
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cg != 0 {
		goto E
	}
	k = 0
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1817(m, l0)
	a = m.M
	bt = k
C:
	m.G0 = c + 16
	return bt
D:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if l == 0 {
		Z = m.G1
		*(*int32)(unsafe.Add(a, uint32(c))) = Z + 85806
		bw = m.G37
		bx = *(*int32)(unsafe.Add(a, uint32(bw)))
		by = m.Env.PyErr_Format(m, bx, Z+9457, c)
		a = m.M
		j = 1498
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bz = m.G30
	if aa == bz {
		goto F
	}
	bA = m.G31
	if aa != bA {
		goto G
	}
F:
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ab {
		ac = 0
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ab + 1
	ac = 0
H:
	b = l
	L = ac
	ae = 0
I:
	af = c + 12
	h = ae
k:
	if L != 0 {
		goto J
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bD = m.G30
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bC != bD {
		goto K
	}
	if ag <= h {
		goto d
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)+12))
	N = *(*int32)(unsafe.Add(a, uint32(bE+h<<2)))
	ah = *(*int32)(unsafe.Add(a, uint32(N)))
	if ah < 1073741824 {
		P = N
		aj = ah
		goto l
	}
	Q = N
m:
	ar = Q
	R = h + 1
L:
	F = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = ar
	if F == 0 {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < as {
		goto e
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = at
	if at != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
e:
	au = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[120])))
	S = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[121])))
	bJ = *(*int32)(unsafe.Add(a, uint32(S)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bI, S, bJ)
	a = m.M
	if w == 0 {
		goto M
	}
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < av {
		f = w
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = av + 1
	f = w
n:
	bN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bO = m.G21
	if bN == bO {
		goto N
	}
	x = f
	aC = -2147483647
	n = 0
	aD = af
O:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	bP = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bP
	aE = 0
	e = Fn1802(m, x, aD, aC, aE)
	a = m.M
	if n == aE {
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aF {
		goto f
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aG
	if aG != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aH {
		goto o
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aI
	if aI != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
o:
	i = 1497
	o = 0
	if e == o {
		s = i
		t = b
		u = o
		goto c
	}
	bQ = m.G12
	if e == bQ {
		goto p
	}
	bR = m.G11
	if e == bR {
		goto p
	}
	bS = m.G5
	if e != bS {
		goto P
	}
p:
	bT = m.G12
	aL = base.B2i32(e == bT)
Q:
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		goto q
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aN != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	if aL == 0 {
		h = R
		goto k
	}
	aO = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[120])))
	V = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[122])))
	bV = *(*int32)(unsafe.Add(a, uint32(V)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bU, V, bV)
	a = m.M
	if y == 0 {
		goto R
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		d = y
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aP + 1
	d = y
r:
	bZ = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[123])))
	W = *(*int32)(unsafe.Add(a, uint32(v)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(b0)+72))
	if aT == 0 {
		goto S
	}
	b1 = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, W, aS)
	a = m.M
	g = b1
T:
	if g == 0 {
		G = d
		H = i
		I = b
		J = o
		goto g
	}
	b3 = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[124])))
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(b4)+72))
	if aV == 0 {
		goto U
	}
	b5 = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, g, aU)
	a = m.M
	p = b5
V:
	if p == 0 {
		A = d
		B = g
		C = i
		K = b
		D = o
		goto W
	}
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aW {
		goto s
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aX
	if aX != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b8 = m.G21
	if b7 == b8 {
		goto X
	}
	z = d
	q = 0
	a2 = -2147483647
	a3 = af
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	a4 = 0
	r = Fn1802(m, z, a3, a2, a4)
	a = m.M
	if q == a4 {
		goto h
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a5 {
		goto h
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a6
	if a6 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	a7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a7 {
		goto t
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a8
	if a8 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	a9 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a9 {
		goto u
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ba
	if ba != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
u:
	if r != 0 {
		goto Z
	}
	s = i
	t = b
	u = 0
c:
	G = 0
	H = s
	I = t
	J = u
g:
	A = G
	B = 0
	C = H
	K = I
	D = J
W:
	bj = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bj {
		goto v
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bk
	if bk != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
v:
	if D == 0 {
		goto i
	}
	bl = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bl {
		goto i
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bm
	if bm != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
i:
	if A == 0 {
		goto j
	}
	bn = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bn {
		goto j
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bo
	if bo != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	if B == 0 {
		j = C
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bp {
		j = C
		goto a
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bq
	if bq != 0 {
		j = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	j = C
	goto a
w:
	s = 1498
	t = bi
	u = 0
	goto c
G:
	E = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if E == 0 {
		j = 1498
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bB)+112))
	if ad == 0 {
		bi = E
		goto w
	}
	b = E
	L = ad
	ae = -1
	goto I
x:
	s = 1497
	t = b
	u = 0
	goto c
aa:
	cb = m.G12
	bf = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < bf {
		goto ab
	}
	cc = m.G12
	*(*int32)(unsafe.Add(a, uint32(cc))) = bf + 1
ab:
	bg = *(*int32)(unsafe.Add(a, uint32(b)))
	cd = m.G12
	if 1073741823 < bg {
		k = cd
		goto b
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bh
	ce = m.G12
	if bh != 0 {
		k = ce
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	cf = m.G12
	k = cf
	goto b
d:
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < am {
		goto y
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	if an != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
y:
	ao = m.G11
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ap {
		k = ao
		goto b
	}
	aq = m.G11
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap + 1
	k = aq
	goto b
J:
	ak = m.T0[L].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if ak != 0 {
		ar = ak
		R = h
		goto L
	}
	al = m.Env.PyErr_Occurred(m)
	a = m.M
	if al == 0 {
		goto d
	}
	bF = m.G25
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = Fn1841(m, al, bG)
	a = m.M
	if bH == 0 {
		bi = b
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d
l:
	*(*int32)(unsafe.Add(a, uint32(P))) = aj + 1
	Q = P
	goto m
K:
	if ag <= h {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(b+16+h<<2)))
	ai = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ai {
		Q = O
		goto m
	}
	P = O
	aj = ai
	goto l
M:
	aw = m.Env.PyErr_Occurred(m)
	a = m.M
	if aw == 0 {
		goto ac
	}
	bK = m.G15
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_GivenExceptionMatches(m, aw, bL)
	a = m.M
	if bM == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ac:
	ax = Fn1813(m, S)
	a = m.M
	if ax == 0 {
		goto x
	}
	f = ax
	goto n
N:
	T = *(*int32)(unsafe.Add(a, uint32(f)+8))
	U = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ay {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ay + 1
ad:
	az = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < az {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = az + 1
ae:
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		goto z
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	if aB != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	x = T
	aC = 2
	n = U
	aD = c + 8
	goto O
P:
	aJ = 0
	aK = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if aJ <= aK {
		aL = aK
		goto Q
	}
	G = aJ
	H = i
	I = b
	J = e
	goto g
R:
	aQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aQ == 0 {
		goto af
	}
	bW = m.G15
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_GivenExceptionMatches(m, aQ, bX)
	a = m.M
	if bY == 0 {
		s = i
		t = b
		u = o
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
af:
	aR = Fn1813(m, V)
	a = m.M
	if aR == 0 {
		s = i
		t = b
		u = o
		goto c
	}
	d = aR
	goto r
S:
	b2 = m.Env.PyObject_GetAttr(m, W, aS)
	a = m.M
	g = b2
	goto T
U:
	b6 = m.Env.PyObject_GetAttr(m, g, aU)
	a = m.M
	p = b6
	goto V
X:
	X = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aY {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aY + 1
ag:
	aZ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aZ {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aZ + 1
ah:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a0 {
		goto A
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a1
	if a1 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	z = X
	q = Y
	a2 = 2
	a3 = c + 8
	goto Y
Z:
	bb = 0
	b9 = m.G5
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	bc = m.Env.PySequence_Contains(m, r, ca)
	a = m.M
	if bc < bb {
		G = bb
		H = i
		I = b
		J = r
		goto g
	}
	bd = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bd {
		goto B
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = be
	if be != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
B:
	if bc != 1 {
		h = R
		goto k
	}
	goto aa
E:
	br = 0
	Fn2095(m, br)
	a = m.M
	bs = m.G1
	Fn1806(m, bs+31976, j, bs+2056)
	a = m.M
	k = br
	goto b
}
func Fn4309(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aU = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aU
	bR = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[126])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u + 39078
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u + 95378
	a1 = m.G10
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, u+94797, b+16)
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
	Fn4144(m, S+39038, 232, S+2989)
	a = m.M
	s = 0
d:
	m.G0 = b + 112
	return s
B:
	bf = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[128])))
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
	Fn4144(m, aN+39038, e, aN+2989)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = N + 39078
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bb
	bc = m.G10
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, N+84514, b+48)
	a = m.M
	goto b
y:
	a4 = m.G1
	a5 = Fn4275(m, l3, K, b+96, b+88, l2, t, a4+39078)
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v + 39078
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v + 95378
	a7 = m.G10
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, v+94797, b+64)
	a = m.M
	goto b
i:
	if l2 != 1 {
		goto A
	}
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 39078
	aX = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aX
	aY = m.G10
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, E+84514, b)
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
	aW = Fn4275(m, l3, K, b+96, b+88, l2, t, aV+39078)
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
	bj = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[129])))
	F = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[130])))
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
	bo = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[129])))
	G = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[131])))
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
	bt = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bt
	i = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[133])))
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
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[134])))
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
	aq = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[135])))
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
	au = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[128])))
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
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[136])))
	if bF == 0 {
		goto w
	}
	bG = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[135])))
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
	bL = m.G51
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	aC = 0
	Fn4179(m, bM, aC, aC)
	a = m.M
	e = az
	goto a
I:
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto T
	}
	bl = m.G15
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_GivenExceptionMatches(m, aa, bm)
	a = m.M
	if bn == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
T:
	ab = Fn4147(m, F)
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
	bq = m.G15
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_GivenExceptionMatches(m, ae, br)
	a = m.M
	if bs == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
U:
	af = Fn4147(m, G)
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
	aD = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[135])))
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
func Fn4638(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a1, b, Q, a2, r, R, C, S, D, T, a3, a4, E, U, F, V int32
	var s, a5, a6, a7, a8, a9, W, G, H, X, ba, Y, Z, I, i, j int32
	var bb, bc, bd, be, aa, g, bf, bg, bh, h, ab, ac, ad, ae, t, J int32
	var bi, bj, bk, af, ag, bl, bm, c, ah, ai, aj, ak, al, bn, bo, u int32
	var am, K, an, ao, ap, aq, ar, as, bp, L, bq, n, at, au, br, bs int32
	var bt, av, e, bu, bv, N, O, aw, ax, ay, az, aA, k, aB, o, P int32
	var f, aC, aD, aE, aF, v, bw, aG, bx, aH, by, bz, aI, w, aJ, bA int32
	var aK, bB, aL, bC, bD, aM, aN, aO, aP, aQ, d, aR, l, x, aS, aT int32
	var y, aU, aV, p, z, bE, bF, bG, A, aW, aX, B, aY, aZ, a0, q int32
	var bH int64
	_, _ = a7, bG
	a1 = m.G0
	b = a1 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	Q = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a2
	bH = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bH
	if l3 == 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto c
	}
	if r == 0 {
		goto k
	}
	R = l1 + l2<<2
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
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 24961
	a5 = m.G10
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, s+94797, b)
	a = m.M
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		goto g
	}
	aY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aY {
		goto g
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aZ
	if aZ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	a0 = m.G1
	Fn4470(m, a0+72172, 65, a0+1187)
	a = m.M
	q = 0
e:
	m.G0 = b + 80
	return q
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aW {
		goto d
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aX
	if aX != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 24961
	bE = m.G10
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_Format(m, bF, z+94797, b+32)
	a = m.M
	goto c
z:
	p = i + 2
	goto b
A:
	p = i + 3
	goto b
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto B
	}
	bf = m.G1
	bg = m.G6
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	m.Env.PyErr_SetString(m, bh, bf+45664)
	a = m.M
	d = 66
a:
	aR = m.G1
	Fn4470(m, aR+72172, d, aR+1187)
	a = m.M
	l = 0
m:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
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
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		q = l
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aU {
		q = l
		goto e
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aV
	if aV != 0 {
		q = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	q = l
	goto e
n:
	W = (2 - l2) & 3
	if W == 0 {
		I = l2
		goto C
	}
	G = l2
	H = b + 56 + l2<<2
	X = W
D:
	ba = *(*int32)(unsafe.Add(a, uint32(H)))
	if ba == 0 {
		p = G
		goto b
	}
	Y = G + 1
	Z = X + -1
	if Z != 0 {
		G = Y
		H = H + 4
		X = Z
		goto D
	}
	I = Y
C:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = I
	j = b + 56 + I<<2
E:
	bb = *(*int32)(unsafe.Add(a, uint32(j)))
	if bb == 0 {
		p = i
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bc != 0 {
		goto F
	}
	p = i + 1
	goto b
w:
	a8 = m.G1
	a9 = Fn4623(m, l3, R, b+64, b+56, l2, r, a8+74495)
	a = m.M
	if a9 < 0 {
		goto c
	}
	goto n
k:
	if l2 != 2 {
		goto y
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < U {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = U + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto f
l:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < T {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = T + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	a3 = m.G1
	a4 = Fn4623(m, l3, R, b+64, b+56, l2, r, a3+74495)
	a = m.M
	if a4 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto n
x:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < S {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = S + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto l
F:
	bd = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bd == 0 {
		goto z
	}
	be = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if be == 0 {
		goto A
	}
	aa = i + 4
	if aa != 2 {
		i = aa
		j = j + 16
		goto E
	}
	goto f
B:
	h = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ab {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ab + 1
K:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ad = b + 68
	ae = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[139])))
	J = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[140])))
	if J != bi {
		goto L
	}
	af = 24
M:
	ag = *(*int32)(unsafe.Add(a, uint32(t+af)))
	if ag == 0 {
		goto o
	}
	bl = m.T0[ag].(func(*base.Module, int32, int32, int32, int32) int32)(m, t, ad, -2147483646, 0)
	a = m.M
	c = bl
N:
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto p
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	aj = 66
	if c == 0 {
		d = aj
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ak + 1
O:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = al
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	u = m.Env.PyObject_VectorcallMethod(m, bo, b+64, int32(-2147483647), al)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto i
	}
	K = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		ao = K
		goto P
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto i
	}
	ao = an
P:
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if u == 0 {
		d = aj
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
q:
	as = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[142])))
	L = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[143])))
	bq = *(*int32)(unsafe.Add(a, uint32(L)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, bp, L, bq)
	a = m.M
	if n == 0 {
		goto Q
	}
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < at {
		e = n
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = at + 1
	e = n
r:
	bu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bv = m.G21
	if bu == bv {
		goto R
	}
	aA = -2147483648
	k = 0
	aB = b + 68
	o = e
S:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	f = Fn4463(m, o, aB, aA, P)
	a = m.M
	if k == P {
		goto j
	}
	aC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aC {
		goto j
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aD
	if aD != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	aE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aE {
		goto s
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aF
	if aF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
s:
	v = 67
	if f == 0 {
		d = v
		goto a
	}
	bw = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[144])))
	bx = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bx)+76))
	if aH == 0 {
		goto T
	}
	by = m.T0[aH].(func(*base.Module, int32, int32, int32) int32)(m, h, aG, f)
	a = m.M
	aI = by
U:
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if aI < 0 {
		goto V
	}
	if 1073741823 < w {
		goto t
	}
	aJ = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ
	if aJ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	bA = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[145])))
	bB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(bB)+76))
	if aL == 0 {
		goto W
	}
	bC = m.T0[aL].(func(*base.Module, int32, int32, int32) int32)(m, h, aK, ac)
	a = m.M
	aM = bC
X:
	if 0 <= aM {
		goto Y
	}
	d = 68
	goto a
o:
	bm = m.Env.PyObject_VectorcallDict(m, t, ad, int32(-2147483646), int32(0))
	a = m.M
	c = bm
	goto N
L:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(J)+85)))
	if bj&8 == 0 {
		goto o
	}
	bk = *(*int32)(unsafe.Add(a, uint32(J)+28))
	af = bk
	goto M
Q:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto u
	}
	br = m.G15
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_GivenExceptionMatches(m, au, bs)
	a = m.M
	if bt != 0 {
		goto Z
	}
	d = 67
	goto a
u:
	av = Fn4473(m, L)
	a = m.M
	if av != 0 {
		e = av
		goto r
	}
	d = 67
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
R:
	N = *(*int32)(unsafe.Add(a, uint32(e)+8))
	O = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aw {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aw + 1
aa:
	ax = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ax {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ax + 1
ab:
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		goto v
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	aA = 1
	k = O
	aB = b + 64
	o = N
	goto S
T:
	bz = m.Env.PyObject_SetAttr(m, h, aG, f)
	a = m.M
	aI = bz
	goto U
V:
	if 1073741823 < w {
		d = v
		goto a
	}
	aQ = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	if aQ != 0 {
		d = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = v
	goto a
W:
	bD = m.Env.PyObject_SetAttr(m, h, aK, ac)
	a = m.M
	aM = bD
	goto X
Y:
	aN = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < aO {
		l = aN
		goto m
	}
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(aP))) = aO + 1
	l = aP
	goto m
}
func Fn5427(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a3 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a3
	bL = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[147])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 24961
	a6 = m.G10
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, u+94797, b)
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
	Fn5134(m, a1+74219, 1023, a1+2003)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 24961
	bI = m.G10
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, A+94797, b+32)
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
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[148])))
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
	bp = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[149])))
	N = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[150])))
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
	bv = m.G21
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
	e = Fn5122(m, o, an, ao)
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
	au = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[151])))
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
	ay = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[152])))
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
	Fn5134(m, aS+74219, k, aS+2003)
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
	ba = Fn5294(m, l3, U, b+64, I, b+80, l2, t, a9+74495, I)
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
	a5 = Fn5294(m, l3, U, b+64, F, b+80, l2, t, a4+74495, F)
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
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[153])))
	p = Fn5426(m, b+92, bF)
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
	bG = m.G10
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	q = Fn5122(m, bH, b+68, -2147483647)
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
	Fn5167(m, q, S, S, S)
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
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[154])))
	bn = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bo = m.G20
	if bn == bo {
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = v
		goto s
	}
	ae = Fn5356(m, v, bm)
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
	br = m.G15
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_GivenExceptionMatches(m, ah, bs)
	a = m.M
	if bt != 0 {
		goto V
	}
	c = 1027
	goto a
v:
	ai = Fn5132(m, N)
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
func Fn5626(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, a9, b, A, B, C, U, ba, bb, V, bc, W, bd, X, D, Y int32
	var be, Z, bf, aa, E, ab, bg, ac, bh, ad, F, ae, bi, af, bj, ag int32
	var G, bk, k, bl, bm, bn, l, ah, ai, H, aj, bo, n, bp, ak, bq int32
	var br, bs, o, bt, al, bu, I, am, J, K, L, N, an, bv, bw, O int32
	var bx, i, ao, p, by, bz, bA, q, ap, aq, r, ar, as, s, at, au int32
	var t, av, aw, ax, ay, bB, bC, bD, az, e, bE, bF, P, Q, aA, aB int32
	var aC, aD, d, f, aE, aF, bG, h, aG, c, aH, aI, aJ, aK, aL, aM int32
	var bH, bI, bJ, aN, aO, aP, R, S, u, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, g, v, aY, aZ, w, a0, a1, x, a2, a3, y, a4, a5, z, a6 int32
	var a7, j int32
	var a8, bK, bL, bM int64
	_, _ = bn, bA
	T = 0
	a9 = m.G0
	b = a9 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = T
	a8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a8
	A = m.G1
	bK = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bM
	if l3 == T {
		goto r
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto e
	}
	if B == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 67026
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 95378
	by = m.G10
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, p+94797, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if q == 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		goto f
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aq
	if aq != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ar {
		goto g
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = as
	if as != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < at {
		goto h
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = au
	if au != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	t = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if t == 0 {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < av {
		goto i
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aw
	if aw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	ax = m.G1
	Fn5477(m, ax+67011, 16, ax+3391)
	a = m.M
	j = 0
d:
	m.G0 = b + 128
	return j
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if v == 0 {
		goto j
	}
	aY = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aY {
		goto j
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aZ
	if aZ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	w = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if w == 0 {
		goto k
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a0 {
		goto k
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a1
	if a1 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x == 0 {
		goto l
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a2 {
		goto l
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a3
	if a3 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
l:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		goto m
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a4 {
		goto m
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a5
	if a5 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if z == 0 {
		j = g
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a6 {
		j = g
		goto d
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a7
	if a7 != 0 {
		j = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	j = g
	goto d
a:
	aX = m.G1
	Fn5477(m, aX+67011, 43, aX+3391)
	a = m.M
	g = 0
	goto b
n:
	bE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bF = m.G21
	if bE == bF {
		goto D
	}
	d = 0
	f = e
	aE = b + 96 | 4
	aF = -2147483647
E:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	bG = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[160])))
	if h == 0 {
		goto F
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aG + 1
G:
	c = m.Env.PyObject_Vectorcall(m, f, aE, aF, h)
	a = m.M
	if d == 0 {
		goto o
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aH {
		goto o
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	if aI != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aJ {
		goto t
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aK
	if aK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aL {
		goto u
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aM
	if aM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	if c == 0 {
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bI = m.G30
	if bH != bI {
		goto v
	}
	bJ = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, c)
	a = m.M
	if bJ == 0 {
		goto v
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if aN <= 1073741823 {
		goto H
	}
	g = c
	goto b
I:
	ay = m.Env.PyErr_Occurred(m)
	a = m.M
	if ay == 0 {
		goto J
	}
	bB = m.G15
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_GivenExceptionMatches(m, ay, bC)
	a = m.M
	if bD == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
J:
	az = Fn5484(m, O)
	a = m.M
	if az == 0 {
		goto a
	}
	e = az
	goto n
p:
	an = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bw = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[158])))
	O = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[159])))
	bx = *(*int32)(unsafe.Add(a, uint32(O)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, bw, O, bx)
	a = m.M
	if i == 0 {
		goto I
	}
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ao {
		e = i
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ao + 1
	e = i
	goto n
r:
	if l2 != 1 {
		goto C
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aj {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aj + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
	bo = m.G5
	n = *(*int32)(unsafe.Add(a, uint32(bo)))
	if n < 1073741824 {
		goto L
	}
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bp
w:
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = br
	bs = m.G11
	o = *(*int32)(unsafe.Add(a, uint32(bs)))
	if o < 1073741824 {
		goto M
	}
	bt = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bt
x:
	I = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	am = m.G5
	J = I
	K = am
	L = am
	N = I
	goto p
e:
	l = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if l == 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ah {
		goto c
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ai
	if ai != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto c
s:
	ba = m.G1
	bb = Fn5627(m, l3, l1+l2<<2, b+96, b+64, l2, B, ba+67026)
	a = m.M
	if bb < 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if V != 0 {
		D = V
		goto N
	}
	bc = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < W {
		goto O
	}
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(bd))) = W + 1
O:
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	D = X
N:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Y != 0 {
		E = Y
		goto P
	}
	be = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < Z {
		goto Q
	}
	bf = m.G5
	*(*int32)(unsafe.Add(a, uint32(bf))) = Z + 1
Q:
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aa
	E = aa
P:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ab != 0 {
		F = ab
		goto R
	}
	bg = m.G11
	ac = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ac {
		goto S
	}
	bh = m.G11
	*(*int32)(unsafe.Add(a, uint32(bh))) = ac + 1
S:
	ad = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad
	F = ad
R:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ae != 0 {
		G = ae
		goto T
	}
	bi = m.G11
	af = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < af {
		goto U
	}
	bj = m.G11
	*(*int32)(unsafe.Add(a, uint32(bj))) = af + 1
U:
	ag = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ag
	G = ag
T:
	if l2 != 0 {
		J = G
		K = D
		L = E
		N = F
		goto p
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bk != 0 {
		J = G
		K = D
		L = E
		N = F
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 67026
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 95378
	bl = m.G10
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, k+94797, b+32)
	a = m.M
	goto e
B:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	goto s
L:
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(ak))) = n + 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak
	if n == 1073741823 {
		goto w
	}
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(bq))) = n + 2
	goto w
M:
	al = m.G11
	*(*int32)(unsafe.Add(a, uint32(al))) = o + 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = al
	if o == 1073741823 {
		goto x
	}
	bu = m.G11
	*(*int32)(unsafe.Add(a, uint32(bu))) = o + 2
	goto x
D:
	P = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aA {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aA + 1
W:
	aB = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aB {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aB + 1
X:
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		goto y
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	if aD != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	d = Q
	f = P
	aE = b + 96
	aF = 2
	goto E
z:
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	goto a
F:
	if d == 0 {
		goto q
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aS {
		goto q
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	if aT != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aU {
		goto a
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aV
	if aV != 0 {
		goto a
	}
	aW = f
	goto z
Y:
	if 1073741823 < R {
		goto a
	}
	aR = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	if aR == 0 {
		aW = c
		goto z
	}
	goto a
A:
	if 1073741823 < S {
		g = u
		goto b
	}
	aQ = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		g = u
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = u
	goto b
v:
	aP = m.Env.PySequence_List(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if aP == 0 {
		goto Y
	}
	S = R
	u = aP
	goto A
H:
	aO = aN + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	S = aO
	u = c
	goto A
}
func Fn6667(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aa + 85806
	bI = m.G37
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, aa+9457, h+16)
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
	ca = m.G25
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
	*(*int32)(unsafe.Add(a, uint32(h))) = by + 42710
	cq = m.G6
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	w = m.Env.PyObject_CallFunction(m, cr, by+24961, h)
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
	Fn6578(m, bE+31976, 181, bE+2443)
	a = m.M
J:
	x = 0
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6590(m, l0)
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
	bM = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[161])))
	J = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[162])))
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
	al = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[163])))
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
	b3 = m.G12
	aO = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < aO {
		goto ac
	}
	b4 = m.G12
	*(*int32)(unsafe.Add(a, uint32(b4))) = aO + 1
ac:
	aP = *(*int32)(unsafe.Add(a, uint32(b)))
	b5 = m.G12
	if 1073741823 < aP {
		x = b5
		goto e
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aQ
	b6 = m.G12
	if aQ != 0 {
		x = b6
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	b7 = m.G12
	x = b7
	goto e
p:
	bX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bY = m.G21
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
	j = Fn6570(m, z, aC, aB)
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
	bZ = m.G12
	if j == bZ {
		goto z
	}
	b0 = m.G11
	if j == b0 {
		goto z
	}
	b1 = m.G5
	if j != b1 {
		goto af
	}
z:
	b2 = m.G12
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
	au = m.G11
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < av {
		x = au
		goto e
	}
	aw = m.G11
	*(*int32)(unsafe.Add(a, uint32(aw))) = av + 1
	x = aw
	goto e
W:
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj == 0 {
		goto ah
	}
	bO = m.G15
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_GivenExceptionMatches(m, aj, bP)
	a = m.M
	if bQ == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ah:
	ak = Fn6571(m, J)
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
	bW = m.G20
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
	cg = m.G18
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
	cm = m.G18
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
func Fn6727(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bo = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bo
	bT = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[165])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v + 66062
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v + 24961
	br = m.G10
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, v+94797, b+16)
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
	Fn6578(m, bm+66038, 565, bm+2443)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = J + 66062
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J + 24961
	bQ = m.G10
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, J+94797, b+48)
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
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[166])))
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
	Fn6578(m, a9+66038, a6, a9+2443)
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
	bv = Fn6669(m, l3, ag, b+72, b+88, l2, u, bu+66062)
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
	bq = Fn6669(m, l3, ag, b+72, b+88, l2, u, bp+66062)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ax + 18391
	bF = m.G4
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, ax+95018, b)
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
	bI = m.G9
	bJ = m.G1
	if V == bI {
		goto U
	}
	az = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[167])))
	bK = m.G32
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
	bO = Fn6705(m, g, aI, b+104, b+108, b+100, aJ)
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
	bL = m.G31
	if aF == bL {
		goto A
	}
	bM = m.G30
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
func Fn7314(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, a8, b, a9, K, L, R, N, ba, bb, n, D, bc, bd, be, E int32
	var S, k, q, bf, bg, e, T, bh, U, bi, V, bj, F, bk, bl, bm int32
	var W, X, bn, r, Y, bo, bp, c, Z, aa, ab, ac, ad, bq, ae, br int32
	var af, bs, bt, f, ag, ah, ai, bu, bv, d, aj, O, ak, al, am, bw int32
	var an, bx, ao, by, bz, j, ap, bA, aq, bB, ar, bC, bD, as, G, at int32
	var bE, au, bF, av, H, aw, bG, ax, ay, o, bH, bI, az, aA, aB, aC int32
	var aD, aE, aF, p, aG, bJ, w, bK, bL, bM, bN, bO, x, aH, aI, bP int32
	var bQ, aJ, aK, aL, bR, aM, bS, aN, aO, y, I, aP, aQ, bT, aR, bU int32
	var bV, s, t, u, v, aS, aT, aU, aV, aW, aX, g, h, i, aY, z int32
	var A, B, aZ, a0, a1, a2, a3, a4, l, J, a5, a6, a7, C int32
	var bW, P int64
	_, _, _ = be, bm, bH
	Q = 0
	a8 = m.G0
	b = a8 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q
	a9 = m.G1
	bW = *(*int64)(unsafe.Add(a, uint32(a9)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bW
	if l3 == Q {
		goto j
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto b
	}
	if K == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 43603
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F + 95378
	bk = m.G10
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, F+94797, b)
	a = m.M
b:
	a7 = m.G1
	Fn7008(m, a7+43575, 852, a7+4278)
	a = m.M
	C = 0
d:
	m.G0 = b + 64
	return C
c:
	J = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if J == 0 {
		C = l
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a5 {
		C = l
		goto d
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a6
	if a6 != 0 {
		C = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	C = l
	goto d
l:
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aZ {
		goto m
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a0
	if a0 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if z == 0 {
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a1 {
		goto f
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a2
	if a2 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
f:
	if A == 0 {
		l = B
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a3 {
		l = B
		goto c
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a4
	if a4 != 0 {
		l = B
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	l = B
	goto c
a:
	aY = m.G1
	Fn7008(m, aY+43575, i, aY+4278)
	a = m.M
	z = g
	A = h
	B = 0
	goto l
n:
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	g = aU
	h = aV
	i = aX
	goto a
e:
	aS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aS {
		g = s
		h = t
		i = v
		goto a
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aT
	if aT != 0 {
		g = s
		h = t
		i = v
		goto a
	}
	aU = s
	aV = t
	aW = u
	aX = v
	goto n
g:
	I = 860
	aP = m.G1
	Fn7008(m, aP+30638, I, aP+4278)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(y)))
	bT = m.G9
	if 1073741823 < aQ {
		s = c
		t = d
		u = bT
		v = I
		goto e
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aR
	bU = m.G9
	if aR != 0 {
		s = c
		t = d
		u = bU
		v = I
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	bV = m.G9
	s = c
	t = d
	u = bV
	v = I
	goto e
o:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = d
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aG + 1
z:
	bJ = m.G2
	w = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[173])))
	bL = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[174])))
	bM = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[175])))
	bN = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[176])))
	bO = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[177])))
	x = Fn7207(m, bK, bJ+3803, bL, p, bM, bN, bO)
	a = m.M
	if x == 0 {
		y = p
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aH {
		goto p
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aI
	if aI != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[178])))
	aJ = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aJ
	aK = m.Env.PyObject_VectorcallMethod(m, bQ, b+56, int32(-2147483646), int32(0))
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < aL {
		goto q
	}
	bR = m.G9
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = aM
	if aM != 0 {
		goto q
	}
	bS = m.G9
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
q:
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto r
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
r:
	if aK != 0 {
		z = c
		A = d
		B = aK
		goto l
	}
	g = c
	h = d
	i = 860
	goto a
A:
	aF = m.G1
	Fn7008(m, aF+43575, 854, aF+4278)
	a = m.M
	l = q
	goto c
s:
	if r != 0 {
		goto B
	}
	Y = 0
	s = Y
	t = Y
	u = e
	v = 856
	goto e
C:
	bn = m.Env.PyObject_GetAttr(m, k, U)
	a = m.M
	r = bn
	goto s
D:
	if n == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < W {
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	if X != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
h:
	q = 0
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[169])))
	e = Fn6993(m, bg, q, q, q, q)
	a = m.M
	if e == q {
		goto A
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = T + 1
E:
	bh = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[170])))
	bi = *(*int32)(unsafe.Add(a, uint32(k)+4))
	V = *(*int32)(unsafe.Add(a, uint32(bi)+72))
	if V == 0 {
		goto C
	}
	bj = m.T0[V].(func(*base.Module, int32, int32) int32)(m, k, U)
	a = m.M
	r = bj
	goto s
j:
	if l2 != 1 {
		goto y
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < S {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = S + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	k = E
	goto h
k:
	N = 0
	ba = m.G1
	bb = Fn7196(m, l3, l1+l2<<2, b+56, N, b+52, l2, K, ba+43603, N)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bb < N {
		goto D
	}
	if l2 != 0 {
		k = n
		goto h
	}
	if n != 0 {
		k = n
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 43603
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 95378
	bc = m.G10
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, D+94797, b+32)
	a = m.M
	goto b
x:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < R {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = R + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
	goto k
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	c = m.Env.PyObject_VectorcallMethod(m, bp, b+56, int32(-2147483646), int32(0))
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto t
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	ab = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ab {
		goto u
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ac
	if ac != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	ad = 0
	if c == 0 {
		g = 0
		h = ad
		i = 856
		goto a
	}
	bq = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[170])))
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(br)+72))
	if af == 0 {
		goto H
	}
	bs = m.T0[af].(func(*base.Module, int32, int32) int32)(m, c, ae)
	a = m.M
	f = bs
I:
	ag = 857
	if f == 0 {
		g = c
		h = ad
		i = ag
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ah + 1
J:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ai
	bu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	d = m.Env.PyObject_VectorcallMethod(m, bv, b+56, int32(-2147483647), ai)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		goto i
	}
	O = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		al = O
		goto K
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto i
	}
	al = ak
K:
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	if d != 0 {
		goto L
	}
	g = c
	h = 0
	i = ag
	goto a
H:
	bt = m.Env.PyObject_GetAttr(m, c, ae)
	a = m.M
	f = bt
	goto I
L:
	bw = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[179])))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bx)+72))
	if ao == 0 {
		goto M
	}
	by = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, c, an)
	a = m.M
	j = by
N:
	ap = 858
	if j == 0 {
		g = c
		h = d
		i = ap
		goto a
	}
	bA = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[179])))
	bB = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bB)+76))
	if ar == 0 {
		goto O
	}
	bC = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, k, aq, j)
	a = m.M
	as = bC
P:
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if as < 0 {
		goto Q
	}
	if 1073741823 < G {
		goto v
	}
	at = G + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = at
	if at != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	bE = m.G9
	au = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < au {
		goto R
	}
	bF = m.G9
	*(*int32)(unsafe.Add(a, uint32(bF))) = au + 1
R:
	av = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[180])))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[181])))
	if aw < 1 {
		goto w
	}
	bG = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if bG != 28 {
		goto w
	}
	ax = m.G1
	ay = aw + -1
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[181]))) = ay
	o = *(*int32)(unsafe.Add(a, uint32(ax+889188+ay<<2)+3976))
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = 0
	P = 0
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = P
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(o))) = P
	bH = m.Env.PyObject_Init(m, o, H)
	a = m.M
	m.Env.PyObject_GC_Track(m, o)
	a = m.M
	p = o
	goto o
M:
	bz = m.Env.PyObject_GetAttr(m, c, an)
	a = m.M
	j = bz
	goto N
O:
	bD = m.Env.PyObject_SetAttr(m, k, aq, j)
	a = m.M
	as = bD
	goto P
Q:
	if 1073741823 < G {
		g = c
		h = d
		i = ap
		goto a
	}
	aD = G + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	aE = 858
	if aD != 0 {
		g = c
		h = d
		i = aE
		goto a
	}
	aU = c
	aV = d
	aW = j
	aX = aE
	goto n
w:
	bI = *(*int32)(unsafe.Add(a, uint32(H)+152))
	az = m.T0[bI].(func(*base.Module, int32, int32) int32)(m, H, 0)
	a = m.M
	if az != 0 {
		p = az
		goto o
	}
	aA = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aB {
		y = aA
		goto g
	}
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB + 1
	y = aC
	goto g
}
func Fn8266(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn8074(m, l0)
	a = m.M
	J = I
	goto g
b:
	Fn8022(m, s)
	a = m.M
	Fn8022(m, r)
	a = m.M
	Fn8022(m, o)
	a = m.M
	Fn8022(m, q)
	a = m.M
	ai = 0
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cf == ai {
		I = ai
		goto d
	}
	bq = m.G1
	Fn8270(m)
	a = m.M
	Fn8063(m, bq+59541, p, bq+1558)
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
	bI = m.G10
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, bH+32630, u)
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
	bx = m.G10
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	m.Env.PyErr_SetString(m, by, bw+32934)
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
		Fn8268(m)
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
	bA = m.G30
	if aq == bA {
		goto I
	}
	bB = m.G31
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
	be = Fn8269(m, f, h)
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
	bM = m.G30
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
	aO = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[182])))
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
	aR = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[182])))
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
	bR = m.G25
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = Fn8086(m, aQ, bS)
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
	bZ = m.G34
	b0 = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[183])))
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
	b6 = m.G33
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
	b2 = m.G34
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
func Fn8459(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, a3, b, a4, F, G, P, a5, a6, j, B, a7, a8, a9, C, Q int32
	var c, ba, R, bb, S, bc, D, bd, be, bf, T, U, bg, f, V, bh int32
	var H, bi, v, W, X, bj, bk, bl, Y, g, bm, bn, I, J, Z, aa int32
	var ab, ac, w, ad, n, ae, bo, bp, o, af, ag, ah, ai, aj, ak, al int32
	var am, an, ao, bq, ap, br, aq, bs, bt, e, ar, bu, K, bv, x, as int32
	var at, bw, bx, by, au, h, bz, bA, L, N, av, aw, ax, ay, y, az int32
	var p, aA, bB, bC, q, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL int32
	var aM, bD, aN, bE, aO, bF, bG, d, bH, bI, bJ, bK, aP, aQ, aR, aS int32
	var aT, bL, bM, z, aU, r, s, k, aV, aW, t, u, aX, aY, l, aZ int32
	var i, E, a0, a1, a2, A int32
	var bN int64
	_, _ = a9, bf
	O = 0
	a3 = m.G0
	b = a3 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = O
	a4 = m.G1
	bN = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bN
	if l3 == O {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto a
	}
	if F == 0 {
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
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 47144
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 95378
	bd = m.G10
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, D+94797, b)
	a = m.M
a:
	a2 = m.G1
	Fn8063(m, a2+47122, 1551, a2+1558)
	a = m.M
	A = 0
c:
	m.G0 = b + 64
	return A
l:
	if f != 0 {
		goto E
	}
	l = 1561
b:
	aZ = m.G1
	Fn8063(m, aZ+47122, l, aZ+1558)
	a = m.M
	i = 0
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if E == 0 {
		A = i
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a0 {
		A = i
		goto c
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a1
	if a1 != 0 {
		A = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	A = i
	goto c
F:
	bg = m.Env.PyObject_GetAttr(m, c, R)
	a = m.M
	f = bg
	goto l
G:
	if j == 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
f:
	ba = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[185])))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	S = *(*int32)(unsafe.Add(a, uint32(bb)+72))
	if S == 0 {
		goto F
	}
	bc = m.T0[S].(func(*base.Module, int32, int32) int32)(m, c, R)
	a = m.M
	f = bc
	goto l
j:
	if l2 != 1 {
		goto D
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	c = C
	goto f
k:
	a5 = m.G1
	a6 = Fn8248(m, l3, l1+l2<<2, b+56, b+52, l2, F, a5+47144)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a6 < 0 {
		goto G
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
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 47144
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 95378
	a7 = m.G10
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, B+94797, b+32)
	a = m.M
	goto a
C:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < P {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = P + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	goto k
E:
	V = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[186])))
	H = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[187])))
	bi = *(*int32)(unsafe.Add(a, uint32(H)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bh, H, bi)
	a = m.M
	if v == 0 {
		goto J
	}
	W = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < W {
		g = v
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = W + 1
	g = v
m:
	bm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bn = m.G21
	if bm == bn {
		goto K
	}
	w = g
	ad = b + 60
	n = 0
	ae = -2147483647
L:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bp
	o = Fn8056(m, w, ad, ae)
	a = m.M
	if n == 0 {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		goto g
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ag
	if ag != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	ah = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ah {
		goto n
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ai
	if ai != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
n:
	aj = 1561
	if o != 0 {
		goto M
	}
	r = aj
	s = 0
	k = f
e:
	aV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aV {
		goto o
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aW
	if aW != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	if s == 0 {
		l = r
		goto b
	}
	t = r
	u = s
h:
	aX = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aX {
		l = t
		goto b
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aY
	if aY != 0 {
		l = t
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	l = t
	goto b
p:
	r = 1561
	s = 0
	k = f
	goto e
J:
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto N
	}
	bj = m.G15
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_GivenExceptionMatches(m, X, bk)
	a = m.M
	if bl == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	Y = Fn8070(m, H)
	a = m.M
	if Y == 0 {
		goto p
	}
	g = Y
	goto m
K:
	I = *(*int32)(unsafe.Add(a, uint32(g)+8))
	J = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Z {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Z + 1
O:
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
P:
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
	w = I
	ad = b + 56
	n = J
	ae = 2
	goto L
M:
	ak = m.Env.PySequence_Contains(m, o, f)
	a = m.M
	if ak < 0 {
		r = aj
		s = o
		k = f
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto r
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < an {
		goto s
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ao
	if ao != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
s:
	if ak != 1 {
		goto t
	}
	bq = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[189])))
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(br)+72))
	if aq == 0 {
		goto Q
	}
	bs = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, c, ap)
	a = m.M
	e = bs
R:
	if e != 0 {
		goto S
	}
	l = 1562
	goto b
t:
	bD = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[190])))
	bE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(bE)+72))
	if aO == 0 {
		goto T
	}
	bF = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, c, aN)
	a = m.M
	d = bF
U:
	if d != 0 {
		goto V
	}
	l = 1563
	goto b
Q:
	bt = m.Env.PyObject_GetAttr(m, c, ap)
	a = m.M
	e = bt
	goto R
S:
	ar = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[186])))
	K = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[187])))
	bv = *(*int32)(unsafe.Add(a, uint32(K)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, bu, K, bv)
	a = m.M
	if x == 0 {
		goto W
	}
	as = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < as {
		h = x
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = as + 1
	h = x
u:
	bz = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bA = m.G21
	if bz == bA {
		goto X
	}
	y = h
	az = b + 60
	p = 0
	aA = -2147483647
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	bB = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bC
	q = Fn8056(m, y, az, aA)
	a = m.M
	if p == 0 {
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aB {
		goto i
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aC
	if aC != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	aD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aD {
		goto v
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aE
	if aE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
v:
	if q != 0 {
		goto Z
	}
	t = 1562
	u = e
	goto h
W:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto w
	}
	bw = m.G15
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_GivenExceptionMatches(m, at, bx)
	a = m.M
	if by != 0 {
		goto aa
	}
	t = 1562
	u = e
	goto h
w:
	au = Fn8070(m, K)
	a = m.M
	if au != 0 {
		h = au
		goto u
	}
	t = 1562
	u = e
	goto h
aa:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
X:
	L = *(*int32)(unsafe.Add(a, uint32(h)+8))
	N = *(*int32)(unsafe.Add(a, uint32(h)+12))
	av = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < av {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = av + 1
ab:
	aw = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aw {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aw + 1
ac:
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ax {
		goto x
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ay
	if ay != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	y = L
	az = b + 56
	p = N
	aA = 2
	goto Y
Z:
	aF = m.Env.PySequence_Contains(m, q, e)
	a = m.M
	if !(0 <= aF) {
		r = 1562
		s = e
		k = q
		goto e
	}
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
	aI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aI {
		goto z
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aJ
	if aJ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
z:
	if aF != 1 {
		goto t
	}
	aK = m.G11
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < aL {
		i = aK
		goto d
	}
	aM = m.G11
	*(*int32)(unsafe.Add(a, uint32(aM))) = aL + 1
	i = aM
	goto d
T:
	bG = m.Env.PyObject_GetAttr(m, c, aN)
	a = m.M
	d = bG
	goto U
V:
	bH = m.G12
	if d == bH {
		goto A
	}
	bI = m.G11
	if d == bI {
		goto A
	}
	bJ = m.G5
	if d != bJ {
		goto ad
	}
A:
	bK = m.G12
	aR = base.B2i32(d == bK)
ae:
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aS {
		goto B
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	if aT != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	bL = m.G12
	bM = m.G11
	if aR != 0 {
		goto af
	}
	z = bL
ag:
	aU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aU {
		i = z
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aU + 1
	i = z
	goto d
ad:
	aP = 0
	aQ = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if aP <= aQ {
		aR = aQ
		goto ae
	}
	r = 1563
	s = aP
	k = d
	goto e
af:
	z = bM
	goto ag
}
func Fn9168(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a4, b, S, a5, B, C, T, D, U, a6, a7, V, a8, W, a9, X int32
	var E, ba, s, bb, bc, bd, t, Y, Z, u, aa, F, G, ab, be, ac int32
	var bf, ad, v, ae, bg, bh, H, bi, j, af, bj, g, bk, ag, ah, ai int32
	var bl, bm, bn, w, aj, ak, al, am, an, bo, bp, bq, I, br, k, J int32
	var ao, bs, bt, ap, bu, K, bv, l, aq, ar, bw, bx, by, as, e, bz int32
	var bA, L, N, at, au, av, aw, ax, n, h, ay, az, x, aA, aB, aC int32
	var aD, aE, aF, aG, bB, O, bC, o, aH, aI, bD, bE, bF, aJ, d, bG int32
	var aK, bH, aL, bI, bJ, f, y, aM, bK, bL, P, Q, aN, aO, aP, aQ int32
	var i, aR, p, aS, aT, aU, aV, aW, aX, R, aY, c, aZ, q, z, a0 int32
	var a1, A, a2, a3, r int32
	var bM int64
	_, _, _ = bd, bk, bn
	a4 = m.G0
	b = a4 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	S = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a5
	bM = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bM
	if l3 == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto f
	}
	if B == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 55037
	bk = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto E
	}
	ag = g + 7248
F:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	if l2 < 1 {
		goto G
	}
	ah = 2
H:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ah
	if l2 < 1 {
		goto I
	}
	ai = g + 24961
J:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai
	bl = m.G10
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, g+94797, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aj {
		goto g
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ak
	if ak != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	al = m.G1
	Fn9023(m, al+54996, 330, al+2340)
	a = m.M
	r = 0
d:
	m.G0 = b + 80
	return r
o:
	z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if z == 0 {
		goto h
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a0 {
		goto h
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a1
	if a1 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A == 0 {
		r = q
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a2 {
		r = q
		goto d
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a3
	if a3 != 0 {
		r = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	r = q
	goto d
a:
	aZ = m.G1
	Fn9023(m, aZ+54996, c, aZ+2340)
	a = m.M
	q = 0
	goto o
b:
	aG = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[193])))
	O = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[194])))
	bC = *(*int32)(unsafe.Add(a, uint32(O)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bB, O, bC)
	a = m.M
	if o == 0 {
		goto K
	}
	aH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aH {
		d = o
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aH + 1
	d = o
p:
	bG = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[195])))
	bH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(bH)+72))
	if aL == 0 {
		goto L
	}
	bI = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, d, aK)
	a = m.M
	f = bI
M:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto N
	}
	if 1073741823 < y {
		goto q
	}
	aM = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aM
	if aM != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	bK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bL = m.G21
	if bK == bL {
		goto O
	}
	i = 0
	aR = b + 68
	p = f
	aS = -2147483646
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	aT = Fn9033(m, p, aR, aS)
	a = m.M
	if i == 0 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aV
	if aV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	aW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aW {
		goto r
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aX
	if aX != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
r:
	if aT != 0 {
		q = aT
		goto o
	}
	c = 350
	goto a
j:
	ap = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[193])))
	K = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[196])))
	bv = *(*int32)(unsafe.Add(a, uint32(K)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, bu, K, bv)
	a = m.M
	if l == 0 {
		goto Q
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aq {
		e = l
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aq + 1
	e = l
s:
	bz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bA = m.G21
	if bz == bA {
		goto R
	}
	ax = b + 68
	n = e
	h = 0
	ay = -2147483648
S:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	x = Fn9033(m, n, ax, ay)
	a = m.M
	if h == az {
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aA {
		goto k
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aB
	if aB != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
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
	if x != 0 {
		goto T
	}
	c = 349
	goto a
u:
	if 1073741823 < J {
		goto v
	}
	ao = J + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if ao != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	bs = m.G5
	if k == bs {
		goto j
	}
	goto b
U:
	an = m.Env.PyErr_Occurred(m)
	a = m.M
	if an == 0 {
		goto w
	}
	bo = m.G15
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_GivenExceptionMatches(m, an, bp)
	a = m.M
	if bq != 0 {
		goto V
	}
	c = 348
	goto a
W:
	am = af + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = am
	k = j
	J = am
	goto u
e:
	ae = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bh = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[193])))
	H = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[194])))
	bi = *(*int32)(unsafe.Add(a, uint32(H)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, bh, H, bi)
	a = m.M
	if j == 0 {
		goto U
	}
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	if af < 1073741824 {
		goto W
	}
	bj = m.G5
	if j == bj {
		goto j
	}
	goto b
l:
	switch l2 + -1 {
	case 0:
		F = 0
		goto x
	case 1:
		goto X
	default:
		goto D
	}
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if t == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < Y {
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = Z
	if Z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
m:
	a6 = m.G1
	a7 = Fn9127(m, l3, l1+l2<<2, b+64, b+56, l2, B, a6+55037)
	a = m.M
	if a7 < 0 {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if V != 0 {
		E = V
		goto Y
	}
	a8 = m.G12
	W = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < W {
		goto Z
	}
	a9 = m.G12
	*(*int32)(unsafe.Add(a, uint32(a9))) = W + 1
Z:
	X = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	E = X
Y:
	if l2 != 0 {
		v = E
		goto e
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ba != 0 {
		v = E
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 55037
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 95378
	bb = m.G10
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, s+94797, b+32)
	a = m.M
	goto f
n:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	goto m
C:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto n
x:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ab {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ab + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	if F != 0 {
		v = F
		goto e
	}
	be = m.G12
	ac = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ac {
		goto ad
	}
	bf = m.G12
	*(*int32)(unsafe.Add(a, uint32(bf))) = ac + 1
ad:
	ad = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	v = ad
	goto e
X:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aa {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aa + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	F = u
	goto x
E:
	ag = g + 7675
	goto F
G:
	ah = 1
	goto H
I:
	ai = g + 95378
	goto J
w:
	I = Fn9040(m, H)
	a = m.M
	if I != 0 {
		goto af
	}
	c = 348
	goto a
V:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
af:
	br = *(*int32)(unsafe.Add(a, uint32(I)))
	k = I
	J = br
	goto u
v:
	bt = m.G5
	if k != bt {
		goto b
	}
	goto j
Q:
	ar = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar == 0 {
		goto y
	}
	bw = m.G15
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_GivenExceptionMatches(m, ar, bx)
	a = m.M
	if by != 0 {
		goto ag
	}
	c = 349
	goto a
y:
	as = Fn9040(m, K)
	a = m.M
	if as != 0 {
		e = as
		goto s
	}
	c = 349
	goto a
ag:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
R:
	L = *(*int32)(unsafe.Add(a, uint32(e)+8))
	N = *(*int32)(unsafe.Add(a, uint32(e)+12))
	at = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < at {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = at + 1
ah:
	au = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < au {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = au + 1
ai:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto z
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	ax = b + 64
	n = L
	h = N
	ay = 1
	goto S
T:
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aE {
		goto b
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aF
	if aF != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto b
K:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto A
	}
	bD = m.G15
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_GivenExceptionMatches(m, aI, bE)
	a = m.M
	if bF != 0 {
		goto aj
	}
	c = 350
	goto a
A:
	aJ = Fn9040(m, O)
	a = m.M
	if aJ != 0 {
		d = aJ
		goto p
	}
	c = 350
	goto a
aj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
L:
	bJ = m.Env.PyObject_GetAttr(m, d, aK)
	a = m.M
	f = bJ
	goto M
N:
	R = 350
	if 1073741823 < y {
		c = R
		goto a
	}
	aY = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aY
	if aY != 0 {
		c = R
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = R
	goto a
O:
	P = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aN {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aN + 1
ak:
	aO = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aO {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aO + 1
al:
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
	i = Q
	aR = b + 64
	p = P
	aS = 3
	goto P
}
func Fn9170(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a4, b, S, a5, B, C, T, D, U, a6, a7, V, a8, W, a9, X int32
	var E, ba, s, bb, bc, bd, t, Y, Z, u, aa, F, G, ab, be, ac int32
	var bf, ad, v, ae, bg, bh, H, bi, j, af, bj, g, bk, ag, ah, ai int32
	var bl, bm, bn, w, aj, ak, al, am, an, bo, bp, bq, I, br, k, J int32
	var ao, bs, bt, ap, bu, K, bv, l, aq, ar, bw, bx, by, as, e, bz int32
	var bA, L, N, at, au, av, aw, ax, n, h, ay, az, x, aA, aB, aC int32
	var aD, aE, aF, aG, bB, O, bC, o, aH, aI, bD, bE, bF, aJ, d, bG int32
	var aK, bH, aL, bI, bJ, f, y, aM, bK, bL, P, Q, aN, aO, aP, aQ int32
	var i, aR, p, aS, aT, aU, aV, aW, aX, R, aY, c, aZ, q, z, a0 int32
	var a1, A, a2, a3, r int32
	var bM int64
	_, _, _ = bd, bk, bn
	a4 = m.G0
	b = a4 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	S = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a5
	bM = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[198])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bM
	if l3 == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto f
	}
	if B == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 18137
	bk = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto E
	}
	ag = g + 7248
F:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	if l2 < 1 {
		goto G
	}
	ah = 2
H:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ah
	if l2 < 1 {
		goto I
	}
	ai = g + 24961
J:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai
	bl = m.G10
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, g+94797, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aj {
		goto g
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ak
	if ak != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	al = m.G1
	Fn9023(m, al+18086, 363, al+2340)
	a = m.M
	r = 0
d:
	m.G0 = b + 80
	return r
o:
	z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if z == 0 {
		goto h
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a0 {
		goto h
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a1
	if a1 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A == 0 {
		r = q
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a2 {
		r = q
		goto d
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a3
	if a3 != 0 {
		r = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	r = q
	goto d
a:
	aZ = m.G1
	Fn9023(m, aZ+18086, c, aZ+2340)
	a = m.M
	q = 0
	goto o
b:
	aG = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[193])))
	O = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[194])))
	bC = *(*int32)(unsafe.Add(a, uint32(O)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bB, O, bC)
	a = m.M
	if o == 0 {
		goto K
	}
	aH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aH {
		d = o
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aH + 1
	d = o
p:
	bG = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[199])))
	bH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(bH)+72))
	if aL == 0 {
		goto L
	}
	bI = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, d, aK)
	a = m.M
	f = bI
M:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto N
	}
	if 1073741823 < y {
		goto q
	}
	aM = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aM
	if aM != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	bK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bL = m.G21
	if bK == bL {
		goto O
	}
	i = 0
	aR = b + 68
	p = f
	aS = -2147483646
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	aT = Fn9033(m, p, aR, aS)
	a = m.M
	if i == 0 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aV
	if aV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	aW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aW {
		goto r
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aX
	if aX != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
r:
	if aT != 0 {
		q = aT
		goto o
	}
	c = 378
	goto a
j:
	ap = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[193])))
	K = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[196])))
	bv = *(*int32)(unsafe.Add(a, uint32(K)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, bu, K, bv)
	a = m.M
	if l == 0 {
		goto Q
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aq {
		e = l
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aq + 1
	e = l
s:
	bz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bA = m.G21
	if bz == bA {
		goto R
	}
	ax = b + 68
	n = e
	h = 0
	ay = -2147483648
S:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	x = Fn9033(m, n, ax, ay)
	a = m.M
	if h == az {
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aA {
		goto k
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aB
	if aB != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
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
	if x != 0 {
		goto T
	}
	c = 377
	goto a
u:
	if 1073741823 < J {
		goto v
	}
	ao = J + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if ao != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	bs = m.G5
	if k == bs {
		goto j
	}
	goto b
U:
	an = m.Env.PyErr_Occurred(m)
	a = m.M
	if an == 0 {
		goto w
	}
	bo = m.G15
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_GivenExceptionMatches(m, an, bp)
	a = m.M
	if bq != 0 {
		goto V
	}
	c = 376
	goto a
W:
	am = af + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = am
	k = j
	J = am
	goto u
e:
	ae = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bh = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[193])))
	H = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[194])))
	bi = *(*int32)(unsafe.Add(a, uint32(H)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, bh, H, bi)
	a = m.M
	if j == 0 {
		goto U
	}
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	if af < 1073741824 {
		goto W
	}
	bj = m.G5
	if j == bj {
		goto j
	}
	goto b
l:
	switch l2 + -1 {
	case 0:
		F = 0
		goto x
	case 1:
		goto X
	default:
		goto D
	}
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if t == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < Y {
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = Z
	if Z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
m:
	a6 = m.G1
	a7 = Fn9127(m, l3, l1+l2<<2, b+64, b+56, l2, B, a6+18137)
	a = m.M
	if a7 < 0 {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if V != 0 {
		E = V
		goto Y
	}
	a8 = m.G12
	W = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < W {
		goto Z
	}
	a9 = m.G12
	*(*int32)(unsafe.Add(a, uint32(a9))) = W + 1
Z:
	X = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	E = X
Y:
	if l2 != 0 {
		v = E
		goto e
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ba != 0 {
		v = E
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 18137
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 95378
	bb = m.G10
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, s+94797, b+32)
	a = m.M
	goto f
n:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	goto m
C:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto n
x:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ab {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ab + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	if F != 0 {
		v = F
		goto e
	}
	be = m.G12
	ac = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ac {
		goto ad
	}
	bf = m.G12
	*(*int32)(unsafe.Add(a, uint32(bf))) = ac + 1
ad:
	ad = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	v = ad
	goto e
X:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aa {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aa + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	F = u
	goto x
E:
	ag = g + 7675
	goto F
G:
	ah = 1
	goto H
I:
	ai = g + 95378
	goto J
w:
	I = Fn9040(m, H)
	a = m.M
	if I != 0 {
		goto af
	}
	c = 376
	goto a
V:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
af:
	br = *(*int32)(unsafe.Add(a, uint32(I)))
	k = I
	J = br
	goto u
v:
	bt = m.G5
	if k != bt {
		goto b
	}
	goto j
Q:
	ar = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar == 0 {
		goto y
	}
	bw = m.G15
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_GivenExceptionMatches(m, ar, bx)
	a = m.M
	if by != 0 {
		goto ag
	}
	c = 377
	goto a
y:
	as = Fn9040(m, K)
	a = m.M
	if as != 0 {
		e = as
		goto s
	}
	c = 377
	goto a
ag:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
R:
	L = *(*int32)(unsafe.Add(a, uint32(e)+8))
	N = *(*int32)(unsafe.Add(a, uint32(e)+12))
	at = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < at {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = at + 1
ah:
	au = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < au {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = au + 1
ai:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto z
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	ax = b + 64
	n = L
	h = N
	ay = 1
	goto S
T:
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aE {
		goto b
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aF
	if aF != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto b
K:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto A
	}
	bD = m.G15
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_GivenExceptionMatches(m, aI, bE)
	a = m.M
	if bF != 0 {
		goto aj
	}
	c = 378
	goto a
A:
	aJ = Fn9040(m, O)
	a = m.M
	if aJ != 0 {
		d = aJ
		goto p
	}
	c = 378
	goto a
aj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
L:
	bJ = m.Env.PyObject_GetAttr(m, d, aK)
	a = m.M
	f = bJ
	goto M
N:
	R = 378
	if 1073741823 < y {
		c = R
		goto a
	}
	aY = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aY
	if aY != 0 {
		c = R
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = R
	goto a
O:
	P = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aN {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aN + 1
ak:
	aO = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aO {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aO + 1
al:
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
	i = Q
	aR = b + 64
	p = P
	aS = 3
	goto P
}
func Fn9171(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a4, b, S, a5, B, C, T, D, U, a6, a7, V, a8, W, a9, X int32
	var E, ba, s, bb, bc, bd, t, Y, Z, u, aa, F, G, ab, be, ac int32
	var bf, ad, v, ae, bg, bh, H, bi, j, af, bj, g, bk, ag, ah, ai int32
	var bl, bm, bn, w, aj, ak, al, am, an, bo, bp, bq, I, br, k, J int32
	var ao, bs, bt, ap, bu, K, bv, l, aq, ar, bw, bx, by, as, e, bz int32
	var bA, L, N, at, au, av, aw, ax, n, h, ay, az, x, aA, aB, aC int32
	var aD, aE, aF, aG, bB, O, bC, o, aH, aI, bD, bE, bF, aJ, d, bG int32
	var aK, bH, aL, bI, bJ, f, y, aM, bK, bL, P, Q, aN, aO, aP, aQ int32
	var i, aR, p, aS, aT, aU, aV, aW, aX, R, aY, c, aZ, q, z, a0 int32
	var a1, A, a2, a3, r int32
	var bM int64
	_, _, _ = bd, bk, bn
	a4 = m.G0
	b = a4 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	S = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a5
	bM = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[198])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bM
	if l3 == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto f
	}
	if B == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 43273
	bk = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto E
	}
	ag = g + 7248
F:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	if l2 < 1 {
		goto G
	}
	ah = 2
H:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ah
	if l2 < 1 {
		goto I
	}
	ai = g + 24961
J:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai
	bl = m.G10
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, g+94797, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aj {
		goto g
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ak
	if ak != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	al = m.G1
	Fn9023(m, al+43227, 380, al+2340)
	a = m.M
	r = 0
d:
	m.G0 = b + 80
	return r
o:
	z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if z == 0 {
		goto h
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a0 {
		goto h
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a1
	if a1 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A == 0 {
		r = q
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a2 {
		r = q
		goto d
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a3
	if a3 != 0 {
		r = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	r = q
	goto d
a:
	aZ = m.G1
	Fn9023(m, aZ+43227, c, aZ+2340)
	a = m.M
	q = 0
	goto o
b:
	aG = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[193])))
	O = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[194])))
	bC = *(*int32)(unsafe.Add(a, uint32(O)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bB, O, bC)
	a = m.M
	if o == 0 {
		goto K
	}
	aH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aH {
		d = o
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aH + 1
	d = o
p:
	bG = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[200])))
	bH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(bH)+72))
	if aL == 0 {
		goto L
	}
	bI = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, d, aK)
	a = m.M
	f = bI
M:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto N
	}
	if 1073741823 < y {
		goto q
	}
	aM = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aM
	if aM != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	bK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bL = m.G21
	if bK == bL {
		goto O
	}
	i = 0
	aR = b + 68
	p = f
	aS = -2147483646
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	aT = Fn9033(m, p, aR, aS)
	a = m.M
	if i == 0 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aV
	if aV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	aW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aW {
		goto r
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aX
	if aX != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
r:
	if aT != 0 {
		q = aT
		goto o
	}
	c = 394
	goto a
j:
	ap = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[193])))
	K = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[196])))
	bv = *(*int32)(unsafe.Add(a, uint32(K)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, bu, K, bv)
	a = m.M
	if l == 0 {
		goto Q
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aq {
		e = l
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aq + 1
	e = l
s:
	bz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bA = m.G21
	if bz == bA {
		goto R
	}
	ax = b + 68
	n = e
	h = 0
	ay = -2147483648
S:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	x = Fn9033(m, n, ax, ay)
	a = m.M
	if h == az {
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aA {
		goto k
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aB
	if aB != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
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
	if x != 0 {
		goto T
	}
	c = 393
	goto a
u:
	if 1073741823 < J {
		goto v
	}
	ao = J + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if ao != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	bs = m.G5
	if k == bs {
		goto j
	}
	goto b
U:
	an = m.Env.PyErr_Occurred(m)
	a = m.M
	if an == 0 {
		goto w
	}
	bo = m.G15
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_GivenExceptionMatches(m, an, bp)
	a = m.M
	if bq != 0 {
		goto V
	}
	c = 392
	goto a
W:
	am = af + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = am
	k = j
	J = am
	goto u
e:
	ae = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bh = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[193])))
	H = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[194])))
	bi = *(*int32)(unsafe.Add(a, uint32(H)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, bh, H, bi)
	a = m.M
	if j == 0 {
		goto U
	}
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	if af < 1073741824 {
		goto W
	}
	bj = m.G5
	if j == bj {
		goto j
	}
	goto b
l:
	switch l2 + -1 {
	case 0:
		F = 0
		goto x
	case 1:
		goto X
	default:
		goto D
	}
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if t == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < Y {
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = Z
	if Z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
m:
	a6 = m.G1
	a7 = Fn9127(m, l3, l1+l2<<2, b+64, b+56, l2, B, a6+43273)
	a = m.M
	if a7 < 0 {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if V != 0 {
		E = V
		goto Y
	}
	a8 = m.G12
	W = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < W {
		goto Z
	}
	a9 = m.G12
	*(*int32)(unsafe.Add(a, uint32(a9))) = W + 1
Z:
	X = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	E = X
Y:
	if l2 != 0 {
		v = E
		goto e
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ba != 0 {
		v = E
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 43273
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 95378
	bb = m.G10
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, s+94797, b+32)
	a = m.M
	goto f
n:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	goto m
C:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto n
x:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ab {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ab + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	if F != 0 {
		v = F
		goto e
	}
	be = m.G12
	ac = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ac {
		goto ad
	}
	bf = m.G12
	*(*int32)(unsafe.Add(a, uint32(bf))) = ac + 1
ad:
	ad = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	v = ad
	goto e
X:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aa {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aa + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	F = u
	goto x
E:
	ag = g + 7675
	goto F
G:
	ah = 1
	goto H
I:
	ai = g + 95378
	goto J
w:
	I = Fn9040(m, H)
	a = m.M
	if I != 0 {
		goto af
	}
	c = 392
	goto a
V:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
af:
	br = *(*int32)(unsafe.Add(a, uint32(I)))
	k = I
	J = br
	goto u
v:
	bt = m.G5
	if k != bt {
		goto b
	}
	goto j
Q:
	ar = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar == 0 {
		goto y
	}
	bw = m.G15
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_GivenExceptionMatches(m, ar, bx)
	a = m.M
	if by != 0 {
		goto ag
	}
	c = 393
	goto a
y:
	as = Fn9040(m, K)
	a = m.M
	if as != 0 {
		e = as
		goto s
	}
	c = 393
	goto a
ag:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
R:
	L = *(*int32)(unsafe.Add(a, uint32(e)+8))
	N = *(*int32)(unsafe.Add(a, uint32(e)+12))
	at = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < at {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = at + 1
ah:
	au = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < au {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = au + 1
ai:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto z
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	ax = b + 64
	n = L
	h = N
	ay = 1
	goto S
T:
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aE {
		goto b
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aF
	if aF != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto b
K:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto A
	}
	bD = m.G15
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_GivenExceptionMatches(m, aI, bE)
	a = m.M
	if bF != 0 {
		goto aj
	}
	c = 394
	goto a
A:
	aJ = Fn9040(m, O)
	a = m.M
	if aJ != 0 {
		d = aJ
		goto p
	}
	c = 394
	goto a
aj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
L:
	bJ = m.Env.PyObject_GetAttr(m, d, aK)
	a = m.M
	f = bJ
	goto M
N:
	R = 394
	if 1073741823 < y {
		c = R
		goto a
	}
	aY = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aY
	if aY != 0 {
		c = R
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = R
	goto a
O:
	P = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aN {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aN + 1
ak:
	aO = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aO {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aO + 1
al:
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
	i = Q
	aR = b + 64
	p = P
	aS = 3
	goto P
}
func Fn9462(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a2, b, g, a3, v, w, L, x, N, y, O, z, P, A, Q, B int32
	var R, a4, a5, S, a6, T, a7, U, C, a8, a9, V, ba, bb, bc, bd int32
	var W, be, bf, bg, bh, X, bi, bj, bk, bl, Y, bm, bn, bo, h, bp int32
	var bq, br, i, Z, aa, c, D, ab, ac, E, ad, ae, af, F, ag, ah int32
	var ai, aj, G, ak, al, am, an, ao, j, ap, aq, H, ar, as, at, I int32
	var au, bs, av, bt, aw, J, bu, ax, bv, bw, bx, ay, by, bz, bA, az int32
	var bB, bC, bD, aA, bE, bF, d, bG, aB, bH, k, aC, aD, aE, aF, l int32
	var aG, aH, n, aI, aJ, o, aK, aL, bI, p, aM, bJ, aN, bK, bL, e int32
	var bM, aO, aP, aQ, bN, bO, bP, q, aR, aS, r, aT, aU, s, aV, aW int32
	var t, aX, aY, u, aZ, a0, a1, f int32
	var K, bQ, bR, bS int64
	_, _, _ = br, bM, bP
	a2 = m.G0
	b = a2 - 128
	m.G0 = b
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = K
	g = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a3
	bQ = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[202])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[204])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bS
	if l3 == 0 {
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto d
	}
	if v == 0 {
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
		goto s
	case 5:
		goto t
	case 6:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 74495
	bM = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto C
	}
	aO = e + 7248
D:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO
	if l2 < 1 {
		goto E
	}
	aP = 6
F:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aP
	if l2 < 1 {
		goto G
	}
	aQ = e + 24961
H:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aQ
	bN = m.G10
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, e+94797, b)
	a = m.M
a:
	q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if q == 0 {
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aR {
		goto e
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aS
	if aS != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if r == 0 {
		goto f
	}
	aT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aT {
		goto f
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aU
	if aU != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if s == 0 {
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aV {
		goto g
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aW
	if aW != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if t == 0 {
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aX {
		goto h
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aY
	if aY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if u == 0 {
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aZ {
		goto i
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a0
	if a0 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	a1 = m.G1
	Fn9351(m, a1+70578, 125, a1+3646)
	a = m.M
	f = 0
b:
	m.G0 = b + 128
	return f
c:
	bG = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < aB {
		goto I
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = aB + 1
I:
	k = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if k == 0 {
		goto j
	}
	aC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aC {
		goto j
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aD
	if aD != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		goto u
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	l = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if l == 0 {
		goto k
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aG {
		goto k
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aH
	if aH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	n = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if n == 0 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aI {
		goto l
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aJ
	if aJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	o = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if o == 0 {
		goto m
	}
	aK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aK {
		goto m
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aL
	if aL != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	bI = m.G5
	p = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if p == 0 {
		f = bI
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(p)))
	bJ = m.G5
	if 1073741823 < aM {
		f = bJ
		goto b
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aN
	bK = m.G5
	if aN != 0 {
		f = bK
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	bL = m.G5
	f = bL
	goto b
n:
	c = 1
	switch l2 + -1 {
	case 0:
		aq = c
		H = 0
		ar = c
		as = c
		at = c
		goto v
	case 1:
		al = c
		am = c
		an = c
		ao = c
		goto w
	case 2:
		ah = c
		ai = c
		aj = c
		goto x
	case 3:
		ae = c
		af = c
		goto y
	case 4:
		ac = c
		goto z
	case 5:
		goto J
	default:
		goto B
	}
d:
	i = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if i == 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Z {
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aa
	if aa != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
o:
	a4 = m.G1
	a5 = Fn9438(m, l3, l1+l2<<2, b+64, b+96, l2, v, a4+74495)
	a = m.M
	if a5 < 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if S != 0 {
		C = S
		goto K
	}
	a6 = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < T {
		goto L
	}
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a7))) = T + 1
L:
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = U
	C = U
K:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a8 != 0 {
		goto M
	}
	a9 = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < V {
		goto N
	}
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(ba))) = V + 1
N:
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bb
M:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bc != 0 {
		goto O
	}
	bd = m.G12
	W = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < W {
		goto P
	}
	be = m.G12
	*(*int32)(unsafe.Add(a, uint32(be))) = W + 1
P:
	bf = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bf
O:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bg != 0 {
		goto Q
	}
	bh = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < X {
		goto R
	}
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(bi))) = X + 1
R:
	bj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bj
Q:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bk != 0 {
		goto S
	}
	bl = m.G11
	Y = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < Y {
		goto T
	}
	bm = m.G11
	*(*int32)(unsafe.Add(a, uint32(bm))) = Y + 1
T:
	bn = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bn
S:
	if l2 != 0 {
		d = C
		goto c
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bo != 0 {
		d = C
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 95378
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, h+94797, b+32)
	a = m.M
	goto d
p:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < R {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = R + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = B
	goto o
q:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Q {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Q + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = A
	goto p
r:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < P {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = P + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = z
	goto q
s:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < O {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = O + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y
	goto r
t:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < N {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = N + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = x
	goto s
A:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < L {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = L + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = w
	goto t
v:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < au {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = au + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = I
	if H != 0 {
		J = H
		goto ab
	}
	bs = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < av {
		goto ac
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(bt))) = av + 1
ac:
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aw
	J = aw
ab:
	if as == 0 {
		goto ad
	}
	bu = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ax {
		goto ae
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = ax + 1
ae:
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bw
ad:
	if ar == 0 {
		goto af
	}
	bx = m.G12
	ay = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ay {
		goto ag
	}
	by = m.G12
	*(*int32)(unsafe.Add(a, uint32(by))) = ay + 1
ag:
	bz = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bz
af:
	if aq == 0 {
		goto ah
	}
	bA = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < az {
		goto ai
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(bB))) = az + 1
ai:
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bC
ah:
	if at == 0 {
		d = J
		goto c
	}
	bD = m.G11
	aA = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < aA {
		goto aj
	}
	bE = m.G11
	*(*int32)(unsafe.Add(a, uint32(bE))) = aA + 1
aj:
	bF = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bF
	d = J
	goto c
w:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ap + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = j
	aq = am
	H = j
	ar = an
	as = ao
	at = al
	goto v
x:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ak {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ak + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	al = ah
	am = ai
	an = aj
	ao = 0
	goto w
y:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ag {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ag + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = F
	ah = ae
	ai = af
	aj = 0
	goto x
z:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ad {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ad + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = E
	ae = ac
	af = 0
	goto y
J:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ab {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ab + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = D
	ac = 0
	goto z
C:
	aO = e + 7675
	goto D
E:
	aP = 1
	goto F
G:
	aQ = e + 95378
	goto H
}
func Fn10024(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aD, b, c, aE, g, k, q, L, aF, aG, r, N, s, t, u, O int32
	var P, v, w, Q, aH, R, S, aI, aJ, x, T, y, U, aK, V, aL int32
	var aM, aN, aO, W, aP, aQ, aR, aS, X, aT, aU, aV, aW, Y, aX, aY int32
	var aZ, a0, Z, a1, a2, a3, a4, aa, a5, a6, a7, a8, ab, a9, ba, bb int32
	var bc, ac, bd, be, bf, bg, ad, bh, bi, bj, bk, ae, bl, bm, af, ag int32
	var z, A, bn, ah, ai, B, d, e, bo, bp, bq, br, aj, C, ak, bs int32
	var f, bt, al, am, bu, an, bv, bw, ao, D, bx, by, ap, l, bz, bA int32
	var bB, bC, bD, E, bE, bF, aq, bG, bH, F, bI, bJ, ar, bK, bL, G int32
	var bM, bN, as, bO, bP, H, bQ, bR, at, bS, bT, I, bU, bV, bW, bX int32
	var au, bY, J, n, av, aw, bZ, ax, h, o, b0, b1, b2, i, K, p int32
	var ay, az, aA, aB, aC int32
	var j, b3, b4, b5, b6, b7 int64
	_, _ = bB, b2
	aD = m.G0
	b = aD - 160
	m.G0 = b
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = j
	c = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aE
	b3 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[207])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[210])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b7
	if l3 == 0 {
		goto f
	}
	g = 0
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < g {
		i = g
		goto b
	}
	if k == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 10824
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 95378
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, l+94797, b)
	a = m.M
	i = 0
b:
	K = i
m:
	p = *(*int32)(unsafe.Add(a, uint32(b+112+K)))
	if p == 0 {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ay {
		goto d
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = az
	if az != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
d:
	aA = K + 4
	if aA != 40 {
		K = aA
		goto m
	}
	aB = m.G1
	Fn9972(m, aB+10788, 159, aB+3962)
	a = m.M
	aC = 0
n:
	m.G0 = b + 160
	return aC
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 10824
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 95378
	b0 = m.G10
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, o+94797, b+32)
	a = m.M
	i = g
	goto b
o:
	h = d + 2
	goto a
p:
	h = d + 3
	goto a
c:
	bX = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < au {
		goto q
	}
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(bY))) = au + 1
q:
	J = 0
r:
	n = *(*int32)(unsafe.Add(a, uint32(b+112+J)))
	if n == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < av {
		goto e
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aw
	if aw != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
e:
	bZ = m.G5
	ax = J + 4
	if ax != 40 {
		J = ax
		goto r
	}
	aC = bZ
	goto n
h:
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bE
	if 1073741823 < E {
		goto s
	}
	bF = m.G5
	aq = E + 1
	*(*int32)(unsafe.Add(a, uint32(bF))) = aq
	F = aq
t:
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bI
	if 1073741823 < F {
		goto u
	}
	bJ = m.G5
	ar = F + 1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ar
	G = ar
v:
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bM
	if 1073741823 < G {
		goto w
	}
	bN = m.G5
	as = G + 1
	*(*int32)(unsafe.Add(a, uint32(bN))) = as
	H = as
x:
	bQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bQ
	if 1073741823 < H {
		goto y
	}
	bR = m.G5
	at = H + 1
	*(*int32)(unsafe.Add(a, uint32(bR))) = at
	I = at
z:
	bU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bU
	if 1073741823 < I {
		goto A
	}
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(bV))) = I + 1
A:
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bW
	goto c
i:
	bC = m.G5
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	E = bD
	goto h
f:
	if l2 != 1 {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ak {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ak + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = C
	bs = m.G5
	f = *(*int32)(unsafe.Add(a, uint32(bs)))
	if f < 1073741824 {
		goto C
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bt
D:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = am
	bu = *(*int32)(unsafe.Add(a, uint32(am)))
	D = bu
E:
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bx
	if 1073741823 < D {
		goto i
	}
	by = m.G5
	ap = D + 1
	*(*int32)(unsafe.Add(a, uint32(by))) = ap
	E = ap
	goto h
g:
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+87)))
	if aG&4 == 0 {
		goto F
	}
	r = l2 << 2
	N = l1 + r
	s = b + 64 + r
	t = 0
G:
	u = t << 2
	O = *(*int32)(unsafe.Add(a, uint32(l3+16+u)))
	P = *(*int32)(unsafe.Add(a, uint32(s)))
	if P == 0 {
		goto H
	}
	v = b + 112 + r
	w = s + 4
	Q = P
I:
	aH = *(*int32)(unsafe.Add(a, uint32(Q)))
	if aH == O {
		goto J
	}
	R = 4
	S = *(*int32)(unsafe.Add(a, uint32(w)))
	if S != 0 {
		v = v + R
		w = w + R
		Q = S
		goto I
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	aI = m.G1
	aJ = Fn10019(m, O, b+64, s, b+156, aI+10824)
	a = m.M
	switch aJ + 1 {
	case 0:
		i = g
		goto b
	default:
	case 2:
		goto K
	}
j:
	V = t + 1
	if V != k {
		t = V
		goto G
	}
L:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aN != 0 {
		goto M
	}
	aO = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < W {
		goto N
	}
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(aP))) = W + 1
N:
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aQ
M:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aR != 0 {
		goto O
	}
	aS = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < X {
		goto P
	}
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(aT))) = X + 1
P:
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aU
O:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aV != 0 {
		goto Q
	}
	aW = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < Y {
		goto R
	}
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(aX))) = Y + 1
R:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aY
Q:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aZ != 0 {
		goto S
	}
	a0 = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < Z {
		goto T
	}
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a1))) = Z + 1
T:
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a2
S:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if a3 != 0 {
		goto U
	}
	a4 = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < aa {
		goto V
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = aa + 1
V:
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a6
U:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if a7 != 0 {
		goto W
	}
	a8 = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ab {
		goto X
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = ab + 1
X:
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ba
W:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bb != 0 {
		goto Y
	}
	bc = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ac {
		goto Z
	}
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(bd))) = ac + 1
Z:
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = be
Y:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bf != 0 {
		goto aa
	}
	bg = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ad {
		goto ab
	}
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(bh))) = ad + 1
ab:
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bi
aa:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bj != 0 {
		goto ac
	}
	bk = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ae {
		goto ad
	}
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(bl))) = ae + 1
ad:
	bm = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bm
ac:
	if 0 < l2 {
		goto c
	}
	af = (1 - l2) & 3
	if af == 0 {
		B = l2
		goto ae
	}
	ag = af
	z = l2
	A = b + 112 + l2<<2
af:
	bn = *(*int32)(unsafe.Add(a, uint32(A)))
	if bn == 0 {
		h = z
		goto a
	}
	ah = z + 1
	ai = ag + -1
	if ai != 0 {
		ag = ai
		z = ah
		A = A + 4
		goto af
	}
	B = ah
ae:
	if uint32(l2+2) < 3 {
		goto c
	}
	d = B
	e = b + 112 + B<<2
ag:
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	if bo == 0 {
		h = d
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if bp != 0 {
		goto ah
	}
	h = d + 1
	goto a
k:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < L {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = L + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = q
	goto g
F:
	aL = m.G1
	aM = Fn10020(m, l3, b+64, b+112, l2, k, aL+10824, 1)
	a = m.M
	if aM < 0 {
		i = g
		goto b
	}
	goto L
K:
	y = *(*int32)(unsafe.Add(a, uint32(N+u)))
	U = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < U {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = U + 1
aj:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b+112+aK<<2))) = y
	goto j
J:
	x = *(*int32)(unsafe.Add(a, uint32(N+u)))
	T = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < T {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = T + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(v))) = x
	goto j
ah:
	bq = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if bq == 0 {
		goto o
	}
	br = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if br == 0 {
		goto p
	}
	aj = d + 4
	if aj != 1 {
		d = aj
		e = e + 16
		goto ag
	}
	goto c
al:
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(an))) = f + 2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = an
	if f < 1073741822 {
		goto am
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bv
	goto i
C:
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(al))) = f + 1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = al
	if f != 1073741823 {
		goto al
	}
	goto D
am:
	bw = m.G5
	ao = f + 3
	*(*int32)(unsafe.Add(a, uint32(bw))) = ao
	D = ao
	goto E
s:
	bG = m.G5
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	F = bH
	goto t
u:
	bK = m.G5
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	G = bL
	goto v
w:
	bO = m.G5
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	H = bP
	goto x
y:
	bS = m.G5
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	I = bT
	goto z
}
func Fn10028(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aD, b, c, aE, g, k, q, L, aF, aG, r, N, s, t, u, O int32
	var P, v, w, Q, aH, R, S, aI, aJ, x, T, y, U, aK, V, aL int32
	var aM, aN, aO, W, aP, aQ, aR, aS, X, aT, aU, aV, aW, Y, aX, aY int32
	var aZ, a0, Z, a1, a2, a3, a4, aa, a5, a6, a7, a8, ab, a9, ba, bb int32
	var bc, ac, bd, be, bf, bg, ad, bh, bi, bj, bk, ae, bl, bm, af, ag int32
	var z, A, bn, ah, ai, B, d, e, bo, bp, bq, br, aj, C, ak, bs int32
	var f, bt, al, am, bu, an, bv, bw, ao, D, bx, by, ap, l, bz, bA int32
	var bB, bC, bD, E, bE, bF, aq, bG, bH, F, bI, bJ, ar, bK, bL, G int32
	var bM, bN, as, bO, bP, H, bQ, bR, at, bS, bT, I, bU, bV, bW, bX int32
	var au, bY, J, n, av, aw, bZ, ax, h, o, b0, b1, b2, i, K, p int32
	var ay, az, aA, aB, aC int32
	var j, b3, b4, b5, b6, b7 int64
	_, _ = bB, b2
	aD = m.G0
	b = aD - 160
	m.G0 = b
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = j
	c = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aE
	b3 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[207])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[210])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b7
	if l3 == 0 {
		goto f
	}
	g = 0
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < g {
		i = g
		goto b
	}
	if k == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 10824
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 95378
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, l+94797, b)
	a = m.M
	i = 0
b:
	K = i
m:
	p = *(*int32)(unsafe.Add(a, uint32(b+112+K)))
	if p == 0 {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ay {
		goto d
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = az
	if az != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
d:
	aA = K + 4
	if aA != 40 {
		K = aA
		goto m
	}
	aB = m.G1
	Fn9972(m, aB+10743, 225, aB+3962)
	a = m.M
	aC = 0
n:
	m.G0 = b + 160
	return aC
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 10824
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 95378
	b0 = m.G10
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, o+94797, b+32)
	a = m.M
	i = g
	goto b
o:
	h = d + 2
	goto a
p:
	h = d + 3
	goto a
c:
	bX = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < au {
		goto q
	}
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(bY))) = au + 1
q:
	J = 0
r:
	n = *(*int32)(unsafe.Add(a, uint32(b+112+J)))
	if n == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < av {
		goto e
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aw
	if aw != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
e:
	bZ = m.G5
	ax = J + 4
	if ax != 40 {
		J = ax
		goto r
	}
	aC = bZ
	goto n
h:
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bE
	if 1073741823 < E {
		goto s
	}
	bF = m.G5
	aq = E + 1
	*(*int32)(unsafe.Add(a, uint32(bF))) = aq
	F = aq
t:
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bI
	if 1073741823 < F {
		goto u
	}
	bJ = m.G5
	ar = F + 1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ar
	G = ar
v:
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bM
	if 1073741823 < G {
		goto w
	}
	bN = m.G5
	as = G + 1
	*(*int32)(unsafe.Add(a, uint32(bN))) = as
	H = as
x:
	bQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bQ
	if 1073741823 < H {
		goto y
	}
	bR = m.G5
	at = H + 1
	*(*int32)(unsafe.Add(a, uint32(bR))) = at
	I = at
z:
	bU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bU
	if 1073741823 < I {
		goto A
	}
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(bV))) = I + 1
A:
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bW
	goto c
i:
	bC = m.G5
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	E = bD
	goto h
f:
	if l2 != 1 {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ak {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ak + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = C
	bs = m.G5
	f = *(*int32)(unsafe.Add(a, uint32(bs)))
	if f < 1073741824 {
		goto C
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bt
D:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = am
	bu = *(*int32)(unsafe.Add(a, uint32(am)))
	D = bu
E:
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bx
	if 1073741823 < D {
		goto i
	}
	by = m.G5
	ap = D + 1
	*(*int32)(unsafe.Add(a, uint32(by))) = ap
	E = ap
	goto h
g:
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+87)))
	if aG&4 == 0 {
		goto F
	}
	r = l2 << 2
	N = l1 + r
	s = b + 64 + r
	t = 0
G:
	u = t << 2
	O = *(*int32)(unsafe.Add(a, uint32(l3+16+u)))
	P = *(*int32)(unsafe.Add(a, uint32(s)))
	if P == 0 {
		goto H
	}
	v = b + 112 + r
	w = s + 4
	Q = P
I:
	aH = *(*int32)(unsafe.Add(a, uint32(Q)))
	if aH == O {
		goto J
	}
	R = 4
	S = *(*int32)(unsafe.Add(a, uint32(w)))
	if S != 0 {
		v = v + R
		w = w + R
		Q = S
		goto I
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	aI = m.G1
	aJ = Fn10019(m, O, b+64, s, b+156, aI+10824)
	a = m.M
	switch aJ + 1 {
	case 0:
		i = g
		goto b
	default:
	case 2:
		goto K
	}
j:
	V = t + 1
	if V != k {
		t = V
		goto G
	}
L:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aN != 0 {
		goto M
	}
	aO = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < W {
		goto N
	}
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(aP))) = W + 1
N:
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aQ
M:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aR != 0 {
		goto O
	}
	aS = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < X {
		goto P
	}
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(aT))) = X + 1
P:
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aU
O:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aV != 0 {
		goto Q
	}
	aW = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < Y {
		goto R
	}
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(aX))) = Y + 1
R:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aY
Q:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aZ != 0 {
		goto S
	}
	a0 = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < Z {
		goto T
	}
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a1))) = Z + 1
T:
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a2
S:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if a3 != 0 {
		goto U
	}
	a4 = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < aa {
		goto V
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = aa + 1
V:
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a6
U:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if a7 != 0 {
		goto W
	}
	a8 = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ab {
		goto X
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = ab + 1
X:
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ba
W:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bb != 0 {
		goto Y
	}
	bc = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ac {
		goto Z
	}
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(bd))) = ac + 1
Z:
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = be
Y:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bf != 0 {
		goto aa
	}
	bg = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ad {
		goto ab
	}
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(bh))) = ad + 1
ab:
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bi
aa:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bj != 0 {
		goto ac
	}
	bk = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ae {
		goto ad
	}
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(bl))) = ae + 1
ad:
	bm = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bm
ac:
	if 0 < l2 {
		goto c
	}
	af = (1 - l2) & 3
	if af == 0 {
		B = l2
		goto ae
	}
	ag = af
	z = l2
	A = b + 112 + l2<<2
af:
	bn = *(*int32)(unsafe.Add(a, uint32(A)))
	if bn == 0 {
		h = z
		goto a
	}
	ah = z + 1
	ai = ag + -1
	if ai != 0 {
		ag = ai
		z = ah
		A = A + 4
		goto af
	}
	B = ah
ae:
	if uint32(l2+2) < 3 {
		goto c
	}
	d = B
	e = b + 112 + B<<2
ag:
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	if bo == 0 {
		h = d
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if bp != 0 {
		goto ah
	}
	h = d + 1
	goto a
k:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < L {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = L + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = q
	goto g
F:
	aL = m.G1
	aM = Fn10020(m, l3, b+64, b+112, l2, k, aL+10824, 1)
	a = m.M
	if aM < 0 {
		i = g
		goto b
	}
	goto L
K:
	y = *(*int32)(unsafe.Add(a, uint32(N+u)))
	U = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < U {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = U + 1
aj:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b+112+aK<<2))) = y
	goto j
J:
	x = *(*int32)(unsafe.Add(a, uint32(N+u)))
	T = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < T {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = T + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(v))) = x
	goto j
ah:
	bq = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if bq == 0 {
		goto o
	}
	br = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if br == 0 {
		goto p
	}
	aj = d + 4
	if aj != 1 {
		d = aj
		e = e + 16
		goto ag
	}
	goto c
al:
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(an))) = f + 2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = an
	if f < 1073741822 {
		goto am
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bv
	goto i
C:
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(al))) = f + 1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = al
	if f != 1073741823 {
		goto al
	}
	goto D
am:
	bw = m.G5
	ao = f + 3
	*(*int32)(unsafe.Add(a, uint32(bw))) = ao
	D = ao
	goto E
s:
	bG = m.G5
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	F = bH
	goto t
u:
	bK = m.G5
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	G = bL
	goto v
w:
	bO = m.G5
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	H = bP
	goto x
y:
	bS = m.G5
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	I = bT
	goto z
}
func Fn10034(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aD, b, c, aE, g, k, q, L, aF, aG, r, N, s, t, u, O int32
	var P, v, w, Q, aH, R, S, aI, aJ, x, T, y, U, aK, V, aL int32
	var aM, aN, aO, W, aP, aQ, aR, aS, X, aT, aU, aV, aW, Y, aX, aY int32
	var aZ, a0, Z, a1, a2, a3, a4, aa, a5, a6, a7, a8, ab, a9, ba, bb int32
	var bc, ac, bd, be, bf, bg, ad, bh, bi, bj, bk, ae, bl, bm, af, ag int32
	var z, A, bn, ah, ai, B, d, e, bo, bp, bq, br, aj, C, ak, bs int32
	var f, bt, al, am, bu, an, bv, bw, ao, D, bx, by, ap, l, bz, bA int32
	var bB, bC, bD, E, bE, bF, aq, bG, bH, F, bI, bJ, ar, bK, bL, G int32
	var bM, bN, as, bO, bP, H, bQ, bR, at, bS, bT, I, bU, bV, bW, bX int32
	var au, bY, J, n, av, aw, bZ, ax, h, o, b0, b1, b2, i, K, p int32
	var ay, az, aA, aB, aC int32
	var j, b3, b4, b5, b6, b7 int64
	_, _ = bB, b2
	aD = m.G0
	b = aD - 160
	m.G0 = b
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = j
	c = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aE
	b3 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[207])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[210])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b7
	if l3 == 0 {
		goto f
	}
	g = 0
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < g {
		i = g
		goto b
	}
	if k == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 10824
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 95378
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, l+94797, b)
	a = m.M
	i = 0
b:
	K = i
m:
	p = *(*int32)(unsafe.Add(a, uint32(b+112+K)))
	if p == 0 {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ay {
		goto d
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = az
	if az != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
d:
	aA = K + 4
	if aA != 40 {
		K = aA
		goto m
	}
	aB = m.G1
	Fn9972(m, aB+10697, 306, aB+3962)
	a = m.M
	aC = 0
n:
	m.G0 = b + 160
	return aC
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 10824
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 95378
	b0 = m.G10
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, o+94797, b+32)
	a = m.M
	i = g
	goto b
o:
	h = d + 2
	goto a
p:
	h = d + 3
	goto a
c:
	bX = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < au {
		goto q
	}
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(bY))) = au + 1
q:
	J = 0
r:
	n = *(*int32)(unsafe.Add(a, uint32(b+112+J)))
	if n == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < av {
		goto e
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aw
	if aw != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
e:
	bZ = m.G5
	ax = J + 4
	if ax != 40 {
		J = ax
		goto r
	}
	aC = bZ
	goto n
h:
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bE
	if 1073741823 < E {
		goto s
	}
	bF = m.G5
	aq = E + 1
	*(*int32)(unsafe.Add(a, uint32(bF))) = aq
	F = aq
t:
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bI
	if 1073741823 < F {
		goto u
	}
	bJ = m.G5
	ar = F + 1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ar
	G = ar
v:
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bM
	if 1073741823 < G {
		goto w
	}
	bN = m.G5
	as = G + 1
	*(*int32)(unsafe.Add(a, uint32(bN))) = as
	H = as
x:
	bQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bQ
	if 1073741823 < H {
		goto y
	}
	bR = m.G5
	at = H + 1
	*(*int32)(unsafe.Add(a, uint32(bR))) = at
	I = at
z:
	bU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bU
	if 1073741823 < I {
		goto A
	}
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(bV))) = I + 1
A:
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bW
	goto c
i:
	bC = m.G5
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	E = bD
	goto h
f:
	if l2 != 1 {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ak {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ak + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = C
	bs = m.G5
	f = *(*int32)(unsafe.Add(a, uint32(bs)))
	if f < 1073741824 {
		goto C
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bt
D:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = am
	bu = *(*int32)(unsafe.Add(a, uint32(am)))
	D = bu
E:
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bx
	if 1073741823 < D {
		goto i
	}
	by = m.G5
	ap = D + 1
	*(*int32)(unsafe.Add(a, uint32(by))) = ap
	E = ap
	goto h
g:
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+87)))
	if aG&4 == 0 {
		goto F
	}
	r = l2 << 2
	N = l1 + r
	s = b + 64 + r
	t = 0
G:
	u = t << 2
	O = *(*int32)(unsafe.Add(a, uint32(l3+16+u)))
	P = *(*int32)(unsafe.Add(a, uint32(s)))
	if P == 0 {
		goto H
	}
	v = b + 112 + r
	w = s + 4
	Q = P
I:
	aH = *(*int32)(unsafe.Add(a, uint32(Q)))
	if aH == O {
		goto J
	}
	R = 4
	S = *(*int32)(unsafe.Add(a, uint32(w)))
	if S != 0 {
		v = v + R
		w = w + R
		Q = S
		goto I
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	aI = m.G1
	aJ = Fn10019(m, O, b+64, s, b+156, aI+10824)
	a = m.M
	switch aJ + 1 {
	case 0:
		i = g
		goto b
	default:
	case 2:
		goto K
	}
j:
	V = t + 1
	if V != k {
		t = V
		goto G
	}
L:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aN != 0 {
		goto M
	}
	aO = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < W {
		goto N
	}
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(aP))) = W + 1
N:
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aQ
M:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aR != 0 {
		goto O
	}
	aS = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < X {
		goto P
	}
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(aT))) = X + 1
P:
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aU
O:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aV != 0 {
		goto Q
	}
	aW = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < Y {
		goto R
	}
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(aX))) = Y + 1
R:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aY
Q:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aZ != 0 {
		goto S
	}
	a0 = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < Z {
		goto T
	}
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a1))) = Z + 1
T:
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a2
S:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if a3 != 0 {
		goto U
	}
	a4 = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < aa {
		goto V
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = aa + 1
V:
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a6
U:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if a7 != 0 {
		goto W
	}
	a8 = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ab {
		goto X
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = ab + 1
X:
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ba
W:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bb != 0 {
		goto Y
	}
	bc = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ac {
		goto Z
	}
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(bd))) = ac + 1
Z:
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = be
Y:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bf != 0 {
		goto aa
	}
	bg = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ad {
		goto ab
	}
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(bh))) = ad + 1
ab:
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bi
aa:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bj != 0 {
		goto ac
	}
	bk = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ae {
		goto ad
	}
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(bl))) = ae + 1
ad:
	bm = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bm
ac:
	if 0 < l2 {
		goto c
	}
	af = (1 - l2) & 3
	if af == 0 {
		B = l2
		goto ae
	}
	ag = af
	z = l2
	A = b + 112 + l2<<2
af:
	bn = *(*int32)(unsafe.Add(a, uint32(A)))
	if bn == 0 {
		h = z
		goto a
	}
	ah = z + 1
	ai = ag + -1
	if ai != 0 {
		ag = ai
		z = ah
		A = A + 4
		goto af
	}
	B = ah
ae:
	if uint32(l2+2) < 3 {
		goto c
	}
	d = B
	e = b + 112 + B<<2
ag:
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	if bo == 0 {
		h = d
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if bp != 0 {
		goto ah
	}
	h = d + 1
	goto a
k:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < L {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = L + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = q
	goto g
F:
	aL = m.G1
	aM = Fn10020(m, l3, b+64, b+112, l2, k, aL+10824, 1)
	a = m.M
	if aM < 0 {
		i = g
		goto b
	}
	goto L
K:
	y = *(*int32)(unsafe.Add(a, uint32(N+u)))
	U = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < U {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = U + 1
aj:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b+112+aK<<2))) = y
	goto j
J:
	x = *(*int32)(unsafe.Add(a, uint32(N+u)))
	T = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < T {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = T + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(v))) = x
	goto j
ah:
	bq = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if bq == 0 {
		goto o
	}
	br = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if br == 0 {
		goto p
	}
	aj = d + 4
	if aj != 1 {
		d = aj
		e = e + 16
		goto ag
	}
	goto c
al:
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(an))) = f + 2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = an
	if f < 1073741822 {
		goto am
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bv
	goto i
C:
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(al))) = f + 1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = al
	if f != 1073741823 {
		goto al
	}
	goto D
am:
	bw = m.G5
	ao = f + 3
	*(*int32)(unsafe.Add(a, uint32(bw))) = ao
	D = ao
	goto E
s:
	bG = m.G5
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	F = bH
	goto t
u:
	bK = m.G5
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	G = bL
	goto v
w:
	bO = m.G5
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	H = bP
	goto x
y:
	bS = m.G5
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	I = bT
	goto z
}
func Fn10038(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, a7, b, y, j, z, W, A, X, B, Y, C, Z, D, aa, a8 int32
	var a9, E, ab, F, G, H, ac, ad, ae, I, J, ba, af, ag, bb, bc int32
	var K, ah, L, ai, bd, aj, be, bf, ak, bg, al, bh, am, k, bi, bj int32
	var an, bk, bl, bm, bn, ao, bo, bp, ap, N, O, aq, bq, ar, as, P int32
	var d, e, br, bs, bt, bu, at, f, Q, au, av, R, aw, ax, ay, l int32
	var az, aA, S, aB, T, aC, U, aD, bv, aE, bw, aF, V, bx, aG, by int32
	var bz, bA, aH, bB, bC, c, bD, aI, bE, n, aJ, aK, o, aL, aM, aN int32
	var aO, p, aP, aQ, bF, q, aR, bG, aS, bH, bI, g, bJ, aT, aU, bK int32
	var bL, bM, h, r, bN, bO, bP, s, aV, aW, t, aX, aY, u, aZ, a0 int32
	var v, a1, a2, w, a3, a4, a5, i int32
	var a6, bQ, bR, bS int64
	_, _, _ = bJ, bM, bP
	x = 0
	a7 = m.G0
	b = a7 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = x
	a6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a6
	y = m.G1
	bQ = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[213])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bS
	if l3 == x {
		goto m
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto c
	}
	if j == 0 {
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
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 37571
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 24961
	bJ = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto z
	}
	aT = g + 7248
A:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aT
	if l2 < 2 {
		goto B
	}
	aU = 5
C:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aU
	bK = m.G10
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, g+94797, b)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if t == 0 {
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aX {
		goto f
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aY
	if aY != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if u == 0 {
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aZ {
		goto g
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a0
	if a0 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	v = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if v == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	w = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if w == 0 {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a3 {
		goto i
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a4
	if a4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	a5 = m.G1
	Fn9972(m, a5+37487, 379, a5+3962)
	a = m.M
	i = 0
e:
	m.G0 = b + 128
	return i
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if s == 0 {
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aV {
		goto d
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aW
	if aW != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 37571
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 24961
	bN = m.G10
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, r+94797, b+32)
	a = m.M
	goto c
D:
	h = e + 2
	goto a
E:
	h = e + 3
	goto a
b:
	bD = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < aI {
		goto F
	}
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(bE))) = aI + 1
F:
	n = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if n == 0 {
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	o = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if o == 0 {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aL {
		goto k
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aM
	if aM != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto s
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	p = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if p == 0 {
		goto l
	}
	aP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aP {
		goto l
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aQ
	if aQ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	bF = m.G5
	q = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if q == 0 {
		i = bF
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(q)))
	bG = m.G5
	if 1073741823 < aR {
		i = bG
		goto e
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aS
	bH = m.G5
	if aS != 0 {
		i = bH
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	bI = m.G5
	i = bI
	goto e
m:
	f = 1
	switch l2 + -2 {
	case 0:
		aA = f
		S = x
		aB = f
		goto t
	case 1:
		ax = f
		ay = f
		goto u
	case 2:
		av = f
		goto v
	case 3:
		goto G
	default:
		goto y
	}
n:
	a8 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+87)))
	if a9&4 == 0 {
		goto H
	}
	E = l2 << 2
	ab = l1 + E
	F = b + 64 + E
	G = 0
I:
	H = G << 2
	ac = *(*int32)(unsafe.Add(a, uint32(l3+16+H)))
	ad = *(*int32)(unsafe.Add(a, uint32(F)))
	if ad == 0 {
		goto J
	}
	ae = ad
	I = F + 4
	J = b + 96 + E
K:
	ba = *(*int32)(unsafe.Add(a, uint32(ae)))
	if ba == ac {
		goto L
	}
	af = 4
	ag = *(*int32)(unsafe.Add(a, uint32(I)))
	if ag != 0 {
		ae = ag
		I = I + af
		J = J + af
		goto K
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	bb = m.G1
	bc = Fn10019(m, ac, b+64, F, b+124, bb+37571)
	a = m.M
	switch bc + 1 {
	case 0:
		goto c
	default:
	case 2:
		goto M
	}
w:
	aj = G + 1
	if aj != j {
		G = aj
		goto I
	}
N:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ak != 0 {
		k = ak
		goto O
	}
	bg = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < al {
		goto P
	}
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(bh))) = al + 1
P:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = am
	k = am
O:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bi != 0 {
		goto Q
	}
	bj = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < an {
		goto R
	}
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(bk))) = an + 1
R:
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bl
Q:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bm != 0 {
		goto S
	}
	bn = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ao {
		goto T
	}
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(bo))) = ao + 1
T:
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bp
S:
	if 1 < l2 {
		c = k
		goto b
	}
	ap = (2 - l2) & 3
	if ap == 0 {
		P = l2
		goto U
	}
	N = b + 96 + l2<<2
	O = l2
	aq = ap
V:
	bq = *(*int32)(unsafe.Add(a, uint32(N)))
	if bq == 0 {
		h = O
		goto a
	}
	ar = O + 1
	as = aq + -1
	if as != 0 {
		N = N + 4
		O = ar
		aq = as
		goto V
	}
	P = ar
U:
	if uint32(l2+1) < 3 {
		c = k
		goto b
	}
	d = b + 96 + P<<2
	e = P
W:
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	if br == 0 {
		h = e
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if bs != 0 {
		goto X
	}
	h = e + 1
	goto a
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	goto n
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto o
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Y {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Y + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto p
r:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	X = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < X {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = X + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto q
x:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	W = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < W {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = W + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = z
	goto r
H:
	be = m.G1
	bf = Fn10020(m, l3, b+64, b+96, l2, j, be+37571, 1)
	a = m.M
	if bf < 0 {
		goto c
	}
	goto N
M:
	L = *(*int32)(unsafe.Add(a, uint32(ab+H)))
	ai = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ai {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ai + 1
ad:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b+96+bd<<2))) = L
	goto w
L:
	K = *(*int32)(unsafe.Add(a, uint32(ab+H)))
	ah = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ah {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ah + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	goto w
X:
	bt = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if bt == 0 {
		goto D
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if bu == 0 {
		goto E
	}
	at = e + 4
	if at != 2 {
		d = d + 16
		e = at
		goto W
	}
	c = k
	goto b
t:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aC {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aC + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aD {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aD + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = U
	if S != 0 {
		V = S
		goto ah
	}
	bv = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < aE {
		goto ai
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = aE + 1
ai:
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aF
	V = aF
ah:
	if aA == 0 {
		goto aj
	}
	bx = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < aG {
		goto ak
	}
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(by))) = aG + 1
ak:
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bz
aj:
	if aB == 0 {
		c = V
		goto b
	}
	bA = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < aH {
		goto al
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(bB))) = aH + 1
al:
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bC
	c = V
	goto b
u:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	az = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < az {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = az + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l
	aA = ax
	S = l
	aB = ay
	goto t
v:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aw {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aw + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
	ax = 0
	ay = av
	goto u
G:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	au = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < au {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = au + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Q
	av = 0
	goto v
z:
	aT = g + 7675
	goto A
B:
	aU = 2
	goto C
}
func Fn10122(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, a7, b, y, j, z, W, A, X, B, Y, C, Z, D, aa, a8 int32
	var a9, E, ab, F, G, H, ac, ad, ae, I, J, ba, af, ag, bb, bc int32
	var K, ah, L, ai, bd, aj, be, bf, ak, bg, al, bh, am, k, bi, bj int32
	var an, bk, bl, bm, bn, ao, bo, bp, ap, N, O, aq, bq, ar, as, P int32
	var d, e, br, bs, bt, bu, at, f, Q, au, av, R, aw, ax, ay, l int32
	var az, aA, S, aB, T, aC, U, aD, bv, aE, bw, aF, V, bx, aG, by int32
	var bz, bA, aH, bB, bC, c, bD, aI, bE, n, aJ, aK, o, aL, aM, aN int32
	var aO, p, aP, aQ, bF, q, aR, bG, aS, bH, bI, g, bJ, aT, aU, bK int32
	var bL, bM, h, r, bN, bO, bP, s, aV, aW, t, aX, aY, u, aZ, a0 int32
	var v, a1, a2, w, a3, a4, a5, i int32
	var a6, bQ, bR, bS int64
	_, _, _ = bJ, bM, bP
	x = 0
	a7 = m.G0
	b = a7 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = x
	a6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a6
	y = m.G1
	bQ = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[214])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[216])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bS
	if l3 == x {
		goto m
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto c
	}
	if j == 0 {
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
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 35679
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 24961
	bJ = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto z
	}
	aT = g + 7248
A:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aT
	if l2 < 2 {
		goto B
	}
	aU = 5
C:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aU
	bK = m.G10
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, g+94797, b)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if t == 0 {
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aX {
		goto f
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aY
	if aY != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if u == 0 {
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aZ {
		goto g
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a0
	if a0 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	v = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if v == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	w = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if w == 0 {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a3 {
		goto i
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a4
	if a4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	a5 = m.G1
	Fn10076(m, a5+35591, 101, a5+4010)
	a = m.M
	i = 0
e:
	m.G0 = b + 128
	return i
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if s == 0 {
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aV {
		goto d
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aW
	if aW != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 35679
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 24961
	bN = m.G10
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, r+94797, b+32)
	a = m.M
	goto c
D:
	h = e + 2
	goto a
E:
	h = e + 3
	goto a
b:
	bD = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < aI {
		goto F
	}
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(bE))) = aI + 1
F:
	n = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if n == 0 {
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	o = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if o == 0 {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aL {
		goto k
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aM
	if aM != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto s
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	p = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if p == 0 {
		goto l
	}
	aP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aP {
		goto l
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aQ
	if aQ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	bF = m.G5
	q = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if q == 0 {
		i = bF
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(q)))
	bG = m.G5
	if 1073741823 < aR {
		i = bG
		goto e
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aS
	bH = m.G5
	if aS != 0 {
		i = bH
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	bI = m.G5
	i = bI
	goto e
m:
	f = 1
	switch l2 + -2 {
	case 0:
		aA = f
		S = x
		aB = f
		goto t
	case 1:
		ax = f
		ay = f
		goto u
	case 2:
		av = f
		goto v
	case 3:
		goto G
	default:
		goto y
	}
n:
	a8 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+87)))
	if a9&4 == 0 {
		goto H
	}
	E = l2 << 2
	ab = l1 + E
	F = b + 64 + E
	G = 0
I:
	H = G << 2
	ac = *(*int32)(unsafe.Add(a, uint32(l3+16+H)))
	ad = *(*int32)(unsafe.Add(a, uint32(F)))
	if ad == 0 {
		goto J
	}
	ae = ad
	I = F + 4
	J = b + 96 + E
K:
	ba = *(*int32)(unsafe.Add(a, uint32(ae)))
	if ba == ac {
		goto L
	}
	af = 4
	ag = *(*int32)(unsafe.Add(a, uint32(I)))
	if ag != 0 {
		ae = ag
		I = I + af
		J = J + af
		goto K
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	bb = m.G1
	bc = Fn10123(m, ac, b+64, F, b+124, bb+35679)
	a = m.M
	switch bc + 1 {
	case 0:
		goto c
	default:
	case 2:
		goto M
	}
w:
	aj = G + 1
	if aj != j {
		G = aj
		goto I
	}
N:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ak != 0 {
		k = ak
		goto O
	}
	bg = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < al {
		goto P
	}
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(bh))) = al + 1
P:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = am
	k = am
O:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bi != 0 {
		goto Q
	}
	bj = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < an {
		goto R
	}
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(bk))) = an + 1
R:
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bl
Q:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bm != 0 {
		goto S
	}
	bn = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ao {
		goto T
	}
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(bo))) = ao + 1
T:
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bp
S:
	if 1 < l2 {
		c = k
		goto b
	}
	ap = (2 - l2) & 3
	if ap == 0 {
		P = l2
		goto U
	}
	N = b + 96 + l2<<2
	O = l2
	aq = ap
V:
	bq = *(*int32)(unsafe.Add(a, uint32(N)))
	if bq == 0 {
		h = O
		goto a
	}
	ar = O + 1
	as = aq + -1
	if as != 0 {
		N = N + 4
		O = ar
		aq = as
		goto V
	}
	P = ar
U:
	if uint32(l2+1) < 3 {
		c = k
		goto b
	}
	d = b + 96 + P<<2
	e = P
W:
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	if br == 0 {
		h = e
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if bs != 0 {
		goto X
	}
	h = e + 1
	goto a
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	goto n
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto o
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Y {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Y + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto p
r:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	X = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < X {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = X + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto q
x:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	W = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < W {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = W + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = z
	goto r
H:
	be = m.G1
	bf = Fn10124(m, l3, b+64, b+96, l2, j, be+35679, 1)
	a = m.M
	if bf < 0 {
		goto c
	}
	goto N
M:
	L = *(*int32)(unsafe.Add(a, uint32(ab+H)))
	ai = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ai {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ai + 1
ad:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b+96+bd<<2))) = L
	goto w
L:
	K = *(*int32)(unsafe.Add(a, uint32(ab+H)))
	ah = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ah {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ah + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	goto w
X:
	bt = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if bt == 0 {
		goto D
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if bu == 0 {
		goto E
	}
	at = e + 4
	if at != 2 {
		d = d + 16
		e = at
		goto W
	}
	c = k
	goto b
t:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aC {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aC + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aD {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aD + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = U
	if S != 0 {
		V = S
		goto ah
	}
	bv = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < aE {
		goto ai
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = aE + 1
ai:
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aF
	V = aF
ah:
	if aA == 0 {
		goto aj
	}
	bx = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < aG {
		goto ak
	}
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(by))) = aG + 1
ak:
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bz
aj:
	if aB == 0 {
		c = V
		goto b
	}
	bA = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < aH {
		goto al
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(bB))) = aH + 1
al:
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bC
	c = V
	goto b
u:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	az = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < az {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = az + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l
	aA = ax
	S = l
	aB = ay
	goto t
v:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aw {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aw + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
	ax = 0
	ay = av
	goto u
G:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	au = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < au {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = au + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Q
	av = 0
	goto v
z:
	aT = g + 7675
	goto A
B:
	aU = 2
	goto C
}
func Fn10304(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, a8, b, G, H, I, S, J, T, K, U, L, V, a9, ba, W int32
	var bb, l, X, n, Y, bc, o, Z, p, aa, bd, ab, be, ac, q, bf int32
	var N, bg, r, ad, ae, s, af, O, P, Q, ag, R, ah, bh, t, ai int32
	var aj, bi, u, ak, al, bj, am, bk, an, e, bl, ao, ap, bm, bn, bo int32
	var f, g, h, bp, aq, ar, c, bq, as, br, bs, at, au, bt, av, bu int32
	var aw, bv, bw, ax, bx, ay, by, az, bz, bA, aA, bB, aB, bC, aC, bD int32
	var bE, aD, bF, aE, bG, aF, bH, bI, bJ, bK, aG, aH, aI, aJ, i, aK int32
	var d, v, aL, aM, w, aN, aO, x, aP, aQ, y, aR, aS, z, aT, aU int32
	var aV, A, bL, bM, bN, B, aW, aX, C, aY, aZ, D, a0, a1, E, a2 int32
	var a3, F, a4, a5, a6, j int32
	var a7, bO, bP, bQ int64
	_, _, _ = bl, bo, bN
	k = 0
	a8 = m.G0
	b = a8 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = k
	a7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a7
	G = m.G1
	bO = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bQ
	if l3 == k {
		goto n
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto e
	}
	if H == 0 {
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
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e + 24961
	bl = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto y
	}
	ao = e + 7248
z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ao
	if l2 < 2 {
		goto A
	}
	ap = 4
B:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ap
	bm = m.G10
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, e+94797, b)
	a = m.M
a:
	C = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if C == 0 {
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aY {
		goto f
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aZ
	if aZ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
f:
	D = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if D == 0 {
		goto g
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a0 {
		goto g
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a1
	if a1 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
g:
	E = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if E == 0 {
		goto h
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a2 {
		goto h
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a3
	if a3 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	F = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if F == 0 {
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a4 {
		goto i
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a5
	if a5 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
i:
	a6 = m.G1
	Fn10200(m, a6+69979, 166, a6+1213)
	a = m.M
	j = 0
b:
	m.G0 = b + 128
	return j
e:
	B = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if B == 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aW {
		goto a
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aX
	if aX != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 24961
	bL = m.G10
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, A+94797, b+32)
	a = m.M
	goto e
c:
	bp = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[221])))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bq)+76))
	if as == 0 {
		goto C
	}
	br = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, c, aq, ar)
	a = m.M
	at = br
D:
	au = 0
	if au <= at {
		goto E
	}
	i = 174
d:
	aK = m.G1
	Fn10200(m, aK+69979, i, aK+1213)
	a = m.M
	d = au
t:
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if v == 0 {
		goto j
	}
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aL {
		goto j
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aM
	if aM != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto k
	}
	aN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aN {
		goto k
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aO
	if aO != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto l
	}
	aP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aP {
		goto l
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aQ
	if aQ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
l:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto m
	}
	aR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aR {
		goto m
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aS
	if aS != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	z = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if z == 0 {
		j = d
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aT {
		j = d
		goto b
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aU
	if aU != 0 {
		j = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	j = d
	goto b
n:
	switch l2 + -2 {
	case 0:
		O = k
		P = 0
		goto u
	case 1:
		ae = k
		goto v
	case 2:
		goto F
	default:
		goto x
	}
o:
	a9 = m.G1
	ba = Fn10285(m, l3, l1+l2<<2, b+64, b+96, l2, H, a9+74495)
	a = m.M
	if ba < 0 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if W != 0 {
		n = W
		goto G
	}
	bb = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[220])))
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = X + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l
	n = l
G:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Y != 0 {
		p = Y
		goto I
	}
	bc = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[220])))
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Z {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = Z + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = o
	p = o
I:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aa != 0 {
		q = aa
		goto K
	}
	bd = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ab {
		goto L
	}
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(be))) = ab + 1
L:
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ac
	q = ac
K:
	if 1 < uint32(l2) {
		f = p
		g = n
		h = q
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bf == 0 {
		aV = l2
		goto s
	}
	N = l2 + 1
	if N == 2 {
		f = p
		g = n
		h = q
		goto c
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b+96+N<<2)))
	if bg == 0 {
		aV = N
		goto s
	}
	f = p
	g = n
	h = q
	goto c
p:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < V {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = V + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = L
	goto o
q:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < U {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = U + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = K
	goto p
r:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < T {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = T + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = J
	goto q
w:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < S {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = S + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	goto r
u:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ag {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ag + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ah {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ah + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = R
	if P != 0 {
		aj = P
		goto S
	}
	bh = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[220])))
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ai {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ai + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	aj = t
S:
	if O != 0 {
		al = O
		goto U
	}
	bi = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[220])))
	ak = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ak {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ak + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	al = u
U:
	bj = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < am {
		goto W
	}
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(bk))) = am + 1
W:
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = an
	f = al
	g = aj
	h = an
	goto c
v:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < af {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = af + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = s
	O = ae
	P = s
	goto u
F:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ad {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ad + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = r
	ae = r
	goto v
y:
	ao = e + 7675
	goto z
A:
	ap = 2
	goto B
C:
	bs = m.Env.PyObject_SetAttr(m, c, aq, ar)
	a = m.M
	at = bs
	goto D
E:
	bt = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[222])))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bu)+76))
	if aw == 0 {
		goto Z
	}
	bv = m.T0[aw].(func(*base.Module, int32, int32, int32) int32)(m, c, av, g)
	a = m.M
	ax = bv
aa:
	if 0 <= ax {
		goto ab
	}
	i = 175
	goto d
Z:
	bw = m.Env.PyObject_SetAttr(m, c, av, g)
	a = m.M
	ax = bw
	goto aa
ab:
	bx = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[223])))
	by = *(*int32)(unsafe.Add(a, uint32(c)+4))
	az = *(*int32)(unsafe.Add(a, uint32(by)+76))
	if az == 0 {
		goto ac
	}
	bz = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, c, ay, f)
	a = m.M
	aA = bz
ad:
	if 0 <= aA {
		goto ae
	}
	i = 176
	goto d
ac:
	bA = m.Env.PyObject_SetAttr(m, c, ay, f)
	a = m.M
	aA = bA
	goto ad
ae:
	bB = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[224])))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bC)+76))
	if aC == 0 {
		goto af
	}
	bD = m.T0[aC].(func(*base.Module, int32, int32, int32) int32)(m, c, aB, h)
	a = m.M
	aD = bD
ag:
	if 0 <= aD {
		goto ah
	}
	i = 177
	goto d
af:
	bE = m.Env.PyObject_SetAttr(m, c, aB, h)
	a = m.M
	aD = bE
	goto ag
ah:
	bF = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[225])))
	bG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bG)+76))
	if aF == 0 {
		goto ai
	}
	bH = m.G5
	bI = m.T0[aF].(func(*base.Module, int32, int32, int32) int32)(m, c, aE, bH)
	a = m.M
	aG = bI
aj:
	if 0 <= aG {
		goto ak
	}
	i = 178
	goto d
ai:
	bJ = m.G5
	bK = m.Env.PyObject_SetAttr(m, c, aE, bJ)
	a = m.M
	aG = bK
	goto aj
ak:
	aH = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < aI {
		d = aH
		goto t
	}
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aI + 1
	d = aJ
	goto t
}
func Fn10405(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, aZ, b, a0, I, J, ab, a1, a2, k, x, a3, a4, a5, y, ac int32
	var h, a6, ad, a7, ae, a8, z, a9, ba, bb, af, ag, bc, c, q, K int32
	var bd, ah, ai, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, A, L int32
	var bp, N, B, aj, d, bq, ak, br, al, bs, bt, e, O, P, bu, am int32
	var an, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, C, ao, bG, Q int32
	var D, ap, g, bH, aq, bI, ar, bJ, bK, f, as, R, bL, at, au, bM int32
	var bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, E, bX, S, F, av, i int32
	var s, bY, bZ, b0, b1, aw, b2, b3, b4, ax, ay, T, U, V, W, az int32
	var aA, aB, X, b5, j, G, aC, aD, b6, aE, aF, aG, r, Y, t, u int32
	var Z, aH, b7, aI, aJ, aK, b8, aL, aM, aN, aO, aP, aQ, aR, aS, b9 int32
	var ca, cb, aT, aU, l, n, o, p, aV, v, H, aW, aX, aY, w int32
	var cc int64
	_, _ = a5, bb
	aa = 0
	aZ = m.G0
	b = aZ - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	a0 = m.G1
	cc = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cc
	if l3 == aa {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto a
	}
	if I == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 77959
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 95378
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, z+94797, b)
	a = m.M
a:
	aY = m.G1
	Fn10351(m, aY+77509, 50, aY+2776)
	a = m.M
	w = 0
c:
	m.G0 = b + 96
	return w
l:
	q = 0
	if c == q {
		l = q
		n = q
		o = q
		p = q
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bd = m.G20
	if K != bd {
		goto z
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if ah <= 1073741823 {
		goto A
	}
	d = c
e:
	bq = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[227])))
	br = *(*int32)(unsafe.Add(a, uint32(h)+4))
	al = *(*int32)(unsafe.Add(a, uint32(br)+72))
	if al == 0 {
		goto B
	}
	bs = m.T0[al].(func(*base.Module, int32, int32) int32)(m, h, ak)
	a = m.M
	e = bs
C:
	if e != 0 {
		goto D
	}
	O = 0
	l = O
	n = O
	o = O
	p = d
b:
	Fn10339(m, l)
	a = m.M
	Fn10339(m, p)
	a = m.M
	Fn10339(m, o)
	a = m.M
	Fn10339(m, n)
	a = m.M
	aV = m.G1
	Fn10351(m, aV+77509, 51, aV+2776)
	a = m.M
	v = q
E:
	H = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if H == 0 {
		w = v
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aW {
		w = v
		goto c
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aX
	if aX != 0 {
		w = v
		goto c
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	w = v
	goto c
F:
	bc = m.Env.PyObject_GetAttr(m, h, ad)
	a = m.M
	c = bc
	goto l
G:
	if k == 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < af {
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ag
	if ag != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
f:
	a6 = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[228])))
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(a7)+72))
	if ae == 0 {
		goto F
	}
	a8 = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, h, ad)
	a = m.M
	c = a8
	goto l
j:
	if l2 != 1 {
		goto y
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ac {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ac + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	h = y
	goto f
k:
	a1 = m.G1
	a2 = Fn10391(m, l3, l1+l2<<2, b+64, b+60, l2, I, a1+77959)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a2 < 0 {
		goto G
	}
	if l2 != 0 {
		h = k
		goto f
	}
	if k != 0 {
		h = k
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 77959
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 95378
	a3 = m.G10
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, x+94797, b+32)
	a = m.M
	goto a
x:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	goto k
m:
	if 1073741823 < N {
		d = B
		goto e
	}
	aj = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		d = B
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = B
	goto e
z:
	be = m.G34
	if K != be {
		goto J
	}
	bf = m.G34
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+44))
	bh = m.T0[bg].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	A = bh
n:
	if A != 0 {
		goto K
	}
	L = 0
	l = c
	n = L
	o = L
	p = L
	goto b
A:
	ai = ah + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	N = ai
	B = c
	goto m
J:
	bi = m.G33
	if K == bi {
		bj = m.G33
		bk = *(*int32)(unsafe.Add(a, uint32(bj)+44))
		bl = m.T0[bk].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		A = bl
		goto n
	}
	bm = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[229])))
	bo = m.Env.PyObject_Format(m, c, bn)
	a = m.M
	A = bo
	goto n
K:
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	N = bp
	B = A
	goto m
B:
	bt = m.Env.PyObject_GetAttr(m, h, ak)
	a = m.M
	e = bt
	goto C
D:
	P = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bu = m.G20
	if P != bu {
		goto L
	}
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if am <= 1073741823 {
		goto M
	}
	g = e
g:
	bH = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[230])))
	bI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bI)+72))
	if ar == 0 {
		goto N
	}
	bJ = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, h, aq)
	a = m.M
	f = bJ
O:
	if f != 0 {
		goto P
	}
	as = 0
	l = as
	n = as
	o = g
	p = d
	goto b
o:
	if 1073741823 < Q {
		g = D
		goto g
	}
	ap = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap != 0 {
		g = D
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = D
	goto g
L:
	bv = m.G34
	if P != bv {
		goto Q
	}
	bw = m.G34
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+44))
	by = m.T0[bx].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	C = by
p:
	if C != 0 {
		goto R
	}
	ao = 0
	l = e
	n = ao
	o = ao
	p = d
	goto b
M:
	an = am + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	Q = an
	D = e
	goto o
Q:
	bz = m.G33
	if P == bz {
		bA = m.G33
		bB = *(*int32)(unsafe.Add(a, uint32(bA)+44))
		bC = m.T0[bB].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		C = bC
		goto p
	}
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[229])))
	bF = m.Env.PyObject_Format(m, e, bE)
	a = m.M
	C = bF
	goto p
R:
	bG = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = bG
	D = C
	goto o
N:
	bK = m.Env.PyObject_GetAttr(m, h, aq)
	a = m.M
	f = bK
	goto O
P:
	R = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bL = m.G20
	if R != bL {
		goto S
	}
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if at <= 1073741823 {
		goto T
	}
	i = f
h:
	s = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	aw = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ax = b2 + b3 + b4 + 42
	ay = *(*int32)(unsafe.Add(a, uint32(g)+16))
	T = 25
	U = 31
	V = 2
	W = 7
	az = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aA = ay<<(uint(T)%32)>>(uint(U)%32) + int32(uint32(ay)>>(uint(V)%32))&W | (aw<<(uint(T)%32)>>(uint(U)%32) + int32(uint32(aw)>>(uint(V)%32))&W) | (az<<(uint(T)%32)>>(uint(U)%32) + int32(uint32(az)>>(uint(V)%32))&W)
	aB = 4
	if aA < aB {
		goto U
	}
	X = aB
V:
	b5 = *(*int32)(unsafe.Add(a, uint32(s+576592+X<<2)))
	j = m.Env.PyUnicode_New(m, ax, b5)
	a = m.M
	if j == 0 {
		goto d
	}
	G = X >> 1
	aC = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if aC&32 == 0 {
		goto W
	}
	if aC&64 != 0 {
		goto X
	}
	aD = 28
Y:
	aE = j + aD
Z:
	aF = int32(base.Ui32(int32(2147483647)) >> (uint(G) % 32))
	if aF < ax {
		goto q
	}
	aG = 0
	r = aG
	Y = aG
aa:
	t = *(*int32)(unsafe.Add(a, uint32(b+64+Y)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if u == 0 {
		aL = r
		goto ab
	}
	if aF-u < r {
		goto q
	}
	Z = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if Z&32 == 0 {
		goto ac
	}
	if Z&64 != 0 {
		goto ad
	}
	aH = 28
ae:
	aI = t + aH
af:
	if int32(uint32(Z)>>2)&7 != int32(1)<<(uint(G)%32) {
		goto ag
	}
	aJ = u << (uint(G) % 32)
	if aJ == 0 {
		goto i
	}
	base.MemoryCopy(m, int32(int64(aE)+int64(r<<(uint(G)%32))), aI, aJ)
i:
	aL = u + r
ab:
	aM = Y + 4
	if aM != 28 {
		r = aL
		Y = aM
		goto aa
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto r
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aP {
		goto s
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aQ
	if aQ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	aR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aR {
		goto t
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aS
	if aS != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	v = j
	goto E
u:
	if 1073741823 < S {
		i = F
		goto h
	}
	av = S + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = av
	if av != 0 {
		i = F
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = F
	goto h
S:
	bM = m.G34
	if R != bM {
		goto ah
	}
	bN = m.G34
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+44))
	bP = m.T0[bO].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	E = bP
v:
	if E != 0 {
		goto ai
	}
	l = f
	n = 0
	o = g
	p = d
	goto b
T:
	au = at + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = au
	S = au
	F = f
	goto u
ah:
	bQ = m.G33
	if R == bQ {
		bR = m.G33
		bS = *(*int32)(unsafe.Add(a, uint32(bR)+44))
		bT = m.T0[bS].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		E = bT
		goto v
	}
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[229])))
	bW = m.Env.PyObject_Format(m, f, bV)
	a = m.M
	E = bW
	goto v
ai:
	bX = *(*int32)(unsafe.Add(a, uint32(f)))
	S = bX
	F = E
	goto u
d:
	l = 0
	n = i
	o = g
	p = d
	goto b
U:
	X = aA
	goto V
W:
	b6 = *(*int32)(unsafe.Add(a, uint32(j)+28))
	aE = b6
	goto Z
X:
	aD = 20
	goto Y
w:
	aT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aT {
		goto d
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aU
	if aU != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto d
q:
	b9 = m.G1
	ca = m.G28
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	m.Env.PyErr_SetString(m, cb, b9+50295)
	a = m.M
	goto w
ac:
	b7 = *(*int32)(unsafe.Add(a, uint32(t)+28))
	aI = b7
	goto af
ad:
	aH = 20
	goto ae
ag:
	aK = 0
	b8 = m.Env.PyUnicode_CopyCharacters(m, j, r, t, aK, u)
	a = m.M
	if b8 < aK {
		goto w
	}
	goto i
	goto i
}
func Fn10793(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, a7, b, y, j, z, W, A, X, B, Y, C, Z, D, aa, a8 int32
	var a9, E, ab, F, G, H, ac, ad, ae, I, J, ba, af, ag, bb, bc int32
	var K, ah, L, ai, bd, aj, be, bf, ak, bg, al, bh, am, k, bi, bj int32
	var an, bk, bl, bm, bn, ao, bo, bp, ap, N, O, aq, bq, ar, as, P int32
	var d, e, br, bs, bt, bu, at, f, Q, au, av, R, aw, ax, ay, l int32
	var az, aA, S, aB, T, aC, U, aD, bv, aE, bw, aF, V, bx, aG, by int32
	var bz, bA, aH, bB, bC, c, bD, aI, bE, n, aJ, aK, o, aL, aM, aN int32
	var aO, p, aP, aQ, bF, q, aR, bG, aS, bH, bI, g, bJ, aT, aU, bK int32
	var bL, bM, h, r, bN, bO, bP, s, aV, aW, t, aX, aY, u, aZ, a0 int32
	var v, a1, a2, w, a3, a4, a5, i int32
	var a6, bQ, bR, bS int64
	_, _, _ = bJ, bM, bP
	x = 0
	a7 = m.G0
	b = a7 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = x
	a6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a6
	y = m.G1
	bQ = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[235])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[236])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[237])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bS
	if l3 == x {
		goto m
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto c
	}
	if j == 0 {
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
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 39257
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 24961
	bJ = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto z
	}
	aT = g + 7248
A:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aT
	if l2 < 2 {
		goto B
	}
	aU = 5
C:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aU
	bK = m.G10
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, g+94797, b)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if t == 0 {
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aX {
		goto f
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aY
	if aY != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if u == 0 {
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aZ {
		goto g
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a0
	if a0 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	v = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if v == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	w = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if w == 0 {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a3 {
		goto i
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a4
	if a4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	a5 = m.G1
	Fn10677(m, a5+39191, 182, a5+4210)
	a = m.M
	i = 0
e:
	m.G0 = b + 128
	return i
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if s == 0 {
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aV {
		goto d
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aW
	if aW != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 39257
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 24961
	bN = m.G10
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, r+94797, b+32)
	a = m.M
	goto c
D:
	h = e + 2
	goto a
E:
	h = e + 3
	goto a
b:
	bD = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < aI {
		goto F
	}
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(bE))) = aI + 1
F:
	n = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if n == 0 {
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	o = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if o == 0 {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aL {
		goto k
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aM
	if aM != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto s
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	p = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if p == 0 {
		goto l
	}
	aP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aP {
		goto l
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aQ
	if aQ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	bF = m.G5
	q = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if q == 0 {
		i = bF
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(q)))
	bG = m.G5
	if 1073741823 < aR {
		i = bG
		goto e
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aS
	bH = m.G5
	if aS != 0 {
		i = bH
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	bI = m.G5
	i = bI
	goto e
m:
	f = 1
	switch l2 + -2 {
	case 0:
		aA = f
		S = x
		aB = f
		goto t
	case 1:
		ax = f
		ay = f
		goto u
	case 2:
		av = f
		goto v
	case 3:
		goto G
	default:
		goto y
	}
n:
	a8 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+87)))
	if a9&4 == 0 {
		goto H
	}
	E = l2 << 2
	ab = l1 + E
	F = b + 64 + E
	G = 0
I:
	H = G << 2
	ac = *(*int32)(unsafe.Add(a, uint32(l3+16+H)))
	ad = *(*int32)(unsafe.Add(a, uint32(F)))
	if ad == 0 {
		goto J
	}
	ae = ad
	I = F + 4
	J = b + 96 + E
K:
	ba = *(*int32)(unsafe.Add(a, uint32(ae)))
	if ba == ac {
		goto L
	}
	af = 4
	ag = *(*int32)(unsafe.Add(a, uint32(I)))
	if ag != 0 {
		ae = ag
		I = I + af
		J = J + af
		goto K
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	bb = m.G1
	bc = Fn10780(m, ac, b+64, F, b+124, bb+39257)
	a = m.M
	switch bc + 1 {
	case 0:
		goto c
	default:
	case 2:
		goto M
	}
w:
	aj = G + 1
	if aj != j {
		G = aj
		goto I
	}
N:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ak != 0 {
		k = ak
		goto O
	}
	bg = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < al {
		goto P
	}
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(bh))) = al + 1
P:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = am
	k = am
O:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bi != 0 {
		goto Q
	}
	bj = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < an {
		goto R
	}
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(bk))) = an + 1
R:
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bl
Q:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bm != 0 {
		goto S
	}
	bn = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ao {
		goto T
	}
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(bo))) = ao + 1
T:
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bp
S:
	if 1 < l2 {
		c = k
		goto b
	}
	ap = (2 - l2) & 3
	if ap == 0 {
		P = l2
		goto U
	}
	N = b + 96 + l2<<2
	O = l2
	aq = ap
V:
	bq = *(*int32)(unsafe.Add(a, uint32(N)))
	if bq == 0 {
		h = O
		goto a
	}
	ar = O + 1
	as = aq + -1
	if as != 0 {
		N = N + 4
		O = ar
		aq = as
		goto V
	}
	P = ar
U:
	if uint32(l2+1) < 3 {
		c = k
		goto b
	}
	d = b + 96 + P<<2
	e = P
W:
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	if br == 0 {
		h = e
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if bs != 0 {
		goto X
	}
	h = e + 1
	goto a
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	goto n
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto o
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Y {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Y + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto p
r:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	X = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < X {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = X + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto q
x:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	W = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < W {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = W + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = z
	goto r
H:
	be = m.G1
	bf = Fn10782(m, l3, b+64, b+96, l2, j, be+39257, 1)
	a = m.M
	if bf < 0 {
		goto c
	}
	goto N
M:
	L = *(*int32)(unsafe.Add(a, uint32(ab+H)))
	ai = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ai {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ai + 1
ad:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b+96+bd<<2))) = L
	goto w
L:
	K = *(*int32)(unsafe.Add(a, uint32(ab+H)))
	ah = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ah {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ah + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	goto w
X:
	bt = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if bt == 0 {
		goto D
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if bu == 0 {
		goto E
	}
	at = e + 4
	if at != 2 {
		d = d + 16
		e = at
		goto W
	}
	c = k
	goto b
t:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aC {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aC + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aD {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aD + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = U
	if S != 0 {
		V = S
		goto ah
	}
	bv = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < aE {
		goto ai
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = aE + 1
ai:
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aF
	V = aF
ah:
	if aA == 0 {
		goto aj
	}
	bx = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < aG {
		goto ak
	}
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(by))) = aG + 1
ak:
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bz
aj:
	if aB == 0 {
		c = V
		goto b
	}
	bA = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < aH {
		goto al
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(bB))) = aH + 1
al:
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bC
	c = V
	goto b
u:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	az = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < az {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = az + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l
	aA = ax
	S = l
	aB = ay
	goto t
v:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aw {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aw + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
	ax = 0
	ay = av
	goto u
G:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	au = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < au {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = au + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Q
	av = 0
	goto v
z:
	aT = g + 7675
	goto A
B:
	aU = 2
	goto C
}
func Fn11568(m *base.Module, l0 int32) int32 {
	a := m.M
	var a2, d, a3, S, a4, a5, a6, T, U, r, z, V, W, X, Y, Z int32
	var aa, A, a7, a8, a9, ba, B, ab, C, ac, bb, ad, D, bc, ae, bd int32
	var af, ag, ah, ai, E, aj, ak, F, s, G, H, al, be, am, an, t int32
	var bf, u, bg, ao, ap, aq, ar, I, as, J, bh, bi, bj, at, bk, bl int32
	var au, l, av, aw, ax, ay, bm, bn, az, bo, bp, bq, br, K, bs, bt int32
	var bu, bv, L, bw, bx, aA, by, bz, i, aB, bA, g, bB, aC, bC, bD int32
	var h, aD, bE, aE, j, bF, bG, bH, aF, aG, aH, aI, e, aJ, N, aK int32
	var bI, bJ, bK, aL, bL, bM, bN, v, bO, bP, bQ, bR, f, bS, n, aM int32
	var bT, bU, bV, aN, aO, k, aP, bW, bX, bY, aQ, aR, O, P, w, x int32
	var o, aS, aT, p, q, aU, aV, aW, b, c, bZ, aX, b0, b1, Q, aY int32
	var y, b2, aZ, a0, b3, b4, b5, b6, b7, b8, a1, R int32
	_, _ = bb, bS
	a2 = m.G0
	d = a2 - 256
	m.G0 = d
	a3 = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[238])))
	if S == 0 {
		goto o
	}
	if S != l0 {
		goto p
	}
	R = 0
h:
	m.G0 = d + 256
	return R
o:
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < T {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = T + 1
q:
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[238]))) = l0
	r = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[239]))) = r
	z = 0
	if r != 0 {
		goto r
	}
	b = z
	c = 1
a:
	bZ = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[238])))
	if aX == 0 {
		goto s
	}
	b0 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[239])))
	if b^1|base.B2i32(b1 == 0) != 0 {
		y = aX
		goto t
	}
	Q = m.G1
	Fn11575(m, Q+19731, c, Q+2242)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[238])))
	if aY == 0 {
		goto b
	}
	y = aY
t:
	b2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[238]))) = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aZ {
		goto b
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a0
	if a0 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
b:
	b7 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[238])))
	if b8 != 0 {
		goto u
	}
	a1 = -1
v:
	R = a1
	goto h
p:
	a4 = m.G1
	a5 = m.G6
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	m.Env.PyErr_SetString(m, a6, a4+90061)
	a = m.M
	R = -1
	goto h
r:
	V = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < V {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = V + 1
w:
	W = m.G1
	X = m.Env.PyImport_AddModuleRef(m, W+18158)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[240]))) = X
	if X == 0 {
		b = z
		c = 1
		goto a
	}
	Y = m.G1
	Z = m.Env.PyImport_AddModuleRef(m, Y+56585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[241]))) = Z
	if Z == 0 {
		b = z
		c = 1
		goto a
	}
	aa = 0
	A = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[238])))
	a8 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[240])))
	a9 = m.Env.PyObject_SetAttrString(m, a7, A+76223, a8)
	a = m.M
	if !(aa <= a9) {
		b = aa
		c = 1
		goto a
	}
	ba = m.G7
	B = *(*int32)(unsafe.Add(a, uint32(ba)))
	if B&-65536 == 51314688 {
		goto x
	}
	ab = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(B) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(B)>>(uint(ab)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = C + 19736
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = C + 49329
	ac = d + 48
	bb = m.Env.PyOS_snprintf(m, ac, int32(200), C+66380, d+ab)
	a = m.M
	ad = 1
	D = 0
	bc = m.Env.PyErr_WarnEx(m, D, ac, ad)
	a = m.M
	if bc < D {
		b = D
		c = ad
		goto a
	}
x:
	ae = 0
	bd = m.G1
	af = m.Env.PyTuple_New(m, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[242]))) = af
	if af == 0 {
		b = ae
		c = 1
		goto a
	}
	ag = 0
	ah = m.G1
	ai = m.Env.PyBytes_FromStringAndSize(m, ah+95378, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[243]))) = ai
	if ai == 0 {
		b = ag
		c = 1
		goto a
	}
	E = 0
	aj = m.G1
	ak = m.Env.PyUnicode_FromStringAndSize(m, aj+95378, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[244]))) = ak
	if ak == E {
		b = E
		c = 1
		goto a
	}
	F = 0
	s = F
	G = F
	H = F
y:
	al = m.G1
	be = int32(*(*uint8)(unsafe.Add(a, uint32(al+624224+s))))
	am = be & 63
	an = 0
	t = m.Env.PyUnicode_DecodeUTF8(m, al+624336+G, am, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = t
	if t == an {
		u = t
		goto i
	}
	if uint32(H) < 4 {
		u = t
		goto i
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(d)+48))
	u = bf
i:
	if u != 0 {
		goto z
	}
	b = 0
	c = 1
	goto a
A:
	aq = m.G1
	ar = m.Env.PyBytes_FromStringAndSize(m, aq+624336+ao, int32(36))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[245]))) = ar
	I = 0
	as = 1
	if ar == I {
		b = I
		c = as
		goto a
	}
	J = 68
B:
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh+934372+J)))
	bj = m.Env.PyObject_Hash(m, bi)
	a = m.M
	if bj == -1 {
		b = I
		c = as
		goto a
	}
	at = J + 4
	if at != 176 {
		J = at
		goto B
	}
	bk = m.Env.PyErr_Occurred(m)
	a = m.M
	if bk != 0 {
		goto c
	}
	bl = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = bl
	au = 1
	l = m.Env.PyTuple_Pack(m, au, d)
	a = m.M
	if l == 0 {
		goto C
	}
	av = m.G1
	aw = Fn11569(m, 0, av+808336, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[246]))) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ax {
		az = aw
		goto D
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ay
	if ay != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
E:
	bm = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[246])))
	az = bn
D:
	if az != 0 {
		goto j
	}
C:
	bo = m.Env.PyErr_Occurred(m)
	a = m.M
	if bo == 0 {
		goto j
	}
	b = 1
	c = au
	goto a
z:
	bg = m.G1
	*(*int32)(unsafe.Add(a, uint32(bg+934372+s+68))) = u
	ao = G + am
	ap = H + 1
	if ap != 26 {
		s = s + 4
		G = ao
		H = ap
		goto y
	}
	goto A
c:
	aW = 1
	b = aW
	c = aW
	goto a
j:
	bp = m.Env.PyErr_Occurred(m)
	a = m.M
	if bp != 0 {
		goto c
	}
	bq = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[247])))
	if br == 0 {
		goto F
	}
	K = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[238])))
	bt = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[248])))
	bu = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[249])))
	bv = m.Env.PyObject_SetAttr(m, bs, bt, bu)
	a = m.M
	if bv < 0 {
		goto c
	}
F:
	L = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if L == 0 {
		goto c
	}
	bw = m.G1
	bx = m.Env.PyDict_GetItemString(m, L, bw+19736)
	a = m.M
	if bx != 0 {
		goto G
	}
	aA = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[238])))
	bz = m.Env.PyDict_SetItemString(m, L, aA+19736, by)
	a = m.M
	if bz < 0 {
		goto c
	}
G:
	i = m.G1
	aB = m.G9
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[250]))) = aB
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[251]))) = aB
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[252]))) = i + 934540
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[253]))) = i + 934508
	bA = Fn11570(m)
	a = m.M
	if bA < 0 {
		goto c
	}
	g = 1
	bB = Fn11571(m)
	a = m.M
	if !(0 <= bB) {
		b = g
		c = 1
		goto a
	}
	aC = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[255])))
	h = Fn11572(m, bD, d+48)
	a = m.M
	if h == 0 {
		b = g
		c = 4
		goto a
	}
	aD = 4
	bE = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[254])))
	j = Fn11573(m, h, aE)
	a = m.M
	if j == 0 {
		O = aD
		P = h
		goto d
	}
	bF = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[239])))
	bH = m.Env.PyDict_SetItem(m, bG, aE, j)
	a = m.M
	if bH < 0 {
		w = j
		x = aD
		o = h
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aF {
		goto k
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aG
	if aG != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aH {
		goto l
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aI
	if aI != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto H
	}
	b = g
	c = 7
	goto a
f:
	aU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aU {
		b = g
		c = q
		goto a
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aV
	if aV != 0 {
		b = g
		c = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	b = g
	c = q
	goto a
e:
	aS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aS {
		goto m
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aT
	if aT != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	if w == 0 {
		b = g
		c = x
		goto a
	}
	p = w
	q = x
	goto f
d:
	w = 0
	x = O
	o = P
	goto e
H:
	aJ = 0
	N = 7
	aK = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[256])))
	bJ = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[254])))
	bK = m.Env.PyDict_SetItem(m, e, bI, bJ)
	a = m.M
	if bK < aJ {
		w = aJ
		x = N
		o = e
		goto e
	}
	aL = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[257])))
	bM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[258])))
	bN = m.Env.PyDict_SetItem(m, e, bL, bM)
	a = m.M
	if bN < 0 {
		O = N
		P = e
		goto d
	}
	v = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[259])))
	bP = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[260])))
	bQ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[239])))
	bR = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[261])))
	f = Fn11574(m, bO, bP, bQ, bR)
	a = m.M
	if f == 0 {
		O = N
		P = e
		goto d
	}
	bS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = e
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < n {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = n + 1
	if n == 1073741823 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	if n != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	aM = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[239])))
	bU = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[259])))
	bV = m.Env.PyDict_SetItem(m, bT, bU, f)
	a = m.M
	if !(0 <= bV) {
		p = f
		q = 7
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aN {
		goto n
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aO
	if aO != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		goto c
	}
	aP = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[239])))
	bX = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[262])))
	bY = m.Env.PyDict_SetItem(m, bW, bX, k)
	a = m.M
	if !(0 <= bY) {
		p = k
		q = 1
		goto f
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aQ {
		goto b
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aR
	if aR != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
s:
	b3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b3 != 0 {
		goto b
	}
	b4 = m.G1
	b5 = m.G3
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	m.Env.PyErr_SetString(m, b6, b4+19731)
	a = m.M
	goto b
u:
	a1 = 0
	goto v
}
