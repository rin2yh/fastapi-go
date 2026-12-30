//go:build !arm64 && !amd64

package p92

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p91"
	"unsafe"
)

func Fn321(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, aM, b, P, z, A, Q, B, R, C, S, D, aN, aO, T, aP int32
	var U, aQ, V, l, aR, E, aS, n, W, F, G, X, H, Y, aT, Z int32
	var aU, aa, f, aV, ab, ac, aW, aX, aY, g, c, h, ad, o, I, J int32
	var aZ, a0, e, ae, a1, a2, i, af, ag, ah, ai, aj, ak, a3, al, a4 int32
	var am, a5, a6, d, an, ao, a7, a8, ap, aq, K, ar, as, at, L, au int32
	var p, N, O, av, j, q, aw, ax, r, ay, az, s, aA, aB, t, aC int32
	var aD, aE, u, a9, ba, bb, v, aF, aG, w, aH, aI, x, aJ, aK, aL int32
	var k int32
	var bc, bd int64
	_, _, _ = aV, aY, bb
	y = 0
	aM = m.G0
	b = aM - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	P = m.G1
	bc = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bd
	if l3 == y {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto d
	}
	if z == 0 {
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
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 20486
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f + 24961
	aV = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto y
	}
	ab = f + 7248
z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab
	if l2 < 2 {
		goto A
	}
	ac = 3
B:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ac
	aW = m.G10
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, f+94797, b)
	a = m.M
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if w == 0 {
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aH {
		goto e
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aI
	if aI != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
e:
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x == 0 {
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aJ {
		goto f
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aK
	if aK != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
f:
	aL = m.G1
	Fn262(m, aL+20419, 110, aL+2556)
	a = m.M
	k = 0
c:
	m.G0 = b + 96
	return k
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aF {
		goto b
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aG
	if aG != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 20486
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 24961
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, u+94797, b+32)
	a = m.M
	goto d
a:
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if h <= 1073741823 {
		goto C
	}
	o = h
p:
	I = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	J = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a0
	e = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[4])))
	if e == 0 {
		goto D
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ae + 1
E:
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[5])))
	i = m.Env.PyObject_VectorcallMethod(m, a2, b+64, int32(-2147483646), e)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto q
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		goto r
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	if i != 0 {
		goto F
	}
	p = 118
g:
	N = c
	O = p
s:
	av = m.G1
	Fn262(m, av+20419, O, av+2556)
	a = m.M
	j = 0
	q = N
G:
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
	r = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if r == 0 {
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ay {
		goto h
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = az
	if az != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	s = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if s == 0 {
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aA {
		goto i
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aB
	if aB != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	t = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if t == 0 {
		k = j
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aC {
		k = j
		goto c
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aD
	if aD != 0 {
		k = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = j
	goto c
k:
	switch l2 + -2 {
	case 0:
		F = y
		goto u
	case 1:
		goto H
	default:
		goto x
	}
l:
	D = 0
	aN = m.G1
	aO = Fn309(m, l3, l1+l2<<2, b+64, D, b+80, l2, z, aN+20486, D)
	a = m.M
	if aO < D {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if T != 0 {
		l = T
		goto I
	}
	aP = m.G11
	U = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < U {
		goto J
	}
	aQ = m.G11
	*(*int32)(unsafe.Add(a, uint32(aQ))) = U + 1
J:
	V = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = V
	l = V
I:
	if 1 < uint32(l2) {
		g = l
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if aR == 0 {
		aE = l2
		goto o
	}
	E = l2 + 1
	if E == 2 {
		g = l
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b+80+E<<2)))
	if aS == 0 {
		aE = E
		goto o
	}
	g = l
	goto a
m:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < S {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = S + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	goto l
n:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < R {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = R + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	goto m
w:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Q {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Q + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	goto n
u:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	if F != 0 {
		g = F
		goto a
	}
	aT = m.G11
	Z = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < Z {
		goto P
	}
	aU = m.G11
	*(*int32)(unsafe.Add(a, uint32(aU))) = Z + 1
P:
	aa = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aa
	g = aa
	goto a
H:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < W {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = W + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	F = n
	goto u
y:
	ab = f + 7675
	goto z
A:
	ac = 2
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
	if h == 1073741823 {
		o = 1073741824
		goto p
	}
	ad = h + 2
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	o = ad
	goto p
D:
	L = 118
	if 1073741823 < o {
		p = L
		goto g
	}
	au = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		p = L
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	p = L
	goto g
F:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto v
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	a3 = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[6])))
	a4 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	am = *(*int32)(unsafe.Add(a, uint32(a4)+72))
	if am == 0 {
		goto R
	}
	a5 = m.T0[am].(func(*base.Module, int32, int32) int32)(m, I, al)
	a = m.M
	d = a5
S:
	an = 119
	if d == 0 {
		N = i
		O = an
		goto s
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ao + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	a7 = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	ap = m.Env.PyObject_VectorcallMethod(m, a8, b+64, int32(-2147483645), int32(0))
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto j
	}
	K = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		as = K
		goto U
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto j
	}
	as = ar
U:
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if ap == 0 {
		N = i
		O = an
		goto s
	}
	j = ap
	q = i
	goto G
R:
	a6 = m.Env.PyObject_GetAttr(m, I, al)
	a = m.M
	d = a6
	goto S
}
func Fn568(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, aH, b, aI, z, A, J, aJ, aK, i, p, aL, aM, aN, q, K int32
	var f, g, aO, B, j, aP, L, C, r, aQ, aR, aS, N, O, P, D int32
	var Q, aT, s, c, d, R, S, aU, aV, l, T, U, aW, V, W, aX int32
	var X, aY, Y, t, Z, aa, ab, ac, aZ, ad, a0, ae, a1, a2, n, a3 int32
	var k, h, a4, af, a5, a6, a7, a8, a9, E, ag, ah, F, ba, ai, G int32
	var aj, bb, bc, H, bd, u, ak, v, al, am, be, an, bf, ao, w, ap int32
	var aq, ar, as, bg, at, bh, au, bi, bj, av, x, aw, ax, ay, az, aA int32
	var aB, aC, aD, bk, e, y, aE, aF, aG, o int32
	var bl int64
	_, _ = aN, aS
	I = 0
	aH = m.G0
	b = aH - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I
	aI = m.G1
	bl = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bl
	if l3 == I {
		goto o
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto b
	}
	if z == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 21092
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 95378
	aQ = m.G10
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, r+94797, b)
	a = m.M
b:
	aG = m.G1
	Fn481(m, aG+21080, 47, aG+2093)
	a = m.M
	o = 0
c:
	m.G0 = b + 64
	return o
q:
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = R + 1
x:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	l = m.Env.PyObject_VectorcallMethod(m, aV, b+56, int32(-2147483647), S)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto r
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	aW = m.G1
	if l == 0 {
		goto y
	}
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < V {
		goto s
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = W
	if W != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	aX = m.G11
	X = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < X {
		goto z
	}
	aY = m.G11
	*(*int32)(unsafe.Add(a, uint32(aY))) = X + 1
z:
	Y = *(*int32)(unsafe.Add(a, uint32(g)+92))
	t = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = s
	if t == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < Z {
		goto f
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aa
	if aa != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	if c == 0 {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto g
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	aZ = m.G11
	if d == 0 {
		e = aZ
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	a0 = m.G11
	if 1073741823 < ad {
		e = a0
		goto a
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	a1 = m.G11
	if ae != 0 {
		e = a1
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	a2 = m.G11
	e = a2
a:
	y = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if y == 0 {
		o = e
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aE {
		o = e
		goto c
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aF
	if aF != 0 {
		o = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	o = e
	goto c
A:
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < P {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = P + 1
B:
	D = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
C:
	aT = m.Env.PyException_GetTraceback(m, j)
	a = m.M
	s = j
	c = D
	d = aT
	goto q
D:
	if i == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	if O != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
h:
	g = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(g)+92))
	B = aO
E:
	j = *(*int32)(unsafe.Add(a, uint32(B)))
	if j == 0 {
		goto F
	}
	aP = m.G5
	if j != aP {
		goto A
	}
F:
	L = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if L != 0 {
		B = L
		goto E
	}
	C = 0
	s = C
	c = C
	d = C
	goto q
o:
	if l2 != 1 {
		goto w
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	f = q
	goto h
p:
	aJ = m.G1
	aK = Fn569(m, l3, l1+l2<<2, b+56, b+52, l2, z, aJ+21092)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aK < 0 {
		goto D
	}
	if l2 != 0 {
		f = i
		goto h
	}
	if i != 0 {
		f = i
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 21092
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 95378
	aL = m.G10
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, p+94797, b+32)
	a = m.M
	goto b
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < J {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = J + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	goto p
y:
	n = *(*int32)(unsafe.Add(a, uint32(g)+88))
	a3 = m.G40
	if n == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(n)+4))
	h = *(*int32)(unsafe.Add(a, uint32(a3)))
	if k != h {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = 0
	v = n
J:
	al = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < al {
		goto i
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = am
	if am != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	be = m.G12
	an = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < an {
		goto K
	}
	bf = m.G12
	*(*int32)(unsafe.Add(a, uint32(bf))) = an + 1
K:
	ao = *(*int32)(unsafe.Add(a, uint32(g)+92))
	w = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = s
	if w == 0 {
		goto j
	}
	ap = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ap {
		goto j
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aq
	if aq != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	if c == 0 {
		goto k
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto k
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	bg = m.G12
	if d == 0 {
		e = bg
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	bh = m.G12
	if 1073741823 < at {
		e = bh
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	bi = m.G12
	if au != 0 {
		e = bi
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	bj = m.G12
	e = bj
	goto a
d:
	av = *(*int32)(unsafe.Add(a, uint32(g)+92))
	x = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = s
	if x == 0 {
		goto l
	}
	aw = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aw {
		goto l
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ax
	if ax != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
l:
	if c == 0 {
		goto m
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto m
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if l != 0 {
		goto L
	}
	aA = 53
M:
	if l != 0 {
		goto N
	}
	aB = aW + 2093
O:
	if d == 0 {
		goto n
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto n
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	bk = m.G1
	Fn481(m, bk+21080, aA, aB)
	a = m.M
	e = 0
	goto a
I:
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	af = *(*int32)(unsafe.Add(a, uint32(a4)+84))
	if af&67108864 == 0 {
		goto P
	}
	a5 = Fn570(m, k, h)
	a = m.M
	H = a5
t:
	if H == 0 {
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(g)+88))
	u = bd
u:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = ak
	if u == ak {
		goto i
	}
	v = u
	goto J
P:
	a6 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+84))
	if -1 < a7 {
		goto e
	}
	if -1 < af {
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(k)+84))
	if a8&1073741824 == 0 {
		goto e
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if a9&64 == 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(k)+172))
	if E == 0 {
		goto Q
	}
	ag = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if ag < 1 {
		goto d
	}
	ah = ag
	F = E + 16
R:
	ba = *(*int32)(unsafe.Add(a, uint32(F)))
	if ba == h {
		u = n
		goto u
	}
	ai = ah + -1
	if ai == 0 {
		goto d
	}
	ah = ai
	F = F + 4
	goto R
e:
	bc = m.Env.PyErr_GivenExceptionMatches(m, k, h)
	a = m.M
	H = bc
	goto t
Q:
	G = k
S:
	if G == 0 {
		goto T
	}
	aj = *(*int32)(unsafe.Add(a, uint32(G)+128))
	if aj != h {
		G = aj
		goto S
	}
	u = n
	goto u
T:
	bb = m.G18
	H = base.B2i32(h == bb)
	goto t
L:
	aA = 0
	goto M
N:
	aB = 0
	goto O
}
func Fn782(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aS, b, z, aT, k, Q, A, R, B, S, C, T, D, U, aU, aV int32
	var E, V, F, W, G, X, H, Y, l, aW, aX, aY, aZ, a0, Z, aa int32
	var I, ab, J, a1, ac, ad, K, e, f, a2, a3, a4, a5, ae, af, ag int32
	var n, L, N, O, P, ah, a6, ai, aj, o, a7, a8, ak, al, am, an int32
	var c, ao, ap, aq, ar, a9, g, ba, bb, bc, bd, be, p, as, at, h int32
	var au, av, aw, ax, ay, az, d, q, aA, aB, r, aC, aD, s, aE, aF int32
	var t, aG, aH, i, u, bf, bg, bh, v, aI, aJ, w, aK, aL, x, aM int32
	var aN, y, aO, aP, aQ, j int32
	var aR, bi, bj int64
	_, _, _ = aY, a7, bh
	aS = m.G0
	b = aS - 112
	m.G0 = b
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aR
	z = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aT
	bi = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bj
	if l3 == 0 {
		goto n
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto n
	}
	Q = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 82336
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 24961
	aW = m.G10
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, l+94797, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aK {
		goto g
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aL
	if aL != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aM {
		goto h
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aN
	if aN != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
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
	Fn649(m, aQ+82038, 78, aQ+1288)
	a = m.M
	j = 0
d:
	m.G0 = b + 112
	return j
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if v == 0 {
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aI {
		goto c
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aJ
	if aJ != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 82336
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 24961
	bf = m.G10
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, u+94797, b+32)
	a = m.M
	goto b
x:
	i = f + 2
	goto a
y:
	i = f + 3
	goto a
e:
	ag = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[13])))
	L = *(*int32)(unsafe.Add(a, uint32(b)+108))
	N = *(*int32)(unsafe.Add(a, uint32(b)+104))
	O = *(*int32)(unsafe.Add(a, uint32(b)+100))
	P = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[14])))
	if ah < 1 {
		goto r
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if a6 != 68 {
		goto r
	}
	ai = m.G1
	aj = ah + -1
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[14]))) = aj
	o = *(*int32)(unsafe.Add(a, uint32(ai+817908+aj<<2)+672))
	base.MemoryFill(m, o, int32(0), int32(68))
	a7 = m.Env.PyObject_Init(m, o, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, o)
	a = m.M
	c = o
z:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = P
	ao = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ao {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ao + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = O
	ap = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ap {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ap + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = N
	aq = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aq {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aq + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = L
	ar = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ar {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ar + 1
D:
	a9 = m.G2
	g = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[15])))
	bb = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[16])))
	bc = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[17])))
	bd = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[18])))
	be = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[19])))
	p = Fn654(m, ba, a9+219, bb, c, bc, bd, be)
	a = m.M
	if p == 0 {
		h = c
		goto j
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		d = p
		goto f
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at == 0 {
		ay = c
		az = p
		goto s
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aA {
		goto k
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aB
	if aB != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto l
	}
	aC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aC {
		goto l
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aD
	if aD != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto m
	}
	aE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aE {
		goto m
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aF
	if aF != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		j = d
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aG {
		j = d
		goto d
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aH
	if aH != 0 {
		j = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	j = d
	goto d
t:
	Z = 0
	aa = (Z - l2) & 3
	if aa == Z {
		K = l2
		goto E
	}
	I = b + 96 + l2<<2
	ab = aa
	J = l2
F:
	a1 = *(*int32)(unsafe.Add(a, uint32(I)))
	if a1 == 0 {
		i = J
		goto a
	}
	ac = J + 1
	ad = ab + -1
	if ad != 0 {
		I = I + 4
		ab = ad
		J = ac
		goto F
	}
	K = ac
E:
	if uint32(l2+-1) < 3 {
		goto e
	}
	e = b + 96 + K<<2
	f = K
G:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a2 == 0 {
		i = f
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if a3 != 0 {
		goto H
	}
	i = f + 1
	goto a
u:
	aZ = m.G1
	a0 = Fn761(m, l3, Q, b+64, b+96, l2, k, aZ+82336)
	a = m.M
	if a0 < 0 {
		goto b
	}
	goto t
n:
	if l2 != 4 {
		goto w
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H
	goto e
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	aU = m.G1
	aV = Fn761(m, l3, Q, b+64, b+96, l2, k, aU+82336)
	a = m.M
	if aV < 0 {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto t
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto o
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto p
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto q
H:
	a4 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if a4 == 0 {
		goto x
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if a5 == 0 {
		goto y
	}
	ae = 4
	af = f + ae
	if af != ae {
		e = e + 16
		f = af
		goto G
	}
	goto e
s:
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	d = az
	goto f
j:
	au = m.G1
	Fn649(m, au+82038, 78, au+1288)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < av {
		d = 0
		goto f
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aw
	ax = 0
	if aw != 0 {
		d = ax
		goto f
	}
	ay = h
	az = ax
	goto s
r:
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+152))
	ak = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if ak != 0 {
		c = ak
		goto z
	}
	al = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < am {
		h = al
		goto j
	}
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(an))) = am + 1
	h = an
	goto j
}
func Fn1632(m *base.Module) int32 {
	a := m.M
	var Z, b, z, c, p, aa, ab, ac, ad, ae, A, f, af, ag, ah, ai int32
	var aj, ak, B, q, al, am, an, ao, ap, C, g, aq, ar, as, at, au int32
	var av, D, r, aw, ax, ay, az, aA, E, h, aB, aC, aD, aE, aF, aG int32
	var F, i, aH, aI, aJ, aK, aL, G, e, aM, aN, aO, aP, aQ, aR, aS int32
	var H, d, aT, aU, aV, I, aW, aX, aY, aZ, J, j, a0, a1, a2, a3 int32
	var a4, a5, K, k, a6, a7, a8, a9, ba, bb, L, l, bc, bd, be, bf int32
	var N, s, bg, bh, bi, bj, bk, O, n, bl, bm, bn, bo, P, t, bp int32
	var bq, br, bs, bt, Q, o, bu, bv, bw, bx, R, u, by, bz, bA, bB int32
	var bC, S, v, bD, bE, bF, bG, bH, T, U, V, x, W, y, X, Y int32
	var w int32
	var bI, bJ, bK, bL, bM, bN, bO, bP int64
	Z = m.G0
	b = Z - 112
	m.G0 = b
	z = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		w = z
		goto b
	}
	p = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[22])))
	ad = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[23])))
	ae = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[24])))
	A = Fn1646(m, b+76, b+80, ac, ad, ae, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[25]))) = A
	if A == 0 {
		goto a
	}
	f = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[22])))
	aj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[29])))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[30])))
	B = Fn1646(m, b+72, b+80, ai, aj, ak, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[31]))) = B
	if B == 0 {
		goto a
	}
	q = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = al
	am = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am
	an = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[22])))
	ao = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[34])))
	ap = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[35])))
	C = Fn1646(m, b+68, b+80, an, ao, ap, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[36]))) = C
	if C == 0 {
		goto a
	}
	g = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	at = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[22])))
	au = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[39])))
	av = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[40])))
	D = Fn1646(m, b+64, b+80, at, au, av, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[41]))) = D
	if D == 0 {
		goto a
	}
	r = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[22])))
	az = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[43])))
	aA = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[44])))
	E = Fn1646(m, b+60, b+80, ay, az, aA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[45]))) = E
	if E == 0 {
		goto a
	}
	h = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[22])))
	aF = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[48])))
	aG = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[49])))
	F = Fn1646(m, b+56, b+80, aE, aF, aG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[50]))) = F
	if F == 0 {
		goto a
	}
	i = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aI
	bI = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = base.I64_rotl(bI, int64(32))
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[22])))
	aK = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[54])))
	aL = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[55])))
	G = Fn1646(m, b+52, b+80, aJ, aK, aL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[56]))) = G
	if G == 0 {
		goto a
	}
	e = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[22])))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[60])))
	aS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[61])))
	H = Fn1646(m, b+48, b+80, aQ, aR, aS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[62]))) = H
	if H == 0 {
		goto a
	}
	d = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aU
	bJ = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bJ
	aV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aV
	I = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I
	aW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[22])))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[67])))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[68])))
	J = Fn1646(m, b+44, b+80, aX, aY, aZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[69]))) = J
	if J == 0 {
		goto a
	}
	j = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[22])))
	a4 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[71])))
	a5 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[72])))
	K = Fn1646(m, b+40, b+80, a3, a4, a5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[73]))) = K
	if K == 0 {
		goto a
	}
	k = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[22])))
	ba = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[75])))
	bb = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[76])))
	L = Fn1646(m, b+36, b+80, a9, ba, bb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[77]))) = L
	if L == 0 {
		goto a
	}
	l = m.G1
	bK = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bK
	bc = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bc
	bL = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = base.I64_rotl(bL, int64(32))
	bd = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[22])))
	be = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[80])))
	bf = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[81])))
	N = Fn1646(m, b+32, b+80, bd, be, bf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[82]))) = N
	if N == 0 {
		goto a
	}
	s = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[22])))
	bj = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[84])))
	bk = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[85])))
	O = Fn1646(m, b+28, b+80, bi, bj, bk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[86]))) = O
	if O == 0 {
		goto a
	}
	n = m.G1
	bM = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bM
	bl = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bl
	bN = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = base.I64_rotl(bN, int64(32))
	bm = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[22])))
	bn = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[88])))
	bo = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[89])))
	P = Fn1646(m, b+24, b+80, bm, bn, bo, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[90]))) = P
	if P == 0 {
		goto a
	}
	t = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[22])))
	bs = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[92])))
	bt = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[93])))
	Q = Fn1646(m, b+20, b+80, br, bs, bt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[94]))) = Q
	if Q == 0 {
		goto a
	}
	o = m.G1
	bO = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bO
	bu = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bu
	bP = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = base.I64_rotl(bP, int64(32))
	bv = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[22])))
	bw = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[96])))
	bx = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[97])))
	R = Fn1646(m, b+16, b+80, bv, bw, bx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[98]))) = R
	if R == 0 {
		goto a
	}
	u = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[22])))
	bB = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[100])))
	bC = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[93])))
	S = Fn1646(m, b+12, b+80, bA, bB, bC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[101]))) = S
	if S == 0 {
		goto a
	}
	v = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[22])))
	bG = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[103])))
	bH = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[104])))
	T = Fn1646(m, b+8, b+80, bF, bG, bH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[105]))) = T
	if T == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		w = 0
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	x = 0
	if V == x {
		Y = x
		goto c
	}
	w = x
b:
	m.G0 = b + 112
	return w
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	w = Y
	goto b
a:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		w = z
		goto b
	}
	y = -1
	X = W + y
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		w = y
		goto b
	}
	Y = y
	goto c
}
func Fn1937(m *base.Module, l0 int32) {
	a := m.M
	var r, s, t, u, v, w, x, b, g, h, c, i, j, d, k, l int32
	var e, n, o, y, p, f, z, q, A int32
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+196))
	if s == 0 {
		goto a
	}
	t = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if t != 0 {
		goto a
	}
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if w != u+883 {
		goto a
	}
	x = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if x != 0 {
		goto f
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < g {
		goto b
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	if h != 0 {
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
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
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
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto d
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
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
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < n {
		goto e
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	if o != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	y = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[106])))
	if 7 < f {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if z != 32 {
		goto g
	}
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[106]))) = f + 1
	*(*int32)(unsafe.Add(a, uint32(q+826084+f<<2+3824))) = l0
	return
f:
	return
g:
	A = *(*int32)(unsafe.Add(a, uint32(p)+160))
	m.T0[A].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto f
}
func Fn3091(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, aT, b, N, y, z, O, aU, aV, h, aW, P, aX, Q, A, R int32
	var aY, S, aZ, T, B, U, a0, V, a1, W, C, X, a2, a3, a4, Y int32
	var Z, aa, ab, D, p, a5, E, a6, a7, ac, a8, ad, a9, i, ba, ae int32
	var af, bb, bc, bd, ag, ah, q, ai, aj, r, ak, al, am, F, G, H int32
	var an, be, I, bf, j, ao, ap, bg, bh, bi, aq, d, bj, ar, bk, as int32
	var bl, bm, f, s, at, bn, bo, k, l, au, av, J, K, aw, ax, c int32
	var e, t, u, bp, g, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int32
	var aJ, aK, aL, aM, n, v, aN, aO, w, aP, aQ, x, aR, aS, o int32
	var bq, br int64
	_ = bd
	L = 0
	aT = m.G0
	b = aT - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	N = m.G1
	bq = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = br
	if l3 == L {
		goto m
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y <= -1 {
		goto b
	}
	if y == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 87
	ba = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ba
	if -1 < l2 {
		goto w
	}
	ae = i + 7675
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae
	if -1 < l2 {
		goto y
	}
	af = i + 24961
z:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = af
	bb = m.G10
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, i+94797, b)
	a = m.M
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if q == 0 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto d
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if r == 0 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		goto e
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
e:
	am = m.G1
	Fn3024(m, am+63, 2522, am+1802)
	a = m.M
	o = 0
c:
	m.G0 = b + 64
	return o
f:
	an = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[109])))
	I = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[110])))
	bf = *(*int32)(unsafe.Add(a, uint32(I)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, be, I, bf)
	a = m.M
	if j == 0 {
		goto A
	}
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ao {
		d = j
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ao + 1
	d = j
o:
	bj = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[111])))
	bk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if as == 0 {
		goto B
	}
	bl = m.T0[as].(func(*base.Module, int32, int32) int32)(m, d, ar)
	a = m.M
	f = bl
C:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto D
	}
	if 1073741823 < s {
		goto p
	}
	at = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	bn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bo = m.G21
	if bn == bo {
		goto E
	}
	c = 0
	e = f
	t = b + 48 | 4
	u = -2147483648
g:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	bp = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[112])))
	if g == 0 {
		goto F
	}
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ay {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ay + 1
G:
	az = m.Env.PyObject_Vectorcall(m, e, t, u, g)
	a = m.M
	if c == 0 {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto h
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aC {
		goto q
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto r
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	if az == 0 {
		goto a
	}
	n = az
H:
	v = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if v == 0 {
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aN {
		goto i
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aO
	if aO != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	w = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if w == 0 {
		goto j
	}
	aP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aP {
		goto j
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aQ
	if aQ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if x == 0 {
		o = n
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aR {
		o = n
		goto c
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aS
	if aS != 0 {
		o = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	o = n
	goto c
I:
	if h == 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ag {
		goto b
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ah
	if ah != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
m:
	switch l2 {
	case 0:
		goto J
	case 1:
		goto K
	default:
		goto v
	}
n:
	aU = m.G1
	aV = Fn3079(m, l3, l1+l2<<2, b+48, b+32, l2, y, aU+87)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aV < 0 {
		goto I
	}
	if h != 0 {
		A = h
		goto L
	}
	aW = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < P {
		goto M
	}
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(aX))) = P + 1
M:
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q
	A = Q
L:
	R = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if R != 0 {
		B = R
		goto N
	}
	aY = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < S {
		goto O
	}
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aZ))) = S + 1
O:
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T
	B = T
N:
	U = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if U != 0 {
		F = A
		G = B
		H = U
		goto f
	}
	a0 = m.G12
	V = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < V {
		goto P
	}
	a1 = m.G12
	*(*int32)(unsafe.Add(a, uint32(a1))) = V + 1
P:
	W = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = W
	F = A
	G = B
	H = W
	goto f
u:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < O {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = O + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z
	goto n
k:
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a6
	a7 = m.G12
	ac = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < ac {
		goto R
	}
	a8 = m.G12
	*(*int32)(unsafe.Add(a, uint32(a8))) = ac + 1
R:
	ad = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ad
	a9 = m.G5
	F = E
	G = a9
	H = ad
	goto f
s:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	if 1073741823 < D {
		E = p
		goto k
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = D + 1
	E = p
	goto k
J:
	a4 = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(a4)))
	if Y < 1073741824 {
		goto S
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z
	E = Z
	goto k
K:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < X {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = X + 1
T:
	a2 = m.G5
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	D = a3
	p = C
	goto s
S:
	aa = m.G5
	ab = Y + 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab
	D = ab
	p = aa
	goto s
w:
	ae = i + 7248
	goto x
y:
	af = i + 95378
	goto z
a:
	aM = m.G1
	Fn3024(m, aM+63, 2610, aM+1802)
	a = m.M
	n = 0
	goto H
A:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto U
	}
	bg = m.G15
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_GivenExceptionMatches(m, ap, bh)
	a = m.M
	if bi == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
U:
	aq = Fn3031(m, I)
	a = m.M
	if aq == 0 {
		goto a
	}
	d = aq
	goto o
B:
	bm = m.Env.PyObject_GetAttr(m, d, ar)
	a = m.M
	f = bm
	goto C
t:
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	goto a
D:
	if 1073741823 < s {
		goto a
	}
	aK = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	if aK != 0 {
		goto a
	}
	aL = d
	goto t
E:
	k = *(*int32)(unsafe.Add(a, uint32(f)+8))
	l = *(*int32)(unsafe.Add(a, uint32(f)+12))
	au = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < au {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = au + 1
V:
	av = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < av {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = av + 1
W:
	J = 1
	K = b + 48
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		c = l
		e = k
		t = K
		u = J
		goto g
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ax
	if ax != 0 {
		c = l
		e = k
		t = K
		u = J
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = l
	e = k
	t = K
	u = J
	goto g
F:
	if c == 0 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto l
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aI {
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ
	if aJ == 0 {
		aL = e
		goto t
	}
	goto a
	goto a
}
func Fn4300(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, b, A, aU, n, R, B, S, C, T, D, U, E, V, aV, aW int32
	var F, W, G, X, H, Y, I, Z, o, aX, aY, aZ, a0, a1, aa, ab int32
	var J, ac, K, a2, ad, ae, L, f, g, a3, a4, a5, a6, af, ag, ah int32
	var p, N, O, P, Q, ai, a7, aj, ak, d, a8, a9, al, am, an, ao int32
	var c, ap, aq, ar, as, ba, h, bb, bc, bd, be, bf, q, at, au, i int32
	var av, aw, ax, ay, az, aA, e, r, aB, aC, s, aD, aE, t, aF, aG int32
	var u, aH, aI, j, v, bg, bh, bi, w, aJ, aK, x, aL, aM, y, aN int32
	var aO, z, aP, aQ, aR, k int32
	var aS, bj, bk, l int64
	_, _, _ = aZ, a8, bi
	aT = m.G0
	b = aT - 112
	m.G0 = b
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	A = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aU
	bj = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bk
	if l3 == 0 {
		goto n
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto n
	}
	R = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 82336
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 24961
	aX = m.G10
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, o+94797, b)
	a = m.M
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if x == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aL {
		goto g
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aM
	if aM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if y == 0 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aN {
		goto h
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aO
	if aO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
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
	Fn4144(m, aR+81976, 162, aR+2989)
	a = m.M
	k = 0
d:
	m.G0 = b + 112
	return k
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if w == 0 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aJ {
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aK
	if aK != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 82336
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 24961
	bg = m.G10
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, v+94797, b+32)
	a = m.M
	goto b
x:
	j = g + 2
	goto a
y:
	j = g + 3
	goto a
e:
	ah = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[116])))
	N = *(*int32)(unsafe.Add(a, uint32(b)+108))
	O = *(*int32)(unsafe.Add(a, uint32(b)+104))
	P = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[117])))
	if ai < 1 {
		goto r
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if a7 != 40 {
		goto r
	}
	aj = m.G1
	ak = ai + -1
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[117]))) = ak
	d = *(*int32)(unsafe.Add(a, uint32(aj+847380+ak<<2)+1840))
	l = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(d))) = l
	a8 = m.Env.PyObject_Init(m, d, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	c = d
z:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = Q
	ap = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ap {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ap + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = P
	aq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aq {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aq + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = O
	ar = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ar {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ar + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = N
	as = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < as {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = as + 1
D:
	ba = m.G2
	h = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[118])))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[119])))
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[120])))
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[121])))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[122])))
	q = Fn4288(m, bb, ba+2226, bc, c, bd, be, bf)
	a = m.M
	if q == 0 {
		i = c
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		e = q
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au == 0 {
		az = c
		aA = q
		goto s
	}
	e = q
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if r == 0 {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aB {
		goto k
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aC
	if aC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if s == 0 {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aD {
		goto l
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aE
	if aE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	t = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if t == 0 {
		goto m
	}
	aF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aF {
		goto m
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aG
	if aG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	u = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if u == 0 {
		k = e
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aH {
		k = e
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aI
	if aI != 0 {
		k = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	k = e
	goto d
t:
	aa = 0
	ab = (aa - l2) & 3
	if ab == aa {
		L = l2
		goto E
	}
	J = b + 96 + l2<<2
	ac = ab
	K = l2
F:
	a2 = *(*int32)(unsafe.Add(a, uint32(J)))
	if a2 == 0 {
		j = K
		goto a
	}
	ad = K + 1
	ae = ac + -1
	if ae != 0 {
		J = J + 4
		ac = ae
		K = ad
		goto F
	}
	L = ad
E:
	if uint32(l2+-1) < 3 {
		goto e
	}
	f = b + 96 + L<<2
	g = L
G:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a3 == 0 {
		j = g
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if a4 != 0 {
		goto H
	}
	j = g + 1
	goto a
u:
	a0 = m.G1
	a1 = Fn4275(m, l3, R, b+64, b+96, l2, n, a0+82336)
	a = m.M
	if a1 < 0 {
		goto b
	}
	goto t
n:
	if l2 != 4 {
		goto w
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	goto e
o:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	aV = m.G1
	aW = Fn4275(m, l3, R, b+64, b+96, l2, n, aV+82336)
	a = m.M
	if aW < 0 {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto t
p:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	goto o
q:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	goto p
v:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	goto q
H:
	a5 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if a5 == 0 {
		goto x
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if a6 == 0 {
		goto y
	}
	af = 4
	ag = g + af
	if ag != af {
		f = f + 16
		g = ag
		goto G
	}
	goto e
s:
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	e = aA
	goto f
j:
	av = m.G1
	Fn4144(m, av+81976, 162, av+2989)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		e = 0
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	ay = 0
	if ax != 0 {
		e = ay
		goto f
	}
	az = i
	aA = ay
	goto s
r:
	a9 = *(*int32)(unsafe.Add(a, uint32(p)+152))
	al = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if al != 0 {
		c = al
		goto z
	}
	am = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
		i = am
		goto j
	}
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(ao))) = an + 1
	i = ao
	goto j
}
func Fn4431(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, a6, b, U, V, h, a7, F, G, W, X, Y, a8, a9, e, Z int32
	var aa, ab, ac, ad, ae, af, ag, v, ah, f, i, ai, w, ba, bb, bc int32
	var aj, ak, al, d, am, an, ao, ap, bd, be, aq, ar, as, x, bf, at int32
	var H, c, y, j, k, bg, bh, au, bi, I, av, J, aw, ax, K, L int32
	var ay, az, bj, bk, bl, aA, aB, aC, aD, g, aE, aF, aG, bm, N, bn int32
	var s, aH, aI, bo, bp, bq, aJ, l, aK, aL, aM, aN, aO, aP, O, z int32
	var P, Q, aQ, aR, n, o, p, aS, aT, A, B, R, S, T, aU, q int32
	var t, r, aV, aW, aX, aY, C, aZ, a0, a1, a2, D, br, bs, bt, a3 int32
	var a4, a5, u int32
	var bu int64
	_, _ = bc, bt
	E = 0
	a6 = m.G0
	b = a6 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	U = 1
	if U < l2 {
		goto A
	}
	V = U
B:
	h = m.Env.PyTuple_FromArray(m, l1+4, V+-1)
	a = m.M
	if h == 0 {
		u = E
		goto b
	}
	a7 = m.G1
	bu = *(*int64)(unsafe.Add(a, uint32(a7)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bu
	if l3 == 0 {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto a
	}
	if F == 0 {
		goto k
	}
	if l2 == 0 {
		goto C
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < W {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = W + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
C:
	X = 1
	if l2 < X {
		goto E
	}
	Y = X
F:
	a8 = m.G1
	a9 = Fn4402(m, l3, l1+l2<<2, b+64, b+76, Y, F, a8+9987)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if a9 < 0 {
		goto G
	}
	if 0 < l2 {
		f = e
		goto d
	}
	Z = (1 - l2) & 7
	if Z == 0 {
		ae = l2
		goto H
	}
	aa = l2
	ab = Z
I:
	if e == 0 {
		goto l
	}
	ac = aa + 1
	ad = ab + -1
	if ad != 0 {
		aa = ac
		ab = ad
		goto I
	}
	ae = ac
H:
	if uint32(l2+6) < 7 {
		f = e
		goto d
	}
	af = ae + -1
J:
	if e == 0 {
		goto l
	}
	ag = af + 8
	if ag != 0 {
		af = ag
		goto J
	}
	f = e
d:
	i = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if i != 0 {
		goto K
	}
	ai = 0
	R = 132
	S = ai
	T = ai
m:
	aU = m.G1
	Fn4355(m, aU+9973, R, aU+2115)
	a = m.M
	q = S
	t = 0
	r = T
n:
	if r == 0 {
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aV {
		goto e
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aW
	if aW != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
e:
	if q == 0 {
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aX {
		goto f
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aY
	if aY != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == 0 {
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aZ {
		goto g
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a0
	if a0 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
g:
	a1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a1 {
		u = t
		goto b
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a2
	if a2 != 0 {
		u = t
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	u = t
b:
	m.G0 = b + 80
	return u
A:
	V = l2
	goto B
a:
	a3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a3 {
		goto o
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a4
	if a4 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	a5 = m.G1
	Fn4355(m, a5+9973, 121, a5+2115)
	a = m.M
	u = E
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 9987
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 95378
	br = m.G10
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, D+94797, b+32)
	a = m.M
	goto a
K:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
L:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = f
	d = m.Env.PyNumber_Add(m, i, h)
	a = m.M
	if d != 0 {
		goto M
	}
	am = 0
	O = 132
	z = i
	P = am
	Q = am
N:
	aQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aQ {
		goto p
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aR
	if aR != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
p:
	if P == 0 {
		A = O
		B = Q
		goto h
	}
	n = O
	o = P
	p = Q
i:
	aS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aS {
		A = n
		B = p
		goto h
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aT
	if aT != 0 {
		A = n
		B = p
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	A = n
	B = p
h:
	R = A
	S = B
	T = d
	goto m
G:
	if e == 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		goto a
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 9987
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 95378
	ba = m.G10
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, w+94797, b)
	a = m.M
	goto a
k:
	if l2 < 1 {
		goto O
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ah {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ah + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	f = v
	goto d
E:
	Y = l2
	goto F
M:
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < an {
		goto q
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ao
	if ao != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bd = m.G30
	if ap == bd {
		goto Q
	}
	be = m.G31
	if ap != be {
		goto R
	}
Q:
	aq = 0
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		H = aq
		c = d
		y = aq
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ar + 1
	as = 0
	H = as
	c = d
	y = as
r:
	j = H
	k = 0
S:
	if y != 0 {
		goto T
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bh = m.G30
	au = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bg != bh {
		goto U
	}
	if au <= j {
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = *(*int32)(unsafe.Add(a, uint32(bi+j<<2)))
	av = *(*int32)(unsafe.Add(a, uint32(I)))
	if av < 1073741824 {
		ax = av
		K = I
		goto s
	}
	L = I
t:
	aD = j + 1
	g = L
V:
	if k == 0 {
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aE {
		goto j
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aF
	if aF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	aG = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[124])))
	N = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[125])))
	bn = *(*int32)(unsafe.Add(a, uint32(N)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bm, N, bn)
	a = m.M
	if s == 0 {
		goto W
	}
	aH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aH {
		l = s
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aH + 1
	l = s
u:
	aK = m.Env.PyObject_IsInstance(m, g, l)
	a = m.M
	if aK != -1 {
		goto X
	}
	O = 134
	z = l
	P = c
	Q = g
	goto N
R:
	x = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if x == 0 {
		R = 133
		S = 0
		T = d
		goto m
	}
	bf = *(*int32)(unsafe.Add(a, uint32(x)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bf)+112))
	if at != 0 {
		H = -1
		c = x
		y = at
		goto r
	}
	n = 133
	o = x
	p = 0
	goto i
v:
	n = 134
	o = c
	p = g
	goto i
w:
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aN {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aN + 1
Y:
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto x
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if aP != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	q = g
	t = g
	r = d
	goto n
c:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto y
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aC {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aC + 1
Z:
	q = k
	t = f
	r = d
	goto n
T:
	ay = m.T0[y].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if ay != 0 {
		aD = j
		g = ay
		goto V
	}
	az = m.Env.PyErr_Occurred(m)
	a = m.M
	if az == 0 {
		goto c
	}
	bj = m.G25
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = Fn4418(m, az, bk)
	a = m.M
	if bl != 0 {
		goto aa
	}
	n = 133
	o = c
	p = k
	goto i
s:
	*(*int32)(unsafe.Add(a, uint32(K))) = ax + 1
	L = K
	goto t
U:
	if au <= j {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+16+j<<2)))
	aw = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aw {
		L = J
		goto t
	}
	ax = aw
	K = J
	goto s
aa:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c
W:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto ab
	}
	bo = m.G15
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_GivenExceptionMatches(m, aI, bp)
	a = m.M
	if bq == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	aJ = Fn4357(m, N)
	a = m.M
	if aJ == 0 {
		goto v
	}
	l = aJ
	goto u
X:
	aL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aL {
		goto z
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aM
	if aM != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	if aK != 0 {
		j = aD
		k = g
		goto S
	}
	goto w
	goto w
}
func Fn4657(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aS, b, z, aT, k, Q, A, R, B, S, C, T, D, U, aU, aV int32
	var E, V, F, W, G, X, H, Y, l, aW, aX, aY, aZ, a0, Z, aa int32
	var I, ab, J, a1, ac, ad, K, e, f, a2, a3, a4, a5, ae, af, ag int32
	var n, L, N, O, P, ah, a6, ai, aj, o, a7, a8, ak, al, am, an int32
	var c, ao, ap, aq, ar, a9, g, ba, bb, bc, bd, be, p, as, at, h int32
	var au, av, aw, ax, ay, az, d, q, aA, aB, r, aC, aD, s, aE, aF int32
	var t, aG, aH, i, u, bf, bg, bh, v, aI, aJ, w, aK, aL, x, aM int32
	var aN, y, aO, aP, aQ, j int32
	var aR, bi, bj int64
	_, _, _ = aY, a7, bh
	aS = m.G0
	b = aS - 112
	m.G0 = b
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aR
	z = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aT
	bi = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bj
	if l3 == 0 {
		goto n
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto n
	}
	Q = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 58006
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 24961
	aW = m.G10
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, l+94797, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aK {
		goto g
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aL
	if aL != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aM {
		goto h
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aN
	if aN != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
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
	Fn4470(m, aQ+57983, 135, aQ+1187)
	a = m.M
	j = 0
d:
	m.G0 = b + 112
	return j
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if v == 0 {
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aI {
		goto c
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aJ
	if aJ != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 58006
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 24961
	bf = m.G10
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, u+94797, b+32)
	a = m.M
	goto b
x:
	i = f + 2
	goto a
y:
	i = f + 3
	goto a
e:
	ag = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[129])))
	L = *(*int32)(unsafe.Add(a, uint32(b)+108))
	N = *(*int32)(unsafe.Add(a, uint32(b)+104))
	O = *(*int32)(unsafe.Add(a, uint32(b)+100))
	P = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[130])))
	if ah < 1 {
		goto r
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if a6 != 72 {
		goto r
	}
	ai = m.G1
	aj = ah + -1
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[130]))) = aj
	o = *(*int32)(unsafe.Add(a, uint32(ai+850452+aj<<2)+1940))
	base.MemoryFill(m, o, int32(0), int32(72))
	a7 = m.Env.PyObject_Init(m, o, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, o)
	a = m.M
	c = o
z:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = P
	ao = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ao {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ao + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = O
	ap = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ap {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ap + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = N
	aq = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aq {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aq + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = L
	ar = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ar {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ar + 1
D:
	a9 = m.G2
	g = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[131])))
	bb = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[132])))
	bc = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[133])))
	bd = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[134])))
	be = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[135])))
	p = Fn4646(m, ba, a9+2402, bb, c, bc, bd, be)
	a = m.M
	if p == 0 {
		h = c
		goto j
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		d = p
		goto f
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at == 0 {
		ay = c
		az = p
		goto s
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aA {
		goto k
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aB
	if aB != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto l
	}
	aC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aC {
		goto l
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aD
	if aD != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto m
	}
	aE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aE {
		goto m
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aF
	if aF != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		j = d
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aG {
		j = d
		goto d
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aH
	if aH != 0 {
		j = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	j = d
	goto d
t:
	Z = 0
	aa = (Z - l2) & 3
	if aa == Z {
		K = l2
		goto E
	}
	I = b + 96 + l2<<2
	ab = aa
	J = l2
F:
	a1 = *(*int32)(unsafe.Add(a, uint32(I)))
	if a1 == 0 {
		i = J
		goto a
	}
	ac = J + 1
	ad = ab + -1
	if ad != 0 {
		I = I + 4
		ab = ad
		J = ac
		goto F
	}
	K = ac
E:
	if uint32(l2+-1) < 3 {
		goto e
	}
	e = b + 96 + K<<2
	f = K
G:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a2 == 0 {
		i = f
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if a3 != 0 {
		goto H
	}
	i = f + 1
	goto a
u:
	aZ = m.G1
	a0 = Fn4623(m, l3, Q, b+64, b+96, l2, k, aZ+58006)
	a = m.M
	if a0 < 0 {
		goto b
	}
	goto t
n:
	if l2 != 4 {
		goto w
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H
	goto e
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	aU = m.G1
	aV = Fn4623(m, l3, Q, b+64, b+96, l2, k, aU+58006)
	a = m.M
	if aV < 0 {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto t
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto o
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto p
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto q
H:
	a4 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if a4 == 0 {
		goto x
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if a5 == 0 {
		goto y
	}
	ae = 4
	af = f + ae
	if af != ae {
		e = e + 16
		f = af
		goto G
	}
	goto e
s:
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	d = az
	goto f
j:
	au = m.G1
	Fn4470(m, au+57983, 135, au+1187)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < av {
		d = 0
		goto f
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aw
	ax = 0
	if aw != 0 {
		d = ax
		goto f
	}
	ay = h
	az = ax
	goto s
r:
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+152))
	ak = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if ak != 0 {
		c = ak
		goto z
	}
	al = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < am {
		h = al
		goto j
	}
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(an))) = am + 1
	h = an
	goto j
}
func Fn5090(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aK, b, N, aL, o, O, z, P, A, Q, aM, aN, B, R, C, S int32
	var p, aO, aP, aQ, aR, aS, T, D, E, U, aT, V, W, F, g, h int32
	var aU, aV, aW, aX, X, Y, c, aY, G, aZ, k, Z, aa, a0, a1, a2 int32
	var ab, e, a3, ac, q, ad, r, ae, a4, af, a5, ag, a6, a7, d, a8 int32
	var ah, a9, ai, ba, bb, i, bc, bd, aj, ak, al, am, an, ao, ap, aq int32
	var ar, as, at, au, av, aw, ax, j, ay, az, aA, be, s, H, aB, I int32
	var t, J, bf, K, L, u, aC, f, v, aD, aE, l, w, bg, bh, bi int32
	var x, aF, aG, y, aH, aI, aJ, n int32
	var bj int64
	_, _ = aQ, bi
	aK = m.G0
	b = aK - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	N = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aL
	bj = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bj
	if l3 == 0 {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto c
	}
	if o == 0 {
		goto k
	}
	O = l1 + l2<<2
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 68038
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 24961
	aO = m.G10
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, p+94797, b)
	a = m.M
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aH {
		goto h
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aI
	if aI != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	aJ = m.G1
	Fn4859(m, aJ+68019, 1075, aJ+1878)
	a = m.M
	n = 0
e:
	m.G0 = b + 80
	return n
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aF {
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aG
	if aG != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 68038
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 24961
	bg = m.G10
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, w+94797, b+32)
	a = m.M
	goto c
A:
	l = g + 2
	goto b
B:
	l = g + 3
	goto b
f:
	Y = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aY = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[138])))
	G = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[139])))
	aZ = *(*int32)(unsafe.Add(a, uint32(G)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aY, G, aZ)
	a = m.M
	if k == 0 {
		goto C
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Z {
		e = k
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = Z + 1
	e = k
m:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = Fn5085(m, a3, e)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if ac < 0 {
		goto D
	}
	if 1073741823 < q {
		goto n
	}
	ad = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if ac == 0 {
		goto E
	}
	if r <= 1073741823 {
		goto F
	}
	f = c
g:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		n = f
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		n = f
		goto e
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aE
	if aE != 0 {
		n = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	n = f
	goto e
o:
	T = (2 - l2) & 3
	if T == 0 {
		F = l2
		goto G
	}
	D = l2
	E = b + 56 + l2<<2
	U = T
H:
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	if aT == 0 {
		l = D
		goto b
	}
	V = D + 1
	W = U + -1
	if W != 0 {
		D = V
		E = E + 4
		U = W
		goto H
	}
	F = V
G:
	if uint32(l2+1) < 3 {
		goto f
	}
	g = F
	h = b + 56 + F<<2
I:
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	if aU == 0 {
		l = g
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aV != 0 {
		goto J
	}
	l = g + 1
	goto b
x:
	aR = m.G1
	aS = Fn4959(m, l3, O, b+64, b+56, l2, o, aR+68038)
	a = m.M
	if aS < 0 {
		goto c
	}
	goto o
k:
	if l2 != 2 {
		goto z
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < R {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = R + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < S {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = S + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto f
l:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Q {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Q + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	aM = m.G1
	aN = Fn4959(m, l3, O, b+64, b+56, l2, o, aM+68038)
	a = m.M
	if aN < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto o
y:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < P {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = P + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto l
J:
	aW = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aW == 0 {
		goto A
	}
	aX = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aX == 0 {
		goto B
	}
	X = g + 4
	if X != 2 {
		g = X
		h = h + 16
		goto I
	}
	goto f
p:
	if 1073741823 < K {
		f = u
		goto g
	}
	aC = K + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = aC
	if aC != 0 {
		f = u
		goto g
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	f = u
	goto g
i:
	bf = *(*int32)(unsafe.Add(a, uint32(t)))
	K = bf
	L = t
	u = J
	goto p
j:
	aB = m.G1
	Fn4859(m, aB+68019, H, aB+1878)
	a = m.M
	I = 0
	if s == I {
		f = I
		goto g
	}
	t = s
	J = I
	goto i
C:
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto q
	}
	a0 = m.G15
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_GivenExceptionMatches(m, aa, a1)
	a = m.M
	if a2 != 0 {
		goto O
	}
	s = c
	H = 1076
	goto j
q:
	ab = Fn4855(m, G)
	a = m.M
	if ab != 0 {
		e = ab
		goto m
	}
	s = c
	H = 1076
	goto j
O:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
r:
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(b)+56))
	s = be
	H = aA
	goto j
a:
	ay = m.G1
	Fn4859(m, ay+68019, j, ay+1878)
	a = m.M
	t = c
	J = 0
	goto i
P:
	aw = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	ax = 1076
	if aw == 0 {
		az = e
		aA = ax
		goto r
	}
	j = ax
	goto a
s:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto t
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	as = 1078
	if d == 0 {
		j = as
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		j = as
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	av = 1078
	if au != 0 {
		j = av
		goto a
	}
	az = d
	aA = av
	goto r
D:
	if q <= 1073741823 {
		goto P
	}
	j = 1076
	goto a
E:
	if 1073741823 < r {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 1
Q:
	a4 = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[140])))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if ag == 0 {
		goto R
	}
	a6 = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, c, af)
	a = m.M
	d = a6
S:
	if d == 0 {
		goto s
	}
	a8 = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[141])))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(a9)+72))
	if ai == 0 {
		goto T
	}
	ba = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, c, ah)
	a = m.M
	i = ba
U:
	if i == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	bc = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aj = m.Env.PyObject_VectorcallMethod(m, bd, b+64, int32(-2147483645), int32(0))
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto u
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto v
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ao {
		goto w
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ap
	if ap != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	if aj != 0 {
		t = c
		J = aj
		goto i
	}
	j = 1078
	goto a
F:
	ae = r + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	K = ae
	L = c
	u = c
	goto p
R:
	a7 = m.Env.PyObject_GetAttr(m, c, af)
	a = m.M
	d = a7
	goto S
T:
	bb = m.Env.PyObject_GetAttr(m, c, ah)
	a = m.M
	i = bb
	goto U
}
func Fn5442(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a1, e, C, O, a2, a3, a4, P, Q, q, R, a5, S, T, U, a6 int32
	var V, W, G, a7, a8, X, Y, H, a9, ba, d, I, bb, bc, b, Z int32
	var bd, aa, be, ab, bf, bg, c, J, v, ac, ad, ae, bh, K, bi, w int32
	var af, ag, bj, bk, bl, ah, u, bm, bn, L, ai, aj, ak, al, am, an int32
	var ao, r, ap, bo, bp, bq, s, aq, br, bs, D, ar, as, at, au, av int32
	var aw, ax, ay, i, j, bt, az, bu, bv, bw, E, k, N, bx, aA, by int32
	var bz, aB, bA, bB, bC, bD, aC, aD, aE, aF, aG, aH, l, n, o, p int32
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, f, g, h, x, y, z int32
	var aS, A, F, B, aT, aU, aV, aW, aX, aY, aZ, a0, t int32
	_ = bw
	a1 = m.G0
	e = a1 - 32
	m.G0 = e
	if l2 == 0 {
		goto l
	}
	C = 0
	O = m.Env.PyDict_Size(m, l2)
	a = m.M
	if O < C {
		t = C
		goto b
	}
	if O == 0 {
		goto l
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+87)))
	if a3&4 != 0 {
		goto y
	}
	a4 = m.Env.PyArg_ValidateKeywordArguments(m, l2)
	a = m.M
	if a4 == 0 {
		t = C
		goto b
	}
y:
	P = m.Env.PyDict_Copy(m, l2)
	a = m.M
	if P == 0 {
		t = C
		goto b
	}
	q = P
z:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < R {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = R + 1
A:
	a5 = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	T = 0
	U = 1185
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[143])))
	V = m.Env.PyDict_Contains(m, q, a6)
	a = m.M
	if T <= V {
		goto B
	}
	W = 0
	x = W
	y = U
	z = W
d:
	aS = m.G1
	Fn5134(m, aS+36122, y, aS+2003)
	a = m.M
	A = x
	F = T
	B = z
C:
	if A == 0 {
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aT {
		goto g
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aU
	if aU != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	if B == 0 {
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aV {
		goto h
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aW
	if aW != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aX {
		goto m
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = aY
	if aY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
m:
	aZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aZ {
		t = F
		goto b
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a0
	if a0 != 0 {
		t = F
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	t = F
b:
	m.G0 = e + 32
	return t
l:
	Q = m.Env.PyDict_New(m)
	a = m.M
	if Q != 0 {
		q = Q
		goto z
	}
	t = 0
	goto b
B:
	if V == 1 {
		goto D
	}
	G = 0
	a7 = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[153])))
	X = m.Env.PyDict_Contains(m, q, a8)
	a = m.M
	if X < G {
		x = G
		y = U
		z = G
		goto d
	}
	Y = 0
	if X != 1 {
		i = Y
		j = Y
		goto e
	}
D:
	H = 0
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[144])))
	d = Fn5116(m, ba, H, H)
	a = m.M
	if d != 0 {
		goto E
	}
	x = H
	y = 1186
	z = 0
	goto d
a:
	x = h
	y = g
	z = f
	goto d
f:
	aQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aQ {
		f = i
		g = E
		h = j
		goto a
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aR
	if aR != 0 {
		f = i
		g = E
		h = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	f = i
	g = E
	h = j
	goto a
i:
	A = j
	F = aD
	B = i
	goto C
c:
	aI = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aI {
		goto n
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ
	if aJ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
n:
	if o == 0 {
		goto j
	}
	aK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aK {
		goto j
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aL
	if aL != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	if p == 0 {
		goto k
	}
	aM = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aM {
		goto k
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aN
	if aN != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	if l == 0 {
		f = b
		g = n
		h = d
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aO {
		f = b
		g = n
		h = d
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aP
	if aP != 0 {
		f = b
		g = n
		h = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	f = b
	g = n
	h = d
	goto a
o:
	l = aG
	n = aH
	o = 0
	p = ao
	goto c
F:
	aG = r
	aH = 1188
	goto o
e:
	bt = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if bt != 0 {
		goto G
	}
	az = m.G1
	*(*int32)(unsafe.Add(a, uint32(e))) = az + 60494
	bu = m.G16
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, az+55760, e)
	a = m.M
	f = i
	g = 1195
	h = j
	goto a
E:
	I = 0
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[145])))
	b = Fn5116(m, bc, I, I)
	a = m.M
	if b == 0 {
		x = d
		y = 1187
		z = I
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Z {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 1
H:
	bd = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[146])))
	be = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(be)+72))
	if ab == 0 {
		goto I
	}
	bf = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, d, aa)
	a = m.M
	c = bf
J:
	J = 0
	v = 1194
	if c != 0 {
		goto K
	}
	ac = 0
	l = ac
	n = v
	o = J
	p = ac
	goto c
I:
	bg = m.Env.PyObject_GetAttr(m, d, aa)
	a = m.M
	c = bg
	goto J
K:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
L:
	ae = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[147])))
	K = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[148])))
	bi = *(*int32)(unsafe.Add(a, uint32(K)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bh, K, bi)
	a = m.M
	if w == 0 {
		goto M
	}
	af = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < af {
		u = w
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = af + 1
	u = w
p:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = u
	bm = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = c
	L = m.Env.PyObject_VectorcallMethod(m, bn, e+16, int32(-2147483646), int32(0))
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto q
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	ak = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
r:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto s
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	ao = 0
	if L != 0 {
		goto N
	}
	aG = 0
	aH = v
	goto o
M:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto t
	}
	bj = m.G15
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_GivenExceptionMatches(m, ag, bk)
	a = m.M
	if bl != 0 {
		goto O
	}
	l = c
	n = v
	o = J
	p = c
	goto c
t:
	ah = Fn5132(m, K)
	a = m.M
	if ah != 0 {
		u = ah
		goto p
	}
	l = c
	n = v
	o = J
	p = c
	goto c
O:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
N:
	r = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if r == 0 {
		l = 0
		n = v
		o = L
		p = ao
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = b
	ap = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bo
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = r
	bp = m.G41
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bq
	s = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[151])))
	if s == 0 {
		goto F
	}
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aq {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aq + 1
P:
	br = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[152])))
	D = m.Env.PyObject_VectorcallMethod(m, bs, e+16, int32(-2147483645), s)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ar {
		goto u
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = as
	if as != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
u:
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < at {
		goto v
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = au
	if au != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
v:
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto w
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	if D == 0 {
		f = b
		g = 1188
		h = d
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ax {
		i = b
		j = d
		goto e
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ay
	if ay != 0 {
		i = b
		j = d
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	i = b
	j = d
	goto e
G:
	E = 1195
	k = m.Env.PyDict_Copy(m, q)
	a = m.M
	if k == 0 {
		f = i
		g = E
		h = j
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(S)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(N)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bx)+64))
	if aA == 0 {
		goto Q
	}
	by = m.G1
	bz = m.Env.Py_EnterRecursiveCall(m, by+12646)
	a = m.M
	if bz != 0 {
		goto f
	}
	aB = m.T0[aA].(func(*base.Module, int32, int32, int32) int32)(m, N, l1, k)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aB != 0 {
		aD = aB
		goto x
	}
	bA = m.Env.PyErr_Occurred(m)
	a = m.M
	if bA != 0 {
		goto f
	}
	bB = m.G1
	bC = m.G14
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	m.Env.PyErr_SetString(m, bD, bB+45831)
	a = m.M
	goto f
x:
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aE {
		goto i
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aF
	if aF != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto i
Q:
	aC = m.Env.PyObject_Call(m, N, l1, k)
	a = m.M
	if aC == 0 {
		goto f
	}
	aD = aC
	goto x
}
func Fn5665(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, aK, b, aL, A, B, J, aM, aN, h, u, aO, aP, aQ, v, K int32
	var n, aR, aS, aT, L, aU, C, aV, o, N, w, aW, aX, aY, O, P int32
	var Q, aZ, a0, a1, R, a2, D, a3, p, S, T, a4, a5, a6, U, d int32
	var a7, V, a8, W, a9, ba, f, x, X, bb, bc, E, F, Y, Z, aa int32
	var ab, q, ac, j, ad, ae, af, ag, ah, ai, aj, ak, al, e, bd, am int32
	var be, an, bf, bg, g, y, ao, bh, bi, G, H, ap, aq, ar, as, r int32
	var at, k, au, av, aw, ax, ay, az, s, bj, bk, bl, l, aA, aB, aC int32
	var aD, aE, aF, aG, c, aH, i, z, aI, aJ, t int32
	var bm int64
	_, _ = aQ, aY
	I = 0
	aK = m.G0
	b = aK - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I
	aL = m.G1
	bm = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bm
	if l3 == I {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto b
	}
	if A == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 66743
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 95378
	aW = m.G10
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, w+94797, b)
	a = m.M
b:
	al = m.G1
	Fn5477(m, al+66738, 245, al+3391)
	a = m.M
	t = 0
c:
	m.G0 = b + 64
	return t
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if z == 0 {
		t = i
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aI {
		t = i
		goto c
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aJ
	if aJ != 0 {
		t = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	t = i
	goto c
a:
	aH = m.G1
	Fn5477(m, aH+66738, c, aH+3391)
	a = m.M
	i = 0
	goto d
k:
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	c = aF
	goto a
x:
	if y <= 1073741823 {
		goto y
	}
	c = 247
	goto a
l:
	bj = m.G5
	bk = m.G12
	bl = m.G11
	if s == bj {
		goto z
	}
	l = bk
A:
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aA {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aA + 1
B:
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aB {
		i = l
		goto d
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aC
	if aC != 0 {
		i = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	i = l
	goto d
e:
	bd = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[157])))
	be = *(*int32)(unsafe.Add(a, uint32(e)+4))
	an = *(*int32)(unsafe.Add(a, uint32(be)+72))
	if an == 0 {
		goto C
	}
	bf = m.T0[an].(func(*base.Module, int32, int32) int32)(m, e, am)
	a = m.M
	g = bf
D:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if g == 0 {
		goto x
	}
	if 1073741823 < y {
		goto m
	}
	ao = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	bh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bi = m.G21
	if bh == bi {
		goto E
	}
	r = g
	at = b + 60
	k = 0
	au = -2147483647
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	av = Fn5470(m, r, at, au)
	a = m.M
	if k == 0 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aw {
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ax
	if ax != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
f:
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
	if av != 0 {
		s = av
		goto l
	}
	c = 247
	goto a
G:
	a2 = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[156])))
	a3 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, L, D, a3)
	a = m.M
	if p == 0 {
		goto H
	}
	S = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < S {
		d = p
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = S + 1
	d = p
o:
	a7 = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[157])))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	W = *(*int32)(unsafe.Add(a, uint32(a8)+72))
	if W == 0 {
		goto I
	}
	a9 = m.T0[W].(func(*base.Module, int32, int32) int32)(m, d, V)
	a = m.M
	f = a9
J:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto K
	}
	if 1073741823 < x {
		goto p
	}
	X = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	bb = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bc = m.G21
	if bb == bc {
		goto L
	}
	q = f
	ac = b + 60
	j = 0
	ad = -2147483647
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	ae = Fn5470(m, q, ac, ad)
	a = m.M
	if j == 0 {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < af {
		goto g
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ag
	if ag != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ah {
		goto q
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ai
	if ai != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
q:
	if ae != 0 {
		s = ae
		goto l
	}
	c = 249
	goto a
N:
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q == 0 {
		goto r
	}
	aZ = m.G15
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_GivenExceptionMatches(m, Q, a0)
	a = m.M
	if a1 != 0 {
		goto O
	}
	c = 247
	goto a
P:
	if h == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < O {
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	if P != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
h:
	aR = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+87)))
	aT = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[155])))
	if aS&8 == 0 {
		goto G
	}
	aU = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[158])))
	aV = *(*int32)(unsafe.Add(a, uint32(C)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, L, C, aV)
	a = m.M
	if o == 0 {
		goto N
	}
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < N {
		e = o
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = N + 1
	e = o
	goto e
i:
	if l2 != 1 {
		goto w
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < K {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = K + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	n = v
	goto h
j:
	aM = m.G1
	aN = Fn5627(m, l3, l1+l2<<2, b+56, b+52, l2, A, aM+66743)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aN < 0 {
		goto P
	}
	if l2 != 0 {
		n = h
		goto h
	}
	if h != 0 {
		n = h
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 66743
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 95378
	aO = m.G10
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, u+94797, b+32)
	a = m.M
	goto b
v:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < J {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = J + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	goto j
r:
	R = Fn5484(m, C)
	a = m.M
	if R != 0 {
		e = R
		goto e
	}
	c = 247
	goto a
O:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
H:
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		goto s
	}
	a4 = m.G15
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_GivenExceptionMatches(m, T, a5)
	a = m.M
	if a6 != 0 {
		goto S
	}
	c = 249
	goto a
s:
	U = Fn5484(m, D)
	a = m.M
	if U != 0 {
		d = U
		goto o
	}
	c = 249
	goto a
S:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
I:
	ba = m.Env.PyObject_GetAttr(m, d, V)
	a = m.M
	f = ba
	goto J
K:
	if x <= 1073741823 {
		goto T
	}
	c = 249
	goto a
L:
	E = *(*int32)(unsafe.Add(a, uint32(f)+8))
	F = *(*int32)(unsafe.Add(a, uint32(f)+12))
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
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aa {
		goto t
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	q = E
	ac = b + 56
	j = F
	ad = 2
	goto M
T:
	aj = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	ak = 249
	if aj == 0 {
		aF = ak
		aG = d
		goto k
	}
	c = ak
	goto a
C:
	bg = m.Env.PyObject_GetAttr(m, e, am)
	a = m.M
	g = bg
	goto D
E:
	G = *(*int32)(unsafe.Add(a, uint32(g)+8))
	H = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ap {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ap + 1
W:
	aq = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aq {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aq + 1
X:
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ar {
		goto u
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	if as != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	r = G
	at = b + 56
	k = H
	au = 2
	goto F
z:
	l = bl
	goto A
y:
	aD = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	aE = 247
	if aD != 0 {
		c = aE
		goto a
	}
	aF = aE
	aG = e
	goto k
}
func Fn5893(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aJ, b, L, aK, q, N, A, O, B, P, aL, aM, C, Q, D, R int32
	var r, aN, aO, aP, aQ, aR, S, E, F, T, aS, U, V, G, f, g int32
	var aT, aU, aV, aW, W, j, d, aX, aY, X, s, Y, aZ, a0, a1, a2 int32
	var t, Z, aa, ab, a3, H, a4, k, ac, ad, a5, a6, a7, ae, c, af int32
	var l, a8, a9, I, J, ag, ah, ai, aj, n, h, ak, al, ba, bb, u int32
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, K, ax, ay, e, az int32
	var i, v, aA, aB, w, aC, aD, o, x, bc, bd, be, y, aE, aF, z int32
	var aG, aH, aI, p int32
	var bf int64
	_, _ = aP, be
	aJ = m.G0
	b = aJ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	L = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aK
	bf = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bf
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
	N = l1 + l2<<2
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
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 48957
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 24961
	aN = m.G10
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, r+94797, b)
	a = m.M
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		goto h
	}
	aG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aG {
		goto h
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aH
	if aH != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	aI = m.G1
	Fn5816(m, aI+48951, 133, aI+2650)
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
	aE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aE {
		goto d
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aF
	if aF != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 48957
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 24961
	bc = m.G10
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, x+94797, b+32)
	a = m.M
	goto c
z:
	o = f + 2
	goto b
A:
	o = f + 3
	goto b
f:
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aY = m.G30
	if aX != aY {
		goto B
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+16))
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if X <= s {
		goto m
	}
	if s <= X>>1 {
		goto m
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Y {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = Y + 1
C:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = s + 1
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(aZ+s<<2))) = j
g:
	ab = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[161])))
	H = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[162])))
	a4 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, a3, H, a4)
	a = m.M
	if k == 0 {
		goto D
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ac {
		c = k
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ac + 1
	c = k
n:
	af = m.Env.PyObject_Size(m, d)
	a = m.M
	if af == -1 {
		goto o
	}
	l = m.Env.PyLong_FromSsize_t(m, af+-1)
	a = m.M
	if l == 0 {
		goto o
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = m.G21
	if a8 == a9 {
		goto E
	}
	n = c
	h = 0
	ak = b + 64 | 4
	al = -2147483645
F:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bb
	u = Fn5815(m, n, ak, al)
	a = m.M
	if h == 0 {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < am {
		goto i
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	if an != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ao {
		goto p
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	aq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	if u != 0 {
		goto G
	}
	e = 136
a:
	az = m.G1
	Fn5816(m, az+48951, e, az+2650)
	a = m.M
	i = 0
r:
	v = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if v == 0 {
		goto j
	}
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aA {
		goto j
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aB
	if aB != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		p = i
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aC {
		p = i
		goto e
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aD
	if aD != 0 {
		p = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	p = i
	goto e
s:
	S = (2 - l2) & 3
	if S == 0 {
		G = l2
		goto H
	}
	E = l2
	F = b + 56 + l2<<2
	T = S
I:
	aS = *(*int32)(unsafe.Add(a, uint32(F)))
	if aS == 0 {
		o = E
		goto b
	}
	U = E + 1
	V = T + -1
	if V != 0 {
		E = U
		F = F + 4
		T = V
		goto I
	}
	G = U
H:
	if uint32(l2+1) < 3 {
		goto f
	}
	f = G
	g = b + 56 + G<<2
J:
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	if aT == 0 {
		o = f
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aU != 0 {
		goto K
	}
	o = f + 1
	goto b
w:
	aQ = m.G1
	aR = Fn5894(m, l3, N, b+64, b+56, l2, q, aQ+48957)
	a = m.M
	if aR < 0 {
		goto c
	}
	goto s
k:
	if l2 != 2 {
		goto y
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	goto f
l:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	aL = m.G1
	aM = Fn5894(m, l3, N, b+64, b+56, l2, q, aL+48957)
	a = m.M
	if aM < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto s
x:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	goto l
K:
	aV = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aV == 0 {
		goto z
	}
	aW = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aW == 0 {
		goto A
	}
	W = f + 4
	if W != 2 {
		f = W
		g = g + 16
		goto J
	}
	goto f
B:
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	t = m.Env.PyObject_VectorcallMethod(m, a2, b+64, int32(-2147483646), int32(0))
	a = m.M
	if t != 0 {
		goto P
	}
	e = 135
	goto a
m:
	a0 = m.Env.PyList_Append(m, d, j)
	a = m.M
	if 0 <= a0 {
		goto g
	}
	e = 135
	goto a
P:
	Z = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < Z {
		goto g
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aa
	if aa != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto g
D:
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad == 0 {
		goto t
	}
	a5 = m.G15
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_GivenExceptionMatches(m, ad, a6)
	a = m.M
	if a7 != 0 {
		goto Q
	}
	e = 136
	goto a
t:
	ae = Fn5825(m, H)
	a = m.M
	if ae != 0 {
		c = ae
		goto n
	}
	e = 136
	goto a
Q:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
o:
	K = 136
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		e = K
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		e = K
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = K
	goto a
E:
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ag {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ag + 1
R:
	ah = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ah {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ah + 1
S:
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
	n = I
	h = J
	ak = b + 64
	al = 4
	goto F
G:
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < as {
		goto v
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = at
	if at != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
v:
	au = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < av {
		i = au
		goto r
	}
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(aw))) = av + 1
	i = aw
	goto r
}
func Fn5924(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aJ, b, L, aK, q, N, A, O, B, P, aL, aM, C, Q, D, R int32
	var r, aN, aO, aP, aQ, aR, S, E, F, T, aS, U, V, G, f, g int32
	var aT, aU, aV, aW, W, j, d, aX, aY, X, s, Y, aZ, a0, a1, a2 int32
	var t, Z, aa, ab, a3, H, a4, k, ac, ad, a5, a6, a7, ae, c, af int32
	var l, a8, a9, I, J, ag, ah, ai, aj, n, h, ak, al, ba, bb, u int32
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, K, ax, ay, e, az int32
	var i, v, aA, aB, w, aC, aD, o, x, bc, bd, be, y, aE, aF, z int32
	var aG, aH, aI, p int32
	var bf int64
	_, _ = aP, be
	aJ = m.G0
	b = aJ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	L = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aK
	bf = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bf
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
	N = l1 + l2<<2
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
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 5705
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 24961
	aN = m.G10
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, r+94797, b)
	a = m.M
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		goto h
	}
	aG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aG {
		goto h
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aH
	if aH != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	aI = m.G1
	Fn5816(m, aI+5699, 199, aI+2650)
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
	aE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aE {
		goto d
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aF
	if aF != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 5705
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 24961
	bc = m.G10
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, x+94797, b+32)
	a = m.M
	goto c
z:
	o = f + 2
	goto b
A:
	o = f + 3
	goto b
f:
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aY = m.G30
	if aX != aY {
		goto B
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+16))
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if X <= s {
		goto m
	}
	if s <= X>>1 {
		goto m
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Y {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = Y + 1
C:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = s + 1
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(aZ+s<<2))) = j
g:
	ab = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[161])))
	H = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[165])))
	a4 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, a3, H, a4)
	a = m.M
	if k == 0 {
		goto D
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ac {
		c = k
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ac + 1
	c = k
n:
	af = m.Env.PyObject_Size(m, d)
	a = m.M
	if af == -1 {
		goto o
	}
	l = m.Env.PyLong_FromSsize_t(m, af+-1)
	a = m.M
	if l == 0 {
		goto o
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = m.G21
	if a8 == a9 {
		goto E
	}
	n = c
	h = 0
	ak = b + 64 | 4
	al = -2147483645
F:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bb
	u = Fn5815(m, n, ak, al)
	a = m.M
	if h == 0 {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < am {
		goto i
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	if an != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ao {
		goto p
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	aq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	if u != 0 {
		goto G
	}
	e = 202
a:
	az = m.G1
	Fn5816(m, az+5699, e, az+2650)
	a = m.M
	i = 0
r:
	v = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if v == 0 {
		goto j
	}
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aA {
		goto j
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aB
	if aB != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		p = i
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aC {
		p = i
		goto e
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aD
	if aD != 0 {
		p = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	p = i
	goto e
s:
	S = (2 - l2) & 3
	if S == 0 {
		G = l2
		goto H
	}
	E = l2
	F = b + 56 + l2<<2
	T = S
I:
	aS = *(*int32)(unsafe.Add(a, uint32(F)))
	if aS == 0 {
		o = E
		goto b
	}
	U = E + 1
	V = T + -1
	if V != 0 {
		E = U
		F = F + 4
		T = V
		goto I
	}
	G = U
H:
	if uint32(l2+1) < 3 {
		goto f
	}
	f = G
	g = b + 56 + G<<2
J:
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	if aT == 0 {
		o = f
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aU != 0 {
		goto K
	}
	o = f + 1
	goto b
w:
	aQ = m.G1
	aR = Fn5894(m, l3, N, b+64, b+56, l2, q, aQ+5705)
	a = m.M
	if aR < 0 {
		goto c
	}
	goto s
k:
	if l2 != 2 {
		goto y
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	goto f
l:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	aL = m.G1
	aM = Fn5894(m, l3, N, b+64, b+56, l2, q, aL+5705)
	a = m.M
	if aM < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto s
x:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	goto l
K:
	aV = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aV == 0 {
		goto z
	}
	aW = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aW == 0 {
		goto A
	}
	W = f + 4
	if W != 2 {
		f = W
		g = g + 16
		goto J
	}
	goto f
B:
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	t = m.Env.PyObject_VectorcallMethod(m, a2, b+64, int32(-2147483646), int32(0))
	a = m.M
	if t != 0 {
		goto P
	}
	e = 201
	goto a
m:
	a0 = m.Env.PyList_Append(m, d, j)
	a = m.M
	if 0 <= a0 {
		goto g
	}
	e = 201
	goto a
P:
	Z = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < Z {
		goto g
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aa
	if aa != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto g
D:
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad == 0 {
		goto t
	}
	a5 = m.G15
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_GivenExceptionMatches(m, ad, a6)
	a = m.M
	if a7 != 0 {
		goto Q
	}
	e = 202
	goto a
t:
	ae = Fn5825(m, H)
	a = m.M
	if ae != 0 {
		c = ae
		goto n
	}
	e = 202
	goto a
Q:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
o:
	K = 202
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		e = K
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		e = K
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = K
	goto a
E:
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ag {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ag + 1
R:
	ah = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ah {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ah + 1
S:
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
	n = I
	h = J
	ak = b + 64
	al = 4
	goto F
G:
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < as {
		goto v
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = at
	if at != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
v:
	au = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < av {
		i = au
		goto r
	}
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(aw))) = av + 1
	i = aw
	goto r
}
func Fn6703(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, aE, b, aF, x, y, F, aG, aH, g, q, aI, aJ, aK, r, G int32
	var i, H, aL, z, aM, n, I, s, aN, aO, aP, J, K, L, aQ, aR int32
	var aS, N, e, aT, aU, A, B, O, P, Q, R, S, o, j, T, U int32
	var d, V, W, X, Y, aV, Z, aW, aX, aY, aa, t, ab, aZ, ac, a0 int32
	var ad, ae, a1, af, a2, ag, a3, a4, c, k, ah, a5, ai, a6, aj, a7 int32
	var a8, l, a9, ba, u, ak, al, am, an, ao, ap, aq, ar, as, at, C int32
	var au, av, aw, h, ax, bb, ay, az, D, v, aA, f, w, aB, aC, aD int32
	var p int32
	var bc int64
	_, _ = aK, aP
	E = 0
	aE = m.G0
	b = aE - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	aF = m.G1
	bc = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bc
	if l3 == E {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto a
	}
	if x == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 833
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 95378
	aN = m.G10
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, s+94797, b)
	a = m.M
a:
	aD = m.G1
	Fn6578(m, aD+798, 329, aD+2443)
	a = m.M
	p = 0
d:
	m.G0 = b + 80
	return p
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		p = f
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		p = f
		goto d
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	if aC != 0 {
		p = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	p = f
	goto d
k:
	if 1073741823 < D {
		f = v
		goto c
	}
	aA = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		f = v
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = v
	goto c
v:
	az = as + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	D = az
	v = d
	goto k
e:
	ay = m.G1
	Fn6578(m, ay+798, 330, ay+2443)
	a = m.M
	f = 0
	goto c
f:
	aT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aU = m.G21
	if aT == aU {
		goto w
	}
	S = b + 68
	o = e
	j = 0
	T = -2147483648
x:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	d = Fn6570(m, o, S, T)
	a = m.M
	if j == U {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < V {
		goto g
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = W
	if W != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		goto l
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Y
	if Y != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
l:
	if d == 0 {
		goto e
	}
	aV = m.G9
	Z = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < Z {
		goto y
	}
	aW = m.G9
	*(*int32)(unsafe.Add(a, uint32(aW))) = Z + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[169])))
	aa = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	t = m.Env.PyObject_VectorcallMethod(m, aY, b+64, int32(-2147483645), int32(0))
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		goto m
	}
	aZ = m.G9
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ac
	if ac != 0 {
		goto m
	}
	a0 = m.G9
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
m:
	if t != 0 {
		goto z
	}
	h = 331
b:
	ax = m.G1
	Fn6578(m, ax+798, h, ax+2443)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	D = bb
	v = 0
	goto k
A:
	L = m.Env.PyErr_Occurred(m)
	a = m.M
	if L == 0 {
		goto B
	}
	aQ = m.G15
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_GivenExceptionMatches(m, L, aR)
	a = m.M
	if aS == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
B:
	N = Fn6571(m, z)
	a = m.M
	if N == 0 {
		goto e
	}
	e = N
	goto f
C:
	if g == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	if K != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
h:
	H = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[167])))
	z = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[168])))
	aM = *(*int32)(unsafe.Add(a, uint32(z)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aL, z, aM)
	a = m.M
	if n == 0 {
		goto A
	}
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < I {
		e = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = I + 1
	e = n
	goto f
i:
	if l2 != 1 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	i = r
	goto h
j:
	aG = m.G1
	aH = Fn6669(m, l3, l1+l2<<2, b+64, b+60, l2, x, aG+833)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aH < 0 {
		goto C
	}
	if l2 != 0 {
		i = g
		goto h
	}
	if g != 0 {
		i = g
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 833
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 95378
	aI = m.G10
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, q+94797, b+32)
	a = m.M
	goto a
t:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < F {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = F + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto j
w:
	A = *(*int32)(unsafe.Add(a, uint32(e)+8))
	B = *(*int32)(unsafe.Add(a, uint32(e)+12))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
F:
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < P {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = P + 1
G:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		goto n
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	S = b + 64
	o = A
	j = B
	T = 1
	goto x
z:
	ad = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ad {
		goto o
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ae
	if ae != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	a1 = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[170])))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(a2)+72))
	if ag == 0 {
		goto H
	}
	a3 = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, d, af)
	a = m.M
	c = a3
I:
	k = 332
	if c == 0 {
		h = k
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ah + 1
J:
	a5 = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[170])))
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if aj == 0 {
		goto K
	}
	a7 = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, i, ai)
	a = m.M
	l = a7
L:
	if l == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	u = m.Env.PyObject_VectorcallMethod(m, ba, b+64, int32(-2147483646), int32(0))
	a = m.M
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
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < am {
		goto q
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = an
	if an != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto r
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if u == 0 {
		h = k
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aq {
		goto s
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ar
	if ar != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
s:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if as <= 1073741823 {
		goto v
	}
	f = d
	goto c
H:
	a4 = m.Env.PyObject_GetAttr(m, d, af)
	a = m.M
	c = a4
	goto I
K:
	a8 = m.Env.PyObject_GetAttr(m, i, ai)
	a = m.M
	l = a8
	goto L
M:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		h = k
		goto b
	}
	C = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		av = C
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		h = k
		goto b
	}
	av = au
N:
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		h = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = k
	goto b
}
func Fn6714(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, aT, b, R, E, F, S, G, T, H, U, aU, aV, V, aW, W int32
	var aX, X, I, Y, aY, p, Z, J, aZ, q, a0, a1, a2, r, aa, ab int32
	var s, ac, ad, t, ae, K, L, N, af, a3, ag, a4, ah, O, a5, u int32
	var ai, v, w, a6, P, k, x, a7, a8, a9, Q, aj, f, ba, ak, al int32
	var am, bb, bc, bd, y, an, ao, z, ap, aq, ar, c, be, as, bf, at int32
	var bg, bh, e, au, av, g, aw, ax, bi, A, bj, bk, bl, ay, d, az int32
	var aA, bm, bn, aB, bo, bp, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL int32
	var h, i, j, aM, l, B, aN, aO, C, aP, aQ, D, aR, aS, n int32
	var bq, br int64
	_, _, _ = a2, ba, bd
	o = 0
	aT = m.G0
	b = aT - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	R = m.G1
	bq = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = br
	if l3 == o {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto e
	}
	if E == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 7165
	ba = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto y
	}
	ak = f + 7248
z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak
	if l2 < 1 {
		goto A
	}
	al = 3
B:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = al
	if l2 < 1 {
		goto C
	}
	am = f + 24961
D:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = am
	bb = m.G10
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, f+94797, b)
	a = m.M
b:
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if y == 0 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < an {
		goto f
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ao
	if ao != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if z == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ap {
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aq
	if aq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	ar = m.G1
	Fn6578(m, ar+7114, 386, ar+2443)
	a = m.M
	n = 0
c:
	m.G0 = b + 96
	return n
n:
	B = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if B == 0 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aN {
		goto h
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aO
	if aO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	C = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if C == 0 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aP {
		goto i
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aQ
	if aQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
i:
	D = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if D == 0 {
		n = l
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aR {
		n = l
		goto c
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aS
	if aS != 0 {
		n = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	n = l
	goto c
a:
	Fn6552(m, j)
	a = m.M
	Fn6552(m, h)
	a = m.M
	Fn6552(m, i)
	a = m.M
	aM = m.G1
	Fn6578(m, aM+7114, 387, aM+2443)
	a = m.M
	l = k
	goto n
o:
	be = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[175])))
	bf = *(*int32)(unsafe.Add(a, uint32(P)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	if at == 0 {
		goto E
	}
	bg = m.T0[at].(func(*base.Module, int32, int32) int32)(m, P, as)
	a = m.M
	e = bg
F:
	if e != 0 {
		goto G
	}
	au = 0
	h = au
	i = au
	j = c
	goto a
d:
	a6 = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(b)+80))
	k = 0
	x = m.Env.PyObject_Str(m, w)
	a = m.M
	if x == k {
		h = k
		i = k
		j = k
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[174])))
	a8 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	a9 = m.G20
	if a8 == a9 {
		c = x
		goto o
	}
	Q = 0
	aj = Fn6687(m, x, a7)
	a = m.M
	if aj != 0 {
		c = aj
		goto o
	}
	h = Q
	i = Q
	j = Q
	goto a
j:
	switch l2 + -1 {
	case 0:
		K = 0
		L = o
		goto p
	case 1:
		ad = o
		goto q
	case 2:
		goto H
	default:
		goto x
	}
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if r == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aa {
		goto b
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ab
	if ab != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto b
k:
	aU = m.G1
	aV = Fn6669(m, l3, l1+l2<<2, b+64, b+80, l2, E, aU+7165)
	a = m.M
	if aV < 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if V != 0 {
		I = V
		goto I
	}
	aW = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < W {
		goto J
	}
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(aX))) = W + 1
J:
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = X
	I = X
I:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Y != 0 {
		J = Y
		goto K
	}
	aY = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[173])))
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
	J = p
K:
	if l2 != 0 {
		v = I
		w = J
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aZ != 0 {
		v = I
		w = J
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 7165
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 95378
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, q+94797, b+32)
	a = m.M
	goto e
l:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < U {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = U + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	goto k
m:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < T {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = T + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	goto l
w:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < S {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = S + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	goto m
p:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < af {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = af + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N
	if K != 0 {
		O = K
		goto Q
	}
	a3 = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ag {
		goto R
	}
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a4))) = ag + 1
R:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ah
	O = ah
Q:
	if L != 0 {
		v = O
		w = L
		goto d
	}
	a5 = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[173])))
	ai = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ai {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ai + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = u
	v = O
	w = u
	goto d
q:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ae {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ae + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	K = t
	L = ad
	goto p
H:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ac {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ac + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	ad = s
	goto q
y:
	ak = f + 7675
	goto z
A:
	al = 1
	goto B
C:
	am = f + 95378
	goto D
E:
	bh = m.Env.PyObject_GetAttr(m, P, as)
	a = m.M
	e = bh
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	g = Fn6570(m, e, b+68, -2147483647)
	a = m.M
	if g == 0 {
		h = e
		i = av
		j = c
		goto a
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
	bi = m.G1
	A = m.Env.PyObject_Str(m, g)
	a = m.M
	if A == 0 {
		goto s
	}
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[174])))
	bk = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bl = m.G20
	if bk == bl {
		d = A
		goto V
	}
	ay = Fn6687(m, A, bj)
	a = m.M
	if ay == 0 {
		goto s
	}
	d = ay
V:
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto t
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	bm = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	bo = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aD = 25
	aE = 31
	aF = 2
	aG = 7
	aH = Fn6688(m, b+64, 3, bo+bp+1, aC<<(uint(aD)%32)>>(uint(aE)%32)+int32(uint32(aC)>>(uint(aF)%32))&aG|(aB<<(uint(aD)%32)>>(uint(aE)%32)+int32(uint32(aB)>>(uint(aF)%32))&aG))
	a = m.M
	if aH != 0 {
		goto W
	}
	h = d
	i = 0
	j = c
	goto a
s:
	h = 0
	i = g
	j = c
	goto a
W:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto u
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aK {
		goto v
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aL
	if aL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	l = aH
	goto n
}
func Fn7247(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, aS, b, d, aT, F, G, K, aU, aV, g, v, aW, aX, aY, w int32
	var L, l, N, x, O, aZ, P, Q, n, a0, y, a1, a2, a3, R, S int32
	var a4, T, U, V, W, X, Y, Z, aa, e, ab, ac, a5, H, a6, o int32
	var ad, ae, a7, a8, a9, af, c, ag, z, ah, ba, ai, aj, h, bb, bc int32
	var ak, al, am, an, f, ao, ap, bd, p, be, bf, bg, bh, bi, q, aq int32
	var ar, bj, bk, r, A, as, at, au, av, aw, I, J, ax, ay, az, aA int32
	var i, s, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, j, k, aL, B int32
	var C, aM, aN, D, aO, aP, aQ, aR, t int32
	var bl, E int64
	_, _, _, _ = aY, a0, a3, bb
	u = 0
	aS = m.G0
	b = aS - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == u {
		t = u
		goto c
	}
	aT = m.G1
	bl = *(*int64)(unsafe.Add(a, uint32(aT)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bl
	if l3 == 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto a
	}
	if F == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 12240
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 95378
	a1 = m.G10
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, y+94797, b)
	a = m.M
a:
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto j
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	aa = m.G1
	Fn7008(m, aa+12172, 340, aa+4278)
	a = m.M
	t = u
c:
	m.G0 = b + 64
	return t
k:
	aM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aM {
		goto l
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aN
	if aN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	D = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if D == 0 {
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aO {
		goto d
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aP
	if aP != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
d:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aQ {
		t = C
		goto c
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	if aR != 0 {
		t = C
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	t = C
	goto c
b:
	aL = m.G1
	Fn7008(m, aL+12172, j, aL+4278)
	a = m.M
	B = k
	C = 0
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = d
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ab + 1
y:
	ac = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[180])))
	H = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[181])))
	a6 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, a5, H, a6)
	a = m.M
	if o == 0 {
		goto z
	}
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ad {
		c = o
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ad + 1
	c = o
n:
	ag = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[182])))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[183])))
	if ah < 1 {
		goto o
	}
	ba = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if ba != 32 {
		goto o
	}
	ai = m.G1
	aj = ah + -1
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[183]))) = aj
	h = *(*int32)(unsafe.Add(a, uint32(ai+889188+aj<<2)+3580))
	E = 0
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = E
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(h))) = E
	bb = m.Env.PyObject_Init(m, h, z)
	a = m.M
	m.Env.PyObject_GC_Track(m, h)
	a = m.M
	f = h
A:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = e
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ao + 1
B:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ap {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ap + 1
C:
	bd = m.G2
	p = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[184])))
	bf = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[185])))
	bg = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[186])))
	bh = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[187])))
	bi = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[188])))
	q = Fn7207(m, be, bd+3796, bf, f, bg, bh, bi)
	a = m.M
	if q == 0 {
		r = f
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aq {
		goto p
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ar
	if ar != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bk = m.G21
	if bj == bk {
		goto D
	}
	i = 0
	s = c
	aB = b + 60
	aC = -2147483647
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	aD = 0
	aE = Fn7000(m, s, aB, aC, aD)
	a = m.M
	if i == aD {
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aF {
		goto f
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aG
	if aG != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
f:
	aH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aH {
		goto q
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aI
	if aI != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
q:
	aJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aJ {
		goto r
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aK
	if aK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	if aE != 0 {
		B = e
		C = aE
		goto k
	}
s:
	j = 345
	k = e
	goto b
t:
	a4 = *(*int32)(unsafe.Add(a, uint32(x)+152))
	T = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, x, 0)
	a = m.M
	if T != 0 {
		e = T
		goto m
	}
	U = 340
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		j = U
		k = V
		goto b
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	j = U
	k = X
	goto b
F:
	if g == 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < R {
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	if S != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
g:
	N = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[178])))
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[179])))
	if O < 1 {
		goto t
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if aZ != 12 {
		goto t
	}
	P = m.G1
	Q = O + -1
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[179]))) = Q
	n = *(*int32)(unsafe.Add(a, uint32(P+889188+Q<<2)+3544))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 0
	a0 = m.Env.PyObject_Init(m, n, x)
	a = m.M
	m.Env.PyObject_GC_Track(m, n)
	a = m.M
	e = n
	goto m
h:
	if l2 != 1 {
		goto x
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < L {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = L + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	l = w
	goto g
i:
	aU = m.G1
	aV = Fn7196(m, l3, l1+l2<<2, b+56, d, b+52, l2, F, aU+12240, 1)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aV < 0 {
		goto F
	}
	if l2 != 0 {
		l = g
		goto g
	}
	if g != 0 {
		l = g
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 12240
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 95378
	aW = m.G10
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, v+94797, b+32)
	a = m.M
	goto a
w:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < K {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = K + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	goto i
z:
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae == 0 {
		goto I
	}
	a7 = m.G15
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_GivenExceptionMatches(m, ae, a8)
	a = m.M
	if a9 == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
I:
	af = Fn7015(m, H)
	a = m.M
	if af == 0 {
		goto s
	}
	c = af
	goto n
D:
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ax {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ax + 1
J:
	ay = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ay {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ay + 1
K:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto u
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	i = J
	s = I
	aB = b + 56
	aC = 2
	goto E
e:
	A = 345
	as = m.G1
	Fn7008(m, as+29191, A, as+4278)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < at {
		goto v
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = au
	if au != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
v:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		j = A
		k = e
		goto b
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		j = A
		k = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = A
	k = e
	goto b
o:
	bc = *(*int32)(unsafe.Add(a, uint32(z)+152))
	ak = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, z, 0)
	a = m.M
	if ak != 0 {
		f = ak
		goto A
	}
	al = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < am {
		r = al
		goto e
	}
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(an))) = am + 1
	r = an
	goto e
}
func Fn7273(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, ax, b, ay, z, A, G, B, az, aA, i, q, aB, aC, aD, r int32
	var H, c, I, J, aE, aF, d, K, L, s, aG, aH, aI, N, O, aJ int32
	var aK, aL, aM, P, Q, R, j, S, T, U, aN, aO, e, V, W, aP int32
	var aQ, aR, aS, X, Y, Z, k, aa, ab, ac, aT, aU, g, ad, ae, l int32
	var t, f, u, aV, aW, n, af, ag, aX, aY, ah, ai, aj, ak, al, am int32
	var an, C, o, v, ao, ap, aq, D, w, x, ar, as, at, E, au, h int32
	var y, av, aw, p int32
	var aZ int64
	_, _ = aD, aI
	F = 0
	ax = m.G0
	b = ax - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	ay = m.G1
	aZ = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aZ
	if l3 == F {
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
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 67226
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 95378
	aG = m.G10
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, s+94797, b)
	a = m.M
b:
	at = m.G1
	Fn7008(m, at+67142, 521, at+4278)
	a = m.M
	p = 0
d:
	m.G0 = b + 64
	return p
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if y == 0 {
		p = h
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < av {
		p = h
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aw
	if aw != 0 {
		p = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	p = h
	goto d
e:
	au = m.G1
	Fn7008(m, au+67142, E, au+4278)
	a = m.M
	h = 0
	goto c
z:
	aJ = m.G12
	if d == aJ {
		goto k
	}
	aK = m.G11
	if d == aK {
		goto k
	}
	aL = m.G5
	if d != aL {
		goto A
	}
k:
	aM = m.G12
	R = base.B2i32(d == aM)
B:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if R != 0 {
		goto C
	}
	if 1073741823 < j {
		goto l
	}
	S = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = T + 1
D:
	U = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	e = m.Env.PyObject_VectorcallMethod(m, aO, b+56, int32(-2147483646), int32(0))
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto m
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if e != 0 {
		goto E
	}
	E = 537
	goto e
F:
	if i == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	if O != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
f:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 1
G:
	J = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	d = m.Env.PyObject_VectorcallMethod(m, aF, b+56, int32(-2147483646), int32(0))
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto n
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if d != 0 {
		goto z
	}
	E = 536
	goto e
i:
	if l2 != 1 {
		goto y
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < H {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = H + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	c = r
	goto f
j:
	B = 0
	az = m.G1
	aA = Fn7196(m, l3, l1+l2<<2, b+56, B, b+52, l2, z, az+67226, B)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aA < B {
		goto F
	}
	if l2 != 0 {
		c = i
		goto f
	}
	if i != 0 {
		c = i
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 67226
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 95378
	aB = m.G10
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, q+94797, b+32)
	a = m.M
	goto b
x:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < G {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = G + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	goto j
o:
	ar = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ar {
		h = w
		goto c
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = as
	if as != 0 {
		h = w
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	h = w
	goto c
g:
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ao {
		goto p
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	aq = m.G1
	Fn7008(m, aq+67142, C, aq+4278)
	a = m.M
	D = 0
	if v == D {
		h = D
		goto c
	}
	w = D
	x = v
	goto o
A:
	P = 0
	Q = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if P <= Q {
		R = Q
		goto B
	}
	C = 536
	o = d
	v = P
	goto g
a:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = u + 1
	if u == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = u + 2
q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	n = m.Env.PyObject_VectorcallMethod(m, aW, b+56, int32(-2147483646), int32(0))
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto r
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if n != 0 {
		goto J
	}
	C = 543
	o = c
	v = f
	goto g
h:
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	f = t
	goto a
E:
	aP = m.G12
	if e == aP {
		goto s
	}
	aQ = m.G11
	if e == aQ {
		goto s
	}
	aR = m.G5
	if e != aR {
		goto K
	}
s:
	aS = m.G12
	Z = base.B2i32(e == aS)
L:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if Z != 0 {
		goto M
	}
	if 1073741823 < k {
		goto t
	}
	aa = k + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ab + 1
N:
	ac = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	g = m.Env.PyObject_VectorcallMethod(m, aU, b+56, int32(-2147483646), int32(0))
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto u
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if g != 0 {
		goto O
	}
	E = 541
	goto e
C:
	if 1073741823 < j {
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
	if j == 1073741823 {
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j == 0 {
		t = d
		goto h
	}
	f = d
	goto a
K:
	X = 0
	Y = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if X <= Y {
		Z = Y
		goto L
	}
	C = 537
	o = e
	v = X
	goto g
O:
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < l {
		f = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = l + 1
	if l == 1073741823 {
		f = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	if l != 0 {
		f = g
		goto a
	}
	t = g
	goto h
M:
	if 1073741823 < k {
		f = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = k + 1
	if k == 1073741823 {
		f = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	if k == 0 {
		t = e
		goto h
	}
	f = e
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	ah = m.Env.PyObject_VectorcallMethod(m, aY, b+56, int32(-2147483646), int32(0))
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto v
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ak {
		goto w
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = al
	if al != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	if ah != 0 {
		an = ah
		goto P
	}
	am = m.G1
	Fn7008(m, am+67142, 543, am+4278)
	a = m.M
	an = 0
P:
	w = an
	x = f
	goto o
}
func Fn7293(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aI, b, J, aJ, q, K, x, L, y, N, z, aK, aL, A, O, B int32
	var P, r, aM, aN, aO, C, aP, aQ, Q, D, E, R, aR, S, T, F int32
	var f, g, aS, aT, aU, aV, U, c, V, aW, W, aX, G, aY, i, X int32
	var Y, aZ, a0, a1, Z, d, a2, aa, a3, ab, a4, a5, e, ac, ad, a6 int32
	var a7, H, I, ae, af, ag, ah, j, h, ai, aj, ak, k, al, am, an int32
	var ao, a8, a9, ap, aq, ar, as, at, l, au, av, aw, ax, ay, n, s int32
	var az, aA, t, aB, aC, o, u, ba, bb, bc, v, aD, aE, w, aF, aG int32
	var aH, p int32
	var bd int64
	_, _ = aO, bc
	aI = m.G0
	b = aI - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	J = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aJ
	bd = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bd
	if l3 == 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto b
	}
	if q == 0 {
		goto k
	}
	K = l1 + l2<<2
	switch l2 {
	case 0:
		goto v
	case 1:
		goto l
	case 2:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 6654
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 24961
	aM = m.G10
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, r+94797, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aF {
		goto g
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aG
	if aG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	aH = m.G1
	Fn7008(m, aH+6622, 689, aH+4278)
	a = m.M
	p = 0
d:
	m.G0 = b + 80
	return p
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		goto c
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aE
	if aE != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 6654
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 24961
	ba = m.G10
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, u+94797, b+32)
	a = m.M
	goto b
y:
	o = f + 2
	goto a
z:
	o = f + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = V + 1
A:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+76))
	W = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[180])))
	G = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[197])))
	aY = *(*int32)(unsafe.Add(a, uint32(G)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aX, G, aY)
	a = m.M
	if i == 0 {
		goto B
	}
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < X {
		d = i
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = X + 1
	d = i
m:
	a2 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[198])))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(a3)+72))
	if ab == 0 {
		goto C
	}
	a4 = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, d, aa)
	a = m.M
	e = a4
D:
	if e == 0 {
		l = d
		goto n
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto o
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a7 = m.G21
	if a6 == a7 {
		goto E
	}
	j = e
	h = 0
	ai = b + 60
	aj = -2147483647
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	ak = 0
	k = Fn7000(m, j, ai, aj, ak)
	a = m.M
	if h == ak {
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < al {
		goto h
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = am
	if am != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	if k == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	ap = m.Env.PyObject_VectorcallMethod(m, a9, b+56, int32(-2147483646), int32(0))
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	as = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < as {
		goto r
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = at
	if at != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	if ap != 0 {
		n = ap
		goto G
	}
f:
	ay = m.G1
	Fn7008(m, ay+6622, 691, ay+4278)
	a = m.M
	n = 0
G:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < az {
		goto j
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aA
	if aA != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
j:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		p = n
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aB {
		p = n
		goto d
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aC
	if aC != 0 {
		p = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	p = n
	goto d
s:
	Q = (2 - l2) & 3
	if Q == 0 {
		F = l2
		goto H
	}
	D = l2
	E = b + 72 + l2<<2
	R = Q
I:
	aR = *(*int32)(unsafe.Add(a, uint32(E)))
	if aR == 0 {
		o = D
		goto a
	}
	S = D + 1
	T = R + -1
	if T != 0 {
		D = S
		E = E + 4
		R = T
		goto I
	}
	F = S
H:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = F
	g = b + 72 + F<<2
J:
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	if aS == 0 {
		o = f
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aT != 0 {
		goto K
	}
	o = f + 1
	goto a
v:
	C = 0
	aP = m.G1
	aQ = Fn7196(m, l3, K, b+56, C, b+72, l2, q, aP+6654, C)
	a = m.M
	if aQ < C {
		goto b
	}
	goto s
k:
	if l2 != 2 {
		goto x
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto e
l:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = 0
	aK = m.G1
	aL = Fn7196(m, l3, K, b+56, z, b+72, l2, q, aK+6654, z)
	a = m.M
	if aL < z {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto s
w:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto l
K:
	aU = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aU == 0 {
		goto y
	}
	aV = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aV == 0 {
		goto z
	}
	U = f + 4
	if U != 2 {
		f = U
		g = g + 16
		goto J
	}
	goto e
n:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto t
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if l == 0 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aw {
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ax
	if ax != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto f
i:
	l = 0
	goto n
B:
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		goto P
	}
	aZ = m.G15
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_GivenExceptionMatches(m, Y, a0)
	a = m.M
	if a1 == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	Z = Fn7015(m, G)
	a = m.M
	if Z == 0 {
		goto i
	}
	d = Z
	goto m
C:
	a5 = m.Env.PyObject_GetAttr(m, d, aa)
	a = m.M
	e = a5
	goto D
E:
	H = *(*int32)(unsafe.Add(a, uint32(e)+8))
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ae {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ae + 1
Q:
	af = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < af {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = af + 1
R:
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		goto u
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	if ah != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	j = H
	h = I
	ai = b + 56
	aj = 2
	goto F
}
func Fn7330(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aH, b, H, aI, I, x, y, J, z, K, A, aJ, aK, L, n, N int32
	var B, aL, o, aM, aN, aO, p, O, P, q, Q, C, D, R, r, S int32
	var d, e, T, aP, U, aQ, V, aR, g, aS, W, X, Y, aT, aU, aV int32
	var s, Z, aa, ab, aW, c, aX, ac, aY, ad, aZ, a0, h, a1, a2, j int32
	var ae, af, ag, ah, ai, aj, ak, a3, E, a4, k, al, am, a5, a6, a7 int32
	var an, i, ao, ap, t, F, a8, a9, ba, aq, ar, bb, bc, G, as, at int32
	var au, u, av, aw, ax, ay, az, aA, aB, aC, f, v, aD, aE, w, aF int32
	var aG, l int32
	var bd int64
	_, _, _ = aO, aS, aV
	aH = m.G0
	b = aH - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	H = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aI
	bd = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[201])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bd
	I = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 17811
	aS = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto z
	}
	W = g + 7248
A:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W
	if l2 < 1 {
		goto B
	}
	X = 2
C:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = X
	if l2 < 1 {
		goto D
	}
	Y = g + 24961
E:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y
	aT = m.G10
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, g+94797, b)
	a = m.M
a:
	s = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if s == 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < Z {
		goto e
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aa
	if aa != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	ab = m.G1
	Fn7008(m, ab+17773, 984, ab+4278)
	a = m.M
	l = 0
b:
	m.G0 = b + 80
	return l
l:
	if c == 0 {
		goto m
	}
	aX = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[203])))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(aY)+72))
	if ad == 0 {
		goto F
	}
	aZ = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, d, ac)
	a = m.M
	h = aZ
G:
	if h == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	j = m.Env.PyObject_VectorcallMethod(m, a2, b+64, int32(-2147483645), int32(0))
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		goto n
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	if af != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto o
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ai {
		goto p
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aj
	if aj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	if j == 0 {
		goto H
	}
	ak = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[180])))
	E = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[205])))
	a4 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, a3, E, a4)
	a = m.M
	if k == 0 {
		goto I
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		i = k
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = al + 1
	i = k
q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ao = b + 68
	ap = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[206])))
	F = *(*int32)(unsafe.Add(a, uint32(t)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[207])))
	if F != a8 {
		goto J
	}
	aq = 24
K:
	ar = *(*int32)(unsafe.Add(a, uint32(t+aq)))
	if ar == 0 {
		goto r
	}
	bb = m.T0[ar].(func(*base.Module, int32, int32, int32, int32) int32)(m, t, ao, -2147483646, 0)
	a = m.M
	G = bb
L:
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < as {
		goto s
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = at
	if at != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	if G != 0 {
		u = G
		goto M
	}
t:
	au = m.G1
	Fn7008(m, au+17773, 997, au+4278)
	a = m.M
	u = 0
M:
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < av {
		f = u
		goto f
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aw
	if aw != 0 {
		f = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = u
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+56))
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
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		l = f
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aF {
		l = f
		goto b
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aG
	if aG != 0 {
		l = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	l = f
	goto b
N:
	aW = m.Env.PyObject_GetAttr(m, d, U)
	a = m.M
	c = aW
	goto l
c:
	e = *(*int32)(unsafe.Add(a, uint32(b)+56))
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = T + 1
O:
	aP = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[202])))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aQ)+72))
	if V == 0 {
		goto N
	}
	aR = m.T0[V].(func(*base.Module, int32, int32) int32)(m, d, U)
	a = m.M
	c = aR
	goto l
i:
	switch l2 + -1 {
	case 0:
		C = 0
		goto u
	case 1:
		goto P
	default:
		goto y
	}
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if p == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < O {
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = P
	if P != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
j:
	A = 0
	aJ = m.G1
	aK = Fn7196(m, l3, l1+l2<<2, b+64, A, b+56, l2, x, aJ+17811, A)
	a = m.M
	if aK < A {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if L != 0 {
		B = L
		goto Q
	}
	n = *(*int32)(unsafe.Add(a, uint32(I)+8))
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < N {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = N + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	B = n
Q:
	if l2 != 0 {
		d = B
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aL != 0 {
		d = B
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 17811
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 95378
	aM = m.G10
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, o+94797, b+32)
	a = m.M
	goto d
k:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	goto j
x:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto k
u:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	if C != 0 {
		d = C
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(I)+8))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < S {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = S + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	d = r
	goto c
P:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Q {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = Q + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	C = q
	goto u
z:
	W = g + 7675
	goto A
B:
	X = 1
	goto C
D:
	Y = g + 95378
	goto E
v:
	f = 0
	goto f
H:
	aC = m.G1
	Fn7008(m, aC+17773, 996, aC+4278)
	a = m.M
	goto v
m:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto w
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	if c == 0 {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto h
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	aB = m.G1
	Fn7008(m, aB+17773, 996, aB+4278)
	a = m.M
	goto v
F:
	a0 = m.Env.PyObject_GetAttr(m, d, ac)
	a = m.M
	h = a0
	goto G
I:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto X
	}
	a5 = m.G15
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_GivenExceptionMatches(m, am, a6)
	a = m.M
	if a7 == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
X:
	an = Fn7015(m, E)
	a = m.M
	if an == 0 {
		goto t
	}
	i = an
	goto q
r:
	bc = m.Env.PyObject_VectorcallDict(m, t, ao, int32(-2147483646), int32(0))
	a = m.M
	G = bc
	goto L
J:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+85)))
	if a9&8 == 0 {
		goto r
	}
	ba = *(*int32)(unsafe.Add(a, uint32(F)+28))
	aq = ba
	goto K
}
func Fn7513(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aI, b, K, aJ, o, L, x, N, y, O, aK, aL, z, P, A, Q int32
	var p, aM, aN, aO, aP, aQ, R, B, C, S, aR, T, U, D, g, h int32
	var aS, aT, aU, aV, V, f, aW, aX, aY, W, X, aZ, Y, Z, q, E int32
	var a0, a1, a2, aa, ab, a3, a4, c, ac, ad, a5, ae, a6, af, a7, a8 int32
	var d, r, ag, a9, ba, bb, F, ah, ai, G, aj, e, H, ak, bc, bd int32
	var I, J, al, am, an, ao, j, ap, aq, i, ar, as, at, au, av, aw int32
	var ax, ay, k, s, az, aA, t, aB, aC, l, u, be, bf, bg, v, aD int32
	var aE, w, aF, aG, aH, n int32
	var bh int64
	_, _ = aO, bg
	aI = m.G0
	b = aI - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	K = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aJ
	bh = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bh
	if l3 == 0 {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto c
	}
	if o == 0 {
		goto j
	}
	L = l1 + l2<<2
	switch l2 {
	case 0:
		goto s
	case 1:
		goto k
	case 2:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 82882
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 24961
	aM = m.G10
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, p+94797, b)
	a = m.M
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aF {
		goto g
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aG
	if aG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	aH = m.G1
	Fn7467(m, aH+82829, 21, aH+1836)
	a = m.M
	n = 0
e:
	m.G0 = b + 80
	return n
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if v == 0 {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		goto d
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aE
	if aE != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 82882
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 24961
	be = m.G10
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, u+94797, b+32)
	a = m.M
	goto c
v:
	l = g + 2
	goto b
w:
	l = g + 3
	goto b
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto x
	}
	aW = m.G1
	aX = m.G6
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	m.Env.PyErr_SetString(m, aY, aW+45664)
	a = m.M
a:
	ay = m.G1
	Fn7467(m, ay+82829, 22, ay+1836)
	a = m.M
	k = 0
y:
	s = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if s == 0 {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < az {
		goto h
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aA
	if aA != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if t == 0 {
		n = k
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aB {
		n = k
		goto e
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aC
	if aC != 0 {
		n = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	n = k
	goto e
l:
	R = (2 - l2) & 3
	if R == 0 {
		D = l2
		goto z
	}
	B = l2
	C = b + 56 + l2<<2
	S = R
A:
	aR = *(*int32)(unsafe.Add(a, uint32(C)))
	if aR == 0 {
		l = B
		goto b
	}
	T = B + 1
	U = S + -1
	if U != 0 {
		B = T
		C = C + 4
		S = U
		goto A
	}
	D = T
z:
	if uint32(l2+1) < 3 {
		goto f
	}
	g = D
	h = b + 56 + D<<2
B:
	aS = *(*int32)(unsafe.Add(a, uint32(h)))
	if aS == 0 {
		l = g
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aT != 0 {
		goto C
	}
	l = g + 1
	goto b
s:
	aP = m.G1
	aQ = Fn7514(m, l3, L, b+64, b+56, l2, o, aP+82882)
	a = m.M
	if aQ < 0 {
		goto c
	}
	goto l
j:
	if l2 != 2 {
		goto u
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < P {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = P + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Q {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Q + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	goto f
k:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < O {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = O + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	aK = m.G1
	aL = Fn7514(m, l3, L, b+64, b+56, l2, o, aK+82882)
	a = m.M
	if aL < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto l
t:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < N {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = N + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	goto k
C:
	aU = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aU == 0 {
		goto v
	}
	aV = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aV == 0 {
		goto w
	}
	V = g + 4
	if V != 2 {
		g = V
		h = h + 16
		goto B
	}
	goto f
x:
	W = *(*int32)(unsafe.Add(a, uint32(b)+56))
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = X + 1
H:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	Y = b + 68
	Z = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[210])))
	E = *(*int32)(unsafe.Add(a, uint32(q)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[211])))
	if E != a0 {
		goto I
	}
	aa = 24
J:
	ab = *(*int32)(unsafe.Add(a, uint32(q+aa)))
	if ab == 0 {
		goto m
	}
	a3 = m.T0[ab].(func(*base.Module, int32, int32, int32, int32) int32)(m, q, Y, -2147483646, 0)
	a = m.M
	c = a3
K:
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ac {
		goto n
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	if ad != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	if c == 0 {
		goto a
	}
	a5 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[212])))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if af == 0 {
		goto L
	}
	a7 = m.T0[af].(func(*base.Module, int32, int32) int32)(m, c, ae)
	a = m.M
	d = a7
M:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto N
	}
	if 1073741823 < r {
		goto o
	}
	ag = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[213])))
	bb = m.Env.PyObject_GetOptionalAttr(m, W, ba, b+64)
	a = m.M
	if bb != 0 {
		goto O
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < F {
		ai = F
		goto P
	}
	ah = F + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	ai = ah
P:
	e = d
	H = ai
Q:
	if 1073741823 < H {
		goto p
	}
	ak = H + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	bc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bd = m.G21
	if bc == bd {
		goto R
	}
	j = e
	ap = -2147483647
	aq = b + 68
	i = 0
S:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	ar = Fn7470(m, j, aq, ap)
	a = m.M
	if i == 0 {
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < as {
		goto i
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = at
	if at != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < au {
		goto q
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = av
	if av != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	if ar == 0 {
		goto a
	}
	k = ar
	goto y
m:
	a4 = m.Env.PyObject_VectorcallDict(m, q, Y, int32(-2147483646), int32(0))
	a = m.M
	c = a4
	goto K
I:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+85)))
	if a1&8 == 0 {
		goto m
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(E)+28))
	aa = a2
	goto J
L:
	a8 = m.Env.PyObject_GetAttr(m, c, ae)
	a = m.M
	d = a8
	goto M
T:
	if 1073741823 < G {
		goto a
	}
	ax = G + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
N:
	if 1073741823 < r {
		goto a
	}
	aw = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
O:
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aj == 0 {
		goto T
	}
	e = aj
	H = G
	goto Q
R:
	I = *(*int32)(unsafe.Add(a, uint32(e)+8))
	J = *(*int32)(unsafe.Add(a, uint32(e)+12))
	al = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < al {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = al + 1
U:
	am = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < am {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = am + 1
V:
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
	j = I
	ap = 2
	aq = b + 64
	i = J
	goto S
}
func Fn8006(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aD, b, E, aE, o, F, u, G, v, H, aF, aG, w, I, x, J int32
	var p, aH, aI, aJ, aK, aL, K, y, z, L, aM, N, O, A, g, h int32
	var aN, aO, aP, aQ, P, e, i, f, aR, aS, aT, Q, R, S, q, B int32
	var aU, aV, aW, T, U, aX, aY, d, V, W, X, Y, aZ, a0, c, Z int32
	var C, aa, ab, ac, ad, ae, af, a1, a2, j, ag, ah, a3, a4, ai, aj int32
	var ak, al, am, an, ao, ap, D, aq, ar, as, at, k, au, av, aw, ax int32
	var l, r, a5, a6, a7, s, ay, az, t, aA, aB, aC, n int32
	var a8 int64
	_, _ = aJ, a7
	aD = m.G0
	b = aD - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	E = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aE
	a8 = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a8
	if l3 == 0 {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto c
	}
	if o == 0 {
		goto j
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto s
	case 1:
		goto k
	case 2:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 76461
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 24961
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, p+94797, b)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if t == 0 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aA {
		goto g
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aB
	if aB != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	aC = m.G1
	Fn7941(m, aC+76371, 82, aC+1111)
	a = m.M
	n = 0
e:
	m.G0 = b + 80
	return n
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if s == 0 {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ay {
		goto d
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = az
	if az != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 76461
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 24961
	a5 = m.G10
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, r+94797, b+32)
	a = m.M
	goto c
v:
	l = g + 2
	goto b
w:
	l = g + 3
	goto b
f:
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	i = *(*int32)(unsafe.Add(a, uint32(b)+56))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto x
	}
	aR = m.G1
	aS = m.G6
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	m.Env.PyErr_SetString(m, aT, aR+45664)
	a = m.M
a:
	at = m.G1
	Fn7941(m, at+76371, 83, at+1111)
	a = m.M
	k = 0
y:
	if i == 0 {
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < au {
		goto h
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = av
	if av != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	if e == 0 {
		n = k
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		n = k
		goto e
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		n = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	n = k
	goto e
l:
	K = (2 - l2) & 3
	if K == 0 {
		A = l2
		goto z
	}
	y = l2
	z = b + 56 + l2<<2
	L = K
A:
	aM = *(*int32)(unsafe.Add(a, uint32(z)))
	if aM == 0 {
		l = y
		goto b
	}
	N = y + 1
	O = L + -1
	if O != 0 {
		y = N
		z = z + 4
		L = O
		goto A
	}
	A = N
z:
	if uint32(l2+1) < 3 {
		goto f
	}
	g = A
	h = b + 56 + A<<2
B:
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	if aN == 0 {
		l = g
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aO != 0 {
		goto C
	}
	l = g + 1
	goto b
s:
	aK = m.G1
	aL = Fn7981(m, l3, F, b+64, b+56, l2, o, aK+76461)
	a = m.M
	if aL < 0 {
		goto c
	}
	goto l
j:
	if l2 != 2 {
		goto u
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	goto f
k:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	aF = m.G1
	aG = Fn7981(m, l3, F, b+64, b+56, l2, o, aF+76461)
	a = m.M
	if aG < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto l
t:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < G {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = G + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	goto k
C:
	aP = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aP == 0 {
		goto v
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aQ == 0 {
		goto w
	}
	P = g + 4
	if P != 2 {
		g = P
		h = h + 16
		goto B
	}
	goto f
x:
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Q {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = Q + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	R = b + 68
	S = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[216])))
	B = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[217])))
	if B != aU {
		goto I
	}
	T = 24
J:
	U = *(*int32)(unsafe.Add(a, uint32(q+T)))
	if U == 0 {
		goto m
	}
	aX = m.T0[U].(func(*base.Module, int32, int32, int32, int32) int32)(m, q, R, -2147483646, 0)
	a = m.M
	d = aX
K:
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		goto n
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	if W != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	if d == 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = X + 1
L:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	c = m.Env.PyObject_VectorcallMethod(m, a0, b+64, int32(-2147483647), Y)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto i
	}
	C = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		ab = C
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto i
	}
	ab = aa
M:
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if c == 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
N:
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ae + 1
O:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	j = m.Env.PyObject_VectorcallMethod(m, a2, b+64, int32(-2147483647), af)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		goto o
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	if ah != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	if j == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ai = m.Env.PyObject_VectorcallMethod(m, a4, b+64, int32(-2147483646), int32(0))
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto p
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < al {
		goto q
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = am
	if am != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto r
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if ai == 0 {
		goto a
	}
	k = ai
	goto y
m:
	aY = m.Env.PyObject_VectorcallDict(m, q, R, int32(-2147483646), int32(0))
	a = m.M
	d = aY
	goto K
I:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(B)+85)))
	if aV&8 == 0 {
		goto m
	}
	aW = *(*int32)(unsafe.Add(a, uint32(B)+28))
	T = aW
	goto J
P:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto a
	}
	D = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		ar = D
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto a
	}
	ar = aq
Q:
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn8259(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, aJ, b, aK, C, D, Q, aL, aM, i, q, aN, aO, aP, r, R int32
	var c, S, o, aQ, E, j, aR, T, F, s, aS, aT, aU, U, V, W int32
	var G, X, aV, H, d, e, Y, Z, aW, aX, k, aa, ab, aY, ac, t int32
	var ad, ae, af, ag, ah, ai, aj, ak, aZ, al, a0, u, v, l, f, a1 int32
	var am, a2, a3, a4, a5, a6, I, a7, an, J, ao, a8, ap, K, aq, a9 int32
	var ba, L, N, bb, w, bc, bd, p, O, be, ar, as, bf, bg, g, h int32
	var at, x, au, av, aw, ax, ay, az, y, aA, aB, z, aC, aD, A, aE int32
	var aF, bh, n, aG, aH, aI, B int32
	var bi int64
	_, _ = aP, aU
	P = 0
	aJ = m.G0
	b = aJ - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P
	aK = m.G1
	bi = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bi
	if l3 == P {
		goto p
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto b
	}
	if C == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 64993
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 95378
	aS = m.G10
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, s+94797, b)
	a = m.M
b:
	aI = m.G1
	Fn8063(m, aI+64983, 117, aI+1558)
	a = m.M
	B = 0
g:
	m.G0 = b + 80
	return B
r:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Y + 1
w:
	Z = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	k = m.Env.PyObject_VectorcallMethod(m, aX, b+56, int32(-2147483646), int32(0))
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto s
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	aY = m.G1
	if k == 0 {
		goto x
	}
	ac = *(*int32)(unsafe.Add(a, uint32(o)+92))
	t = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = H
	if t == 0 {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ad {
		goto h
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ae
	if ae != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	if d == 0 {
		goto i
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto i
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if e == 0 {
		n = k
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		n = k
		goto c
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		n = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	n = k
c:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		B = n
		goto g
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		B = n
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	B = n
	goto g
y:
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = W + 1
z:
	G = *(*int32)(unsafe.Add(a, uint32(j)+4))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
A:
	aV = m.Env.PyException_GetTraceback(m, j)
	a = m.M
	H = j
	d = G
	e = aV
	goto r
B:
	if i == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < U {
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = V
	if V != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
d:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(o)+92))
	E = aQ
C:
	j = *(*int32)(unsafe.Add(a, uint32(E)))
	if j == 0 {
		goto D
	}
	aR = m.G5
	if j != aR {
		goto y
	}
D:
	T = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if T != 0 {
		E = T
		goto C
	}
	F = 0
	H = F
	d = F
	e = F
	goto r
p:
	if l2 != 1 {
		goto v
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < R {
		c = r
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = R + 1
	c = r
	goto d
q:
	aL = m.G1
	aM = Fn8248(m, l3, l1+l2<<2, b+56, b+52, l2, C, aL+64993)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aM < 0 {
		goto B
	}
	if l2 != 0 {
		c = i
		goto d
	}
	if i != 0 {
		c = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 64993
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 95378
	aN = m.G10
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, q+94797, b+32)
	a = m.M
	goto b
u:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	goto q
x:
	aj = 132
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ak
	aZ = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(o)+88))
	a0 = m.G28
	if al != 0 {
		goto F
	}
	g = aj
	h = aZ + 1558
a:
	at = *(*int32)(unsafe.Add(a, uint32(o)+92))
	x = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = H
	if x == 0 {
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < au {
		goto j
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = av
	if av != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
j:
	if d == 0 {
		goto k
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto k
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if e == 0 {
		goto l
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		goto l
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		goto m
	}
	aA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aA {
		goto m
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aB
	if aB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto n
	}
	aC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aC {
		goto n
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aD
	if aD != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
n:
	A = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if A == 0 {
		goto o
	}
	aE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aE {
		goto o
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aF
	if aF != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
o:
	bh = m.G1
	Fn8063(m, bh+64983, g, h)
	a = m.M
	n = 0
	goto c
F:
	if k != 0 {
		goto G
	}
	u = 132
H:
	if k != 0 {
		goto I
	}
	v = aY + 1558
J:
	l = *(*int32)(unsafe.Add(a, uint32(al)+4))
	f = *(*int32)(unsafe.Add(a, uint32(a0)))
	if l == f {
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	am = *(*int32)(unsafe.Add(a, uint32(a1)+84))
	if am&67108864 == 0 {
		goto K
	}
	a2 = Fn8260(m, l, f)
	a = m.M
	L = a2
t:
	if L != 0 {
		goto e
	}
	g = u
	h = v
	goto a
G:
	u = 0
	goto H
I:
	v = 0
	goto J
e:
	N = m.G1
	Fn8063(m, N+64983, u, v)
	a = m.M
	Fn8261(m, o, b+76, b+72, b+68)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	bb = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bb
	w = 134
	bc = m.G24
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	p = Fn8056(m, bd, b+60, -2147483647)
	a = m.M
	if p != 0 {
		goto L
	}
	g = w
	h = N + 1558
	goto a
K:
	a3 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+84))
	if -1 < a4 {
		goto f
	}
	if -1 < am {
		goto f
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l)+84))
	if a5&1073741824 == 0 {
		goto f
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if a6&64 == 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(l)+172))
	if I == 0 {
		goto M
	}
	a7 = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if 1 <= an {
		goto N
	}
	g = aj
	h = a7 + 1558
	goto a
f:
	ba = m.Env.PyErr_GivenExceptionMatches(m, l, f)
	a = m.M
	L = ba
	goto t
M:
	K = l
O:
	if K == 0 {
		goto P
	}
	aq = *(*int32)(unsafe.Add(a, uint32(K)+128))
	if aq == f {
		goto e
	}
	K = aq
	goto O
N:
	J = I + 16
	ao = an
Q:
	a8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if a8 == f {
		goto e
	}
	ap = ao + -1
	if ap != 0 {
		J = J + 4
		ao = ap
		goto Q
	}
	g = u
	h = v
	goto a
P:
	a9 = m.G18
	L = base.B2i32(f == a9)
	goto t
L:
	O = 0
	Fn8097(m, p, O, O, O)
	a = m.M
	be = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(p)))
	if !(ar <= 1073741823) {
		g = w
		h = be + 1558
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = as
	bf = m.G1
	if as != 0 {
		g = w
		h = bf + 1558
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	bg = m.G1
	g = w
	h = bg + 1558
	goto a
}
func Fn8263(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, aJ, b, aK, C, D, Q, aL, aM, i, q, aN, aO, aP, r, R int32
	var c, S, o, aQ, E, j, aR, T, F, s, aS, aT, aU, U, V, W int32
	var G, X, aV, H, d, e, Y, Z, aW, aX, k, aa, ab, aY, ac, t int32
	var ad, ae, af, ag, ah, ai, aj, ak, aZ, al, a0, u, v, l, f, a1 int32
	var am, a2, a3, a4, a5, a6, I, a7, an, J, ao, a8, ap, K, aq, a9 int32
	var ba, L, N, bb, w, bc, bd, p, O, be, ar, as, bf, bg, g, h int32
	var at, x, au, av, aw, ax, ay, az, y, aA, aB, z, aC, aD, A, aE int32
	var aF, bh, n, aG, aH, aI, B int32
	var bi int64
	_, _ = aP, aU
	P = 0
	aJ = m.G0
	b = aJ - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P
	aK = m.G1
	bi = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bi
	if l3 == P {
		goto p
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto b
	}
	if C == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 64966
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 95378
	aS = m.G10
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, s+94797, b)
	a = m.M
b:
	aI = m.G1
	Fn8063(m, aI+64956, 137, aI+1558)
	a = m.M
	B = 0
g:
	m.G0 = b + 80
	return B
r:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Y + 1
w:
	Z = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	k = m.Env.PyObject_VectorcallMethod(m, aX, b+56, int32(-2147483646), int32(0))
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto s
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	aY = m.G1
	if k == 0 {
		goto x
	}
	ac = *(*int32)(unsafe.Add(a, uint32(o)+92))
	t = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = H
	if t == 0 {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ad {
		goto h
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ae
	if ae != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	if d == 0 {
		goto i
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto i
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if e == 0 {
		n = k
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		n = k
		goto c
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		n = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	n = k
c:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		B = n
		goto g
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		B = n
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	B = n
	goto g
y:
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = W + 1
z:
	G = *(*int32)(unsafe.Add(a, uint32(j)+4))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
A:
	aV = m.Env.PyException_GetTraceback(m, j)
	a = m.M
	H = j
	d = G
	e = aV
	goto r
B:
	if i == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < U {
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = V
	if V != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
d:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(o)+92))
	E = aQ
C:
	j = *(*int32)(unsafe.Add(a, uint32(E)))
	if j == 0 {
		goto D
	}
	aR = m.G5
	if j != aR {
		goto y
	}
D:
	T = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if T != 0 {
		E = T
		goto C
	}
	F = 0
	H = F
	d = F
	e = F
	goto r
p:
	if l2 != 1 {
		goto v
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < R {
		c = r
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = R + 1
	c = r
	goto d
q:
	aL = m.G1
	aM = Fn8248(m, l3, l1+l2<<2, b+56, b+52, l2, C, aL+64966)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aM < 0 {
		goto B
	}
	if l2 != 0 {
		c = i
		goto d
	}
	if i != 0 {
		c = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 64966
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 95378
	aN = m.G10
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, q+94797, b+32)
	a = m.M
	goto b
u:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	goto q
x:
	aj = 148
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ak
	aZ = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(o)+88))
	a0 = m.G28
	if al != 0 {
		goto F
	}
	g = aj
	h = aZ + 1558
a:
	at = *(*int32)(unsafe.Add(a, uint32(o)+92))
	x = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = H
	if x == 0 {
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < au {
		goto j
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = av
	if av != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
j:
	if d == 0 {
		goto k
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto k
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if e == 0 {
		goto l
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		goto l
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		goto m
	}
	aA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aA {
		goto m
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aB
	if aB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto n
	}
	aC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aC {
		goto n
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aD
	if aD != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
n:
	A = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if A == 0 {
		goto o
	}
	aE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aE {
		goto o
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aF
	if aF != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
o:
	bh = m.G1
	Fn8063(m, bh+64956, g, h)
	a = m.M
	n = 0
	goto c
F:
	if k != 0 {
		goto G
	}
	u = 148
H:
	if k != 0 {
		goto I
	}
	v = aY + 1558
J:
	l = *(*int32)(unsafe.Add(a, uint32(al)+4))
	f = *(*int32)(unsafe.Add(a, uint32(a0)))
	if l == f {
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	am = *(*int32)(unsafe.Add(a, uint32(a1)+84))
	if am&67108864 == 0 {
		goto K
	}
	a2 = Fn8260(m, l, f)
	a = m.M
	L = a2
t:
	if L != 0 {
		goto e
	}
	g = u
	h = v
	goto a
G:
	u = 0
	goto H
I:
	v = 0
	goto J
e:
	N = m.G1
	Fn8063(m, N+64956, u, v)
	a = m.M
	Fn8261(m, o, b+76, b+72, b+68)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	bb = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bb
	w = 150
	bc = m.G24
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	p = Fn8056(m, bd, b+60, -2147483647)
	a = m.M
	if p != 0 {
		goto L
	}
	g = w
	h = N + 1558
	goto a
K:
	a3 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+84))
	if -1 < a4 {
		goto f
	}
	if -1 < am {
		goto f
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l)+84))
	if a5&1073741824 == 0 {
		goto f
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if a6&64 == 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(l)+172))
	if I == 0 {
		goto M
	}
	a7 = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if 1 <= an {
		goto N
	}
	g = aj
	h = a7 + 1558
	goto a
f:
	ba = m.Env.PyErr_GivenExceptionMatches(m, l, f)
	a = m.M
	L = ba
	goto t
M:
	K = l
O:
	if K == 0 {
		goto P
	}
	aq = *(*int32)(unsafe.Add(a, uint32(K)+128))
	if aq == f {
		goto e
	}
	K = aq
	goto O
N:
	J = I + 16
	ao = an
Q:
	a8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if a8 == f {
		goto e
	}
	ap = ao + -1
	if ap != 0 {
		J = J + 4
		ao = ap
		goto Q
	}
	g = u
	h = v
	goto a
P:
	a9 = m.G18
	L = base.B2i32(f == a9)
	goto t
L:
	O = 0
	Fn8097(m, p, O, O, O)
	a = m.M
	be = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(p)))
	if !(ar <= 1073741823) {
		g = w
		h = be + 1558
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = as
	bf = m.G1
	if as != 0 {
		g = w
		h = bf + 1558
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	bg = m.G1
	g = w
	h = bg + 1558
	goto a
}
func Fn8377(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var R, aR, b, c, aS, aT, S, B, aU, aV, aW, aX, T, C, aY, U int32
	var aZ, a0, g, a1, a2, V, W, X, a3, t, D, Y, u, Z, a4, aa int32
	var E, a5, ab, a6, a7, f, a8, a9, F, ac, ad, G, H, v, ae, i int32
	var af, ba, bb, l, I, ag, ah, ai, bc, bd, be, bf, bg, bh, bi, bj int32
	var aj, ak, bk, J, al, am, an, bl, n, o, bm, ao, bn, bo, bp, K int32
	var bq, br, ap, bs, aq, bt, bu, bv, bw, k, ar, as, L, p, bx, w int32
	var at, au, h, r, s, av, by, bz, bA, aw, bB, bC, bD, bE, N, x int32
	var ax, ay, q, az, bF, bG, bH, O, aA, aB, y, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, d, e, z, aK, aL, aM, aN, j, P, bI, aO, A, Q int32
	var bJ, bK, aP, aQ int64
	var bL float64
	R = 0
	aR = m.G0
	b = aR - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aS {
	case 0:
		goto v
	case 1:
		goto w
	default:
		Q = R
	}
l:
	m.G0 = b + 16
	return Q
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8074(m, l0)
	a = m.M
	Q = A
	goto l
b:
	P = 0
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bI == P {
		A = P
		goto d
	}
	aO = m.G1
	Fn8270(m)
	a = m.M
	Fn8063(m, aO+13965, j, aO+1558)
	a = m.M
	A = P
	goto d
a:
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if z == 0 {
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aK {
		goto f
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aL
	if aL != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
f:
	if e == 0 {
		j = d
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		j = d
		goto b
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aN != 0 {
		j = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = d
	goto b
m:
	d = 687
	e = aJ
	goto a
e:
	s = m.T0[r].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	if s != 0 {
		goto x
	}
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		goto n
	}
	by = m.G25
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = Fn8086(m, av, bz)
	a = m.M
	if bA != 0 {
		goto y
	}
	d = 686
	e = h
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	bm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bm
	ao = b + 4
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[229])))
	bp = m.G62
	K = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	if bo != K {
		goto z
	}
	ap = 24
A:
	bs = m.G62
	aq = *(*int32)(unsafe.Add(a, uint32(bs+ap)))
	if aq == 0 {
		goto o
	}
	bt = m.G62
	bu = m.T0[aq].(func(*base.Module, int32, int32, int32, int32) int32)(m, bt, ao, -2147483646, 0)
	a = m.M
	k = bu
B:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ar {
		goto p
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = as
	if as != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	L = 686
	if k != 0 {
		goto C
	}
	d = L
	e = 0
	goto a
c:
	if n != 0 {
		o = n
		goto g
	}
	d = 686
	e = 0
	goto a
D:
	am = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if ah != 0 {
		goto E
	}
	an = am
F:
	bl = m.Env.PyLong_FromLong(m, an+1)
	a = m.M
	n = bl
	goto c
G:
	J = 685
	if 1073741823 < G {
		j = J
		goto b
	}
	al = G + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		j = J
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = J
	goto b
w:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ak
	if l2 == ak {
		aJ = aj
		goto m
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)+28))
	h = aj
	r = bk
	goto e
v:
	aT = m.G5
	if l2 == aT {
		goto H
	}
	S = 677
	B = 0
	if l2 == B {
		d = S
		e = B
		goto a
	}
	aU = m.G1
	aV = m.G10
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	m.Env.PyErr_SetString(m, aW, aU+32934)
	a = m.M
	d = S
	e = B
	goto a
H:
	aX = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[226])))
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(C)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aY)+72))
	if U == 0 {
		goto I
	}
	aZ = m.T0[U].(func(*base.Module, int32, int32) int32)(m, C, T)
	a = m.M
	g = aZ
J:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if g != 0 {
		goto K
	}
	j = 684
	goto b
I:
	a0 = m.Env.PyObject_GetAttr(m, C, T)
	a = m.M
	g = a0
	goto J
K:
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a2 = m.G34
	if a1 != a2 {
		goto L
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if V <= 1073741823 {
		goto M
	}
	u = g
h:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z
	a4 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[227])))
	E = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if ab == Z {
		goto N
	}
	a6 = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, E, aa)
	a = m.M
	f = a6
O:
	if f != 0 {
		goto P
	}
	d = 685
	e = 0
	goto a
q:
	if 1073741823 < D {
		u = t
		goto h
	}
	Y = D + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Y
	if Y != 0 {
		u = t
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	u = t
	goto h
L:
	X = m.Env.PyNumber_Long(m, g)
	a = m.M
	if X != 0 {
		goto Q
	}
	d = 684
	e = 0
	goto a
M:
	W = V + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	t = g
	D = W
	goto q
Q:
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	t = X
	D = a3
	goto q
N:
	a7 = m.Env.PyObject_GetAttr(m, E, aa)
	a = m.M
	f = a7
	goto O
P:
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a9 = m.G34
	if a8 != a9 {
		goto R
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if F <= 1073741823 {
		goto S
	}
	H = f
	v = F
r:
	if 1073741823 < v {
		goto s
	}
	ae = v + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	if ae != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ba = m.G34
	bb = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[228])))
	if af != ba {
		goto T
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if I&1 == 0 {
		goto U
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ag {
		o = l
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ag + 1
	o = l
	goto g
R:
	ad = m.Env.PyNumber_Long(m, f)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if ad == 0 {
		goto G
	}
	H = ad
	v = G
	goto r
S:
	ac = F + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	H = f
	v = ac
	goto r
T:
	bh = m.G33
	if af != bh {
		goto V
	}
	bL = *(*float64)(unsafe.Add(a, uint32(i)+8))
	bi = m.Env.PyFloat_FromDouble(m, base.F64_add(bL, float64(1)))
	a = m.M
	n = bi
	goto c
U:
	ah = I & 2
	ai = int32(uint32(I) >> 3)
	if ai == 1 {
		goto D
	}
	if ai != 2 {
		goto W
	}
	bJ = int64(*(*uint32)(unsafe.Add(a, uint32(i)+16)))
	bK = int64(*(*uint32)(unsafe.Add(a, uint32(i)+12)))
	aP = bJ<<30 | bK
	if ah != 0 {
		goto X
	}
	aQ = aP
Y:
	bc = m.Env.PyLong_FromLongLong(m, aQ+1)
	a = m.M
	n = bc
	goto c
W:
	bd = m.G34
	be = *(*int32)(unsafe.Add(a, uint32(bd)+48))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, i, l)
	a = m.M
	n = bg
	goto c
X:
	aQ = 0 - aP
	goto Y
V:
	bj = m.Env.PyNumber_Add(m, i, l)
	a = m.M
	n = bj
	goto c
E:
	an = 0 - am
	goto F
o:
	bv = m.G62
	bw = m.Env.PyObject_VectorcallDict(m, bv, ao, int32(-2147483646), int32(0))
	a = m.M
	k = bw
	goto B
z:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(K)+85)))
	if bq&8 == 0 {
		goto o
	}
	br = *(*int32)(unsafe.Add(a, uint32(K)+28))
	ap = br
	goto A
C:
	p = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if p == 0 {
		d = L
		e = 0
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(p)+4))
	w = *(*int32)(unsafe.Add(a, uint32(bx)+112))
	if w == 0 {
		d = L
		e = p
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < at {
		h = p
		r = w
		goto e
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = au
	if au != 0 {
		h = p
		r = w
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	h = p
	r = w
	goto e
n:
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto t
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	aG = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < aH {
		A = aG
		goto d
	}
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(aI))) = aH + 1
	A = aI
	goto d
y:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
x:
	aw = m.G5
	if s == aw {
		N = aw
		goto i
	}
	bB = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bC = m.G34
	if bB == bC {
		N = s
		goto i
	}
	bD = Fn8378(m, b+12)
	a = m.M
	if 0 <= bD {
		goto Z
	}
	d = 686
	e = h
	goto a
i:
	x = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = N
	if x == 0 {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ax {
		goto j
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ay
	if ay != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
j:
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < az {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = az + 1
aa:
	bF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bF
	bG = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	O = m.Env.PyObject_VectorcallMethod(m, bH, b, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aA {
		goto u
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aB
	if aB != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
u:
	if O == 0 {
		aJ = h
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = r
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if y == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aC {
		goto k
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aD
	if aD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	Q = O
	goto l
Z:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+12))
	N = bE
	goto i
}
func Fn8380(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Q, aQ, b, c, aR, aS, R, B, aT, aU, aV, aW, S, C, aX, T int32
	var aY, aZ, g, a0, a1, U, V, W, a2, t, D, X, u, Y, a3, Z int32
	var E, a4, aa, a5, a6, f, a7, a8, F, ab, ac, G, v, h, ad, ae int32
	var a9, ba, l, H, af, ag, ah, bb, bc, bd, be, bf, bg, bh, bi, ai int32
	var aj, bj, I, ak, al, am, bk, n, o, bl, an, bm, bn, bo, J, bp int32
	var bq, ao, br, ap, bs, bt, bu, bv, k, aq, ar, K, p, bw, w, as int32
	var at, i, r, s, au, bx, by, bz, av, bA, bB, bC, bD, L, x, aw int32
	var ax, q, ay, bE, bF, bG, N, az, aA, y, aB, aC, aD, aE, aF, aG int32
	var aH, aI, d, e, z, aJ, aK, aL, aM, j, O, bH, aN, A, P int32
	var bI, bJ, aO, aP int64
	var bK float64
	Q = 0
	aQ = m.G0
	b = aQ - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aR {
	case 0:
		goto v
	case 1:
		goto w
	default:
		P = Q
	}
l:
	m.G0 = b + 16
	return P
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8074(m, l0)
	a = m.M
	P = A
	goto l
b:
	O = 0
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bH == O {
		A = O
		goto d
	}
	aN = m.G1
	Fn8270(m)
	a = m.M
	Fn8063(m, aN+78756, j, aN+1558)
	a = m.M
	A = O
	goto d
a:
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if z == 0 {
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aJ {
		goto f
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aK
	if aK != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
f:
	if e == 0 {
		j = d
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		j = d
		goto b
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		j = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = d
	goto b
m:
	d = 693
	e = aI
	goto a
e:
	s = m.T0[r].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	if s != 0 {
		goto x
	}
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto n
	}
	bx = m.G25
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = Fn8086(m, au, by)
	a = m.M
	if bz != 0 {
		goto y
	}
	d = 692
	e = i
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	bl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bl
	an = b + 4
	bm = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[229])))
	bo = m.G62
	J = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	if bn != J {
		goto z
	}
	ao = 24
A:
	br = m.G62
	ap = *(*int32)(unsafe.Add(a, uint32(br+ao)))
	if ap == 0 {
		goto o
	}
	bs = m.G62
	bt = m.T0[ap].(func(*base.Module, int32, int32, int32, int32) int32)(m, bs, an, -2147483646, 0)
	a = m.M
	k = bt
B:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	aq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aq {
		goto p
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ar
	if ar != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	K = 692
	if k != 0 {
		goto C
	}
	d = K
	e = 0
	goto a
c:
	if n != 0 {
		o = n
		goto g
	}
	d = 692
	e = 0
	goto a
D:
	al = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if ag != 0 {
		goto E
	}
	am = al
F:
	bk = m.Env.PyLong_FromLong(m, am+1)
	a = m.M
	n = bk
	goto c
G:
	I = 691
	if 1073741823 < G {
		j = I
		goto b
	}
	ak = G + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		j = I
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = I
	goto b
w:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aj
	if l2 == aj {
		aI = ai
		goto m
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)+28))
	i = ai
	r = bj
	goto e
v:
	aS = m.G5
	if l2 == aS {
		goto H
	}
	R = 689
	B = 0
	if l2 == B {
		d = R
		e = B
		goto a
	}
	aT = m.G1
	aU = m.G10
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	m.Env.PyErr_SetString(m, aV, aT+32934)
	a = m.M
	d = R
	e = B
	goto a
H:
	aW = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[226])))
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(C)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if T == 0 {
		goto I
	}
	aY = m.T0[T].(func(*base.Module, int32, int32) int32)(m, C, S)
	a = m.M
	g = aY
J:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if g != 0 {
		goto K
	}
	j = 690
	goto b
I:
	aZ = m.Env.PyObject_GetAttr(m, C, S)
	a = m.M
	g = aZ
	goto J
K:
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a1 = m.G34
	if a0 != a1 {
		goto L
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if U <= 1073741823 {
		goto M
	}
	u = g
h:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y
	a3 = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[227])))
	E = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(a4)+72))
	if aa == Y {
		goto N
	}
	a5 = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, E, Z)
	a = m.M
	f = a5
O:
	if f != 0 {
		goto P
	}
	d = 691
	e = 0
	goto a
q:
	if 1073741823 < D {
		u = t
		goto h
	}
	X = D + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	if X != 0 {
		u = t
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	u = t
	goto h
L:
	W = m.Env.PyNumber_Long(m, g)
	a = m.M
	if W != 0 {
		goto Q
	}
	d = 690
	e = 0
	goto a
M:
	V = U + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	t = g
	D = V
	goto q
Q:
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	t = W
	D = a2
	goto q
N:
	a6 = m.Env.PyObject_GetAttr(m, E, Z)
	a = m.M
	f = a6
	goto O
P:
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a8 = m.G34
	if a7 != a8 {
		goto R
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if F <= 1073741823 {
		goto S
	}
	v = F
	h = f
r:
	if 1073741823 < v {
		goto s
	}
	ad = v + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	if ad != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a9 = m.G34
	ba = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[228])))
	if ae != a9 {
		goto T
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if H&1 == 0 {
		goto U
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		o = l
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = af + 1
	o = l
	goto g
R:
	ac = m.Env.PyNumber_Long(m, f)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if ac == 0 {
		goto G
	}
	v = G
	h = ac
	goto r
S:
	ab = F + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	v = ab
	h = f
	goto r
T:
	bg = m.G33
	if ae != bg {
		goto V
	}
	bK = *(*float64)(unsafe.Add(a, uint32(h)+8))
	bh = m.Env.PyFloat_FromDouble(m, base.F64_add(bK, float64(1)))
	a = m.M
	n = bh
	goto c
U:
	ag = H & 2
	ah = int32(uint32(H) >> 3)
	if ah == 1 {
		goto D
	}
	if ah != 2 {
		goto W
	}
	bI = int64(*(*uint32)(unsafe.Add(a, uint32(h)+16)))
	bJ = int64(*(*uint32)(unsafe.Add(a, uint32(h)+12)))
	aO = bI<<30 | bJ
	if ag != 0 {
		goto X
	}
	aP = aO
Y:
	bb = m.Env.PyLong_FromLongLong(m, aP+1)
	a = m.M
	n = bb
	goto c
W:
	bc = m.G34
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+48))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.T0[be].(func(*base.Module, int32, int32) int32)(m, h, l)
	a = m.M
	n = bf
	goto c
X:
	aP = 0 - aO
	goto Y
V:
	bi = m.Env.PyNumber_Add(m, h, l)
	a = m.M
	n = bi
	goto c
E:
	am = 0 - al
	goto F
o:
	bu = m.G62
	bv = m.Env.PyObject_VectorcallDict(m, bu, an, int32(-2147483646), int32(0))
	a = m.M
	k = bv
	goto B
z:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(J)+85)))
	if bp&8 == 0 {
		goto o
	}
	bq = *(*int32)(unsafe.Add(a, uint32(J)+28))
	ao = bq
	goto A
C:
	p = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if p == 0 {
		d = K
		e = 0
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(p)+4))
	w = *(*int32)(unsafe.Add(a, uint32(bw)+112))
	if w == 0 {
		d = K
		e = p
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < as {
		i = p
		r = w
		goto e
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = at
	if at != 0 {
		i = p
		r = w
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	i = p
	r = w
	goto e
n:
	aD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aD {
		goto t
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aE
	if aE != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	aF = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < aG {
		A = aF
		goto d
	}
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(aH))) = aG + 1
	A = aH
	goto d
y:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
x:
	av = m.G5
	if s == av {
		L = av
		goto i
	}
	bA = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bB = m.G34
	if bA == bB {
		L = s
		goto i
	}
	bC = Fn8378(m, b+12)
	a = m.M
	if 0 <= bC {
		goto Z
	}
	d = 692
	e = i
	goto a
i:
	x = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = L
	if x == 0 {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aw {
		goto j
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ax
	if ax != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
j:
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ay {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ay + 1
aa:
	bE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bE
	bF = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	N = m.Env.PyObject_VectorcallMethod(m, bG, b, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < az {
		goto u
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aA
	if aA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
u:
	if N == 0 {
		aI = i
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = r
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if y == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aB {
		goto k
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aC
	if aC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	P = N
	goto l
Z:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	L = bD
	goto i
}
func Fn8497(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, aN, b, aO, z, A, I, aP, aQ, h, u, aR, aS, aT, v, J int32
	var f, aU, K, aV, L, aW, w, aX, aY, aZ, N, O, a0, g, B, a1 int32
	var a2, c, x, P, a3, Q, R, a4, a5, a6, a7, a8, S, p, T, U int32
	var V, W, X, Y, a9, C, ba, q, Z, aa, bb, bc, bd, ab, ac, ad int32
	var ae, af, ag, d, be, ah, bf, ai, bg, bh, i, aj, bi, bj, k, ak int32
	var al, bk, bl, r, am, an, bm, bn, D, E, ao, ap, aq, ar, l, as int32
	var s, at, au, av, aw, ax, ay, az, aA, n, o, aB, aC, aD, aE, aF int32
	var aG, aH, aI, F, G, e, aJ, j, y, aK, aL, aM, t int32
	var bo int64
	var bp float64
	_, _ = aT, aZ
	H = 0
	aN = m.G0
	b = aN - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	aO = m.G1
	bo = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bo
	if l3 == H {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto b
	}
	if z == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 24985
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 95378
	aX = m.G10
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, w+94797, b)
	a = m.M
b:
	aM = m.G1
	Fn8063(m, aM+24963, 2193, aM+1558)
	a = m.M
	t = 0
c:
	m.G0 = b + 64
	return t
m:
	B = 2202
	if g == 0 {
		e = B
		goto a
	}
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[233])))
	c = m.Env.PyNumber_Rshift(m, g, a2)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if c == 0 {
		goto z
	}
	if 1073741823 < x {
		goto n
	}
	P = x + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	a3 = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[234])))
	if c != Q {
		goto A
	}
	p = 0
d:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto o
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if p == 0 {
		goto B
	}
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		j = V
		goto e
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	j = X
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if y == 0 {
		t = j
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		t = j
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aL
	if aL != 0 {
		t = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	t = j
	goto c
C:
	a0 = m.Env.PyObject_GetAttr(m, f, K)
	a = m.M
	g = a0
	goto m
D:
	if h == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	if O != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
f:
	aU = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[232])))
	aV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	L = *(*int32)(unsafe.Add(a, uint32(aV)+72))
	if L == 0 {
		goto C
	}
	aW = m.T0[L].(func(*base.Module, int32, int32) int32)(m, f, K)
	a = m.M
	g = aW
	goto m
k:
	if l2 != 1 {
		goto y
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	f = v
	goto f
l:
	aP = m.G1
	aQ = Fn8248(m, l3, l1+l2<<2, b+56, b+52, l2, z, aP+24985)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aQ < 0 {
		goto D
	}
	if l2 != 0 {
		f = h
		goto f
	}
	if h != 0 {
		f = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 24985
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 95378
	aR = m.G10
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, u+94797, b+32)
	a = m.M
	goto b
x:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < I {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = I + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	goto l
a:
	aJ = m.G1
	Fn8063(m, aJ+24963, e, aJ+1558)
	a = m.M
	j = 0
	goto e
g:
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	e = G
	goto a
h:
	be = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[232])))
	bf = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	if ai == 0 {
		goto G
	}
	bg = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, f, ah)
	a = m.M
	i = bg
H:
	aj = 0
	if i != 0 {
		goto I
	}
	n = aj
	o = 0
p:
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aB {
		goto q
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	if aC != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	if o == 0 {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aD {
		goto i
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aE
	if aE != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
i:
	aF = 2204
	if n == 0 {
		e = aF
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aG {
		e = aF
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aH
	aI = 2204
	if aH != 0 {
		e = aI
		goto a
	}
	F = n
	G = aI
	goto g
J:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		e = B
		goto a
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	ag = 2202
	if af != 0 {
		e = ag
		goto a
	}
	F = c
	G = ag
	goto g
z:
	if 1073741823 < x {
		e = B
		goto a
	}
	ac = x + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	ad = 2202
	if ac == 0 {
		F = g
		G = ad
		goto g
	}
	e = ad
	goto a
A:
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a4 = m.G34
	if R != a4 {
		goto K
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a5&-6 == 8 {
		goto L
	}
	p = 1
	goto d
K:
	a7 = m.G33
	if R != a7 {
		goto M
	}
	bp = *(*float64)(unsafe.Add(a, uint32(c)+8))
	p = base.F64_ne(bp, float64(8194))
	goto d
L:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = base.B2i32(a6 != 8194)
	goto d
M:
	a8 = m.Env.PyObject_RichCompare(m, c, Q, int32(3))
	a = m.M
	S = Fn8277(m, a8)
	a = m.M
	if S < 0 {
		goto J
	}
	p = S
	goto d
B:
	Y = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[235])))
	C = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[236])))
	ba = *(*int32)(unsafe.Add(a, uint32(C)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, a9, C, ba)
	a = m.M
	if q == 0 {
		goto N
	}
	Z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Z {
		d = q
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = Z + 1
	d = q
	goto h
N:
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto r
	}
	bb = m.G15
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_GivenExceptionMatches(m, aa, bc)
	a = m.M
	if bd != 0 {
		goto O
	}
	e = 2204
	goto a
r:
	ab = Fn8070(m, C)
	a = m.M
	if ab != 0 {
		d = ab
		goto h
	}
	e = 2204
	goto a
O:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
G:
	bh = m.Env.PyObject_GetAttr(m, f, ah)
	a = m.M
	i = bh
	goto H
I:
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[237])))
	k = m.Env.PyNumber_Rshift(m, i, bj)
	a = m.M
	if k == 0 {
		n = aj
		o = i
		goto p
	}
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
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[238])))
	r = Fn8495(m, k, bl)
	a = m.M
	if r == 0 {
		n = k
		o = 0
		goto p
	}
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < am {
		goto t
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = an
	if an != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	bm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bn = m.G21
	if bm == bn {
		goto P
	}
	l = 0
	as = b + 60
	s = d
	at = -2147483647
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	au = Fn8056(m, s, as, at)
	a = m.M
	if l == 0 {
		goto j
	}
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < av {
		goto j
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aw
	if aw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	ax = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ax {
		goto u
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ay
	if ay != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < az {
		goto v
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aA
	if aA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	if au != 0 {
		j = au
		goto e
	}
	e = 2204
	goto a
P:
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ao {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ao + 1
R:
	ap = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ap {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ap + 1
S:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto w
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	l = E
	as = b + 56
	s = D
	at = 2
	goto Q
}
func Fn9453(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bs, b, c, bt, bu, bv, bw, bx, h, ai, by, bz, bA, w, bB, bC int32
	var aj, ak, x, bD, al, y, J, am, an, bE, i, K, g, bF, ao, bG int32
	var L, ap, N, aq, ar, O, P, as, k, Q, at, au, bH, bI, bJ, l int32
	var av, aw, ax, ay, az, aA, n, aB, aC, z, aD, aE, aF, bK, R, bL int32
	var r, aG, aH, bM, bN, bO, aI, f, bP, bQ, aJ, bR, bS, bT, bU, bV int32
	var S, T, aK, aL, aM, aN, aO, s, o, aP, bW, bX, bY, aQ, aR, aS int32
	var aT, aU, A, aV, aW, B, C, D, E, F, aX, aY, j, aZ, a0, bZ int32
	var a1, a2, b0, d, b1, e, b2, b3, b4, b5, a3, b6, a4, U, a5, V int32
	var W, a6, a7, X, a8, b7, t, a9, Y, Z, ba, b8, bb, aa, p, b9 int32
	var ca, cb, G, ab, bc, ac, bd, cc, be, ad, bf, cd, bg, u, ae, ce int32
	var af, H, bh, bi, I, bj, bk, bl, cf, cg, q, v, bm, bn, ch, ci int32
	var bo, bp, bq, br, ag, ah int32
	_, _ = bA, bT
	bs = m.G0
	b = bs - 64
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bt {
	case 0:
		goto F
	case 1:
		goto G
	default:
		ah = 0
	}
r:
	m.G0 = b + 64
	return ah
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn9364(m, l0)
	a = m.M
	ah = ag
	goto r
a:
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bZ == 0 {
		goto H
	}
	a1 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+88))
	if a2 != 0 {
		goto I
	}
	d = 0
J:
	b1 = m.G25
	e = *(*int32)(unsafe.Add(a, uint32(b1)))
	if d == e {
		goto K
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+84))
	if -1 < b3 {
		goto j
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if b4&64 == 0 {
		goto j
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(b5)+84))
	if -1 < a3 {
		goto s
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if b6&64 == 0 {
		goto s
	}
	a4 = 1
	if d == e {
		t = a4
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if U == 0 {
		goto L
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if 1 <= a5 {
		goto M
	}
	a9 = 0
N:
	af = a9
t:
	if af == 0 {
		goto b
	}
K:
	Fn9457(m, a1, b+44, b+60, b+56)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if H == 0 {
		goto k
	}
	bh = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bh {
		goto k
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bi
	if bi != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
k:
	I = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if I == 0 {
		goto l
	}
	bj = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bj {
		goto l
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bk
	if bk != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
l:
	bl = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bl + 42710
	cf = m.G6
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	q = m.Env.PyObject_CallFunction(m, cg, bl+24961, b)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if q != 0 {
		goto O
	}
	if v == 0 {
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bm {
		goto b
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bn
	if bn == 0 {
		bq = v
		goto u
	}
b:
	br = m.G1
	Fn9351(m, br+31976, 67, br+3646)
	a = m.M
H:
	ag = 0
	goto i
f:
	if j == 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aZ {
		goto a
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a0
	if a0 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
v:
	aX = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aX {
		j = F
		goto f
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aY
	if aY != 0 {
		j = F
		goto f
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	j = F
	goto f
m:
	if C == 0 {
		j = D
		goto f
	}
	E = C
	F = D
	goto v
g:
	C = B
	D = 0
	goto m
w:
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aB
	if z == 0 {
		goto n
	}
	aD = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aD {
		goto n
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aE
	if aE != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
n:
	aF = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[239])))
	R = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[240])))
	bL = *(*int32)(unsafe.Add(a, uint32(R)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bK, R, bL)
	a = m.M
	if r == 0 {
		goto P
	}
	aG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aG {
		f = r
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aG + 1
	f = r
x:
	bP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	if bQ != 0 {
		goto Q
	}
	aJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aJ + 48507
	bR = m.G16
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, aJ+55760, b+32)
	a = m.M
	C = n
	D = f
	goto m
h:
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < av {
		goto y
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aw
	if aw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	ax = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ay {
		ag = ax
		goto i
	}
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(az))) = ay + 1
	ag = az
	goto i
z:
	at = m.T0[Q].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if at != 0 {
		aA = as
		n = k
		aB = at
		aC = Q
		goto w
	}
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		l = k
		goto h
	}
	bH = m.G25
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = Fn9375(m, au, bI)
	a = m.M
	if bJ == 0 {
		B = k
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	l = k
	goto h
o:
	bF = m.G30
	ao = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if K != bF {
		goto R
	}
	if ao <= i {
		l = g
		goto h
	}
	bG = *(*int32)(unsafe.Add(a, uint32(g)+12))
	L = *(*int32)(unsafe.Add(a, uint32(bG+i<<2)))
	ap = *(*int32)(unsafe.Add(a, uint32(L)))
	if ap < 1073741824 {
		ar = ap
		O = L
		goto A
	}
	P = L
B:
	aA = i + 1
	n = g
	aB = P
	aC = 0
	goto w
G:
	y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	J = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = J
	if l2 == J {
		C = y
		D = J
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+24))
	an = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if an != 0 {
		as = am
		k = y
		Q = an
		goto z
	}
	bE = *(*int32)(unsafe.Add(a, uint32(y)+4))
	i = am
	K = bE
	g = y
	goto o
F:
	bu = m.G5
	if l2 == bu {
		goto S
	}
	if l2 == 0 {
		goto a
	}
	bv = m.G1
	bw = m.G10
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	m.Env.PyErr_SetString(m, bx, bv+32934)
	a = m.M
	goto a
S:
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if h == 0 {
		ai = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = ai + 85806
		by = m.G37
		bz = *(*int32)(unsafe.Add(a, uint32(by)))
		bA = m.Env.PyErr_Format(m, bz, ai+9457, b+16)
		a = m.M
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bB = m.G30
	if w == bB {
		goto T
	}
	bC = m.G31
	if w != bC {
		goto U
	}
T:
	aj = 0
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ak {
		i = aj
		K = w
		g = h
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ak + 1
	i = aj
	K = w
	g = h
	goto o
U:
	x = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if x == 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(x)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bD)+112))
	if al != 0 {
		as = -1
		k = x
		Q = al
		goto z
	}
	E = x
	F = 0
	goto v
A:
	*(*int32)(unsafe.Add(a, uint32(O))) = ar + 1
	P = O
	goto B
R:
	if ao <= i {
		l = g
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(g+i<<2+16)))
	aq = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aq {
		P = N
		goto B
	}
	ar = aq
	O = N
	goto A
P:
	aH = m.Env.PyErr_Occurred(m)
	a = m.M
	if aH == 0 {
		goto V
	}
	bM = m.G15
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_GivenExceptionMatches(m, aH, bN)
	a = m.M
	if bO == 0 {
		B = n
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	aI = Fn9354(m, R)
	a = m.M
	if aI == 0 {
		B = n
		goto g
	}
	f = aI
	goto x
Q:
	bU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bV = m.G21
	if bU == bV {
		goto W
	}
	aO = b + 48
	s = f
	o = 0
	aP = -2147483646
X:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	bW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bY
	aQ = Fn9344(m, s, aO, aP)
	a = m.M
	if o == 0 {
		goto p
	}
	aR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aR {
		goto p
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aS
	if aS != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	aT = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aT {
		goto C
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aU
	if aU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
C:
	if aQ == 0 {
		B = n
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aC
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aA
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if A == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aV {
		goto q
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aW
	if aW != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	ah = aQ
	goto r
W:
	S = *(*int32)(unsafe.Add(a, uint32(f)+8))
	T = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aK {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aK + 1
Y:
	aL = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aL {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aL + 1
Z:
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aM {
		goto D
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	aO = b + 44
	s = S
	o = T
	aP = 3
	goto X
I:
	b0 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	d = b0
	goto J
j:
	ce = m.Env.PyErr_GivenExceptionMatches(m, d, e)
	a = m.M
	af = ce
	goto t
s:
	if a3&67108864 == 0 {
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 <= Y {
		goto aa
	}
	ae = 0
E:
	af = ae
	goto t
c:
	a9 = t
	goto N
L:
	X = d
ab:
	if X == 0 {
		goto ac
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(X)+128))
	if a8 != e {
		X = a8
		goto ab
	}
	t = a4
	goto c
M:
	V = U + 16
	W = a5 + -1
ad:
	a6 = *(*int32)(unsafe.Add(a, uint32(V)))
	a7 = base.B2i32(a6 == e)
	if a6 == e {
		t = a7
		goto c
	}
	if W != 0 {
		V = V + 4
		W = W + -1
		goto ad
	}
	t = a7
	goto c
ac:
	b7 = m.G18
	t = base.B2i32(e == b7)
	goto c
aa:
	Z = e + 16
	ba = Y
ae:
	b8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if d == b8 {
		goto af
	}
	bb = ba + -1
	if bb != 0 {
		Z = Z + 4
		ba = bb
		goto ae
	}
	aa = 0
ag:
	p = *(*int32)(unsafe.Add(a, uint32(e+16+aa<<2)))
	b9 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+84))
	if -1 < ca {
		goto d
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(p)+87)))
	if cb&64 == 0 {
		goto d
	}
	G = 1
	if d == p {
		u = G
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if ab == 0 {
		goto ah
	}
	bc = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if bc < 1 {
		goto d
	}
	ac = ab + 16
	bd = bc
ai:
	cc = *(*int32)(unsafe.Add(a, uint32(ac)))
	if cc == p {
		u = G
		goto e
	}
	be = bd + -1
	if be == 0 {
		goto d
	}
	ac = ac + 4
	bd = be
	goto ai
af:
	ae = 1
	goto E
e:
	ae = u
	goto E
aj:
	u = 0
	goto e
d:
	bg = aa + 1
	if bg != Y {
		aa = bg
		goto ag
	}
	goto aj
ah:
	ad = d
ak:
	if ad == 0 {
		goto al
	}
	bf = *(*int32)(unsafe.Add(a, uint32(ad)+128))
	if bf != p {
		ad = bf
		goto ak
	}
	u = G
	goto e
al:
	cd = m.G18
	if p == cd {
		u = G
		goto e
	}
	goto d
u:
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	goto b
O:
	m.Env.PyException_SetCause(m, q, v)
	a = m.M
	ch = m.G6
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	m.Env.PyErr_SetObject(m, ci, q)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bo {
		goto b
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bp
	if bp != 0 {
		goto b
	}
	bq = q
	goto u
}
func Fn10323(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, aJ, b, w, x, y, N, z, O, A, P, B, Q, C, R, aK int32
	var aL, S, aM, g, T, h, aN, aO, D, U, aP, aQ, V, aR, aS, aT int32
	var E, aU, d, F, W, X, G, Y, Z, aa, i, ab, ac, H, ad, I int32
	var ae, J, af, aV, j, ag, K, aW, L, ah, aX, ai, aY, aZ, e, a0 int32
	var aj, ak, a1, a2, a3, c, a4, al, a5, k, am, an, l, ao, ap, aq int32
	var ar, n, as, at, a6, o, au, a7, av, a8, a9, aw, p, ba, bb, bc int32
	var q, ax, ay, r, az, aA, s, aB, aC, t, aD, aE, u, aF, aG, aH int32
	var f int32
	var aI, bd, be, bf int64
	_, _, _ = a0, a3, bc
	v = 0
	aJ = m.G0
	b = aJ - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = v
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aI
	w = m.G1
	bd = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[241])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[242])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[243])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bf
	if l3 == v {
		goto l
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto p
	case 4:
		goto q
	case 5:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e + 24961
	a0 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto y
	}
	aj = e + 7248
z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj
	if l2 < 2 {
		goto A
	}
	ak = 5
B:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ak
	a1 = m.G10
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, e+94797, b)
	a = m.M
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < az {
		goto e
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aA
	if aA != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aB {
		goto f
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aC
	if aC != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aD {
		goto g
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aE
	if aE != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if u == 0 {
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aF {
		goto h
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aG
	if aG != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	aH = m.G1
	Fn10200(m, aH+72850, 427, aH+1213)
	a = m.M
	f = 0
c:
	m.G0 = b + 128
	return f
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ax {
		goto b
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ay
	if ay != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 24961
	ba = m.G10
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, p+94797, b+32)
	a = m.M
	goto d
a:
	a4 = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < al {
		goto C
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = al + 1
C:
	k = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if k == 0 {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < am {
		goto i
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = an
	if an != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	l = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if l == 0 {
		goto j
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ao {
		goto j
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ap
	if ap != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto s
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	n = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if n == 0 {
		goto k
	}
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		goto k
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = at
	if at != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	a6 = m.G5
	o = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if o == 0 {
		f = a6
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(o)))
	a7 = m.G5
	if 1073741823 < au {
		f = a7
		goto c
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = av
	a8 = m.G5
	if av != 0 {
		f = a8
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	a9 = m.G5
	f = a9
	goto c
l:
	d = 1
	switch l2 + -2 {
	case 0:
		ac = d
		H = v
		ad = d
		goto t
	case 1:
		Z = d
		aa = d
		goto u
	case 2:
		X = d
		goto v
	case 3:
		goto D
	default:
		goto x
	}
m:
	aK = m.G1
	aL = Fn10285(m, l3, l1+l2<<2, b+64, b+96, l2, x, aK+74495)
	a = m.M
	if aL < 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if S != 0 {
		h = S
		goto E
	}
	aM = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[244])))
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < T {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = T + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	h = g
E:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aN != 0 {
		goto G
	}
	aO = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[244])))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
G:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aP != 0 {
		goto I
	}
	aQ = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < V {
		goto J
	}
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(aR))) = V + 1
J:
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aS
I:
	if 1 < uint32(l2) {
		c = h
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aT == 0 {
		aw = l2
		goto r
	}
	E = l2 + 1
	if E == 2 {
		c = h
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b+96+E<<2)))
	if aU == 0 {
		aw = E
		goto r
	}
	c = h
	goto a
n:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = C
	goto m
o:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = B
	goto n
p:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < P {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = P + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A
	goto o
q:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < O {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = O + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = z
	goto p
w:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	goto q
t:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ae {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ae + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < af {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = af + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = J
	if H != 0 {
		K = H
		goto R
	}
	aV = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[244])))
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ag {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ag + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = j
	K = j
R:
	if ad == 0 {
		goto T
	}
	aW = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[244])))
	ah = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ah {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ah + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
T:
	if ac == 0 {
		c = K
		goto a
	}
	aX = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ai {
		goto V
	}
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(aY))) = ai + 1
V:
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aZ
	c = K
	goto a
u:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ab + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = i
	ac = Z
	H = i
	ad = aa
	goto t
v:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = G
	Z = X
	aa = 0
	goto u
D:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = F
	X = 0
	goto v
y:
	aj = e + 7675
	goto z
A:
	ak = 2
	goto B
}
func Fn10640(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, aF, b, O, o, P, x, Q, y, R, z, S, aG, aH, A, T int32
	var B, U, C, V, p, aI, aJ, aK, aL, aM, W, X, D, E, aN, F int32
	var G, h, i, aO, aP, aQ, aR, Y, j, d, Z, aS, aT, aU, c, aa int32
	var ab, aV, ac, ad, ae, af, ag, aW, H, aX, k, ah, ai, aY, aZ, a0 int32
	var aj, ak, e, al, q, am, a1, a2, an, I, ao, a3, J, ap, g, aq int32
	var K, a4, r, L, ar, f, s, as, at, au, av, aw, ax, l, t, a5 int32
	var a6, a7, u, ay, az, v, aA, aB, w, aC, aD, aE, n int32
	var a8, a9 int64
	_, _ = aK, a7
	N = 0
	aF = m.G0
	b = aF - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	O = m.G1
	a8 = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[245])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[246])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a9
	if l3 == N {
		goto m
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto c
	}
	if o == 0 {
		goto m
	}
	P = l1 + l2<<2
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 11809
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 24961
	aI = m.G10
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, p+94797, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v == 0 {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aA {
		goto h
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aB
	if aB != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aC {
		goto i
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aD
	if aD != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	aE = m.G1
	Fn10582(m, aE+11628, 64, aE+2732)
	a = m.M
	n = 0
e:
	m.G0 = b + 96
	return n
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if u == 0 {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ay {
		goto d
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = az
	if az != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 11809
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 24961
	a5 = m.G10
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, t+94797, b+32)
	a = m.M
	goto c
y:
	l = i + 2
	goto b
z:
	l = i + 3
	goto b
A:
	l = l2 + E
	goto b
f:
	j = *(*int32)(unsafe.Add(a, uint32(b)+88))
	d = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Z + 1
B:
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	c = m.Env.PyObject_VectorcallMethod(m, aU, b+64, int32(-2147483645), int32(0))
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto p
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	if c == 0 {
		goto C
	}
	aV = m.G5
	if c != aV {
		goto D
	}
	ac = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ad {
		f = ac
		goto g
	}
	ae = m.G5
	af = ad + 1
	*(*int32)(unsafe.Add(a, uint32(ae))) = af
	r = ae
	L = af
E:
	if 1073741823 < L {
		f = r
		goto g
	}
	ar = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		f = r
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = r
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if s == 0 {
		goto j
	}
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < as {
		goto j
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = at
	if at != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
j:
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		goto q
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	if j == 0 {
		n = f
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aw {
		n = f
		goto e
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ax
	if ax != 0 {
		n = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	n = f
	goto e
r:
	W = 3
	X = l2 & W
	if X == W {
		G = l2
		goto F
	}
	D = b + 80 + l2<<2
	E = 0
G:
	aN = *(*int32)(unsafe.Add(a, uint32(D)))
	if aN == 0 {
		goto A
	}
	F = E + 1
	if X^F != 3 {
		D = D + 4
		E = F
		goto G
	}
	G = l2 + F
F:
	if uint32(l2) < 3 {
		goto f
	}
	h = b + 80 + G<<2
	i = G
H:
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	if aO == 0 {
		l = i
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aP != 0 {
		goto I
	}
	l = i + 1
	goto b
v:
	aL = m.G1
	aM = Fn10633(m, l3, P, b+64, b+80, l2, o, aL+11809)
	a = m.M
	if aM < 0 {
		goto c
	}
	goto r
m:
	if l2 != 3 {
		goto x
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < T {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = T + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < U {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = U + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	goto f
n:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < S {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = S + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	aG = m.G1
	aH = Fn10633(m, l3, P, b+64, b+80, l2, o, aG+11809)
	a = m.M
	if aH < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto r
o:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < R {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = R + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	goto n
w:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Q {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = Q + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	goto o
I:
	aQ = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aQ == 0 {
		goto y
	}
	aR = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aR == 0 {
		goto z
	}
	Y = i + 4
	if Y != 3 {
		h = h + 16
		i = Y
		goto H
	}
	goto f
k:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	r = K
	L = a4
	goto E
a:
	aq = m.G1
	Fn10582(m, aq+11628, g, aq+2732)
	a = m.M
	K = 0
	goto k
l:
	al = m.Env.PyObject_IsInstance(m, c, e)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if al == -1 {
		goto P
	}
	if 1073741823 < q {
		goto s
	}
	am = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	if am != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	if al == 0 {
		goto t
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+87)))
	if a2&16 != 0 {
		goto t
	}
	an = m.Env.PySequence_List(m, c)
	a = m.M
	if an != 0 {
		K = an
		goto k
	}
	g = 77
	goto a
C:
	ak = m.G1
	Fn10582(m, ak+11628, 73, ak+2732)
	a = m.M
	f = 0
	goto g
D:
	ag = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[248])))
	H = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[249])))
	aX = *(*int32)(unsafe.Add(a, uint32(H)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aW, H, aX)
	a = m.M
	if k == 0 {
		goto Q
	}
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ah {
		e = k
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ah + 1
	e = k
	goto l
Q:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto u
	}
	aY = m.G15
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_GivenExceptionMatches(m, ai, aZ)
	a = m.M
	if a0 != 0 {
		goto R
	}
	g = 76
	goto a
u:
	aj = Fn10584(m, H)
	a = m.M
	if aj != 0 {
		e = aj
		goto l
	}
	g = 76
	goto a
R:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
P:
	J = 76
	if 1073741823 < q {
		g = J
		goto a
	}
	ap = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap != 0 {
		g = J
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = J
	goto a
t:
	I = m.Env.PyList_New(m, int32(1))
	a = m.M
	if I == 0 {
		g = 78
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ao + 1
S:
	a3 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	*(*int32)(unsafe.Add(a, uint32(a3))) = c
	K = I
	goto k
}
func Fn10871(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aJ, b, I, aK, y, z, J, A, K, aL, aM, L, aN, N, aO, O int32
	var B, aP, r, aQ, aR, aS, s, P, Q, t, R, C, D, S, aT, T int32
	var aU, U, u, V, aV, aW, E, aX, n, W, l, aY, X, Y, Z, aZ int32
	var a0, a1, v, aa, ab, ac, ad, a2, a3, a4, ae, c, af, a5, F, a6 int32
	var o, ag, ah, a7, a8, a9, ai, d, ba, bb, G, H, aj, ak, al, am int32
	var f, e, an, ao, bc, k, ap, g, aq, ar, as, at, au, av, aw, ax int32
	var p, ay, az, h, i, aA, aB, aC, aD, aE, j, w, aF, aG, x, aH int32
	var aI, q int32
	var bd int64
	_, _, _ = aS, aY, a1
	aJ = m.G0
	b = aJ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	I = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aK
	bd = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[251])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bd
	if l3 == 0 {
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto g
	}
	if y == 0 {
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 6255
	aY = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto y
	}
	X = l + 7248
z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X
	if l2 < 1 {
		goto A
	}
	Y = 2
B:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Y
	if l2 < 1 {
		goto C
	}
	Z = l + 24961
D:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z
	aZ = m.G10
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, l+94797, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aa {
		goto h
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ab
	if ab != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	ac = m.G1
	Fn10832(m, ac+6223, 12, ac+3887)
	a = m.M
	q = 0
e:
	m.G0 = b + 80
	return q
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if w == 0 {
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aF {
		goto i
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aG
	if aG != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		q = j
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aH {
		q = j
		goto e
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aI
	if aI != 0 {
		q = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	q = j
	goto e
a:
	aE = m.G1
	Fn10832(m, aE+6223, 20, aE+3887)
	a = m.M
	j = 0
	goto c
j:
	af = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[252])))
	F = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[254])))
	a6 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, a5, F, a6)
	a = m.M
	if o == 0 {
		goto E
	}
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ag {
		d = o
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ag + 1
	d = o
o:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = m.G21
	if ba == bb {
		goto F
	}
	f = c
	e = 0
	an = b + 64 | 4
	ao = -2147483646
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	bc = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[255])))
	if k == 0 {
		goto H
	}
	ap = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ap {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ap + 1
I:
	g = m.Env.PyObject_Vectorcall(m, f, an, ao, k)
	a = m.M
	if e == 0 {
		goto k
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto k
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto p
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < au {
		goto q
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = av
	if av != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		goto r
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ax
	if ax != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	if g == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741824 <= p {
		j = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	if p == 1073741823 {
		j = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = p
	if p != 0 {
		j = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = g
	goto c
J:
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad == 0 {
		goto K
	}
	a2 = m.G15
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_GivenExceptionMatches(m, ad, a3)
	a = m.M
	if a4 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	ae = Fn10834(m, E)
	a = m.M
	if ae == 0 {
		goto a
	}
	c = ae
	goto j
f:
	V = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aW = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[252])))
	E = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[253])))
	aX = *(*int32)(unsafe.Add(a, uint32(E)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aW, E, aX)
	a = m.M
	if n == 0 {
		goto J
	}
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < W {
		c = n
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = W + 1
	c = n
	goto j
l:
	switch l2 + -1 {
	case 0:
		C = 0
		goto s
	case 1:
		goto L
	default:
		goto x
	}
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if s == 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = Q
	if Q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto d
m:
	aL = m.G1
	aM = Fn10872(m, l3, l1+l2<<2, b+64, b+56, l2, y, aL+6255)
	a = m.M
	if aM < 0 {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if L != 0 {
		B = L
		goto M
	}
	aN = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < N {
		goto N
	}
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(aO))) = N + 1
N:
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	B = O
M:
	if l2 != 0 {
		u = B
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aP != 0 {
		u = B
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 6255
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 95378
	aQ = m.G10
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, r+94797, b+32)
	a = m.M
	goto g
n:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < K {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = K + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	goto m
w:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < J {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = J + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto n
s:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < S {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = S + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	if C != 0 {
		u = C
		goto f
	}
	aT = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < T {
		goto R
	}
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(aU))) = T + 1
R:
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	u = U
	goto f
L:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < R {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = R + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	C = t
	goto s
y:
	X = l + 7675
	goto z
A:
	Y = 1
	goto B
C:
	Z = l + 95378
	goto D
b:
	aA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aA {
		goto t
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aB
	if aB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	if h == 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aC {
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aD
	if aD != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
E:
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto u
	}
	a7 = m.G15
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_GivenExceptionMatches(m, ah, a8)
	a = m.M
	if a9 != 0 {
		goto T
	}
	h = 0
	i = c
	goto b
u:
	ai = Fn10834(m, F)
	a = m.M
	if ai != 0 {
		d = ai
		goto o
	}
	h = 0
	i = c
	goto b
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
F:
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aj {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aj + 1
U:
	ak = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ak {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ak + 1
V:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto v
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	f = G
	e = H
	an = b + 64
	ao = 3
	goto G
H:
	if e == 0 {
		h = d
		i = f
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		h = d
		i = f
		goto b
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		h = d
		i = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = d
	i = f
	goto b
}
func Fn11128(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, aF, b, G, u, v, H, w, I, x, J, aG, aH, aI, aJ, K int32
	var aK, aL, aM, y, aN, z, L, N, A, O, B, P, aO, Q, aP, aQ int32
	var g, aR, R, S, aS, aT, aU, T, aV, C, aW, h, U, V, aX, aY int32
	var aZ, W, c, a0, X, a1, Y, a2, a3, d, k, Z, a4, a5, D, E int32
	var aa, ab, ac, ad, i, e, ae, af, a6, a7, l, ag, ah, ai, aj, ak int32
	var al, am, an, ao, ap, aq, f, n, ar, as, o, at, au, p, av, aw int32
	var ax, q, a8, a9, ba, r, ay, az, s, aA, aB, t, aC, aD, aE, j int32
	var bb, bc int64
	_, _, _ = aR, aU, ba
	F = 0
	aF = m.G0
	b = aF - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	G = m.G1
	bb = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[256])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[257])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bc
	if l3 == F {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto e
	}
	if u == 0 {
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
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 47886
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 24961
	aR = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto y
	}
	R = g + 7248
z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R
	if l2 < 2 {
		goto A
	}
	S = 3
B:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = S
	aS = m.G10
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, g+94797, b)
	a = m.M
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if s == 0 {
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aA {
		goto f
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aB
	if aB != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if t == 0 {
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aC {
		goto g
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aD
	if aD != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	aE = m.G1
	Fn11033(m, aE+47856, 122, aE+2830)
	a = m.M
	j = 0
d:
	m.G0 = b + 96
	return j
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if r == 0 {
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ay {
		goto c
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = az
	if az != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 47886
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 24961
	a8 = m.G10
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, q+94797, b+32)
	a = m.M
	goto e
b:
	T = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[258])))
	C = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[259])))
	aW = *(*int32)(unsafe.Add(a, uint32(C)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, aV, C, aW)
	a = m.M
	if h == 0 {
		goto C
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		c = h
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = U + 1
	c = h
p:
	a0 = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[260])))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if Y == 0 {
		goto D
	}
	a2 = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, c, X)
	a = m.M
	d = a2
E:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto F
	}
	if 1073741823 < k {
		goto q
	}
	Z = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a5 = m.G21
	if a4 == a5 {
		goto G
	}
	i = d
	e = 0
	ae = b + 68
	af = -2147483647
H:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a7
	l = Fn11022(m, i, ae, af)
	a = m.M
	if e == 0 {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		goto h
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	if ah != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ai {
		goto r
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aj
	if aj != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	if l == 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ak {
		goto s
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = al
	if al != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	am = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
		f = am
		goto t
	}
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(ao))) = an + 1
	f = ao
t:
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if n == 0 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ar {
		goto i
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = as
	if as != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
i:
	o = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if o == 0 {
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < at {
		goto j
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = au
	if au != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if p == 0 {
		j = f
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < av {
		j = f
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aw
	if aw != 0 {
		j = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	j = f
	goto d
k:
	switch l2 + -2 {
	case 0:
		N = 1
		goto u
	case 1:
		goto I
	default:
		goto x
	}
l:
	aG = m.G1
	aH = Fn11118(m, l3, l1+l2<<2, b+64, b+80, l2, u, aG+47886)
	a = m.M
	if aH < 0 {
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aI != 0 {
		goto J
	}
	aJ = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < K {
		goto K
	}
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(aK))) = K + 1
K:
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aL
J:
	if 1 < uint32(l2) {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if aM == 0 {
		ax = l2
		goto o
	}
	y = l2 + 1
	if y == 2 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b+80+y<<2)))
	if aN == 0 {
		ax = y
		goto o
	}
	goto b
m:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	goto l
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	goto m
w:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	goto n
u:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	if N == 0 {
		goto b
	}
	aO = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < Q {
		goto Q
	}
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(aP))) = Q + 1
Q:
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aQ
	goto b
I:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	N = 0
	goto u
y:
	R = g + 7675
	goto z
A:
	S = 2
	goto B
a:
	aq = m.G1
	Fn11033(m, aq+47856, 138, aq+2830)
	a = m.M
	f = 0
	goto t
C:
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		goto S
	}
	aX = m.G15
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_GivenExceptionMatches(m, V, aY)
	a = m.M
	if aZ == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
S:
	W = Fn11036(m, C)
	a = m.M
	if W == 0 {
		goto a
	}
	c = W
	goto p
D:
	a3 = m.Env.PyObject_GetAttr(m, c, X)
	a = m.M
	d = a3
	goto E
F:
	if 1073741823 < k {
		goto a
	}
	ap = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
G:
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aa {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aa + 1
T:
	ab = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ab {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ab + 1
U:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto v
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	i = D
	e = E
	ae = b + 64
	af = 2
	goto H
}
func Fn11132(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, aH, b, u, v, w, I, x, J, y, K, z, L, A, N, aI int32
	var aJ, O, aK, P, aL, Q, g, aM, aN, R, aO, aP, aQ, aR, S, aS int32
	var aT, aU, B, aV, d, C, T, U, D, V, W, X, h, Y, Z, E int32
	var aa, F, ab, G, ac, aW, ad, aX, ae, H, aY, af, aZ, a0, a1, ag int32
	var a2, a3, e, a4, ah, ai, a5, a6, a7, c, a8, aj, a9, i, ak, al int32
	var j, am, an, ao, ap, k, aq, ar, ba, l, as, bb, at, bc, bd, au int32
	var n, be, bf, bg, o, av, aw, p, ax, ay, q, az, aA, r, aB, aC int32
	var s, aD, aE, aF, f int32
	var aG, bh, bi, bj int64
	_, _, _ = a4, a7, bg
	t = 0
	aH = m.G0
	b = aH - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = t
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aG
	u = m.G1
	bh = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bj
	if l3 == t {
		goto l
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto d
	}
	if v == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto p
	case 4:
		goto q
	case 5:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 41669
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e + 24961
	a4 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto y
	}
	ah = e + 7248
z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	if l2 < 2 {
		goto A
	}
	ai = 5
B:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ai
	a5 = m.G10
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, e+94797, b)
	a = m.M
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if p == 0 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ax {
		goto e
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ay
	if ay != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if q == 0 {
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < az {
		goto f
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aA
	if aA != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if r == 0 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aB {
		goto g
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aC
	if aC != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if s == 0 {
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aD {
		goto h
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aE
	if aE != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	aF = m.G1
	Fn11033(m, aF+41639, 171, aF+2830)
	a = m.M
	f = 0
c:
	m.G0 = b + 128
	return f
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if o == 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < av {
		goto b
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aw
	if aw != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 41669
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 24961
	be = m.G10
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, n+94797, b+32)
	a = m.M
	goto d
a:
	a8 = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < aj {
		goto C
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = aj + 1
C:
	i = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if i == 0 {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ak {
		goto i
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = al
	if al != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	j = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if j == 0 {
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < am {
		goto j
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = an
	if an != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto s
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	k = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if k == 0 {
		goto k
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aq {
		goto k
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ar
	if ar != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	ba = m.G5
	l = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if l == 0 {
		f = ba
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	bb = m.G5
	if 1073741823 < as {
		f = bb
		goto c
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = at
	bc = m.G5
	if at != 0 {
		f = bc
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	bd = m.G5
	f = bd
	goto c
l:
	d = 1
	switch l2 + -2 {
	case 0:
		Z = d
		E = t
		aa = d
		goto t
	case 1:
		W = d
		X = d
		goto u
	case 2:
		U = d
		goto v
	case 3:
		goto D
	default:
		goto x
	}
m:
	aI = m.G1
	aJ = Fn11118(m, l3, l1+l2<<2, b+64, b+96, l2, v, aI+41669)
	a = m.M
	if aJ < 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if O != 0 {
		g = O
		goto E
	}
	aK = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < P {
		goto F
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = P + 1
F:
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Q
	g = Q
E:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aM != 0 {
		goto G
	}
	aN = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < R {
		goto H
	}
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(aO))) = R + 1
H:
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aP
G:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aQ != 0 {
		goto I
	}
	aR = m.G11
	S = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < S {
		goto J
	}
	aS = m.G11
	*(*int32)(unsafe.Add(a, uint32(aS))) = S + 1
J:
	aT = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aT
I:
	if 1 < uint32(l2) {
		c = g
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aU == 0 {
		au = l2
		goto r
	}
	B = l2 + 1
	if B == 2 {
		c = g
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b+96+B<<2)))
	if aV == 0 {
		au = B
		goto r
	}
	c = g
	goto a
n:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
	goto m
o:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	goto n
p:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = y
	goto o
q:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	goto p
w:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = w
	goto q
t:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ab {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ab + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ac {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ac + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	if E != 0 {
		H = E
		goto R
	}
	aW = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ad {
		goto S
	}
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(aX))) = ad + 1
S:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ae
	H = ae
R:
	if aa == 0 {
		goto T
	}
	aY = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < af {
		goto U
	}
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aZ))) = af + 1
U:
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a0
T:
	if Z == 0 {
		c = H
		goto a
	}
	a1 = m.G11
	ag = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ag {
		goto V
	}
	a2 = m.G11
	*(*int32)(unsafe.Add(a, uint32(a2))) = ag + 1
V:
	a3 = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a3
	c = H
	goto a
u:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Y {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = Y + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h
	Z = W
	E = h
	aa = X
	goto t
v:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
	W = U
	X = 0
	goto u
D:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = C
	U = 0
	goto v
y:
	ah = e + 7675
	goto z
A:
	ai = 2
	goto B
}
func Fn11204(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, aH, b, u, v, w, I, x, J, y, K, z, L, A, N, aI int32
	var aJ, O, aK, P, aL, Q, g, aM, aN, R, aO, aP, aQ, aR, S, aS int32
	var aT, aU, B, aV, d, C, T, U, D, V, W, X, h, Y, Z, E int32
	var aa, F, ab, G, ac, aW, ad, aX, ae, H, aY, af, aZ, a0, a1, ag int32
	var a2, a3, e, a4, ah, ai, a5, a6, a7, c, a8, aj, a9, i, ak, al int32
	var j, am, an, ao, ap, k, aq, ar, ba, l, as, bb, at, bc, bd, au int32
	var n, be, bf, bg, o, av, aw, p, ax, ay, q, az, aA, r, aB, aC int32
	var s, aD, aE, aF, f int32
	var aG, bh, bi, bj int64
	_, _, _ = a4, a7, bg
	t = 0
	aH = m.G0
	b = aH - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = t
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aG
	u = m.G1
	bh = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bj
	if l3 == t {
		goto l
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto d
	}
	if v == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto p
	case 4:
		goto q
	case 5:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 41669
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e + 24961
	a4 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto y
	}
	ah = e + 7248
z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	if l2 < 2 {
		goto A
	}
	ai = 5
B:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ai
	a5 = m.G10
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, e+94797, b)
	a = m.M
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if p == 0 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ax {
		goto e
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ay
	if ay != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if q == 0 {
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < az {
		goto f
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aA
	if aA != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if r == 0 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aB {
		goto g
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aC
	if aC != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if s == 0 {
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aD {
		goto h
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aE
	if aE != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	aF = m.G1
	Fn11033(m, aF+41580, 572, aF+2830)
	a = m.M
	f = 0
c:
	m.G0 = b + 128
	return f
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if o == 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < av {
		goto b
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aw
	if aw != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 41669
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 24961
	be = m.G10
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, n+94797, b+32)
	a = m.M
	goto d
a:
	a8 = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < aj {
		goto C
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = aj + 1
C:
	i = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if i == 0 {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ak {
		goto i
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = al
	if al != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	j = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if j == 0 {
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < am {
		goto j
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = an
	if an != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto s
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	k = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if k == 0 {
		goto k
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aq {
		goto k
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ar
	if ar != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	ba = m.G5
	l = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if l == 0 {
		f = ba
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	bb = m.G5
	if 1073741823 < as {
		f = bb
		goto c
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = at
	bc = m.G5
	if at != 0 {
		f = bc
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	bd = m.G5
	f = bd
	goto c
l:
	d = 1
	switch l2 + -2 {
	case 0:
		Z = d
		E = t
		aa = d
		goto t
	case 1:
		W = d
		X = d
		goto u
	case 2:
		U = d
		goto v
	case 3:
		goto D
	default:
		goto x
	}
m:
	aI = m.G1
	aJ = Fn11118(m, l3, l1+l2<<2, b+64, b+96, l2, v, aI+41669)
	a = m.M
	if aJ < 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if O != 0 {
		g = O
		goto E
	}
	aK = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < P {
		goto F
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = P + 1
F:
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Q
	g = Q
E:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aM != 0 {
		goto G
	}
	aN = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < R {
		goto H
	}
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(aO))) = R + 1
H:
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aP
G:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aQ != 0 {
		goto I
	}
	aR = m.G11
	S = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < S {
		goto J
	}
	aS = m.G11
	*(*int32)(unsafe.Add(a, uint32(aS))) = S + 1
J:
	aT = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aT
I:
	if 1 < uint32(l2) {
		c = g
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aU == 0 {
		au = l2
		goto r
	}
	B = l2 + 1
	if B == 2 {
		c = g
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b+96+B<<2)))
	if aV == 0 {
		au = B
		goto r
	}
	c = g
	goto a
n:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
	goto m
o:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	goto n
p:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = y
	goto o
q:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	goto p
w:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = w
	goto q
t:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ab {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ab + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ac {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ac + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	if E != 0 {
		H = E
		goto R
	}
	aW = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ad {
		goto S
	}
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(aX))) = ad + 1
S:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ae
	H = ae
R:
	if aa == 0 {
		goto T
	}
	aY = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < af {
		goto U
	}
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aZ))) = af + 1
U:
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a0
T:
	if Z == 0 {
		c = H
		goto a
	}
	a1 = m.G11
	ag = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ag {
		goto V
	}
	a2 = m.G11
	*(*int32)(unsafe.Add(a, uint32(a2))) = ag + 1
V:
	a3 = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a3
	c = H
	goto a
u:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Y {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = Y + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h
	Z = W
	E = h
	aa = X
	goto t
v:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
	W = U
	X = 0
	goto u
D:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = C
	U = 0
	goto v
y:
	ah = e + 7675
	goto z
A:
	ai = 2
	goto B
}
