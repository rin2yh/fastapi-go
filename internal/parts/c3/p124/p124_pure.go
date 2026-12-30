//go:build !arm64 && !amd64

package p124

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p123"
	"unsafe"
)

func Fn1159(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, aH, b, aI, B, C, T, D, aJ, aK, g, r, aL, aM, aN, s int32
	var U, E, V, aO, F, aP, k, W, t, aQ, aR, aS, X, Y, Z, aT int32
	var aU, aV, aa, h, ab, d, ac, ad, G, aW, ae, af, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, u, a8, H, v, ag, c, ah, I, l int32
	var n, a9, ai, aj, ak, J, ba, e, i, al, am, bb, w, x, K, f int32
	var L, an, bc, ao, ap, N, bd, o, O, aq, be, ar, as, bf, at, y int32
	var z, P, au, bg, av, aw, bh, ax, bi, bj, bk, ay, az, p, aA, aB int32
	var aC, Q, R, aD, j, A, aE, aF, aG, q int32
	var bl int64
	_, _ = aN, aS
	S = 0
	aH = m.G0
	b = aH - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S
	aI = m.G1
	bl = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bl
	if l3 == S {
		goto n
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto a
	}
	if B == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 58676
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 104833
	aQ = m.G12
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, t+104287, b)
	a = m.M
a:
	aG = m.G1
	Fn1109(m, aG+58658, 18, aG+1554)
	a = m.M
	q = 0
b:
	m.G0 = b + 64
	return q
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if A == 0 {
		q = j
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aE {
		q = j
		goto b
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aF
	if aF != 0 {
		q = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	q = j
	goto b
g:
	Fn1093(m, R)
	a = m.M
	Fn1093(m, Q)
	a = m.M
	aD = m.G1
	Fn1109(m, aD+58658, 19, aD+1554)
	a = m.M
	j = 0
	goto c
p:
	aC = 0
	Q = aC
	R = aC
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	d = Fn1106(m, h, b+60, -2147483647)
	a = m.M
	if d == ab {
		p = h
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		goto q
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aW = m.G27
	if G != aW {
		goto w
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if ae <= 1073741823 {
		goto x
	}
	c = d
i:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+16))
	I = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[3])))
	n = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[4])))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ai = a9 + 14
	aj = ah<<25>>31 + int32(uint32(ah)>>2)&7
	ak = 4
	if aj < ak {
		goto y
	}
	J = ak
z:
	ba = *(*int32)(unsafe.Add(a, uint32(I+149440+J<<2)))
	e = m.Env.PyUnicode_New(m, ai, ba)
	a = m.M
	if e == 0 {
		p = c
		goto d
	}
	i = J >> 1
	al = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if al&32 == 0 {
		goto A
	}
	if al&64 != 0 {
		goto B
	}
	am = 28
C:
	w = e + am
D:
	x = int32(base.Ui32(int32(2147483647)) >> (uint(i) % 32))
	if x < ai {
		goto e
	}
	K = int32(1) << (uint(i) % 32)
	f = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if f == 0 {
		goto j
	}
	if x < f {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if L&32 == 0 {
		goto E
	}
	if L&64 != 0 {
		goto F
	}
	an = 28
G:
	ao = n + an
H:
	if int32(uint32(L)>>2)&7 != K {
		goto I
	}
	ap = f << (uint(i) % 32)
	if ap == 0 {
		goto j
	}
	base.MemoryCopy(m, w, ao, ap)
j:
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if o == 0 {
		y = f
		goto r
	}
	if x-o < f {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if O&32 == 0 {
		goto J
	}
	if O&64 != 0 {
		goto K
	}
	aq = 28
L:
	ar = c + aq
M:
	if int32(uint32(O)>>2)&7 == K {
		goto N
	}
	as = 0
	bf = m.Env.PyUnicode_CopyCharacters(m, e, f, c, as, o)
	a = m.M
	if as <= bf {
		goto k
	}
l:
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		p = c
		goto d
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		p = c
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	p = c
d:
	Q = 0
	R = p
	goto g
O:
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		goto P
	}
	aT = m.G16
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_GivenExceptionMatches(m, Z, aU)
	a = m.M
	if aV == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	aa = Fn1111(m, F)
	a = m.M
	if aa == 0 {
		goto p
	}
	h = aa
	goto h
Q:
	if g == 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < X {
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Y
	if Y != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
m:
	V = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[1])))
	F = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[2])))
	aP = *(*int32)(unsafe.Add(a, uint32(F)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aO, F, aP)
	a = m.M
	if k == 0 {
		goto O
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < W {
		h = k
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = W + 1
	h = k
	goto h
n:
	if l2 != 1 {
		goto v
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < U {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = U + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	E = s
	goto m
o:
	D = 0
	aJ = m.G1
	aK = Fn1160(m, l3, l1+l2<<2, b+56, D, b+52, l2, B, aJ+58676, D)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aK < D {
		goto Q
	}
	if l2 != 0 {
		E = g
		goto m
	}
	if g != 0 {
		E = g
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 58676
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 104833
	aL = m.G12
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, r+104287, b+32)
	a = m.M
	goto a
u:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	goto o
f:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		j = e
		goto c
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		j = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = e
	goto c
s:
	if 1073741823 < H {
		c = v
		goto i
	}
	ag = H + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		c = v
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = v
	goto i
w:
	aX = m.G28
	if G != aX {
		goto T
	}
	aY = m.G28
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+44))
	a0 = m.T0[aZ].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	u = a0
t:
	if u != 0 {
		goto U
	}
	Q = d
	R = 0
	goto g
x:
	af = ae + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	H = af
	v = d
	goto s
T:
	a1 = m.G29
	if G == a1 {
		a2 = m.G29
		a3 = *(*int32)(unsafe.Add(a, uint32(a2)+44))
		a4 = m.T0[a3].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		u = a4
		goto t
	}
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[5])))
	a7 = m.Env.PyObject_Format(m, d, a6)
	a = m.M
	u = a7
	goto t
U:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	H = a8
	v = u
	goto s
y:
	J = aj
	goto z
A:
	bb = *(*int32)(unsafe.Add(a, uint32(e)+28))
	w = bb
	goto D
B:
	am = 20
	goto C
e:
	bi = m.G1
	bj = m.G30
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	m.Env.PyErr_SetString(m, bk, bi+47128)
	a = m.M
	goto l
E:
	bc = *(*int32)(unsafe.Add(a, uint32(n)+28))
	ao = bc
	goto H
F:
	an = 20
	goto G
I:
	N = 0
	bd = m.Env.PyUnicode_CopyCharacters(m, e, N, n, N, f)
	a = m.M
	if bd < N {
		goto l
	}
	goto j
r:
	z = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if z == 0 {
		goto f
	}
	if x-z < y {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if P&32 == 0 {
		goto V
	}
	if P&64 != 0 {
		goto W
	}
	au = 28
X:
	av = l + au
Y:
	if int32(uint32(P)>>2)&7 == K {
		goto Z
	}
	aw = 0
	bh = m.Env.PyUnicode_CopyCharacters(m, e, y, l, aw, z)
	a = m.M
	if bh < aw {
		goto l
	}
	goto f
J:
	be = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ar = be
	goto M
K:
	aq = 20
	goto L
k:
	y = o + f
	goto r
N:
	at = o << (uint(i) % 32)
	if at == 0 {
		goto k
	}
	base.MemoryCopy(m, int32(int64(w)+int64(f<<(uint(i)%32))), ar, at)
	goto k
V:
	bg = *(*int32)(unsafe.Add(a, uint32(l)+28))
	av = bg
	goto Y
W:
	au = 20
	goto X
Z:
	ax = z << (uint(i) % 32)
	if ax == 0 {
		goto f
	}
	base.MemoryCopy(m, int32(int64(w)+int64(y<<(uint(i)%32))), av, ax)
	goto f
}
func Fn2017(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, ay, b, az, z, A, K, B, aA, aB, l, r, aC, aD, aE, s int32
	var L, k, aF, N, aG, O, aH, t, aI, aJ, aK, P, Q, aL, n, o int32
	var d, R, S, T, C, aM, U, V, aN, aO, aP, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, u, aY, v, D, W, c, aZ, X, a0, Y, a1, a2, f int32
	var Z, a3, aa, a4, ab, a5, a6, E, ac, a7, a8, a9, ba, F, ad, e int32
	var ae, af, G, bb, ag, ah, bc, bd, be, bf, bg, bh, bi, bj, bk, bl int32
	var bm, w, bn, x, H, ai, g, aj, bo, bp, ak, bq, br, I, al, am int32
	var an, ao, ap, aq, ar, as, at, h, i, j, au, p, y, av, aw, ax int32
	var q int32
	var bs int64
	_, _ = aE, aK
	J = 0
	ay = m.G0
	b = ay - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	az = m.G1
	bs = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bs
	if l3 == J {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto b
	}
	if z == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 87816
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 104833
	aI = m.G12
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, t+104287, b)
	a = m.M
b:
	ax = m.G1
	Fn1817(m, ax+87163, 409, ax+1609)
	a = m.M
	q = 0
c:
	m.G0 = b + 80
	return q
i:
	o = 0
	if n == o {
		h = o
		i = o
		j = o
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	d = Fn1810(m, n, b+64|4, -2147483648, 0)
	a = m.M
	if d != 0 {
		goto u
	}
	R = 0
	h = n
	i = R
	j = R
a:
	Fn1787(m, h)
	a = m.M
	Fn1787(m, i)
	a = m.M
	Fn1787(m, j)
	a = m.M
	au = m.G1
	Fn1817(m, au+87163, 410, au+1609)
	a = m.M
	p = o
v:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		q = p
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < av {
		q = p
		goto c
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aw
	if aw != 0 {
		q = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	q = p
	goto c
w:
	aL = m.Env.PyObject_GetAttr(m, k, N)
	a = m.M
	n = aL
	goto i
x:
	if l == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < P {
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Q
	if Q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
d:
	aF = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[7])))
	aG = *(*int32)(unsafe.Add(a, uint32(k)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aG)+72))
	if O == 0 {
		goto w
	}
	aH = m.T0[O].(func(*base.Module, int32, int32) int32)(m, k, N)
	a = m.M
	n = aH
	goto i
g:
	if l2 != 1 {
		goto t
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < L {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = L + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	k = s
	goto d
h:
	B = 0
	aA = m.G1
	aB = Fn1956(m, l3, l1+l2<<2, b+64, B, b+60, l2, z, aA+87816, B)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aB < B {
		goto x
	}
	if l2 != 0 {
		k = l
		goto d
	}
	if l != 0 {
		k = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 87816
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 104833
	aC = m.G12
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, r+104287, b+32)
	a = m.M
	goto b
s:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < K {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = K + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	goto h
u:
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < S {
		goto j
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = T
	if T != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	C = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aM = m.G27
	if C != aM {
		goto A
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if U <= 1073741823 {
		goto B
	}
	c = d
e:
	aZ = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[9])))
	a0 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if Y == 0 {
		goto C
	}
	a1 = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, k, X)
	a = m.M
	f = a1
D:
	if f != 0 {
		goto E
	}
	Z = 0
	h = c
	i = Z
	j = Z
	goto a
k:
	if 1073741823 < D {
		c = v
		goto e
	}
	W = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		c = v
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = v
	goto e
A:
	aN = m.G28
	if C != aN {
		goto F
	}
	aO = m.G28
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+44))
	aQ = m.T0[aP].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	u = aQ
l:
	if u != 0 {
		goto G
	}
	h = 0
	i = d
	j = 0
	goto a
B:
	V = U + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	v = d
	D = V
	goto k
F:
	aR = m.G29
	if C == aR {
		aS = m.G29
		aT = *(*int32)(unsafe.Add(a, uint32(aS)+44))
		aU = m.T0[aT].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		u = aU
		goto l
	}
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[8])))
	aX = m.Env.PyObject_Format(m, d, aW)
	a = m.M
	u = aX
	goto l
G:
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	v = u
	D = aY
	goto k
C:
	a2 = m.Env.PyObject_GetAttr(m, k, X)
	a = m.M
	f = a2
	goto D
E:
	a3 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[10])))
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(a4)+64))
	if ab == 0 {
		goto H
	}
	a5 = m.G1
	a6 = m.Env.Py_EnterRecursiveCall(m, a5+11065)
	a = m.M
	if a6 == 0 {
		goto I
	}
	h = c
	i = f
	j = 0
	goto a
m:
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto n
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if af != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	G = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bb = m.G27
	if G != bb {
		goto J
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if ag <= 1073741823 {
		goto K
	}
	g = e
f:
	aj = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ak = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	bq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	br = *(*int32)(unsafe.Add(a, uint32(g)+8))
	I = 2
	al = *(*int32)(unsafe.Add(a, uint32(g)+16))
	am = 25
	an = 31
	ao = 7
	ap = Fn1960(m, b+64, 4, bq+br+I, al<<(uint(am)%32)>>(uint(an)%32)+int32(uint32(al)>>(uint(I)%32))&ao|(ak<<(uint(am)%32)>>(uint(an)%32)+int32(uint32(ak)>>(uint(I)%32))&ao))
	a = m.M
	if ap != 0 {
		goto L
	}
	h = c
	i = g
	j = 0
	goto a
H:
	F = 0
	ad = m.Env.PyObject_Call(m, f, aa, F)
	a = m.M
	if ad == F {
		h = c
		i = f
		j = F
		goto a
	}
	e = ad
	goto m
I:
	E = 0
	ac = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, f, aa, E)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ac != 0 {
		e = ac
		goto m
	}
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 != 0 {
		h = c
		i = f
		j = E
		goto a
	}
	a8 = m.G1
	a9 = m.G19
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	m.Env.PyErr_SetString(m, ba, a8+43629)
	a = m.M
	h = c
	i = f
	j = E
	goto a
o:
	if 1073741823 < H {
		g = x
		goto f
	}
	ai = H + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		g = x
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = x
	goto f
J:
	bc = m.G28
	if G != bc {
		goto M
	}
	bd = m.G28
	be = *(*int32)(unsafe.Add(a, uint32(bd)+44))
	bf = m.T0[be].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	w = bf
p:
	if w != 0 {
		goto N
	}
	h = c
	i = 0
	j = e
	goto a
K:
	ah = ag + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	x = e
	H = ah
	goto o
M:
	bg = m.G29
	if G == bg {
		bh = m.G29
		bi = *(*int32)(unsafe.Add(a, uint32(bh)+44))
		bj = m.T0[bi].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		w = bj
		goto p
	}
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[8])))
	bm = m.Env.PyObject_Format(m, e, bl)
	a = m.M
	w = bm
	goto p
N:
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	x = w
	H = bn
	goto o
L:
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
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < as {
		goto r
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = at
	if at != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	p = ap
	goto v
}
func Fn2039(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var az, b, F, aA, n, G, t, H, u, I, v, aB, aC, w, J, x int32
	var K, o, aD, aE, aF, y, aG, aH, L, z, A, N, aI, O, P, B int32
	var h, i, aJ, aK, aL, aM, Q, aN, R, j, c, aO, S, aP, aQ, e int32
	var T, aR, aS, f, U, C, V, W, X, Y, aT, aU, d, Z, aa, aV int32
	var aW, aX, aY, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an int32
	var ao, D, aZ, p, E, ap, g, aq, ar, as, at, k, q, a0, a1, a2 int32
	var r, au, av, s, aw, ax, ay, l int32
	var a3 int64
	_, _ = aF, a2
	az = m.G0
	b = az - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	F = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aA
	a3 = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a3
	if l3 == 0 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto j
	}
	G = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto k
	case 2:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 7755
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 21920
	aD = m.G12
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, o+104287, b)
	a = m.M
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aw {
		goto g
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ax
	if ax != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	ay = m.G1
	Fn1817(m, ay+7726, 514, ay+1609)
	a = m.M
	l = 0
d:
	m.G0 = b + 80
	return l
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < au {
		goto c
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = av
	if av != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 7755
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 21920
	a0 = m.G12
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, q+104287, b+32)
	a = m.M
	goto b
x:
	k = h + 2
	goto a
y:
	k = h + 3
	goto a
e:
	aN = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[15])))
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aO)+72))
	if S == 0 {
		goto z
	}
	aP = m.T0[S].(func(*base.Module, int32, int32) int32)(m, c, R)
	a = m.M
	e = aP
A:
	if e == 0 {
		goto l
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = T + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	f = m.Env.PyObject_VectorcallMethod(m, aS, b+56, int32(-2147483646), int32(0))
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		goto h
	}
	C = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		W = C
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < V {
		goto h
	}
	W = V
C:
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	if f == 0 {
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Y + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	d = m.Env.PyObject_VectorcallMethod(m, aU, b+56, int32(-2147483646), int32(0))
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto m
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if d == 0 {
		goto E
	}
	aV = m.G9
	if d == aV {
		goto n
	}
	aW = m.G10
	if d == aW {
		goto n
	}
	aX = m.G5
	if d != aX {
		goto F
	}
n:
	aY = m.G9
	ac = base.B2i32(d == aY)
G:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto o
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	if ac != 0 {
		goto H
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if af <= 1073741823 {
		goto I
	}
	g = f
f:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto p
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if j == 0 {
		l = g
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < as {
		l = g
		goto d
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = at
	if at != 0 {
		l = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = g
	goto d
q:
	L = (2 - l2) & 3
	if L == 0 {
		B = l2
		goto J
	}
	z = l2
	A = b + 72 + l2<<2
	N = L
K:
	aI = *(*int32)(unsafe.Add(a, uint32(A)))
	if aI == 0 {
		k = z
		goto a
	}
	O = z + 1
	P = N + -1
	if P != 0 {
		z = O
		A = A + 4
		N = P
		goto K
	}
	B = O
J:
	if uint32(l2+1) < 3 {
		goto e
	}
	h = B
	i = b + 72 + B<<2
L:
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if aJ == 0 {
		k = h
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aK != 0 {
		goto M
	}
	k = h + 1
	goto a
u:
	y = 0
	aG = m.G1
	aH = Fn1956(m, l3, G, b+56, y, b+72, l2, n, aG+7755, y)
	a = m.M
	if aH < y {
		goto b
	}
	goto q
j:
	if l2 != 2 {
		goto w
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto e
k:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < I {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = I + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	v = 0
	aB = m.G1
	aC = Fn1956(m, l3, G, b+56, v, b+72, l2, n, aB+7755, v)
	a = m.M
	if aC < v {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto q
v:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < H {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = H + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto k
M:
	aL = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aL == 0 {
		goto x
	}
	aM = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aM == 0 {
		goto y
	}
	Q = h + 4
	if Q != 2 {
		h = Q
		i = i + 16
		goto L
	}
	goto e
z:
	aQ = m.Env.PyObject_GetAttr(m, c, R)
	a = m.M
	e = aQ
	goto A
r:
	if 1073741823 < E {
		g = p
		goto f
	}
	ap = E + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	if ap != 0 {
		g = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = p
	goto f
i:
	aZ = *(*int32)(unsafe.Add(a, uint32(f)))
	p = D
	E = aZ
	goto r
s:
	D = 0
	goto i
E:
	ao = m.G1
	Fn1817(m, ao+7726, 521, ao+1609)
	a = m.M
	goto s
l:
	an = m.G1
	Fn1817(m, an+7726, 520, an+1609)
	a = m.M
	g = 0
	goto f
R:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto t
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	am = m.G1
	Fn1817(m, am+7726, 521, am+1609)
	a = m.M
	goto s
F:
	ab = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if ab < 0 {
		goto R
	}
	ac = ab
	goto G
H:
	ah = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ai {
		D = ah
		goto i
	}
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai + 1
	D = aj
	goto i
I:
	ag = af + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	p = f
	E = ag
	goto r
}
func Fn2278(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, aH, b, aI, x, y, I, aJ, aK, j, r, aL, aM, aN, s, J int32
	var c, aO, aP, K, t, aQ, aR, aS, L, N, O, aT, z, aU, l, P int32
	var Q, aV, aW, aX, R, f, aY, aZ, A, B, S, T, U, V, W, n int32
	var k, X, e, Y, Z, aa, ab, ac, a0, a1, a2, a3, ad, ae, af, ag int32
	var a4, a5, ah, ai, u, a6, a7, g, a8, aj, a9, ak, ba, bb, h, v int32
	var al, bc, bd, C, D, am, an, ao, ap, aq, o, E, ar, p, as, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, F, G, d, aD, i, w, aE int32
	var aF, aG, q int32
	var be int64
	_, _ = aN, aS
	H = 0
	aH = m.G0
	b = aH - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	aI = m.G1
	be = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = be
	if l3 == H {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto b
	}
	if x == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 29849
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 104833
	aQ = m.G12
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, t+104287, b)
	a = m.M
b:
	aG = m.G1
	Fn2089(m, aG+29826, 271, aG+1200)
	a = m.M
	q = 0
d:
	m.G0 = b + 64
	return q
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if w == 0 {
		q = i
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aE {
		q = i
		goto d
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aF
	if aF != 0 {
		q = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	q = i
	goto d
u:
	O = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[19])))
	z = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[20])))
	aU = *(*int32)(unsafe.Add(a, uint32(z)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aT, z, aU)
	a = m.M
	if l == 0 {
		goto v
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < P {
		f = l
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = P + 1
	f = l
j:
	aY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aZ = m.G21
	if aY == aZ {
		goto w
	}
	W = b + 60
	n = f
	k = 0
	X = -2147483647
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	e = Fn2085(m, n, W, X)
	a = m.M
	if k == 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Y {
		goto e
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Z
	if Z != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
e:
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto k
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	ac = 274
	if e == 0 {
		d = ac
		goto a
	}
	a0 = m.G9
	if e == a0 {
		goto l
	}
	a1 = m.G10
	if e == a1 {
		goto l
	}
	a2 = m.G5
	if e != a2 {
		goto y
	}
l:
	a3 = m.G9
	ae = base.B2i32(e == a3)
z:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		goto m
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if ae == 0 {
		goto A
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a5 = m.G31
	if a4 != a5 {
		goto B
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		i = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ah + 1
	i = c
	goto c
C:
	if j == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < L {
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = N
	if N != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
f:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+87)))
	if aP&4 == 0 {
		goto u
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		i = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 1
	i = c
	goto c
h:
	if l2 != 1 {
		goto t
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < J {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = J + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	c = s
	goto f
i:
	aJ = m.G1
	aK = Fn2217(m, l3, l1+l2<<2, b+56, b+52, l2, x, aJ+29849)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aK < 0 {
		goto C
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
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 29849
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 104833
	aL = m.G12
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, r+104287, b+32)
	a = m.M
	goto b
s:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < I {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = I + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	goto i
a:
	aD = m.G1
	Fn2089(m, aD+29826, d, aD+1200)
	a = m.M
	i = 0
	goto c
v:
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q == 0 {
		goto n
	}
	aV = m.G16
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_GivenExceptionMatches(m, Q, aW)
	a = m.M
	if aX != 0 {
		goto F
	}
	d = 274
	goto a
n:
	R = Fn2092(m, z)
	a = m.M
	if R != 0 {
		f = R
		goto j
	}
	d = 274
	goto a
F:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
w:
	A = *(*int32)(unsafe.Add(a, uint32(f)+8))
	B = *(*int32)(unsafe.Add(a, uint32(f)+12))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
G:
	T = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < T {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = T + 1
H:
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < U {
		goto o
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = V
	if V != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	W = b + 56
	n = A
	k = B
	X = 2
	goto x
g:
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	d = G
	goto a
I:
	if 1073741823 < v {
		d = u
		goto a
	}
	aB = v + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aB
	aC = 277
	if aB != 0 {
		d = aC
		goto a
	}
	F = g
	G = aC
	goto g
J:
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		d = ac
		goto a
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	aA = 274
	if az == 0 {
		F = e
		G = aA
		goto g
	}
	d = aA
	goto a
y:
	ad = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if ad < 0 {
		goto J
	}
	ae = ad
	goto z
A:
	u = 277
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[21])))
	g = Fn2082(m, a7)
	a = m.M
	if g == 0 {
		d = u
		goto a
	}
	a8 = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[22])))
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(a9)+72))
	if ak == 0 {
		goto K
	}
	ba = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, g, aj)
	a = m.M
	h = ba
L:
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		goto I
	}
	if 1073741823 < v {
		goto p
	}
	al = v + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	if al != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	bc = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bd = m.G21
	if bc == bd {
		goto M
	}
	aq = b + 60
	o = h
	E = 0
	ar = -2147483648
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	p = Fn2085(m, o, aq, ar)
	a = m.M
	Fn2065(m, E)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < as {
		goto q
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = at
	if at != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	if p == 0 {
		d = u
		goto a
	}
	au = 0
	Fn2126(m, p, au, au)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < av {
		d = u
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aw
	ax = 277
	if aw == 0 {
		F = p
		G = ax
		goto g
	}
	d = ax
	goto a
B:
	ai = m.Env.PySequence_Tuple(m, c)
	a = m.M
	if ai != 0 {
		i = ai
		goto c
	}
	d = 275
	goto a
K:
	bb = m.Env.PyObject_GetAttr(m, g, aj)
	a = m.M
	h = bb
	goto L
M:
	C = *(*int32)(unsafe.Add(a, uint32(h)+8))
	D = *(*int32)(unsafe.Add(a, uint32(h)+12))
	am = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < am {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = am + 1
O:
	an = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < an {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = an + 1
P:
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ao {
		goto r
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	if ap != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	aq = b + 56
	o = C
	E = D
	ar = 1
	goto N
}
func Fn2279(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, aH, b, aI, x, y, I, aJ, aK, i, r, aL, aM, aN, s, J int32
	var e, K, aO, aP, aQ, L, t, aR, aS, aT, N, O, P, aU, z, aV int32
	var l, Q, R, aW, aX, aY, S, f, aZ, a0, A, B, T, U, V, W int32
	var X, n, k, Y, d, Z, aa, ab, ac, ad, a1, a2, a3, a4, ae, af int32
	var ag, ah, ai, u, a5, a6, g, a7, aj, a8, ak, a9, ba, h, v, al int32
	var bb, bc, C, D, am, an, ao, ap, aq, o, E, ar, p, as, at, au int32
	var av, aw, ax, ay, az, aA, aB, aC, F, G, c, aD, j, w, aE, aF int32
	var aG, q int32
	var bd int64
	_, _ = aN, aT
	H = 0
	aH = m.G0
	b = aH - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	aI = m.G1
	bd = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bd
	if l3 == H {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto b
	}
	if x == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 27392
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 104833
	aR = m.G12
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, t+104287, b)
	a = m.M
b:
	aG = m.G1
	Fn2089(m, aG+27369, 280, aG+1200)
	a = m.M
	q = 0
c:
	m.G0 = b + 64
	return q
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if w == 0 {
		q = j
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aE {
		q = j
		goto c
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aF
	if aF != 0 {
		q = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	q = j
	goto c
u:
	P = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[19])))
	z = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[20])))
	aV = *(*int32)(unsafe.Add(a, uint32(z)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aU, z, aV)
	a = m.M
	if l == 0 {
		goto v
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		f = l
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = Q + 1
	f = l
j:
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a0 = m.G21
	if aZ == a0 {
		goto w
	}
	X = b + 60
	n = f
	k = 0
	Y = -2147483647
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	d = Fn2085(m, n, X, Y)
	a = m.M
	if k == 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Z {
		goto e
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aa
	if aa != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
e:
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ab {
		goto k
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ac
	if ac != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	ad = 283
	if d == 0 {
		c = ad
		goto a
	}
	a1 = m.G9
	if d == a1 {
		goto l
	}
	a2 = m.G10
	if d == a2 {
		goto l
	}
	a3 = m.G5
	if d != a3 {
		goto y
	}
l:
	a4 = m.G9
	af = base.B2i32(d == a4)
z:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto m
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	if af == 0 {
		goto A
	}
	ai = m.Env.PySet_New(m, e)
	a = m.M
	if ai != 0 {
		j = ai
		goto d
	}
	c = 284
a:
	aD = m.G1
	Fn2089(m, aD+27369, c, aD+1200)
	a = m.M
	j = 0
	goto d
B:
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
	K = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aO = m.G14
	if K == aO {
		goto C
	}
	aP = m.G14
	aQ = m.Env.PyType_IsSubtype(m, K, aP)
	a = m.M
	if aQ == 0 {
		goto u
	}
C:
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < L {
		j = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = L + 1
	j = e
	goto d
h:
	if l2 != 1 {
		goto t
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < J {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = J + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	e = s
	goto f
i:
	aJ = m.G1
	aK = Fn2217(m, l3, l1+l2<<2, b+56, b+52, l2, x, aJ+27392)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aK < 0 {
		goto B
	}
	if l2 != 0 {
		e = i
		goto f
	}
	if i != 0 {
		e = i
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 27392
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 104833
	aL = m.G12
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, r+104287, b+32)
	a = m.M
	goto b
s:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < I {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = I + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	goto i
v:
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R == 0 {
		goto n
	}
	aW = m.G16
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_GivenExceptionMatches(m, R, aX)
	a = m.M
	if aY != 0 {
		goto F
	}
	c = 283
	goto a
n:
	S = Fn2092(m, z)
	a = m.M
	if S != 0 {
		f = S
		goto j
	}
	c = 283
	goto a
F:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
w:
	A = *(*int32)(unsafe.Add(a, uint32(f)+8))
	B = *(*int32)(unsafe.Add(a, uint32(f)+12))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
G:
	U = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < U {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = U + 1
H:
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		goto o
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	if W != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	X = b + 56
	n = A
	k = B
	Y = 2
	goto x
g:
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	c = G
	goto a
I:
	if 1073741823 < v {
		c = u
		goto a
	}
	aB = v + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aB
	aC = 286
	if aB != 0 {
		c = aC
		goto a
	}
	F = g
	G = aC
	goto g
J:
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ay {
		c = ad
		goto a
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	aA = 283
	if az == 0 {
		F = d
		G = aA
		goto g
	}
	c = aA
	goto a
y:
	ae = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if ae < 0 {
		goto J
	}
	af = ae
	goto z
A:
	u = 286
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[21])))
	g = Fn2082(m, a6)
	a = m.M
	if g == 0 {
		c = u
		goto a
	}
	a7 = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[23])))
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(a8)+72))
	if ak == 0 {
		goto K
	}
	a9 = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, g, aj)
	a = m.M
	h = a9
L:
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		goto I
	}
	if 1073741823 < v {
		goto p
	}
	al = v + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	if al != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	bb = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bc = m.G21
	if bb == bc {
		goto M
	}
	aq = b + 60
	o = h
	E = 0
	ar = -2147483648
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	p = Fn2085(m, o, aq, ar)
	a = m.M
	Fn2065(m, E)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < as {
		goto q
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = at
	if at != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	if p == 0 {
		c = u
		goto a
	}
	au = 0
	Fn2126(m, p, au, au)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < av {
		c = u
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aw
	ax = 286
	if aw == 0 {
		F = p
		G = ax
		goto g
	}
	c = ax
	goto a
K:
	ba = m.Env.PyObject_GetAttr(m, g, aj)
	a = m.M
	h = ba
	goto L
M:
	C = *(*int32)(unsafe.Add(a, uint32(h)+8))
	D = *(*int32)(unsafe.Add(a, uint32(h)+12))
	am = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < am {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = am + 1
O:
	an = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < an {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = an + 1
P:
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ao {
		goto r
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	if ap != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	aq = b + 56
	o = C
	E = D
	ar = 1
	goto N
}
func Fn2280(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, aI, b, aJ, x, y, I, aK, aL, j, r, aM, aN, aO, s, J int32
	var c, K, aP, aQ, aR, L, t, aS, aT, aU, N, O, P, aV, z, aW int32
	var l, Q, R, aX, aY, aZ, S, f, a0, a1, A, B, T, U, V, W int32
	var X, n, k, Y, e, Z, aa, ab, ac, ad, a2, a3, a4, a5, ae, af int32
	var ag, ah, a6, a7, ai, aj, u, a8, a9, g, ba, ak, bb, al, bc, bd int32
	var h, v, am, be, bf, C, D, an, ao, ap, aq, ar, o, E, as, p int32
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, F, G, d, aE, i int32
	var w, aF, aG, aH, q int32
	var bg int64
	_, _ = aO, aU
	H = 0
	aI = m.G0
	b = aI - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	aJ = m.G1
	bg = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bg
	if l3 == H {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto b
	}
	if x == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 27349
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 104833
	aS = m.G12
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, t+104287, b)
	a = m.M
b:
	aH = m.G1
	Fn2089(m, aH+27326, 289, aH+1200)
	a = m.M
	q = 0
d:
	m.G0 = b + 64
	return q
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if w == 0 {
		q = i
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aF {
		q = i
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aG
	if aG != 0 {
		q = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	q = i
	goto d
u:
	P = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[19])))
	z = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[20])))
	aW = *(*int32)(unsafe.Add(a, uint32(z)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aV, z, aW)
	a = m.M
	if l == 0 {
		goto v
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		f = l
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = Q + 1
	f = l
j:
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a1 = m.G21
	if a0 == a1 {
		goto w
	}
	X = b + 60
	n = f
	k = 0
	Y = -2147483647
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	e = Fn2085(m, n, X, Y)
	a = m.M
	if k == 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Z {
		goto e
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aa
	if aa != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
e:
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ab {
		goto k
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ac
	if ac != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	ad = 292
	if e == 0 {
		d = ad
		goto a
	}
	a2 = m.G9
	if e == a2 {
		goto l
	}
	a3 = m.G10
	if e == a3 {
		goto l
	}
	a4 = m.G5
	if e != a4 {
		goto y
	}
l:
	a5 = m.G9
	af = base.B2i32(e == a5)
z:
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		goto m
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	if ah != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if af == 0 {
		goto A
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a7 = m.G39
	if a6 != a7 {
		goto B
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		i = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ai + 1
	i = c
	goto c
C:
	if j == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
f:
	K = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aP = m.G39
	if K == aP {
		goto D
	}
	aQ = m.G39
	aR = m.Env.PyType_IsSubtype(m, K, aQ)
	a = m.M
	if aR == 0 {
		goto u
	}
D:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		i = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
	i = c
	goto c
h:
	if l2 != 1 {
		goto t
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < J {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = J + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	c = s
	goto f
i:
	aK = m.G1
	aL = Fn2217(m, l3, l1+l2<<2, b+56, b+52, l2, x, aK+27349)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aL < 0 {
		goto C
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
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 27349
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 104833
	aM = m.G12
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, r+104287, b+32)
	a = m.M
	goto b
s:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < I {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = I + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	goto i
a:
	aE = m.G1
	Fn2089(m, aE+27326, d, aE+1200)
	a = m.M
	i = 0
	goto c
v:
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R == 0 {
		goto n
	}
	aX = m.G16
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_GivenExceptionMatches(m, R, aY)
	a = m.M
	if aZ != 0 {
		goto G
	}
	d = 292
	goto a
n:
	S = Fn2092(m, z)
	a = m.M
	if S != 0 {
		f = S
		goto j
	}
	d = 292
	goto a
G:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
w:
	A = *(*int32)(unsafe.Add(a, uint32(f)+8))
	B = *(*int32)(unsafe.Add(a, uint32(f)+12))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
H:
	U = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < U {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = U + 1
I:
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		goto o
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	if W != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	X = b + 56
	n = A
	k = B
	Y = 2
	goto x
g:
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	d = G
	goto a
J:
	if 1073741823 < v {
		d = u
		goto a
	}
	aC = v + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aC
	aD = 295
	if aC != 0 {
		d = aD
		goto a
	}
	F = g
	G = aD
	goto g
K:
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		d = ad
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	aB = 292
	if aA == 0 {
		F = e
		G = aB
		goto g
	}
	d = aB
	goto a
y:
	ae = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if ae < 0 {
		goto K
	}
	af = ae
	goto z
A:
	u = 295
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[21])))
	g = Fn2082(m, a9)
	a = m.M
	if g == 0 {
		d = u
		goto a
	}
	ba = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[24])))
	bb = *(*int32)(unsafe.Add(a, uint32(g)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bb)+72))
	if al == 0 {
		goto L
	}
	bc = m.T0[al].(func(*base.Module, int32, int32) int32)(m, g, ak)
	a = m.M
	h = bc
M:
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		goto J
	}
	if 1073741823 < v {
		goto p
	}
	am = v + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	if am != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	be = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bf = m.G21
	if be == bf {
		goto N
	}
	ar = b + 60
	o = h
	E = 0
	as = -2147483648
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	p = Fn2085(m, o, ar, as)
	a = m.M
	Fn2065(m, E)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < at {
		goto q
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = au
	if au != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	if p == 0 {
		d = u
		goto a
	}
	av = 0
	Fn2126(m, p, av, av)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aw {
		d = u
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ax
	ay = 295
	if ax == 0 {
		F = p
		G = ay
		goto g
	}
	d = ay
	goto a
B:
	aj = m.Env.PyFrozenSet_New(m, c)
	a = m.M
	if aj != 0 {
		i = aj
		goto c
	}
	d = 293
	goto a
L:
	bd = m.Env.PyObject_GetAttr(m, g, ak)
	a = m.M
	h = bd
	goto M
N:
	C = *(*int32)(unsafe.Add(a, uint32(h)+8))
	D = *(*int32)(unsafe.Add(a, uint32(h)+12))
	an = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < an {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = an + 1
P:
	ao = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ao {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ao + 1
Q:
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ap {
		goto r
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aq
	if aq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	ar = b + 56
	o = C
	E = D
	as = 1
	goto O
}
func Fn2295(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, aK, b, aL, B, C, K, aM, aN, h, t, aO, aP, aQ, u, L int32
	var d, N, aR, D, aS, o, O, v, aT, aU, aV, P, Q, R, aW, aX int32
	var aY, S, T, g, U, w, V, W, X, Y, aZ, E, a0, p, Z, aa int32
	var a1, a2, a3, ab, ac, ad, e, a4, ae, a5, af, a6, a7, f, x, ag int32
	var a8, a9, k, i, ah, ai, aj, ak, ba, al, F, bb, am, j, an, q int32
	var r, ao, ap, s, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB int32
	var aC, aD, aE, l, aF, aG, aH, y, z, c, aI, G, bc, A, H, I int32
	var aJ, n int32
	var bd int64
	_, _ = aQ, aV
	J = 0
	aK = m.G0
	b = aK - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	aL = m.G1
	bd = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bd
	if l3 == J {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto b
	}
	if B == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 28548
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 104833
	aT = m.G12
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, v+104287, b)
	a = m.M
b:
	T = m.G1
	Fn2089(m, T+28525, 467, T+1200)
	a = m.M
	n = 0
c:
	m.G0 = b + 64
	return n
l:
	if 1073741823 < I {
		n = A
		goto c
	}
	aJ = I + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aJ
	if aJ != 0 {
		n = A
		goto c
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	n = A
	goto c
a:
	aI = m.G1
	Fn2089(m, aI+28525, c, aI+1200)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if G != 0 {
		goto v
	}
	n = 0
	goto c
f:
	U = m.Env.PyObject_IsInstance(m, d, g)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if U == -1 {
		goto w
	}
	if 1073741823 < w {
		goto m
	}
	V = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	if V != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	if U == 0 {
		goto x
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		n = d
		goto c
	}
	X = W + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	A = d
	H = d
	I = X
	goto l
y:
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R == 0 {
		goto n
	}
	aW = m.G16
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_GivenExceptionMatches(m, R, aX)
	a = m.M
	if aY != 0 {
		goto z
	}
	c = 468
	goto a
A:
	if h == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < P {
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	if Q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
g:
	N = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[19])))
	D = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[25])))
	aS = *(*int32)(unsafe.Add(a, uint32(D)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, aR, D, aS)
	a = m.M
	if o == 0 {
		goto y
	}
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < O {
		g = o
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = O + 1
	g = o
	goto f
j:
	if l2 != 1 {
		goto u
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < L {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = L + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	d = u
	goto g
k:
	aM = m.G1
	aN = Fn2217(m, l3, l1+l2<<2, b+56, b+52, l2, B, aM+28548)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aN < 0 {
		goto A
	}
	if l2 != 0 {
		d = h
		goto g
	}
	if h != 0 {
		d = h
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 28548
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 104833
	aO = m.G12
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, t+104287, b+32)
	a = m.M
	goto b
t:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < K {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = K + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	goto k
n:
	S = Fn2092(m, D)
	a = m.M
	if S != 0 {
		g = S
		goto f
	}
	c = 468
	goto a
z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
d:
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	c = y
	goto a
h:
	a4 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[26])))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	af = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if af == 0 {
		goto D
	}
	a6 = m.T0[af].(func(*base.Module, int32, int32) int32)(m, e, ae)
	a = m.M
	f = a6
E:
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto F
	}
	if 1073741823 < x {
		goto o
	}
	ag = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a9 = m.G21
	if a8 != a9 {
		goto G
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)+8))
	i = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ah + 1
H:
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ai {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ai + 1
I:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		goto p
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	ba = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[27])))
	if al == 0 {
		goto J
	}
	j = al
	an = b + 56
	q = k
	r = i
	ao = 1
K:
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ap + 1
L:
	s = m.Env.PyObject_Vectorcall(m, q, an, ao, j)
	a = m.M
	if r == 0 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aq {
		goto i
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ar
	if ar != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
i:
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < as {
		goto q
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = at
	if at != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	au = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < au {
		goto r
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = av
	if av != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
r:
	aw = 471
	if s == 0 {
		c = aw
		goto a
	}
	ax = 0
	Fn2126(m, s, ax, ax)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ay {
		c = aw
		goto a
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = az
	aA = 471
	if az == 0 {
		y = aA
		z = s
		goto d
	}
	c = aA
	goto a
w:
	if w <= 1073741823 {
		goto M
	}
	c = 468
	goto a
x:
	Y = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[19])))
	E = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[21])))
	a0 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, aZ, E, a0)
	a = m.M
	if p == 0 {
		goto N
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Z {
		e = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = Z + 1
	e = p
	goto h
N:
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto s
	}
	a1 = m.G16
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_GivenExceptionMatches(m, aa, a2)
	a = m.M
	if a3 != 0 {
		goto O
	}
	c = 471
	goto a
s:
	ab = Fn2092(m, E)
	a = m.M
	if ab != 0 {
		e = ab
		goto h
	}
	c = 471
	goto a
O:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
M:
	ac = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	ad = 468
	if ac == 0 {
		y = ad
		z = g
		goto d
	}
	c = ad
	goto a
D:
	a7 = m.Env.PyObject_GetAttr(m, e, ae)
	a = m.M
	f = a7
	goto E
e:
	aF = *(*int32)(unsafe.Add(a, uint32(l)))
	if aF <= 1073741823 {
		goto P
	}
	c = 471
	goto a
Q:
	l = f
	goto e
F:
	if x <= 1073741823 {
		goto R
	}
	c = 471
	goto a
J:
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if aB <= 1073741823 {
		goto S
	}
	l = k
	goto e
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	bb = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[27])))
	if am == F {
		goto Q
	}
	j = am
	an = b + 60
	q = f
	r = F
	ao = -2147483648
	goto K
S:
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aC
	if aC != 0 {
		l = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	l = k
	goto e
R:
	aD = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	aE = 471
	if aD == 0 {
		y = aE
		z = e
		goto d
	}
	c = aE
	goto a
P:
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aG
	aH = 471
	if aG != 0 {
		c = aH
		goto a
	}
	y = aH
	z = l
	goto d
v:
	bc = *(*int32)(unsafe.Add(a, uint32(G)))
	A = 0
	H = G
	I = bc
	goto l
}
func Fn2296(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, aK, b, aL, B, C, K, aM, aN, h, t, aO, aP, aQ, u, L int32
	var d, N, aR, D, aS, o, O, v, aT, aU, aV, P, Q, R, aW, aX int32
	var aY, S, T, g, U, w, V, W, X, Y, aZ, E, a0, p, Z, aa int32
	var a1, a2, a3, ab, ac, ad, e, a4, ae, a5, af, a6, a7, f, x, ag int32
	var a8, a9, k, i, ah, ai, aj, ak, ba, al, F, bb, am, j, an, q int32
	var r, ao, ap, s, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB int32
	var aC, aD, aE, l, aF, aG, aH, y, z, c, aI, G, bc, A, H, I int32
	var aJ, n int32
	var bd int64
	_, _ = aQ, aV
	J = 0
	aK = m.G0
	b = aK - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	aL = m.G1
	bd = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bd
	if l3 == J {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto b
	}
	if B == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 28506
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 104833
	aT = m.G12
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, v+104287, b)
	a = m.M
b:
	T = m.G1
	Fn2089(m, T+28483, 474, T+1200)
	a = m.M
	n = 0
c:
	m.G0 = b + 64
	return n
l:
	if 1073741823 < I {
		n = A
		goto c
	}
	aJ = I + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aJ
	if aJ != 0 {
		n = A
		goto c
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	n = A
	goto c
a:
	aI = m.G1
	Fn2089(m, aI+28483, c, aI+1200)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if G != 0 {
		goto v
	}
	n = 0
	goto c
f:
	U = m.Env.PyObject_IsInstance(m, d, g)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if U == -1 {
		goto w
	}
	if 1073741823 < w {
		goto m
	}
	V = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	if V != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	if U == 0 {
		goto x
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		n = d
		goto c
	}
	X = W + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	A = d
	H = d
	I = X
	goto l
y:
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R == 0 {
		goto n
	}
	aW = m.G16
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_GivenExceptionMatches(m, R, aX)
	a = m.M
	if aY != 0 {
		goto z
	}
	c = 475
	goto a
A:
	if h == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < P {
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	if Q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
g:
	N = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[19])))
	D = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[28])))
	aS = *(*int32)(unsafe.Add(a, uint32(D)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, aR, D, aS)
	a = m.M
	if o == 0 {
		goto y
	}
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < O {
		g = o
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = O + 1
	g = o
	goto f
j:
	if l2 != 1 {
		goto u
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < L {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = L + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	d = u
	goto g
k:
	aM = m.G1
	aN = Fn2217(m, l3, l1+l2<<2, b+56, b+52, l2, B, aM+28506)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aN < 0 {
		goto A
	}
	if l2 != 0 {
		d = h
		goto g
	}
	if h != 0 {
		d = h
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 28506
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 104833
	aO = m.G12
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, t+104287, b+32)
	a = m.M
	goto b
t:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < K {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = K + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	goto k
n:
	S = Fn2092(m, D)
	a = m.M
	if S != 0 {
		g = S
		goto f
	}
	c = 475
	goto a
z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
d:
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	c = y
	goto a
h:
	a4 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[29])))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	af = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if af == 0 {
		goto D
	}
	a6 = m.T0[af].(func(*base.Module, int32, int32) int32)(m, e, ae)
	a = m.M
	f = a6
E:
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto F
	}
	if 1073741823 < x {
		goto o
	}
	ag = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a9 = m.G21
	if a8 != a9 {
		goto G
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)+8))
	i = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ah + 1
H:
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ai {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ai + 1
I:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		goto p
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	ba = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[27])))
	if al == 0 {
		goto J
	}
	j = al
	an = b + 56
	q = k
	r = i
	ao = 1
K:
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ap + 1
L:
	s = m.Env.PyObject_Vectorcall(m, q, an, ao, j)
	a = m.M
	if r == 0 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aq {
		goto i
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ar
	if ar != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
i:
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < as {
		goto q
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = at
	if at != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	au = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < au {
		goto r
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = av
	if av != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
r:
	aw = 478
	if s == 0 {
		c = aw
		goto a
	}
	ax = 0
	Fn2126(m, s, ax, ax)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ay {
		c = aw
		goto a
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = az
	aA = 478
	if az == 0 {
		y = aA
		z = s
		goto d
	}
	c = aA
	goto a
w:
	if w <= 1073741823 {
		goto M
	}
	c = 475
	goto a
x:
	Y = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[19])))
	E = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[21])))
	a0 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, aZ, E, a0)
	a = m.M
	if p == 0 {
		goto N
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Z {
		e = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = Z + 1
	e = p
	goto h
N:
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto s
	}
	a1 = m.G16
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_GivenExceptionMatches(m, aa, a2)
	a = m.M
	if a3 != 0 {
		goto O
	}
	c = 478
	goto a
s:
	ab = Fn2092(m, E)
	a = m.M
	if ab != 0 {
		e = ab
		goto h
	}
	c = 478
	goto a
O:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
M:
	ac = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	ad = 475
	if ac == 0 {
		y = ad
		z = g
		goto d
	}
	c = ad
	goto a
D:
	a7 = m.Env.PyObject_GetAttr(m, e, ae)
	a = m.M
	f = a7
	goto E
e:
	aF = *(*int32)(unsafe.Add(a, uint32(l)))
	if aF <= 1073741823 {
		goto P
	}
	c = 478
	goto a
Q:
	l = f
	goto e
F:
	if x <= 1073741823 {
		goto R
	}
	c = 478
	goto a
J:
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if aB <= 1073741823 {
		goto S
	}
	l = k
	goto e
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	bb = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[27])))
	if am == F {
		goto Q
	}
	j = am
	an = b + 60
	q = f
	r = F
	ao = -2147483648
	goto K
S:
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aC
	if aC != 0 {
		l = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	l = k
	goto e
R:
	aD = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	aE = 478
	if aD == 0 {
		y = aE
		z = e
		goto d
	}
	c = aE
	goto a
P:
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aG
	aH = 478
	if aG != 0 {
		c = aH
		goto a
	}
	y = aH
	z = l
	goto d
v:
	bc = *(*int32)(unsafe.Add(a, uint32(G)))
	A = 0
	H = G
	I = bc
	goto l
}
func Fn2305(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, aG, b, aH, z, A, L, aI, aJ, h, r, aK, aL, aM, s, N int32
	var g, B, f, O, aN, aO, aP, t, aQ, aR, aS, P, Q, R, S, u int32
	var T, U, V, W, aT, C, aU, l, X, Y, aV, aW, aX, Z, D, aa int32
	var e, aY, ab, aZ, ac, a0, a1, d, v, ad, ae, af, a2, a3, a4, a5 int32
	var a6, w, i, ag, ah, ai, aj, a7, a8, ak, E, a9, al, n, o, j int32
	var am, an, ao, p, ap, aq, ar, as, at, au, x, av, aw, ax, ay, az int32
	var F, aA, q, G, aB, aC, c, aD, H, ba, I, J, y, aE, aF, k int32
	var bb int64
	_, _, _, _ = aM, aP, aS, a4
	K = 0
	aG = m.G0
	b = aG - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	aH = m.G1
	bb = *(*int64)(unsafe.Add(a, uint32(aH)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bb
	if l3 == K {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto b
	}
	if z == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 29574
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 104833
	aQ = m.G12
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, t+104287, b+32)
	a = m.M
b:
	aF = m.G1
	Fn2089(m, aF+29521, 551, aF+1200)
	a = m.M
	k = 0
c:
	m.G0 = b + 96
	return k
i:
	if 1073741823 < J {
		k = y
		goto c
	}
	aE = J + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aE
	if aE != 0 {
		k = y
		goto c
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	k = y
	goto c
a:
	aD = m.G1
	Fn2089(m, aD+29521, c, aD+1200)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if H != 0 {
		goto t
	}
	k = 0
	goto c
u:
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = R + 1
v:
	S = m.Env.PyObject_IsInstance(m, g, f)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	if S == -1 {
		goto w
	}
	if 1073741823 < u {
		goto j
	}
	T = u + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if S == 0 {
		goto x
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < U {
		k = g
		goto c
	}
	V = U + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	I = g
	J = V
	y = g
	goto i
y:
	if h == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < P {
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	if Q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
d:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	f = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if f != 0 {
		goto u
	}
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 73241
	aN = m.G13
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, O+57119, b)
	a = m.M
	c = 552
	goto a
g:
	if l2 != 1 {
		goto s
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < N {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = N + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	g = s
	goto d
h:
	aI = m.G1
	aJ = Fn2217(m, l3, l1+l2<<2, b+88, b+84, l2, z, aI+29574)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aJ < 0 {
		goto y
	}
	if l2 != 0 {
		g = h
		goto d
	}
	if h != 0 {
		g = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r + 29574
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r + 104833
	aK = m.G12
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, r+104287, b+64)
	a = m.M
	goto b
r:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	goto h
e:
	aY = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[30])))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(aZ)+72))
	if ac == 0 {
		goto B
	}
	a0 = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, e, ab)
	a = m.M
	d = a0
C:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if d == 0 {
		goto D
	}
	if 1073741823 < v {
		goto k
	}
	ad = v + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	ae = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if ae != 0 {
		goto E
	}
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = af + 73241
	a2 = m.G13
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, af+57119, b+16)
	a = m.M
	q = d
l:
	G = 554
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aB {
		c = G
		goto a
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aC
	if aC != 0 {
		c = G
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	c = G
	goto a
w:
	D = 552
	if 1073741823 < u {
		c = D
		goto a
	}
	aa = u + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa != 0 {
		c = D
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = D
	goto a
x:
	W = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[19])))
	C = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[21])))
	aU = *(*int32)(unsafe.Add(a, uint32(C)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aT, C, aU)
	a = m.M
	if l == 0 {
		goto F
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		e = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = X + 1
	e = l
	goto e
F:
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		goto m
	}
	aV = m.G16
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_GivenExceptionMatches(m, Y, aW)
	a = m.M
	if aX != 0 {
		goto G
	}
	c = 554
	goto a
m:
	Z = Fn2092(m, C)
	a = m.M
	if Z != 0 {
		e = Z
		goto e
	}
	c = 554
	goto a
G:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
B:
	a1 = m.Env.PyObject_GetAttr(m, e, ab)
	a = m.M
	d = a1
	goto C
D:
	F = 554
	if 1073741823 < v {
		c = F
		goto a
	}
	aA = v + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		c = F
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = F
	goto a
E:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a6 = m.G21
	if a5 != a6 {
		goto H
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	i = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ag + 1
I:
	ah = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ah {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ah + 1
J:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		goto n
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	a7 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a7
	a8 = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[31])))
	if ak == 0 {
		goto K
	}
	n = i
	o = w
	j = ak
	am = b + 88
	an = 1
L:
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ao {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ao + 1
M:
	p = m.Env.PyObject_Vectorcall(m, o, am, an, j)
	a = m.M
	if n == 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ap {
		goto f
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aq
	if aq != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ar {
		goto o
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = as
	if as != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < at {
		goto p
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = au
	if au != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	x = 554
	if p == 0 {
		c = x
		goto a
	}
	av = 0
	Fn2126(m, p, av, av)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aw {
		c = x
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ax
	if ax != 0 {
		c = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	c = x
	goto a
K:
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ay {
		goto q
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = az
	if az != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	q = w
	goto l
H:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ae
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	a9 = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[31])))
	if al == E {
		q = d
		goto l
	}
	n = E
	o = d
	j = al
	am = b + 92
	an = -2147483648
	goto L
t:
	ba = *(*int32)(unsafe.Add(a, uint32(H)))
	I = H
	J = ba
	y = 0
	goto i
}
func Fn3211(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, aF, b, E, w, x, F, y, G, aG, aH, H, aI, I, aJ, J int32
	var k, aK, z, aL, A, K, B, L, aM, N, aN, O, l, aO, aP, aQ int32
	var h, aR, P, Q, c, aS, R, aT, aU, S, T, f, aV, U, aW, V int32
	var aX, aY, W, X, Y, aZ, Z, a0, aa, a1, a2, ab, ac, a3, C, a4 int32
	var i, ad, ae, a5, a6, a7, af, d, a8, ag, a9, ah, ba, bb, ai, aj int32
	var ak, al, am, an, n, o, ao, ap, e, aq, g, p, ar, as, q, at int32
	var au, r, av, aw, ax, s, bc, bd, be, t, ay, az, u, aA, aB, v int32
	var aC, aD, aE, j int32
	var bf, bg int64
	_, _ = aQ, be
	D = 0
	aF = m.G0
	b = aF - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	E = m.G1
	bf = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bg
	if l3 == D {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto e
	}
	if w == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 21920
	aO = m.G12
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, l+104287, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u == 0 {
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aA {
		goto f
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aB
	if aB != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if v == 0 {
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aC {
		goto g
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aD
	if aD != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	aE = m.G1
	Fn3081(m, aE+79705, 278, aE+843)
	a = m.M
	j = 0
c:
	m.G0 = b + 96
	return j
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if t == 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ay {
		goto b
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = az
	if az != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 21920
	bc = m.G12
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, s+104287, b+32)
	a = m.M
	goto e
d:
	aR = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[34])))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aS)+76))
	if R == 0 {
		goto u
	}
	aT = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, c, P, Q)
	a = m.M
	S = aT
v:
	T = 0
	if T <= S {
		goto w
	}
	e = 279
a:
	aq = m.G1
	Fn3081(m, aq+79705, e, aq+843)
	a = m.M
	g = T
n:
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if p == 0 {
		goto h
	}
	ar = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ar {
		goto h
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = as
	if as != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
h:
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if q == 0 {
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < at {
		goto i
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = au
	if au != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if r == 0 {
		j = g
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < av {
		j = g
		goto c
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aw
	if aw != 0 {
		j = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	j = g
	goto c
j:
	if l2 != 2 {
		goto t
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < K {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = K + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < L {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = L + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	aM = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < N {
		goto z
	}
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN))) = N + 1
z:
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	h = O
	goto d
k:
	aG = m.G1
	aH = Fn3189(m, l3, l1+l2<<2, b+64, b+80, l2, w, aG+80351)
	a = m.M
	if aH < 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if H != 0 {
		k = H
		goto A
	}
	aI = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < I {
		goto B
	}
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aJ))) = I + 1
B:
	J = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	k = J
A:
	if 1 < uint32(l2) {
		h = k
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if aK == 0 {
		ax = l2
		goto m
	}
	z = l2 + 1
	if z == 2 {
		h = k
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b+80+z<<2)))
	if aL == 0 {
		ax = z
		goto m
	}
	h = k
	goto d
l:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = G + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	goto k
s:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < F {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = F + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	goto l
u:
	aU = m.Env.PyObject_SetAttr(m, c, P, Q)
	a = m.M
	S = aU
	goto v
w:
	f = m.Env.PyList_New(m, int32(0))
	a = m.M
	if f == 0 {
		e = 280
		goto a
	}
	aV = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[35])))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aW)+76))
	if V == 0 {
		goto E
	}
	aX = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, c, U, f)
	a = m.M
	W = aX
F:
	if 0 <= W {
		goto G
	}
	n = 280
	o = f
H:
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ao {
		e = n
		goto a
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ap
	if ap != 0 {
		e = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	e = n
	goto a
E:
	aY = m.Env.PyObject_SetAttr(m, c, U, f)
	a = m.M
	W = aY
	goto F
G:
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	aZ = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[36])))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(a0)+76))
	if aa == 0 {
		goto I
	}
	a1 = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, c, Z, h)
	a = m.M
	ab = a1
J:
	if 0 <= ab {
		goto K
	}
	e = 281
	goto a
I:
	a2 = m.Env.PyObject_SetAttr(m, c, Z, h)
	a = m.M
	ab = a2
	goto J
K:
	ac = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[37])))
	C = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[38])))
	a4 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, a3, C, a4)
	a = m.M
	if i == 0 {
		goto L
	}
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		d = i
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ad + 1
	d = i
p:
	a8 = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[39])))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(a9)+76))
	if ah == 0 {
		goto M
	}
	ba = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, c, ag, d)
	a = m.M
	ai = ba
N:
	if 0 <= ai {
		goto O
	}
	n = 284
	o = d
	goto H
L:
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae == 0 {
		goto q
	}
	a5 = m.G16
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_GivenExceptionMatches(m, ae, a6)
	a = m.M
	if a7 != 0 {
		goto P
	}
	e = 284
	goto a
q:
	af = Fn3084(m, C)
	a = m.M
	if af != 0 {
		d = af
		goto p
	}
	e = 284
	goto a
P:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
M:
	bb = m.Env.PyObject_SetAttr(m, c, ag, d)
	a = m.M
	ai = bb
	goto N
O:
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto r
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	al = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < am {
		g = al
		goto n
	}
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(an))) = am + 1
	g = an
	goto n
}
func Fn3261(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, aD, b, aE, C, D, Q, aF, aG, j, t, aH, aI, aJ, u, R int32
	var e, aK, S, aL, T, aM, v, aN, aO, aP, U, V, aQ, g, q, aR int32
	var W, aS, X, aT, aU, c, E, Y, Z, F, aV, aa, ab, aW, aX, aY int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, w, G, a7, H, x, ac, d, a8 int32
	var ad, a9, ae, ba, bb, k, af, bc, y, bd, be, bf, ag, f, ah, ai int32
	var bg, aj, bh, ak, bi, bj, h, bk, z, bl, bm, bn, al, i, am, an int32
	var I, bo, bp, bq, ao, br, bs, bt, A, J, K, L, ap, aq, ar, N int32
	var O, as, at, au, av, aw, ax, ay, l, n, o, p, az, r, B, aA int32
	var aB, aC, s int32
	var bu int64
	_, _ = aJ, aP
	P = 0
	aD = m.G0
	b = aD - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	aE = m.G1
	bu = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bu
	if l3 == P {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto a
	}
	if C == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 87816
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 104833
	aN = m.G12
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, v+104287, b)
	a = m.M
a:
	aC = m.G1
	Fn3081(m, aC+87659, 652, aC+843)
	a = m.M
	s = 0
c:
	m.G0 = b + 96
	return s
h:
	q = 0
	if g == q {
		l = q
		n = q
		o = q
		p = q
		goto b
	}
	aR = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[42])))
	aS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aS)+72))
	if X == 0 {
		goto v
	}
	aT = m.T0[X].(func(*base.Module, int32, int32) int32)(m, g, W)
	a = m.M
	c = aT
w:
	if c != 0 {
		goto x
	}
	E = 0
	l = E
	n = E
	o = E
	p = g
b:
	Fn3049(m, p)
	a = m.M
	Fn3049(m, n)
	a = m.M
	Fn3049(m, l)
	a = m.M
	Fn3049(m, o)
	a = m.M
	az = m.G1
	Fn3081(m, az+87659, 653, az+843)
	a = m.M
	r = q
y:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		s = r
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aA {
		s = r
		goto c
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aB
	if aB != 0 {
		s = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	s = r
	goto c
z:
	aQ = m.Env.PyObject_GetAttr(m, e, S)
	a = m.M
	g = aQ
	goto h
A:
	if j == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	if V != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
d:
	aK = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[41])))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aL)+72))
	if T == 0 {
		goto z
	}
	aM = m.T0[T].(func(*base.Module, int32, int32) int32)(m, e, S)
	a = m.M
	g = aM
	goto h
f:
	if l2 != 1 {
		goto u
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < R {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = R + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	e = u
	goto d
g:
	aF = m.G1
	aG = Fn3189(m, l3, l1+l2<<2, b+64, b+60, l2, C, aF+87816)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aG < 0 {
		goto A
	}
	if l2 != 0 {
		e = j
		goto d
	}
	if j != 0 {
		e = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 87816
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 104833
	aH = m.G12
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, t+104287, b+32)
	a = m.M
	goto a
t:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	goto g
v:
	aU = m.Env.PyObject_GetAttr(m, g, W)
	a = m.M
	c = aU
	goto w
x:
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Y {
		goto i
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	if Z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aV = m.G27
	if F != aV {
		goto D
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if aa <= 1073741823 {
		goto E
	}
	d = c
e:
	a8 = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[44])))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(a9)+72))
	if ae == 0 {
		goto F
	}
	ba = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, e, ad)
	a = m.M
	k = ba
G:
	if k != 0 {
		goto H
	}
	af = 0
	N = af
	O = af
j:
	l = N
	n = 0
	o = O
	p = d
	goto b
k:
	if 1073741823 < H {
		d = x
		goto e
	}
	ac = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		d = x
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = x
	goto e
D:
	aW = m.G28
	if F != aW {
		goto I
	}
	aX = m.G28
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+44))
	aZ = m.T0[aY].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	w = aZ
l:
	if w != 0 {
		goto J
	}
	G = 0
	l = G
	n = c
	o = G
	p = G
	goto b
E:
	ab = aa + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	H = ab
	x = c
	goto k
I:
	a0 = m.G29
	if F == a0 {
		a1 = m.G29
		a2 = *(*int32)(unsafe.Add(a, uint32(a1)+44))
		a3 = m.T0[a2].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		w = a3
		goto l
	}
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[43])))
	a6 = m.Env.PyObject_Format(m, c, a5)
	a = m.M
	w = a6
	goto l
J:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	H = a7
	x = w
	goto k
F:
	bb = m.Env.PyObject_GetAttr(m, e, ad)
	a = m.M
	k = bb
	goto G
m:
	ay = 0
	l = ay
	n = k
	o = ay
	p = d
	goto b
K:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto n
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < au {
		goto o
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = av
	if av != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		goto p
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	if ax != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	r = ar
	goto y
H:
	bc = m.G1
	y = m.Env.PyObject_Repr(m, k)
	a = m.M
	if y == 0 {
		goto m
	}
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[43])))
	be = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bf = m.G27
	if be == bf {
		f = y
		goto L
	}
	ag = Fn3229(m, y, bd)
	a = m.M
	if ag == 0 {
		goto m
	}
	f = ag
L:
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ah {
		goto q
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ai
	if ai != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	bg = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[45])))
	bh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if ak == 0 {
		goto M
	}
	bi = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, e, aj)
	a = m.M
	h = bi
N:
	if h != 0 {
		goto O
	}
	N = f
	O = 0
	goto j
M:
	bj = m.Env.PyObject_GetAttr(m, e, aj)
	a = m.M
	h = bj
	goto N
O:
	bk = m.G1
	z = m.Env.PyObject_Repr(m, h)
	a = m.M
	if z == 0 {
		l = f
		n = h
		o = 0
		p = d
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[43])))
	bm = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bn = m.G27
	if bm == bn {
		i = z
		goto r
	}
	al = Fn3229(m, z, bl)
	a = m.M
	if al != 0 {
		i = al
		goto r
	}
	l = f
	n = h
	o = 0
	p = d
	goto b
r:
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < am {
		goto s
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	if an != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	I = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	ao = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	br = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(i)+8))
	A = 25
	J = 31
	K = 2
	L = 7
	ap = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ar = Fn3230(m, b+64, 6, br+bs+bt+A, ao<<(uint(A)%32)>>(uint(J)%32)+int32(uint32(ao)>>(uint(K)%32))&L|(ap<<(uint(A)%32)>>(uint(J)%32)+int32(uint32(ap)>>(uint(K)%32))&L)|(aq<<(uint(A)%32)>>(uint(J)%32)+int32(uint32(aq)>>(uint(K)%32))&L))
	a = m.M
	if ar != 0 {
		goto K
	}
	N = f
	O = i
	goto j
}
func Fn3262(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, aI, b, aJ, y, z, H, aK, aL, g, r, aM, aN, aO, s, I int32
	var f, J, aP, A, aQ, n, K, t, aR, aS, aT, L, N, O, aU, aV int32
	var aW, P, Q, e, aX, R, aY, S, aZ, a0, c, u, T, U, a1, B int32
	var a2, o, V, W, a3, a4, a5, X, j, a6, a7, C, D, Y, Z, aa int32
	var ab, p, ac, k, ad, ae, h, af, ag, ah, ai, aj, ak, a8, al, a9 int32
	var am, ba, bb, an, ao, ap, i, bc, aq, bd, ar, be, bf, as, at, au int32
	var av, aw, ax, ay, az, aA, aB, aC, v, w, aD, aE, E, F, d, aF int32
	var l, x, aG, aH, q int32
	var bg int64
	_, _ = aO, aT
	G = 0
	aI = m.G0
	b = aI - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	aJ = m.G1
	bg = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bg
	if l3 == G {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto b
	}
	if y == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 104833
	aR = m.G12
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, t+104287, b)
	a = m.M
b:
	Q = m.G1
	Fn3081(m, Q+76248, 677, Q+843)
	a = m.M
	q = 0
c:
	m.G0 = b + 64
	return q
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if x == 0 {
		q = l
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aG {
		q = l
		goto c
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aH
	if aH != 0 {
		q = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	q = l
	goto c
a:
	aF = m.G1
	Fn3081(m, aF+76248, d, aF+843)
	a = m.M
	l = 0
	goto d
e:
	aX = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[50])))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aY)+72))
	if S == 0 {
		goto w
	}
	aZ = m.T0[S].(func(*base.Module, int32, int32) int32)(m, e, R)
	a = m.M
	c = aZ
x:
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		goto y
	}
	if 1073741823 < u {
		goto k
	}
	T = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	if T != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	U = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[37])))
	B = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[42])))
	a2 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, a1, B, a2)
	a = m.M
	if o == 0 {
		goto z
	}
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < V {
		j = o
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = V + 1
	j = o
l:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a7 = m.G21
	if a6 == a7 {
		goto A
	}
	p = c
	ac = b + 60
	k = 0
	ad = -2147483647
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	ae = 0
	h = Fn3071(m, p, ac, ad, ae)
	a = m.M
	if k == ae {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < af {
		goto f
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ag
	if ag != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
f:
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ah {
		goto m
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ai
	if ai != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	aj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aj {
		goto n
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ak
	if ak != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	if h != 0 {
		goto C
	}
	d = 678
	goto a
D:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto o
	}
	aU = m.G16
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_GivenExceptionMatches(m, O, aV)
	a = m.M
	if aW != 0 {
		goto E
	}
	d = 678
	goto a
F:
	if g == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < L {
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	if N != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
g:
	J = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[37])))
	A = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[49])))
	aQ = *(*int32)(unsafe.Add(a, uint32(A)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aP, A, aQ)
	a = m.M
	if n == 0 {
		goto D
	}
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < K {
		e = n
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = K + 1
	e = n
	goto e
i:
	if l2 != 1 {
		goto v
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < I {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = I + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	f = s
	goto g
j:
	aK = m.G1
	aL = Fn3189(m, l3, l1+l2<<2, b+56, b+52, l2, y, aK+80351)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aL < 0 {
		goto F
	}
	if l2 != 0 {
		f = g
		goto g
	}
	if g != 0 {
		f = g
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 104833
	aM = m.G12
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, r+104287, b+32)
	a = m.M
	goto b
u:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < H {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = H + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	goto j
o:
	P = Fn3084(m, A)
	a = m.M
	if P != 0 {
		e = P
		goto e
	}
	d = 678
	goto a
E:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
w:
	a0 = m.Env.PyObject_GetAttr(m, e, R)
	a = m.M
	c = a0
	goto x
h:
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	d = E
	goto a
p:
	aD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aD {
		d = v
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aE
	if aE != 0 {
		d = v
		goto a
	}
	E = v
	F = w
	goto h
q:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if aA <= 1073741823 {
		goto I
	}
	d = 678
	goto a
y:
	if u <= 1073741823 {
		goto J
	}
	d = 678
	goto a
z:
	W = m.Env.PyErr_Occurred(m)
	a = m.M
	if W == 0 {
		goto K
	}
	a3 = m.G16
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_GivenExceptionMatches(m, W, a4)
	a = m.M
	if a5 == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	X = Fn3084(m, B)
	a = m.M
	if X == 0 {
		goto q
	}
	j = X
	goto l
A:
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
L:
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
M:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto r
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	p = C
	ac = b + 56
	k = D
	ad = 2
	goto B
C:
	a8 = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[51])))
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	am = *(*int32)(unsafe.Add(a, uint32(a9)+76))
	if am == 0 {
		goto N
	}
	ba = m.T0[am].(func(*base.Module, int32, int32, int32) int32)(m, f, al, h)
	a = m.M
	an = ba
O:
	if 0 <= an {
		goto P
	}
	v = 678
	w = h
	goto p
N:
	bb = m.Env.PyObject_SetAttr(m, f, al, h)
	a = m.M
	an = bb
	goto O
P:
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ao {
		goto s
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	if ap != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	i = m.Env.PyDict_New(m)
	a = m.M
	if i == 0 {
		d = 679
		goto a
	}
	bc = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[52])))
	bd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bd)+76))
	if ar == 0 {
		goto Q
	}
	be = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, f, aq, i)
	a = m.M
	as = be
R:
	if 0 <= as {
		goto S
	}
	v = 679
	w = i
	goto p
Q:
	bf = m.Env.PyObject_SetAttr(m, f, aq, i)
	a = m.M
	as = bf
	goto R
S:
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < at {
		goto t
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = au
	if au != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	av = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aw {
		l = av
		goto d
	}
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(ax))) = aw + 1
	l = ax
	goto d
J:
	ay = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	az = 678
	if ay == 0 {
		E = az
		F = e
		goto h
	}
	d = az
	goto a
I:
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	aC = 678
	if aB != 0 {
		d = aC
		goto a
	}
	E = aC
	F = c
	goto h
}
func Fn3355(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, aD, b, aE, B, C, Q, aF, aG, j, t, aH, aI, aJ, u, R int32
	var e, aK, S, aL, T, aM, v, aN, aO, aP, U, V, aQ, g, q, aR int32
	var W, aS, X, aT, aU, c, D, Y, Z, E, aV, aa, ab, aW, aX, aY int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, w, F, a7, G, x, ac, d, a8 int32
	var ad, a9, ae, ba, bb, k, af, bc, y, bd, be, bf, ag, f, ah, ai int32
	var bg, aj, bh, ak, bi, bj, h, bk, z, bl, bm, bn, al, i, am, an int32
	var H, bo, bp, bq, ao, br, bs, bt, I, J, K, L, ap, aq, ar, N int32
	var O, as, at, au, av, aw, ax, ay, l, n, o, p, az, r, A, aA int32
	var aB, aC, s int32
	var bu int64
	_, _ = aJ, aP
	P = 0
	aD = m.G0
	b = aD - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	aE = m.G1
	bu = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bu
	if l3 == P {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto a
	}
	if B == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 87816
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 104833
	aN = m.G12
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, v+104287, b)
	a = m.M
a:
	aC = m.G1
	Fn3081(m, aC+86587, 2142, aC+843)
	a = m.M
	s = 0
c:
	m.G0 = b + 96
	return s
h:
	q = 0
	if g == q {
		l = q
		n = q
		o = q
		p = q
		goto b
	}
	aR = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[42])))
	aS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aS)+72))
	if X == 0 {
		goto v
	}
	aT = m.T0[X].(func(*base.Module, int32, int32) int32)(m, g, W)
	a = m.M
	c = aT
w:
	if c != 0 {
		goto x
	}
	D = 0
	l = D
	n = D
	o = D
	p = g
b:
	Fn3049(m, p)
	a = m.M
	Fn3049(m, n)
	a = m.M
	Fn3049(m, l)
	a = m.M
	Fn3049(m, o)
	a = m.M
	az = m.G1
	Fn3081(m, az+86587, 2143, az+843)
	a = m.M
	r = q
y:
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A == 0 {
		s = r
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aA {
		s = r
		goto c
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aB
	if aB != 0 {
		s = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	s = r
	goto c
z:
	aQ = m.Env.PyObject_GetAttr(m, e, S)
	a = m.M
	g = aQ
	goto h
A:
	if j == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	if V != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
d:
	aK = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[41])))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aL)+72))
	if T == 0 {
		goto z
	}
	aM = m.T0[T].(func(*base.Module, int32, int32) int32)(m, e, S)
	a = m.M
	g = aM
	goto h
f:
	if l2 != 1 {
		goto u
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < R {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = R + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	e = u
	goto d
g:
	aF = m.G1
	aG = Fn3189(m, l3, l1+l2<<2, b+64, b+60, l2, B, aF+87816)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aG < 0 {
		goto A
	}
	if l2 != 0 {
		e = j
		goto d
	}
	if j != 0 {
		e = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 87816
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 104833
	aH = m.G12
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, t+104287, b+32)
	a = m.M
	goto a
t:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto g
v:
	aU = m.Env.PyObject_GetAttr(m, g, W)
	a = m.M
	c = aU
	goto w
x:
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Y {
		goto i
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	if Z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aV = m.G27
	if E != aV {
		goto D
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if aa <= 1073741823 {
		goto E
	}
	d = c
e:
	a8 = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[53])))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(a9)+72))
	if ae == 0 {
		goto F
	}
	ba = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, e, ad)
	a = m.M
	k = ba
G:
	if k != 0 {
		goto H
	}
	af = 0
	N = af
	O = af
j:
	l = N
	n = 0
	o = O
	p = d
	goto b
k:
	if 1073741823 < G {
		d = x
		goto e
	}
	ac = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		d = x
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = x
	goto e
D:
	aW = m.G28
	if E != aW {
		goto I
	}
	aX = m.G28
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+44))
	aZ = m.T0[aY].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	w = aZ
l:
	if w != 0 {
		goto J
	}
	F = 0
	l = F
	n = c
	o = F
	p = F
	goto b
E:
	ab = aa + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	G = ab
	x = c
	goto k
I:
	a0 = m.G29
	if E == a0 {
		a1 = m.G29
		a2 = *(*int32)(unsafe.Add(a, uint32(a1)+44))
		a3 = m.T0[a2].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		w = a3
		goto l
	}
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[43])))
	a6 = m.Env.PyObject_Format(m, c, a5)
	a = m.M
	w = a6
	goto l
J:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	G = a7
	x = w
	goto k
F:
	bb = m.Env.PyObject_GetAttr(m, e, ad)
	a = m.M
	k = bb
	goto G
m:
	ay = 0
	l = ay
	n = k
	o = ay
	p = d
	goto b
K:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto n
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < au {
		goto o
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = av
	if av != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		goto p
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	if ax != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	r = ar
	goto y
H:
	bc = m.G1
	y = m.Env.PyObject_Repr(m, k)
	a = m.M
	if y == 0 {
		goto m
	}
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[43])))
	be = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bf = m.G27
	if be == bf {
		f = y
		goto L
	}
	ag = Fn3229(m, y, bd)
	a = m.M
	if ag == 0 {
		goto m
	}
	f = ag
L:
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ah {
		goto q
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ai
	if ai != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	bg = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[54])))
	bh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if ak == 0 {
		goto M
	}
	bi = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, e, aj)
	a = m.M
	h = bi
N:
	if h != 0 {
		goto O
	}
	N = f
	O = 0
	goto j
M:
	bj = m.Env.PyObject_GetAttr(m, e, aj)
	a = m.M
	h = bj
	goto N
O:
	bk = m.G1
	z = m.Env.PyObject_Repr(m, h)
	a = m.M
	if z == 0 {
		l = f
		n = h
		o = 0
		p = d
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[43])))
	bm = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bn = m.G27
	if bm == bn {
		i = z
		goto r
	}
	al = Fn3229(m, z, bl)
	a = m.M
	if al != 0 {
		i = al
		goto r
	}
	l = f
	n = h
	o = 0
	p = d
	goto b
r:
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < am {
		goto s
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	if an != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	H = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	ao = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	br = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(i)+8))
	I = 25
	J = 31
	K = 2
	L = 7
	ap = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ar = Fn3230(m, b+64, 6, br+bs+bt+24, ao<<(uint(I)%32)>>(uint(J)%32)+int32(uint32(ao)>>(uint(K)%32))&L|(ap<<(uint(I)%32)>>(uint(J)%32)+int32(uint32(ap)>>(uint(K)%32))&L)|(aq<<(uint(I)%32)>>(uint(J)%32)+int32(uint32(aq)>>(uint(K)%32))&L))
	a = m.M
	if ar != 0 {
		goto K
	}
	N = f
	O = i
	goto j
}
func Fn4183(m *base.Module) int32 {
	a := m.M
	var v, b, c, w, x, y, g, h, z, i, j, A, k, d, B, C int32
	var l, e, n, D, E, o, p, q, r, s, f, F, t, u int32
	var G, H, I, J, K int64
	v = m.G0
	b = v - 16
	m.G0 = b
	c = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[57])))
	x = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[58])))
	y = m.G5
	g = m.Env.PySlice_New(m, w, x, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[59]))) = g
	if g == 0 {
		goto a
	}
	h = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	i = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[61]))) = i
	if i == 0 {
		goto a
	}
	j = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	k = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[63]))) = k
	if k == 0 {
		goto a
	}
	d = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	C = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	l = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[66]))) = l
	if l == 0 {
		goto a
	}
	e = m.G1
	G = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	n = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[69]))) = n
	if n == 0 {
		goto a
	}
	D = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	E = m.G1
	o = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[70]))) = o
	if o == 0 {
		goto a
	}
	p = m.G1
	I = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	q = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[72]))) = q
	if q == 0 {
		goto a
	}
	r = m.G1
	J = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	s = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[74]))) = s
	if s == 0 {
		goto a
	}
	f = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	K = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	t = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[77]))) = t
	if t != 0 {
		u = 0
		goto b
	}
a:
	u = -1
b:
	m.G0 = b + 16
	return u
}
func Fn4562(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, aJ, b, aK, x, y, H, aL, I, aM, e, q, aN, aO, aP, r int32
	var J, f, aQ, z, s, K, A, L, t, aR, aS, aT, N, O, P, B int32
	var aU, Q, C, R, aV, u, S, aW, aX, aY, T, aZ, c, U, a0, D int32
	var a1, k, V, W, a2, a3, a4, X, d, a5, Y, a6, Z, a7, a8, g int32
	var aa, ab, a9, ac, ba, ad, bb, bc, h, bd, be, E, F, ae, af, ag int32
	var ah, i, l, ai, aj, ak, v, al, am, an, ao, ap, aq, ar, as, at int32
	var au, av, aw, ax, ay, n, o, az, aA, aB, aC, aD, aE, aF, j, w int32
	var aG, aH, aI, p int32
	var bf int64
	_, _, _ = aP, aT, aY
	G = 0
	aJ = m.G0
	b = aJ - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	aK = m.G1
	bf = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bf
	if l3 == G {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto b
	}
	if x == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t + 30257
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t + 104833
	aR = m.G12
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, t+104287, b+16)
	a = m.M
b:
	aI = m.G1
	Fn4346(m, aI+30235, 685, aI+2225)
	a = m.M
	p = 0
d:
	m.G0 = b + 96
	return p
e:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		p = j
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aG {
		p = j
		goto d
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aH
	if aH != 0 {
		p = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	p = j
	goto d
c:
	aF = m.G1
	Fn4346(m, aF+30235, 687, aF+2225)
	a = m.M
	j = 0
	goto e
m:
	if c == 0 {
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto f
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	if o == 0 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aB {
		goto g
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aC
	if aC != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
g:
	if n == 0 {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aD {
		goto c
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aE
	if aE != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
n:
	n = 0
	o = ay
	goto m
o:
	ay = 0
	goto n
a:
	av = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aw {
		j = av
		goto e
	}
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(ax))) = aw + 1
	j = ax
	goto e
h:
	u = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if u != 0 {
		goto x
	}
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = S + 68484
	aW = m.G13
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, S+57119, b)
	a = m.M
	goto c
y:
	C = z
z:
	if C == 0 {
		goto A
	}
	R = *(*int32)(unsafe.Add(a, uint32(C)+128))
	if R != s {
		C = R
		goto z
	}
	goto a
B:
	P = L
	B = A + 16
C:
	aU = *(*int32)(unsafe.Add(a, uint32(B)))
	if aU == s {
		goto a
	}
	Q = P + -1
	if Q == 0 {
		goto h
	}
	P = Q
	B = B + 4
	goto C
D:
	if e == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < N {
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	if O != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
i:
	aQ = m.G63
	z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	s = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if z == s {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	A = *(*int32)(unsafe.Add(a, uint32(z)+172))
	if A == 0 {
		goto y
	}
	L = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if L < 1 {
		goto h
	}
	goto B
k:
	if l2 != 1 {
		goto w
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < J {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = J + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	f = r
	goto i
l:
	aL = m.G1
	I = 0
	aM = Fn4490(m, l3, l1+l2<<2, b+80, b+76, l2, x, aL+30257, I)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aM < I {
		goto D
	}
	if l2 != 0 {
		f = e
		goto i
	}
	if e != 0 {
		f = e
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = q + 30257
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q + 104833
	aN = m.G12
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, q+104287, b+48)
	a = m.M
	goto b
v:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < H {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = H + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto l
A:
	aV = m.G18
	if s == aV {
		goto a
	}
	goto h
x:
	T = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < T {
		c = u
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = T + 1
	aZ = *(*int32)(unsafe.Add(a, uint32(K)+8))
	c = aZ
G:
	U = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[79])))
	D = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[80])))
	a1 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, a0, D, a1)
	a = m.M
	if k == 0 {
		goto H
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < V {
		d = k
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = V + 1
	d = k
p:
	a5 = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[81])))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if Z == 0 {
		goto I
	}
	a7 = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, d, Y)
	a = m.M
	g = a7
J:
	if g == 0 {
		ay = d
		goto n
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto q
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	a9 = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[82])))
	ba = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ba)+72))
	if ad == 0 {
		goto K
	}
	bb = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, f, ac)
	a = m.M
	h = bb
L:
	if h != 0 {
		goto M
	}
	n = g
	o = 0
	goto m
H:
	W = m.Env.PyErr_Occurred(m)
	a = m.M
	if W == 0 {
		goto N
	}
	a2 = m.G16
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_GivenExceptionMatches(m, W, a3)
	a = m.M
	if a4 == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	X = Fn4370(m, D)
	a = m.M
	if X == 0 {
		goto o
	}
	d = X
	goto p
I:
	a8 = m.Env.PyObject_GetAttr(m, d, Y)
	a = m.M
	g = a8
	goto J
K:
	bc = m.Env.PyObject_GetAttr(m, f, ac)
	a = m.M
	h = bc
	goto L
M:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	be = m.G21
	if bd == be {
		goto O
	}
	i = 0
	l = c
	ai = b + 80 | 4
	aj = -2147483645
P:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	ak = 0
	v = Fn4371(m, l, ai, aj, ak)
	a = m.M
	if i == ak {
		goto j
	}
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < al {
		goto j
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = am
	if am != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		goto r
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ao
	if ao != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ap {
		goto s
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aq
	if aq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ar {
		goto t
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = as
	if as != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	if v == 0 {
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < at {
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = au
	if au != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto a
O:
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ae {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ae + 1
Q:
	af = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < af {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = af + 1
R:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto u
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	i = F
	l = E
	ai = b + 80
	aj = 4
	goto P
}
func Fn4895(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, aB, b, aC, v, w, A, aD, aE, h, n, aF, aG, aH, o, B int32
	var c, aI, C, aJ, D, aK, p, aL, aM, aN, E, F, aO, i, aP, aQ int32
	var G, H, I, aR, J, aS, K, aT, aU, d, L, aV, aW, N, x, aX int32
	var O, P, aY, aZ, a0, a1, a2, a3, a4, a5, Q, R, a6, e, S, T int32
	var a7, U, a8, V, a9, ba, W, X, Y, bb, Z, bc, aa, bd, be, f int32
	var bf, bg, bh, bi, ab, ac, ad, ae, af, ag, bj, bk, q, ah, ai, aj int32
	var ak, al, am, an, r, s, ao, ap, t, u, aq, ar, as, at, g, au int32
	var y, av, j, k, aw, ax, ay, l int32
	var bl, bm, bn, az, aA int64
	var bo float64
	_, _ = aH, aN
	z = 0
	aB = m.G0
	b = aB - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	aC = m.G1
	bl = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bl
	if l3 == z {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto b
	}
	if v == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 15450
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 104833
	aL = m.G12
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, p+104287, b)
	a = m.M
b:
	ay = m.G1
	Fn4766(m, ay+15436, 506, ay+922)
	a = m.M
	l = 0
d:
	m.G0 = b + 64
	return l
j:
	if i != 0 {
		goto t
	}
	g = 507
a:
	au = m.G1
	Fn4766(m, au+15436, g, au+922)
	a = m.M
	y = 0
	av = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if av == y {
		l = y
		goto d
	}
	j = av
	k = y
k:
	aw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aw {
		l = k
		goto d
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ax
	if ax != 0 {
		l = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = k
	goto d
u:
	aO = m.Env.PyObject_GetAttr(m, c, C)
	a = m.M
	i = aO
	goto j
v:
	if h == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < E {
		goto b
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = F
	if F != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
g:
	aI = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[84])))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = *(*int32)(unsafe.Add(a, uint32(aJ)+72))
	if D == 0 {
		goto u
	}
	aK = m.T0[D].(func(*base.Module, int32, int32) int32)(m, c, C)
	a = m.M
	i = aK
	goto j
h:
	if l2 != 1 {
		goto s
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < B {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = B + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	c = o
	goto g
i:
	aD = m.G1
	aE = Fn4845(m, l3, l1+l2<<2, b+56, b+52, l2, v, aD+15450)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aE < 0 {
		goto v
	}
	if l2 != 0 {
		c = h
		goto g
	}
	if h != 0 {
		c = h
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 15450
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 104833
	aF = m.G12
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, n+104287, b+32)
	a = m.M
	goto b
r:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < A {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = A + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	goto i
t:
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[85])))
	G = Fn4881(m, i, aQ)
	a = m.M
	if 0 <= G {
		goto y
	}
	t = 507
	u = i
z:
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aq {
		g = t
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ar
	if ar != 0 {
		g = t
		goto a
	}
	as = t
	at = u
A:
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	g = as
	goto a
y:
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < H {
		goto l
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	if I != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	if G == 0 {
		goto e
	}
	aR = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[84])))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aS)+72))
	if K == 0 {
		goto B
	}
	aT = m.T0[K].(func(*base.Module, int32, int32) int32)(m, c, J)
	a = m.M
	d = aT
C:
	if d != 0 {
		goto D
	}
	g = 508
	goto a
m:
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ao {
		g = r
		goto a
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ap
	if ap != 0 {
		g = r
		goto a
	}
	as = r
	at = s
	goto A
e:
	bb = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[86])))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(bc)+72))
	if aa == 0 {
		goto E
	}
	bd = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, c, Z)
	a = m.M
	f = bd
F:
	if f != 0 {
		goto G
	}
	g = 509
	goto a
B:
	aU = m.Env.PyObject_GetAttr(m, c, J)
	a = m.M
	d = aU
	goto C
D:
	L = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aV = m.G28
	aW = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[88])))
	if L != aV {
		goto H
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if x&1 == 0 {
		goto I
	}
	aX = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	e = aX
c:
	if e != 0 {
		goto J
	}
	t = 508
	u = d
	goto z
K:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if O != 0 {
		goto L
	}
	R = Q
M:
	a6 = m.Env.PyLong_FromLong(m, R+-1)
	a = m.M
	e = a6
	goto c
H:
	a3 = m.G29
	if L != a3 {
		goto N
	}
	bo = *(*float64)(unsafe.Add(a, uint32(d)+8))
	a4 = m.Env.PyFloat_FromDouble(m, base.F64_add(bo, float64(-1)))
	a = m.M
	e = a4
	goto c
I:
	O = x & 2
	P = int32(uint32(x) >> 3)
	if P == 1 {
		goto K
	}
	if P != 2 {
		goto O
	}
	bm = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	bn = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	az = bm<<30 | bn
	if O != 0 {
		goto P
	}
	aA = az
Q:
	aY = m.Env.PyLong_FromLongLong(m, aA+-1)
	a = m.M
	e = aY
	goto c
O:
	aZ = m.G28
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+48))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	a2 = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, d, N)
	a = m.M
	e = a2
	goto c
P:
	aA = 0 - az
	goto Q
N:
	a5 = m.Env.PyNumber_InPlaceSubtract(m, d, N)
	a = m.M
	e = a5
	goto c
L:
	R = 0 - Q
	goto M
J:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		goto n
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	a7 = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[84])))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	V = *(*int32)(unsafe.Add(a, uint32(a8)+76))
	if V == 0 {
		goto R
	}
	a9 = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, c, U, e)
	a = m.M
	W = a9
S:
	if 0 <= W {
		goto T
	}
	r = 508
	s = e
	goto m
R:
	ba = m.Env.PyObject_SetAttr(m, c, U, e)
	a = m.M
	W = ba
	goto S
T:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto e
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto e
E:
	be = m.Env.PyObject_GetAttr(m, c, Z)
	a = m.M
	f = be
	goto F
G:
	bf = m.G9
	if f == bf {
		goto o
	}
	bg = m.G10
	if f == bg {
		goto o
	}
	bh = m.G5
	if f != bh {
		goto U
	}
o:
	bi = m.G9
	ac = base.B2i32(f == bi)
V:
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		goto p
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	if ae != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if ac == 0 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = af + 1
W:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	q = m.Env.PyObject_VectorcallMethod(m, bk, b+56, int32(-2147483647), ag)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto q
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if q != 0 {
		goto X
	}
	g = 510
	goto a
U:
	ab = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= ab {
		ac = ab
		goto V
	}
	r = 509
	s = f
	goto m
f:
	al = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < am {
		j = c
		k = al
		goto k
	}
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(an))) = am + 1
	j = c
	k = an
	goto k
X:
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto f
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ak
	if ak != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto f
}
func Fn4899(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, aE, b, aF, w, x, F, aG, aH, e, r, aI, aJ, aK, s, G int32
	var y, H, aL, z, aM, l, I, t, aN, aO, aP, J, K, L, aQ, aR int32
	var aS, N, c, f, aT, aU, aV, O, P, Q, R, u, A, aW, aX, aY int32
	var S, T, aZ, a0, d, U, V, W, a1, X, a2, Y, a3, a4, g, Z int32
	var aa, ab, a5, B, a6, n, ac, ad, a7, a8, a9, ae, j, ba, bb, C int32
	var D, af, ag, ah, ai, k, aj, o, ak, al, am, an, ao, ap, aq, ar int32
	var as, at, h, i, au, av, aw, ax, ay, az, aA, p, v, aB, aC, aD int32
	var q int32
	var bc int64
	_, _ = aK, aP
	E = 0
	aE = m.G0
	b = aE - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	aF = m.G1
	bc = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bc
	if l3 == E {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto b
	}
	if w == 0 {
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
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 3042
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 104833
	aN = m.G12
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, t+104287, b)
	a = m.M
b:
	aD = m.G1
	Fn4766(m, aD+3028, 532, aD+922)
	a = m.M
	q = 0
c:
	m.G0 = b + 80
	return q
k:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		q = p
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aB {
		q = p
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aC
	if aC != 0 {
		q = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	q = p
	goto c
a:
	aA = m.G1
	Fn4766(m, aA+3028, 536, aA+922)
	a = m.M
	p = 0
	goto k
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto x
	}
	aT = m.G1
	aU = m.G6
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	m.Env.PyErr_SetString(m, aV, aT+43478)
	a = m.M
	O = 0
	h = O
	i = O
e:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto l
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if i == 0 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	if ax != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
f:
	if h == 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ay {
		goto a
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = az
	if az != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
y:
	L = m.Env.PyErr_Occurred(m)
	a = m.M
	if L == 0 {
		goto z
	}
	aQ = m.G16
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_GivenExceptionMatches(m, L, aR)
	a = m.M
	if aS == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
z:
	N = Fn4790(m, z)
	a = m.M
	if N == 0 {
		goto a
	}
	c = N
	goto d
A:
	if e == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
g:
	H = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[89])))
	z = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[90])))
	aM = *(*int32)(unsafe.Add(a, uint32(z)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aL, z, aM)
	a = m.M
	if l == 0 {
		goto y
	}
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < I {
		c = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = I + 1
	c = l
	goto d
i:
	if l2 != 1 {
		goto w
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < G {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = G + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	y = s
	goto g
j:
	aG = m.G1
	aH = Fn4845(m, l3, l1+l2<<2, b+64, b+60, l2, w, aG+3042)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aH < 0 {
		goto A
	}
	if l2 != 0 {
		y = e
		goto g
	}
	if e != 0 {
		y = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 3042
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 104833
	aI = m.G12
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, r+104287, b+32)
	a = m.M
	goto b
v:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < F {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = F + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	goto j
x:
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = P + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	Q = b + 68
	R = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[91])))
	A = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[92])))
	if A != aW {
		goto E
	}
	S = 24
F:
	T = *(*int32)(unsafe.Add(a, uint32(u+S)))
	if T == 0 {
		goto m
	}
	aZ = m.T0[T].(func(*base.Module, int32, int32, int32, int32) int32)(m, u, Q, -2147483646, 0)
	a = m.M
	d = aZ
G:
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < U {
		goto n
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = V
	if V != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	W = 0
	if d != 0 {
		goto H
	}
	h = W
	i = 0
	goto e
m:
	a0 = m.Env.PyObject_VectorcallDict(m, u, Q, int32(-2147483646), int32(0))
	a = m.M
	d = a0
	goto G
E:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(A)+85)))
	if aX&8 == 0 {
		goto m
	}
	aY = *(*int32)(unsafe.Add(a, uint32(A)+28))
	S = aY
	goto F
H:
	a1 = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[93])))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(a2)+72))
	if Y == 0 {
		goto I
	}
	a3 = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, d, X)
	a = m.M
	g = a3
J:
	if g == 0 {
		h = W
		i = d
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto o
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	ab = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[89])))
	B = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[94])))
	a6 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, a5, B, a6)
	a = m.M
	if n == 0 {
		goto K
	}
	ac = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ac {
		j = n
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ac + 1
	j = n
p:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = m.G21
	if ba == bb {
		goto L
	}
	k = 0
	aj = b + 68
	o = c
	ak = -2147483646
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	al = Fn4772(m, o, aj, ak)
	a = m.M
	if k == 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < am {
		goto h
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = an
	if an != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto q
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ap
	if ap != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	aq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aq {
		goto r
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ar
	if ar != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	as = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < as {
		goto s
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = at
	if at != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
s:
	if al != 0 {
		p = al
		goto k
	}
	goto a
I:
	a4 = m.Env.PyObject_GetAttr(m, d, X)
	a = m.M
	g = a4
	goto J
t:
	h = g
	i = 0
	goto e
K:
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad == 0 {
		goto N
	}
	a7 = m.G16
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_GivenExceptionMatches(m, ad, a8)
	a = m.M
	if a9 == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	ae = Fn4790(m, B)
	a = m.M
	if ae == 0 {
		goto t
	}
	j = ae
	goto p
L:
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < af {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = af + 1
O:
	ag = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ag {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ag + 1
P:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto u
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	k = D
	aj = b + 64
	o = C
	ak = 3
	goto M
}
func Fn4900(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, aE, b, aF, w, x, F, aG, aH, e, r, aI, aJ, aK, s, G int32
	var y, H, aL, z, aM, l, I, t, aN, aO, aP, J, K, L, aQ, aR int32
	var aS, N, c, f, aT, aU, aV, O, P, Q, R, u, A, aW, aX, aY int32
	var S, T, aZ, a0, d, U, V, W, a1, X, a2, Y, a3, a4, g, Z int32
	var aa, ab, a5, B, a6, n, ac, ad, a7, a8, a9, ae, j, ba, bb, C int32
	var D, af, ag, ah, ai, k, aj, o, ak, al, am, an, ao, ap, aq, ar int32
	var as, at, h, i, au, av, aw, ax, ay, az, aA, p, v, aB, aC, aD int32
	var q int32
	var bc int64
	_, _ = aK, aP
	E = 0
	aE = m.G0
	b = aE - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	aF = m.G1
	bc = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bc
	if l3 == E {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto b
	}
	if w == 0 {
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
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 56949
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 104833
	aN = m.G12
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, t+104287, b)
	a = m.M
b:
	aD = m.G1
	Fn4766(m, aD+56724, 538, aD+922)
	a = m.M
	q = 0
c:
	m.G0 = b + 80
	return q
k:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		q = p
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aB {
		q = p
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aC
	if aC != 0 {
		q = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	q = p
	goto c
a:
	aA = m.G1
	Fn4766(m, aA+56724, 542, aA+922)
	a = m.M
	p = 0
	goto k
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto x
	}
	aT = m.G1
	aU = m.G6
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	m.Env.PyErr_SetString(m, aV, aT+43478)
	a = m.M
	O = 0
	h = O
	i = O
e:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto l
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if i == 0 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	if ax != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
f:
	if h == 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ay {
		goto a
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = az
	if az != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
y:
	L = m.Env.PyErr_Occurred(m)
	a = m.M
	if L == 0 {
		goto z
	}
	aQ = m.G16
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_GivenExceptionMatches(m, L, aR)
	a = m.M
	if aS == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
z:
	N = Fn4790(m, z)
	a = m.M
	if N == 0 {
		goto a
	}
	c = N
	goto d
A:
	if e == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
g:
	H = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[89])))
	z = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[90])))
	aM = *(*int32)(unsafe.Add(a, uint32(z)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aL, z, aM)
	a = m.M
	if l == 0 {
		goto y
	}
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < I {
		c = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = I + 1
	c = l
	goto d
i:
	if l2 != 1 {
		goto w
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < G {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = G + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	y = s
	goto g
j:
	aG = m.G1
	aH = Fn4845(m, l3, l1+l2<<2, b+64, b+60, l2, w, aG+56949)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aH < 0 {
		goto A
	}
	if l2 != 0 {
		y = e
		goto g
	}
	if e != 0 {
		y = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 56949
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 104833
	aI = m.G12
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, r+104287, b+32)
	a = m.M
	goto b
v:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < F {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = F + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	goto j
x:
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = P + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	Q = b + 68
	R = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[91])))
	A = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[92])))
	if A != aW {
		goto E
	}
	S = 24
F:
	T = *(*int32)(unsafe.Add(a, uint32(u+S)))
	if T == 0 {
		goto m
	}
	aZ = m.T0[T].(func(*base.Module, int32, int32, int32, int32) int32)(m, u, Q, -2147483646, 0)
	a = m.M
	d = aZ
G:
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < U {
		goto n
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = V
	if V != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	W = 0
	if d != 0 {
		goto H
	}
	h = W
	i = 0
	goto e
m:
	a0 = m.Env.PyObject_VectorcallDict(m, u, Q, int32(-2147483646), int32(0))
	a = m.M
	d = a0
	goto G
E:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(A)+85)))
	if aX&8 == 0 {
		goto m
	}
	aY = *(*int32)(unsafe.Add(a, uint32(A)+28))
	S = aY
	goto F
H:
	a1 = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[95])))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(a2)+72))
	if Y == 0 {
		goto I
	}
	a3 = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, d, X)
	a = m.M
	g = a3
J:
	if g == 0 {
		h = W
		i = d
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto o
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	ab = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[89])))
	B = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[96])))
	a6 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, a5, B, a6)
	a = m.M
	if n == 0 {
		goto K
	}
	ac = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ac {
		j = n
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ac + 1
	j = n
p:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = m.G21
	if ba == bb {
		goto L
	}
	k = 0
	aj = b + 68
	o = c
	ak = -2147483646
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	al = Fn4772(m, o, aj, ak)
	a = m.M
	if k == 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < am {
		goto h
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = an
	if an != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto q
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ap
	if ap != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	aq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aq {
		goto r
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ar
	if ar != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	as = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < as {
		goto s
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = at
	if at != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
s:
	if al != 0 {
		p = al
		goto k
	}
	goto a
I:
	a4 = m.Env.PyObject_GetAttr(m, d, X)
	a = m.M
	g = a4
	goto J
t:
	h = g
	i = 0
	goto e
K:
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad == 0 {
		goto N
	}
	a7 = m.G16
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_GivenExceptionMatches(m, ad, a8)
	a = m.M
	if a9 == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	ae = Fn4790(m, B)
	a = m.M
	if ae == 0 {
		goto t
	}
	j = ae
	goto p
L:
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < af {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = af + 1
O:
	ag = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ag {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ag + 1
P:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto u
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	k = D
	aj = b + 64
	o = C
	ak = 3
	goto M
}
func Fn6153(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aS, b, U, aT, w, V, F, W, G, X, H, aU, aV, I, Y, J int32
	var Z, x, aW, aX, aY, K, aZ, a0, aa, L, N, ab, a1, ac, ad, O int32
	var r, s, a2, a3, a4, a5, ae, af, y, d, a6, P, a7, t, ag, ah int32
	var a8, a9, ba, ai, g, aj, ak, al, am, an, ao, Q, bb, ap, bc, aq int32
	var bd, be, h, i, R, c, ar, as, z, bf, bg, at, bh, au, bi, bj int32
	var j, e, av, aw, S, bk, A, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, k, l, n, o, aH, T, aI, p, q, aJ, aK, f, B, aL, aM int32
	var u, C, bl, bm, bn, D, aN, aO, E, aP, aQ, aR, v int32
	var bo int64
	_, _ = aY, bn
	aS = m.G0
	b = aS - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	U = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aT
	bo = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bo
	if l3 == 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto c
	}
	if w == 0 {
		goto j
	}
	V = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto k
	case 2:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 90028
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 21920
	aW = m.G12
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, x+104287, b)
	a = m.M
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E == 0 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aP {
		goto i
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aQ
	if aQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
i:
	aR = m.G1
	Fn5898(m, aR+89638, 588, aR+1745)
	a = m.M
	v = 0
e:
	m.G0 = b + 80
	return v
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if D == 0 {
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aN {
		goto d
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aO
	if aO != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 90028
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 21920
	bl = m.G12
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, C+104287, b+32)
	a = m.M
	goto c
w:
	u = r + 2
	goto b
x:
	u = r + 3
	goto b
f:
	af = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a6 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[99])))
	P = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[100])))
	a7 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, a6, P, a7)
	a = m.M
	if t == 0 {
		goto y
	}
	ag = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ag {
		g = t
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ag + 1
	g = t
l:
	aj = m.Env.PyObject_IsInstance(m, y, g)
	a = m.M
	if aj != -1 {
		goto z
	}
	aB = g
	aC = 0
	aD = 589
A:
	k = 0
	l = aB
	n = aC
	o = aD
a:
	Fn5873(m, l)
	a = m.M
	Fn5873(m, k)
	a = m.M
	Fn5873(m, n)
	a = m.M
	aH = m.G1
	Fn5898(m, aH+89638, o, aH+1745)
	a = m.M
	T = 0
	aI = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aI == T {
		f = T
		goto g
	}
	p = aI
	q = T
h:
	aJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aJ {
		f = q
		goto g
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aK
	if aK != 0 {
		f = q
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	f = q
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B == 0 {
		v = f
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aL {
		v = f
		goto e
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aM
	if aM != 0 {
		v = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	v = f
	goto e
m:
	aa = (2 - l2) & 3
	if aa == 0 {
		O = l2
		goto B
	}
	L = l2
	N = b + 72 + l2<<2
	ab = aa
C:
	a1 = *(*int32)(unsafe.Add(a, uint32(N)))
	if a1 == 0 {
		u = L
		goto b
	}
	ac = L + 1
	ad = ab + -1
	if ad != 0 {
		L = ac
		N = N + 4
		ab = ad
		goto C
	}
	O = ac
B:
	if uint32(l2+1) < 3 {
		goto f
	}
	r = O
	s = b + 72 + O<<2
D:
	a2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if a2 == 0 {
		u = r
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if a3 != 0 {
		goto E
	}
	u = r + 1
	goto b
t:
	K = 0
	aZ = m.G1
	a0 = Fn6017(m, l3, V, b+56, K, b+72, l2, w, aZ+90028, K)
	a = m.M
	if a0 < K {
		goto c
	}
	goto m
j:
	if l2 != 2 {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Z {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Z + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	goto f
k:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	H = 0
	aU = m.G1
	aV = Fn6017(m, l3, V, b+56, H, b+72, l2, w, aU+90028, H)
	a = m.M
	if aV < H {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto m
u:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	goto k
E:
	a4 = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if a4 == 0 {
		goto w
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(s+12)))
	if a5 == 0 {
		goto x
	}
	ae = r + 4
	if ae != 2 {
		r = ae
		s = s + 16
		goto D
	}
	goto f
n:
	aG = 0
	k = aG
	l = aG
	n = aE
	o = aF
	goto a
o:
	aE = 0
	aF = 589
	goto n
y:
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto J
	}
	a8 = m.G16
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_GivenExceptionMatches(m, ah, a9)
	a = m.M
	if ba == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
J:
	ai = Fn5901(m, P)
	a = m.M
	if ai == 0 {
		goto o
	}
	g = ai
	goto l
z:
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ak {
		goto p
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	if al != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	if aj != 0 {
		goto K
	}
	am = m.G10
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
		Q = am
		goto L
	}
	ao = m.G10
	*(*int32)(unsafe.Add(a, uint32(ao))) = an + 1
	Q = ao
L:
	if d != 0 {
		p = d
		q = Q
		goto h
	}
	f = Q
	goto g
K:
	bb = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[101])))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bc)+72))
	if aq == 0 {
		goto M
	}
	bd = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, d, ap)
	a = m.M
	h = bd
N:
	i = 591
	R = 0
	if h == R {
		aE = R
		aF = i
		goto n
	}
	c = m.Env.PySequence_List(m, h)
	a = m.M
	if c == 0 {
		aB = h
		aC = R
		aD = i
		goto A
	}
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ar {
		goto q
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = as
	if as != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	z = 0
	bf = m.Env.PyList_Sort(m, c)
	a = m.M
	if z <= bf {
		goto O
	}
	k = c
	l = 0
	n = z
	o = i
	goto a
M:
	be = m.Env.PyObject_GetAttr(m, d, ap)
	a = m.M
	h = be
	goto N
O:
	bg = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[101])))
	bh = *(*int32)(unsafe.Add(a, uint32(y)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if au == 0 {
		goto P
	}
	bi = m.T0[au].(func(*base.Module, int32, int32) int32)(m, y, at)
	a = m.M
	j = bi
Q:
	if j != 0 {
		goto R
	}
	k = c
	l = 0
	n = z
	o = i
	goto a
P:
	bj = m.Env.PyObject_GetAttr(m, y, at)
	a = m.M
	j = bj
	goto Q
R:
	e = m.Env.PySequence_List(m, j)
	a = m.M
	if e == 0 {
		k = c
		l = j
		n = z
		o = i
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < av {
		goto r
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aw
	if aw != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	S = 0
	bk = m.Env.PyList_Sort(m, e)
	a = m.M
	if !(S <= bk) {
		k = c
		l = S
		n = e
		o = i
		goto a
	}
	A = m.Env.PyObject_RichCompare(m, c, e, int32(2))
	a = m.M
	if A == 0 {
		k = c
		l = S
		n = e
		o = i
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto s
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		p = d
		q = A
		goto h
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		p = d
		q = A
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	p = d
	q = A
	goto h
}
func Fn7353(m *base.Module) int32 {
	a := m.M
	var R, b, v, c, d, S, T, U, V, W, X, Y, Z, aa, ab, w int32
	var h, ac, ad, ae, af, ag, ah, ai, aj, x, e, ak, al, am, an, ao int32
	var ap, aq, ar, y, k, as, at, au, av, aw, ax, ay, z, i, az, aA int32
	var aB, aC, aD, aE, aF, aG, A, o, aH, aI, aJ, aK, aL, B, p, aM int32
	var aN, aO, aP, aQ, C, q, aR, aS, aT, aU, aV, D, f, aW, aX, aY int32
	var aZ, a0, a1, a2, a3, a4, a5, E, j, a6, a7, a8, a9, ba, bb, bc int32
	var bd, F, g, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, G, r, bo int32
	var bp, bq, br, bs, H, l, bt, bu, bv, bw, bx, by, bz, I, n, bA int32
	var J, bB, bC, bD, bE, K, L, N, t, O, u, P, Q, s int32
	var bF, bG int64
	R = m.G0
	b = R - 96
	m.G0 = b
	v = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		s = v
		goto b
	}
	d = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = U
	V = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = V
	W = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = W
	X = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[109])))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[110])))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[111])))
	w = Fn7377(m, b+60, b+64, Z, aa, ab, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[112]))) = w
	if w == 0 {
		goto a
	}
	h = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[109])))
	ai = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[110])))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[111])))
	x = Fn7377(m, b+56, b+64, ah, ai, aj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[114]))) = x
	if x == 0 {
		goto a
	}
	e = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	bF = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = bF
	al = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = al
	bG = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bG
	am = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = am
	an = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[109])))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[120])))
	ar = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[121])))
	y = Fn7377(m, b+52, b+64, ap, aq, ar, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[122]))) = y
	if y == 0 {
		goto a
	}
	k = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	at = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = at
	au = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = au
	av = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[109])))
	ax = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[124])))
	ay = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[125])))
	z = Fn7377(m, b+48, b+64, aw, ax, ay, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[126]))) = z
	if z == 0 {
		goto a
	}
	i = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[109])))
	aF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[124])))
	aG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[125])))
	A = Fn7377(m, b+44, b+64, aE, aF, aG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[129]))) = A
	if A == 0 {
		goto a
	}
	o = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[109])))
	aK = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[131])))
	aL = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[132])))
	B = Fn7377(m, b+40, b+64, aJ, aK, aL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[133]))) = B
	if B == 0 {
		goto a
	}
	p = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[109])))
	aP = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[136])))
	aQ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[137])))
	C = Fn7377(m, b+36, b+64, aO, aP, aQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[138]))) = C
	if C == 0 {
		goto a
	}
	q = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[109])))
	aU = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[140])))
	aV = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[141])))
	D = Fn7377(m, b+32, b+64, aT, aU, aV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[142]))) = D
	if D == 0 {
		goto a
	}
	f = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[109])))
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[149])))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[150])))
	E = Fn7377(m, b+28, b+64, a3, a4, a5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[151]))) = E
	if E == 0 {
		goto a
	}
	j = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[109])))
	bc = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[149])))
	bd = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[153])))
	F = Fn7377(m, b+24, b+64, bb, bc, bd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[154]))) = F
	if F == 0 {
		goto a
	}
	g = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[109])))
	bm = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[149])))
	bn = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[156])))
	G = Fn7377(m, b+20, b+64, bl, bm, bn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[157]))) = G
	if G == 0 {
		goto a
	}
	r = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[109])))
	br = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[159])))
	bs = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[160])))
	H = Fn7377(m, b+16, b+64, bq, br, bs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[161]))) = H
	if H == 0 {
		goto a
	}
	l = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[109])))
	by = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[163])))
	bz = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[164])))
	I = Fn7377(m, b+12, b+64, bx, by, bz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[165]))) = I
	if I == 0 {
		goto a
	}
	n = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bA
	J = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	bB = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[109])))
	bD = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[168])))
	bE = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[169])))
	K = Fn7377(m, b+8, b+64, bC, bD, bE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[170]))) = K
	if K == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		s = 0
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	t = 0
	if N == t {
		Q = t
		goto c
	}
	s = t
b:
	m.G0 = b + 96
	return s
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	s = Q
	goto b
a:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		s = v
		goto b
	}
	u = -1
	P = O + u
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		s = u
		goto b
	}
	Q = u
	goto c
}
func Fn8053(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aL, b, E, aM, F, G, O, H, aN, aO, P, aP, k, Q, I, R int32
	var aQ, l, S, J, T, aR, n, U, K, aS, o, aT, aU, aV, p, V int32
	var W, L, X, aW, q, Y, aX, r, Z, aY, s, aa, e, f, g, ab int32
	var t, N, ac, aZ, ad, ae, u, a0, v, a1, a2, a3, w, af, ag, x int32
	var ah, ai, y, aj, ak, al, a4, am, an, ao, ap, c, aq, ar, as, at int32
	var a5, h, a6, a7, a8, a9, ba, z, au, av, i, aw, ax, ay, az, aA int32
	var aB, d, A, aC, aD, B, aE, aF, C, aG, aH, D, aI, aJ, j int32
	var aK, bb, bc int64
	_, _, _ = aV, a0, a3
	aL = m.G0
	b = aL - 112
	m.G0 = b
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aK
	E = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aM
	bb = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bc
	if l3 == 0 {
		goto m
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto d
	}
	if F == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 41719
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 104833
	a1 = m.G12
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, v+104287, b)
	a = m.M
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < af {
		goto e
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ag
	if ag != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
e:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ah {
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ai
	if ai != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aj {
		goto g
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ak
	if ak != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	al = m.G1
	Fn7816(m, al+41692, 272, al+1028)
	a = m.M
	j = 0
c:
	m.G0 = b + 112
	return j
a:
	A = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if A == 0 {
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aC {
		goto h
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aD
	if aD != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	B = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if B == 0 {
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aE {
		goto i
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aF
	if aF != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	C = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if C == 0 {
		goto j
	}
	aG = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aG {
		goto j
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aH
	if aH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	D = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if D == 0 {
		j = d
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aI {
		j = d
		goto c
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aJ
	if aJ != 0 {
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	j = d
	goto c
o:
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	d = aA
	goto a
k:
	aw = m.G1
	Fn7816(m, aw+41692, 272, aw+1028)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		d = 0
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	az = 0
	if ay != 0 {
		d = az
		goto a
	}
	aA = az
	aB = i
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = N
	aq = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aq {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aq + 1
t:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ar {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ar + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = as + 1
v:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = g
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = at + 1
w:
	a5 = m.G2
	h = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[178])))
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[179])))
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[180])))
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[181])))
	ba = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[182])))
	z = Fn8036(m, a6, a5+4321, a7, c, a8, a9, ba)
	a = m.M
	if z == 0 {
		i = c
		goto k
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		d = z
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av == 0 {
		aA = z
		aB = c
		goto o
	}
	d = z
	goto a
q:
	a4 = *(*int32)(unsafe.Add(a, uint32(t)+152))
	am = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, t, 0)
	a = m.M
	if am != 0 {
		c = am
		goto p
	}
	an = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ao {
		i = an
		goto k
	}
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(ap))) = ao + 1
	i = ap
	goto k
l:
	ab = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[176])))
	N = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[177])))
	if ac < 1 {
		goto q
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if aZ != 96 {
		goto q
	}
	ad = m.G1
	ae = ac + -1
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[177]))) = ae
	u = *(*int32)(unsafe.Add(a, uint32(ad+939252+ae<<2)+1816))
	base.MemoryFill(m, u, int32(0), int32(96))
	a0 = m.Env.PyObject_Init(m, u, t)
	a = m.M
	m.Env.PyObject_GC_Track(m, u)
	a = m.M
	c = u
	goto p
m:
	if l2 != 1 {
		goto s
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < X {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = X + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = L
	aW = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[174])))
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Y {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = Y + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = q
	aX = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[174])))
	Z = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Z {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = Z + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = r
	aY = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[175])))
	aa = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aa {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aa + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	e = r
	f = q
	g = s
	goto l
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if p == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < V {
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = W
	if W != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
n:
	H = 0
	aN = m.G1
	aO = Fn8002(m, l3, l1+l2<<2, b+64, H, b+96, l2, F, aN+41719, H)
	a = m.M
	if aO < H {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if P != 0 {
		I = P
		goto B
	}
	aP = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[174])))
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Q {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = Q + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = k
	I = k
B:
	R = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if R != 0 {
		J = R
		goto D
	}
	aQ = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[174])))
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < S {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = S + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l
	J = l
D:
	T = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if T != 0 {
		K = T
		goto F
	}
	aR = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[175])))
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < U {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = U + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = n
	K = n
F:
	if l2 != 0 {
		e = J
		f = I
		g = K
		goto l
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aS != 0 {
		e = J
		f = I
		g = K
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 41719
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 104833
	aT = m.G12
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, o+104287, b+32)
	a = m.M
	goto d
r:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < O {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = O + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	goto n
}
func Fn8684(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, aI, b, Q, l, R, y, S, z, T, A, U, B, aJ, aK, C int32
	var V, D, W, E, X, n, aL, aM, aN, F, aO, aP, Y, Z, G, H int32
	var aQ, I, J, f, g, aR, aS, aT, aU, aa, ab, o, K, L, N, ac int32
	var aV, ad, ae, e, aW, aX, af, ag, ah, ai, c, O, aj, ak, al, am int32
	var aY, h, aZ, a0, a1, a2, a3, p, an, ao, i, ap, aq, ar, as, at int32
	var au, d, q, av, aw, r, ax, ay, s, az, aA, j, t, a4, a5, a6 int32
	var u, aB, aC, v, aD, aE, w, aF, aG, aH, k int32
	var a7, a8, x int64
	_, _, _ = aN, aW, a6
	P = 0
	aI = m.G0
	b = aI - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	Q = m.G1
	a7 = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a8
	if l3 == P {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto l
	}
	R = l1 + l2<<2
	switch l2 {
	case 0:
		goto r
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 34857
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21920
	aL = m.G12
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, n+104287, b)
	a = m.M
c:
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
	Fn8478(m, aH+34822, 58, aH+2303)
	a = m.M
	k = 0
d:
	m.G0 = b + 96
	return k
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if u == 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aB {
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aC
	if aC != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 34857
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 21920
	a4 = m.G12
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, t+104287, b+32)
	a = m.M
	goto b
u:
	j = g + 2
	goto a
v:
	j = g + 3
	goto a
w:
	j = l2 + H
	goto a
e:
	ab = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[185])))
	K = *(*int32)(unsafe.Add(a, uint32(b)+88))
	L = *(*int32)(unsafe.Add(a, uint32(b)+84))
	N = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[186])))
	if ac < 1 {
		goto o
	}
	aV = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aV != 32 {
		goto o
	}
	ad = m.G1
	ae = ac + -1
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[186]))) = ae
	e = *(*int32)(unsafe.Add(a, uint32(ad+945652+ae<<2)+2504))
	x = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = x
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(e))) = x
	aW = m.Env.PyObject_Init(m, e, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
x:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = O
	aj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aj {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aj + 1
y:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = N
	ak = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ak {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ak + 1
z:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = L
	al = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < al {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = al + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = K
	am = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < am {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = am + 1
B:
	aY = m.G2
	h = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[187])))
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[188])))
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[189])))
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[190])))
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[191])))
	p = Fn8686(m, aZ, aY+4736, a0, c, a1, a2, a3)
	a = m.M
	if p == 0 {
		i = c
		goto i
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		d = p
		goto f
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao == 0 {
		at = c
		au = p
		goto p
	}
	d = p
f:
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
		k = d
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < az {
		k = d
		goto d
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aA
	if aA != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	k = d
	goto d
q:
	Y = 3
	Z = l2 & Y
	if Z == Y {
		J = l2
		goto C
	}
	G = b + 80 + l2<<2
	H = 0
D:
	aQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if aQ == 0 {
		goto w
	}
	I = H + 1
	if Z^I != 3 {
		G = G + 4
		H = I
		goto D
	}
	J = l2 + I
C:
	if uint32(l2) < 3 {
		goto e
	}
	f = b + 80 + J<<2
	g = J
E:
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if aR == 0 {
		j = g
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aS != 0 {
		goto F
	}
	j = g + 1
	goto a
r:
	F = 0
	aO = m.G1
	aP = Fn8676(m, l3, R, b+64, F, b+80, l2, l, aO+34857, F)
	a = m.M
	if aP < F {
		goto b
	}
	goto q
l:
	if l2 != 3 {
		goto t
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < W {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = W + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < X {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = X + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	goto e
m:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < U {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = U + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	B = 0
	aJ = m.G1
	aK = Fn8676(m, l3, R, b+64, B, b+80, l2, l, aJ+34857, B)
	a = m.M
	if aK < B {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto q
n:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < T {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = T + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	goto m
s:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < S {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = S + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	goto n
F:
	aT = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aT == 0 {
		goto u
	}
	aU = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aU == 0 {
		goto v
	}
	aa = g + 4
	if aa != 3 {
		f = f + 16
		g = aa
		goto E
	}
	goto e
p:
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	d = au
	goto f
i:
	ap = m.G1
	Fn8478(m, ap+34822, 58, ap+2303)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aq {
		d = 0
		goto f
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ar
	as = 0
	if ar != 0 {
		d = as
		goto f
	}
	at = i
	au = as
	goto p
o:
	aX = *(*int32)(unsafe.Add(a, uint32(o)+152))
	af = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if af != 0 {
		c = af
		goto x
	}
	ag = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ah {
		i = ag
		goto i
	}
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah + 1
	i = ai
	goto i
}
func Fn8691(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, aI, b, Q, l, R, x, S, y, T, z, U, A, aJ, aK, B int32
	var V, C, W, D, X, n, aL, aM, aN, E, aO, aP, Y, Z, F, G int32
	var aQ, H, I, f, g, aR, aS, aT, aU, aa, ab, o, J, K, L, ac int32
	var aV, ad, ae, e, aW, aX, af, ag, ah, ai, c, N, aj, ak, al, am int32
	var aY, h, aZ, a0, a1, a2, a3, p, an, ao, i, ap, aq, ar, as, at int32
	var au, d, q, av, aw, r, ax, ay, s, az, aA, j, t, a4, a5, a6 int32
	var u, aB, aC, v, aD, aE, w, aF, aG, aH, k int32
	var a7, a8, O int64
	_, _, _ = aN, aW, a6
	P = 0
	aI = m.G0
	b = aI - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	Q = m.G1
	a7 = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a8
	if l3 == P {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto l
	}
	R = l1 + l2<<2
	switch l2 {
	case 0:
		goto r
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 34857
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21920
	aL = m.G12
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, n+104287, b)
	a = m.M
c:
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
	Fn8478(m, aH+34701, 61, aH+2303)
	a = m.M
	k = 0
d:
	m.G0 = b + 96
	return k
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if u == 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aB {
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aC
	if aC != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 34857
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 21920
	a4 = m.G12
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, t+104287, b+32)
	a = m.M
	goto b
u:
	j = g + 2
	goto a
v:
	j = g + 3
	goto a
w:
	j = l2 + G
	goto a
e:
	ab = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[192])))
	J = *(*int32)(unsafe.Add(a, uint32(b)+88))
	K = *(*int32)(unsafe.Add(a, uint32(b)+84))
	L = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[193])))
	if ac < 1 {
		goto o
	}
	aV = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aV != 28 {
		goto o
	}
	ad = m.G1
	ae = ac + -1
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[193]))) = ae
	e = *(*int32)(unsafe.Add(a, uint32(ad+945652+ae<<2)+2540))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	O = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = O
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(e))) = O
	aW = m.Env.PyObject_Init(m, e, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
x:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N
	aj = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aj {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aj + 1
y:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = L
	ak = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ak {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ak + 1
z:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K
	al = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < al {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = al + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = J
	am = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < am {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = am + 1
B:
	aY = m.G2
	h = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[187])))
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[194])))
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[189])))
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[195])))
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[191])))
	p = Fn8686(m, aZ, aY+4737, a0, c, a1, a2, a3)
	a = m.M
	if p == 0 {
		i = c
		goto i
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		d = p
		goto f
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao == 0 {
		at = c
		au = p
		goto p
	}
	d = p
f:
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
		k = d
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < az {
		k = d
		goto d
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aA
	if aA != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	k = d
	goto d
q:
	Y = 3
	Z = l2 & Y
	if Z == Y {
		I = l2
		goto C
	}
	F = b + 80 + l2<<2
	G = 0
D:
	aQ = *(*int32)(unsafe.Add(a, uint32(F)))
	if aQ == 0 {
		goto w
	}
	H = G + 1
	if Z^H != 3 {
		F = F + 4
		G = H
		goto D
	}
	I = l2 + H
C:
	if uint32(l2) < 3 {
		goto e
	}
	f = b + 80 + I<<2
	g = I
E:
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if aR == 0 {
		j = g
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aS != 0 {
		goto F
	}
	j = g + 1
	goto a
r:
	E = 0
	aO = m.G1
	aP = Fn8676(m, l3, R, b+64, E, b+80, l2, l, aO+34857, E)
	a = m.M
	if aP < E {
		goto b
	}
	goto q
l:
	if l2 != 3 {
		goto t
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < V {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = V + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < W {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = W + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < X {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = X + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	goto e
m:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < U {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = U + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	A = 0
	aJ = m.G1
	aK = Fn8676(m, l3, R, b+64, A, b+80, l2, l, aJ+34857, A)
	a = m.M
	if aK < A {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto q
n:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < T {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = T + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	goto m
s:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < S {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = S + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	goto n
F:
	aT = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aT == 0 {
		goto u
	}
	aU = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aU == 0 {
		goto v
	}
	aa = g + 4
	if aa != 3 {
		f = f + 16
		g = aa
		goto E
	}
	goto e
p:
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	d = au
	goto f
i:
	ap = m.G1
	Fn8478(m, ap+34701, 61, ap+2303)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aq {
		d = 0
		goto f
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ar
	as = 0
	if ar != 0 {
		d = as
		goto f
	}
	at = i
	au = as
	goto p
o:
	aX = *(*int32)(unsafe.Add(a, uint32(o)+152))
	af = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if af != 0 {
		c = af
		goto x
	}
	ag = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ah {
		i = ag
		goto i
	}
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah + 1
	i = ai
	goto i
}
func Fn8694(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, aI, b, Q, l, R, y, S, z, T, A, U, B, aJ, aK, C int32
	var V, D, W, E, X, n, aL, aM, aN, F, aO, aP, Y, Z, G, H int32
	var aQ, I, J, f, g, aR, aS, aT, aU, aa, ab, o, K, L, N, ac int32
	var aV, ad, ae, e, aW, aX, af, ag, ah, ai, c, O, aj, ak, al, am int32
	var aY, h, aZ, a0, a1, a2, a3, p, an, ao, i, ap, aq, ar, as, at int32
	var au, d, q, av, aw, r, ax, ay, s, az, aA, j, t, a4, a5, a6 int32
	var u, aB, aC, v, aD, aE, w, aF, aG, aH, k int32
	var a7, a8, x int64
	_, _, _ = aN, aW, a6
	P = 0
	aI = m.G0
	b = aI - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	Q = m.G1
	a7 = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a8
	if l3 == P {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto l
	}
	R = l1 + l2<<2
	switch l2 {
	case 0:
		goto r
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 34857
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21920
	aL = m.G12
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, n+104287, b)
	a = m.M
c:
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
	Fn8478(m, aH+34782, 78, aH+2303)
	a = m.M
	k = 0
d:
	m.G0 = b + 96
	return k
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if u == 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aB {
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aC
	if aC != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 34857
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 21920
	a4 = m.G12
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, t+104287, b+32)
	a = m.M
	goto b
u:
	j = g + 2
	goto a
v:
	j = g + 3
	goto a
w:
	j = l2 + H
	goto a
e:
	ab = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[196])))
	K = *(*int32)(unsafe.Add(a, uint32(b)+88))
	L = *(*int32)(unsafe.Add(a, uint32(b)+84))
	N = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[197])))
	if ac < 1 {
		goto o
	}
	aV = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aV != 32 {
		goto o
	}
	ad = m.G1
	ae = ac + -1
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[197]))) = ae
	e = *(*int32)(unsafe.Add(a, uint32(ad+945652+ae<<2)+2612))
	x = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = x
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(e))) = x
	aW = m.Env.PyObject_Init(m, e, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
x:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = O
	aj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aj {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aj + 1
y:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = N
	ak = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ak {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ak + 1
z:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = L
	al = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < al {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = al + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = K
	am = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < am {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = am + 1
B:
	aY = m.G2
	h = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[187])))
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[198])))
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[189])))
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[199])))
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[191])))
	p = Fn8686(m, aZ, aY+4738, a0, c, a1, a2, a3)
	a = m.M
	if p == 0 {
		i = c
		goto i
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		d = p
		goto f
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao == 0 {
		at = c
		au = p
		goto p
	}
	d = p
f:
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
		k = d
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < az {
		k = d
		goto d
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aA
	if aA != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	k = d
	goto d
q:
	Y = 3
	Z = l2 & Y
	if Z == Y {
		J = l2
		goto C
	}
	G = b + 80 + l2<<2
	H = 0
D:
	aQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if aQ == 0 {
		goto w
	}
	I = H + 1
	if Z^I != 3 {
		G = G + 4
		H = I
		goto D
	}
	J = l2 + I
C:
	if uint32(l2) < 3 {
		goto e
	}
	f = b + 80 + J<<2
	g = J
E:
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if aR == 0 {
		j = g
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aS != 0 {
		goto F
	}
	j = g + 1
	goto a
r:
	F = 0
	aO = m.G1
	aP = Fn8676(m, l3, R, b+64, F, b+80, l2, l, aO+34857, F)
	a = m.M
	if aP < F {
		goto b
	}
	goto q
l:
	if l2 != 3 {
		goto t
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < W {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = W + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < X {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = X + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	goto e
m:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < U {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = U + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	B = 0
	aJ = m.G1
	aK = Fn8676(m, l3, R, b+64, B, b+80, l2, l, aJ+34857, B)
	a = m.M
	if aK < B {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto q
n:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < T {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = T + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	goto m
s:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < S {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = S + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	goto n
F:
	aT = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aT == 0 {
		goto u
	}
	aU = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aU == 0 {
		goto v
	}
	aa = g + 4
	if aa != 3 {
		f = f + 16
		g = aa
		goto E
	}
	goto e
p:
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	d = au
	goto f
i:
	ap = m.G1
	Fn8478(m, ap+34782, 78, ap+2303)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aq {
		d = 0
		goto f
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ar
	as = 0
	if ar != 0 {
		d = as
		goto f
	}
	at = i
	au = as
	goto p
o:
	aX = *(*int32)(unsafe.Add(a, uint32(o)+152))
	af = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if af != 0 {
		c = af
		goto x
	}
	ag = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ah {
		i = ag
		goto i
	}
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah + 1
	i = ai
	goto i
}
func Fn8696(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, aI, b, Q, l, R, x, S, y, T, z, U, A, aJ, aK, B int32
	var V, C, W, D, X, n, aL, aM, aN, E, aO, aP, Y, Z, F, G int32
	var aQ, H, I, e, f, aR, aS, aT, aU, aa, ab, o, J, K, L, ac int32
	var aV, ad, ae, g, aW, aX, af, ag, ah, ai, c, N, aj, ak, al, am int32
	var aY, h, aZ, a0, a1, a2, a3, p, an, ao, i, ap, aq, ar, as, at int32
	var au, d, q, av, aw, r, ax, ay, s, az, aA, j, t, a4, a5, a6 int32
	var u, aB, aC, v, aD, aE, w, aF, aG, aH, k int32
	var a7, a8, O int64
	_, _, _ = aN, aW, a6
	P = 0
	aI = m.G0
	b = aI - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	Q = m.G1
	a7 = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a8
	if l3 == P {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto l
	}
	R = l1 + l2<<2
	switch l2 {
	case 0:
		goto r
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 34857
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21920
	aL = m.G12
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, n+104287, b)
	a = m.M
c:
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
	Fn8478(m, aH+34657, 81, aH+2303)
	a = m.M
	k = 0
d:
	m.G0 = b + 96
	return k
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if u == 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aB {
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aC
	if aC != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 34857
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 21920
	a4 = m.G12
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, t+104287, b+32)
	a = m.M
	goto b
u:
	j = f + 2
	goto a
v:
	j = f + 3
	goto a
w:
	j = l2 + G
	goto a
e:
	ab = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[200])))
	J = *(*int32)(unsafe.Add(a, uint32(b)+88))
	K = *(*int32)(unsafe.Add(a, uint32(b)+84))
	L = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[201])))
	if ac < 1 {
		goto o
	}
	aV = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aV != 24 {
		goto o
	}
	ad = m.G1
	ae = ac + -1
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[201]))) = ae
	g = *(*int32)(unsafe.Add(a, uint32(ad+945652+ae<<2)+2648))
	O = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = O
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(g))) = O
	aW = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
x:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N
	aj = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aj {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aj + 1
y:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = L
	ak = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ak {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ak + 1
z:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K
	al = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < al {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = al + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = J
	am = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < am {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = am + 1
B:
	aY = m.G2
	h = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[187])))
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[202])))
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[189])))
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[203])))
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[191])))
	p = Fn8686(m, aZ, aY+4739, a0, c, a1, a2, a3)
	a = m.M
	if p == 0 {
		i = c
		goto i
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		d = p
		goto f
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao == 0 {
		at = c
		au = p
		goto p
	}
	d = p
f:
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
		k = d
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < az {
		k = d
		goto d
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aA
	if aA != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	k = d
	goto d
q:
	Y = 3
	Z = l2 & Y
	if Z == Y {
		I = l2
		goto C
	}
	F = b + 80 + l2<<2
	G = 0
D:
	aQ = *(*int32)(unsafe.Add(a, uint32(F)))
	if aQ == 0 {
		goto w
	}
	H = G + 1
	if Z^H != 3 {
		F = F + 4
		G = H
		goto D
	}
	I = l2 + H
C:
	if uint32(l2) < 3 {
		goto e
	}
	e = b + 80 + I<<2
	f = I
E:
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	if aR == 0 {
		j = f
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aS != 0 {
		goto F
	}
	j = f + 1
	goto a
r:
	E = 0
	aO = m.G1
	aP = Fn8676(m, l3, R, b+64, E, b+80, l2, l, aO+34857, E)
	a = m.M
	if aP < E {
		goto b
	}
	goto q
l:
	if l2 != 3 {
		goto t
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < V {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = V + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < W {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = W + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < X {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = X + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	goto e
m:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < U {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = U + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	A = 0
	aJ = m.G1
	aK = Fn8676(m, l3, R, b+64, A, b+80, l2, l, aJ+34857, A)
	a = m.M
	if aK < A {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto q
n:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < T {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = T + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	goto m
s:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < S {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = S + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	goto n
F:
	aT = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if aT == 0 {
		goto u
	}
	aU = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aU == 0 {
		goto v
	}
	aa = f + 4
	if aa != 3 {
		e = e + 16
		f = aa
		goto E
	}
	goto e
p:
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	d = au
	goto f
i:
	ap = m.G1
	Fn8478(m, ap+34657, 81, ap+2303)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aq {
		d = 0
		goto f
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ar
	as = 0
	if ar != 0 {
		d = as
		goto f
	}
	at = i
	au = as
	goto p
o:
	aX = *(*int32)(unsafe.Add(a, uint32(o)+152))
	af = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if af != 0 {
		c = af
		goto x
	}
	ag = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ah {
		i = ag
		goto i
	}
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah + 1
	i = ai
	goto i
}
func Fn8752(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, aE, b, aF, B, C, R, D, aG, aH, j, t, aI, aJ, aK, u int32
	var S, e, aL, T, aM, U, aN, v, aO, aP, aQ, V, W, aR, g, q int32
	var aS, X, aT, Y, aU, aV, c, E, Z, aa, F, aW, ab, ac, aX, aY int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, w, G, a8, H, x, ad, d int32
	var a9, ae, ba, af, bb, bc, k, ag, bd, y, be, bf, bg, ah, f, ai int32
	var aj, bh, ak, bi, al, bj, bk, h, bl, z, bm, bn, bo, am, i, an int32
	var ao, I, bp, bq, br, ap, bs, bt, bu, J, K, L, N, aq, ar, as int32
	var O, P, at, au, av, aw, ax, ay, az, l, n, o, p, aA, r, A int32
	var aB, aC, aD, s int32
	var bv int64
	_, _ = aK, aQ
	Q = 0
	aE = m.G0
	b = aE - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	aF = m.G1
	bv = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[204])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bv
	if l3 == Q {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto a
	}
	if B == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 87816
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 104833
	aO = m.G12
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, v+104287, b)
	a = m.M
a:
	aD = m.G1
	Fn8478(m, aD+87380, 382, aD+2303)
	a = m.M
	s = 0
c:
	m.G0 = b + 96
	return s
h:
	q = 0
	if g == q {
		l = q
		n = q
		o = q
		p = q
		goto b
	}
	aS = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[206])))
	aT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if Y == 0 {
		goto v
	}
	aU = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, g, X)
	a = m.M
	c = aU
w:
	if c != 0 {
		goto x
	}
	E = 0
	l = E
	n = E
	o = E
	p = g
b:
	Fn8439(m, p)
	a = m.M
	Fn8439(m, n)
	a = m.M
	Fn8439(m, l)
	a = m.M
	Fn8439(m, o)
	a = m.M
	aA = m.G1
	Fn8478(m, aA+87380, 383, aA+2303)
	a = m.M
	r = q
y:
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A == 0 {
		s = r
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aB {
		s = r
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aC
	if aC != 0 {
		s = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	s = r
	goto c
z:
	aR = m.Env.PyObject_GetAttr(m, e, T)
	a = m.M
	g = aR
	goto h
A:
	if j == 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < V {
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = W
	if W != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
d:
	aL = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[205])))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aM)+72))
	if U == 0 {
		goto z
	}
	aN = m.T0[U].(func(*base.Module, int32, int32) int32)(m, e, T)
	a = m.M
	g = aN
	goto h
f:
	if l2 != 1 {
		goto u
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < S {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = S + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	e = u
	goto d
g:
	D = 0
	aG = m.G1
	aH = Fn8676(m, l3, l1+l2<<2, b+64, D, b+60, l2, B, aG+87816, D)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aH < D {
		goto A
	}
	if l2 != 0 {
		e = j
		goto d
	}
	if j != 0 {
		e = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 87816
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 104833
	aI = m.G12
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, t+104287, b+32)
	a = m.M
	goto a
t:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto g
v:
	aV = m.Env.PyObject_GetAttr(m, g, X)
	a = m.M
	c = aV
	goto w
x:
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Z {
		goto i
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	if aa != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aW = m.G27
	if F != aW {
		goto D
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if ab <= 1073741823 {
		goto E
	}
	d = c
e:
	a9 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[208])))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ba)+72))
	if af == 0 {
		goto F
	}
	bb = m.T0[af].(func(*base.Module, int32, int32) int32)(m, e, ae)
	a = m.M
	k = bb
G:
	if k != 0 {
		goto H
	}
	ag = 0
	O = ag
	P = ag
j:
	l = O
	n = 0
	o = P
	p = d
	goto b
k:
	if 1073741823 < H {
		d = x
		goto e
	}
	ad = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		d = x
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = x
	goto e
D:
	aX = m.G28
	if F != aX {
		goto I
	}
	aY = m.G28
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+44))
	a0 = m.T0[aZ].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	w = a0
l:
	if w != 0 {
		goto J
	}
	G = 0
	l = G
	n = c
	o = G
	p = G
	goto b
E:
	ac = ab + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	H = ac
	x = c
	goto k
I:
	a1 = m.G29
	if F == a1 {
		a2 = m.G29
		a3 = *(*int32)(unsafe.Add(a, uint32(a2)+44))
		a4 = m.T0[a3].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		w = a4
		goto l
	}
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[207])))
	a7 = m.Env.PyObject_Format(m, c, a6)
	a = m.M
	w = a7
	goto l
J:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	H = a8
	x = w
	goto k
F:
	bc = m.Env.PyObject_GetAttr(m, e, ae)
	a = m.M
	k = bc
	goto G
m:
	az = 0
	l = az
	n = k
	o = az
	p = d
	goto b
K:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto n
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto o
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		goto p
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	r = as
	goto y
H:
	bd = m.G1
	y = m.Env.PyObject_Repr(m, k)
	a = m.M
	if y == 0 {
		goto m
	}
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[207])))
	bf = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bg = m.G27
	if bf == bg {
		f = y
		goto L
	}
	ah = Fn8745(m, y, be)
	a = m.M
	if ah == 0 {
		goto m
	}
	f = ah
L:
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ai {
		goto q
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aj
	if aj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	bh = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[209])))
	bi = *(*int32)(unsafe.Add(a, uint32(e)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bi)+72))
	if al == 0 {
		goto M
	}
	bj = m.T0[al].(func(*base.Module, int32, int32) int32)(m, e, ak)
	a = m.M
	h = bj
N:
	if h != 0 {
		goto O
	}
	O = f
	P = 0
	goto j
M:
	bk = m.Env.PyObject_GetAttr(m, e, ak)
	a = m.M
	h = bk
	goto N
O:
	bl = m.G1
	z = m.Env.PyObject_Repr(m, h)
	a = m.M
	if z == 0 {
		l = f
		n = h
		o = 0
		p = d
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[207])))
	bn = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bo = m.G27
	if bn == bo {
		i = z
		goto r
	}
	am = Fn8745(m, z, bm)
	a = m.M
	if am != 0 {
		i = am
		goto r
	}
	l = f
	n = h
	o = 0
	p = d
	goto b
r:
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < an {
		goto s
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ao
	if ao != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	I = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	ap = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bs = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(i)+8))
	J = 25
	K = 31
	L = 2
	N = 7
	aq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(i)+16))
	as = Fn8677(m, b+64, 6, bs+bt+bu+14, ap<<(uint(J)%32)>>(uint(K)%32)+int32(uint32(ap)>>(uint(L)%32))&N|(aq<<(uint(J)%32)>>(uint(K)%32)+int32(uint32(aq)>>(uint(L)%32))&N)|(ar<<(uint(J)%32)>>(uint(K)%32)+int32(uint32(ar)>>(uint(L)%32))&N))
	a = m.M
	if as != 0 {
		goto K
	}
	O = f
	P = i
	goto j
}
func Fn9337(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, aJ, b, J, y, z, K, A, L, B, N, aK, aL, O, aM, l int32
	var P, C, Q, aN, R, aO, S, D, aP, n, aQ, aR, aS, o, T, U int32
	var p, V, W, q, X, E, F, G, Y, aT, r, Z, H, aU, aa, aV int32
	var ab, i, c, aW, ac, e, aX, ad, aY, f, aZ, ae, af, ag, a0, a1 int32
	var a2, s, ah, ai, t, aj, ak, al, a3, am, an, a4, a5, a6, a7, ao int32
	var ap, aq, a8, I, ar, a9, ba, d, bb, as, bc, at, bd, be, au, av int32
	var aw, ax, ay, az, u, aA, aB, g, aC, h, v, aD, aE, w, aF, aG int32
	var x, aH, aI, j int32
	var bf, bg int64
	_, _, _ = aS, aZ, a2
	k = 0
	aJ = m.G0
	b = aJ - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	J = m.G1
	bf = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[213])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[214])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bg
	if l3 == k {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto e
	}
	if y == 0 {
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
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 80351
	aZ = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto w
	}
	ae = f + 5130
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae
	if l2 < 1 {
		goto y
	}
	af = 3
z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = af
	if l2 < 1 {
		goto A
	}
	ag = f + 21920
B:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ag
	a0 = m.G12
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, f+104287, b)
	a = m.M
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if s == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ah {
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ai
	if ai != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if t == 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aj {
		goto g
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ak
	if ak != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	al = m.G1
	Fn9085(m, al+78218, 197, al+1075)
	a = m.M
	j = 0
c:
	m.G0 = b + 96
	return j
o:
	an = 0
	if an <= am {
		goto C
	}
	g = 198
a:
	aC = m.G1
	Fn9085(m, aC+78218, g, aC+1075)
	a = m.M
	h = an
p:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		goto h
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aE
	if aE != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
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
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x == 0 {
		j = h
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aH {
		j = h
		goto c
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aI
	if aI != 0 {
		j = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	j = h
	goto c
D:
	a3 = m.Env.PyObject_SetAttr(m, e, ac, i)
	a = m.M
	am = a3
	goto o
d:
	aW = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[216])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(aX)+76))
	if ad == 0 {
		goto D
	}
	aY = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, e, ac, i)
	a = m.M
	am = aY
	goto o
k:
	switch l2 + -1 {
	case 0:
		E = 0
		F = k
		goto q
	case 1:
		W = k
		goto r
	case 2:
		goto E
	default:
		goto v
	}
e:
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if o == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < T {
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = U
	if U != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
l:
	aK = m.G1
	aL = Fn9277(m, l3, l1+l2<<2, b+64, b+80, l2, y, aK+80351)
	a = m.M
	if aL < 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if O != 0 {
		C = O
		goto F
	}
	aM = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[215])))
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < P {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = P + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l
	C = l
F:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Q != 0 {
		D = Q
		goto H
	}
	aN = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < R {
		goto I
	}
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(aO))) = R + 1
I:
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	D = S
H:
	if l2 != 0 {
		i = C
		c = D
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aP != 0 {
		i = C
		c = D
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 104833
	aQ = m.G12
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, n+104287, b+32)
	a = m.M
	goto e
m:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	goto l
n:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	goto m
u:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	goto n
q:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	if E != 0 {
		H = E
		goto N
	}
	aT = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[215])))
	Z = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Z {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = Z + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	H = r
N:
	if F != 0 {
		i = H
		c = F
		goto d
	}
	aU = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < aa {
		goto P
	}
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(aV))) = aa + 1
P:
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	i = H
	c = ab
	goto d
r:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = X + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	E = q
	F = W
	goto q
E:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
	W = p
	goto r
w:
	ae = f + 5883
	goto x
y:
	af = 1
	goto z
A:
	ag = f + 104833
	goto B
C:
	a4 = m.G9
	if c == a4 {
		goto s
	}
	a5 = m.G10
	if c == a5 {
		goto s
	}
	a6 = m.G5
	if c != a6 {
		goto S
	}
s:
	a7 = m.G9
	ap = base.B2i32(c == a7)
T:
	if ap == 0 {
		goto U
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		d = c
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aq + 1
	d = c
j:
	bb = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[218])))
	bc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bc)+76))
	if at == 0 {
		goto V
	}
	bd = m.T0[at].(func(*base.Module, int32, int32, int32) int32)(m, e, as, d)
	a = m.M
	au = bd
W:
	if au < 0 {
		goto X
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		goto t
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	ax = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ay {
		h = ax
		goto p
	}
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(az))) = ay + 1
	h = az
	goto p
S:
	ao = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= ao {
		ap = ao
		goto T
	}
	g = 199
	goto a
U:
	a8 = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[217])))
	ar = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ar {
		d = I
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ar + 1
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[217])))
	d = ba
	goto j
V:
	be = m.Env.PyObject_SetAttr(m, e, as, d)
	a = m.M
	au = be
	goto W
X:
	u = 199
	if d == 0 {
		g = u
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aA {
		g = u
		goto a
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	if aB != 0 {
		g = u
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = u
	goto a
}
func Fn9864(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, aH, b, aI, A, B, O, aJ, aK, k, s, aL, aM, aN, t, P int32
	var c, l, aO, C, n, aP, Q, D, u, aQ, aR, aS, R, S, T, E int32
	var U, aT, p, f, g, aU, V, aV, W, aW, aX, e, aY, X, aZ, Y int32
	var a0, a1, o, Z, aa, ab, v, ac, ad, ae, af, ag, ah, F, a2, a3 int32
	var a4, G, ai, a5, aj, a6, a7, d, ak, a8, a9, al, ba, bb, bc, H int32
	var am, an, I, ao, ap, J, aq, ar, K, as, at, w, x, au, av, q int32
	var h, y, aw, ax, z, ay, az, aA, aB, aC, L, aD, i, j, aE, aF int32
	var aG, r int32
	var bd int64
	_, _ = aN, aS
	N = 0
	aH = m.G0
	b = aH - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	aI = m.G1
	bd = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bd
	if l3 == N {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto a
	}
	if A == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 62977
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 104833
	aQ = m.G12
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, u+104287, b)
	a = m.M
a:
	aG = m.G1
	Fn9652(m, aG+62899, 860, aG+2501)
	a = m.M
	r = 0
c:
	m.G0 = b + 80
	return r
m:
	aU = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[220])))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aV)+72))
	if W == 0 {
		goto w
	}
	aW = m.T0[W].(func(*base.Module, int32, int32) int32)(m, c, V)
	a = m.M
	e = aW
x:
	if e == 0 {
		goto n
	}
	aY = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[221])))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aZ)+72))
	if Y == 0 {
		goto y
	}
	a0 = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, e, X)
	a = m.M
	o = a0
z:
	if o == 0 {
		goto n
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto o
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	ab = *(*int32)(unsafe.Add(a, uint32(l)+92))
	v = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = p
	if v == 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ac {
		goto e
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ad
	if ad != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
e:
	if f == 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if af != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	if g == 0 {
		i = c
		j = o
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ag {
		i = c
		j = o
		goto b
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ah
	if ah != 0 {
		i = c
		j = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = c
	j = o
b:
	aE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aE {
		r = j
		goto c
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aF
	if aF != 0 {
		r = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	r = j
	goto c
A:
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < T {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = T + 1
B:
	E = *(*int32)(unsafe.Add(a, uint32(n)+4))
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < U {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = U + 1
C:
	aT = m.Env.PyException_GetTraceback(m, n)
	a = m.M
	p = n
	f = E
	g = aT
	goto m
D:
	if k == 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < R {
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = S
	if S != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	l = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(l)+92))
	C = aO
E:
	n = *(*int32)(unsafe.Add(a, uint32(C)))
	if n == 0 {
		goto F
	}
	aP = m.G5
	if n != aP {
		goto A
	}
F:
	Q = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if Q != 0 {
		C = Q
		goto E
	}
	D = 0
	p = D
	f = D
	g = D
	goto m
k:
	if l2 != 1 {
		goto v
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < P {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = P + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	c = t
	goto g
l:
	aJ = m.G1
	aK = Fn9778(m, l3, l1+l2<<2, b+56, b+68, l2, A, aJ+62977)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aK < 0 {
		goto D
	}
	if l2 != 0 {
		c = k
		goto g
	}
	if k != 0 {
		c = k
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 62977
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 104833
	aL = m.G12
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, s+104287, b+32)
	a = m.M
	goto a
u:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	goto l
w:
	aX = m.Env.PyObject_GetAttr(m, c, V)
	a = m.M
	e = aX
	goto x
n:
	Fn9627(m, e)
	a = m.M
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	a2 = m.G4
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = Fn9651(m, l, a3)
	a = m.M
	if a4 != 0 {
		goto I
	}
	Fn9654(m, l, f, p, g)
	a = m.M
	q = 863
	h = F
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aw {
		goto h
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ax
	if ax != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ay {
		goto i
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = az
	if az != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	if h == 0 {
		goto j
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aA {
		goto j
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aB
	if aB != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	aC = m.G1
	Fn9652(m, aC+62899, q, aC+2501)
	a = m.M
	L = 0
	aD = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aD == L {
		r = L
		goto c
	}
	i = aD
	j = L
	goto b
y:
	a1 = m.Env.PyObject_GetAttr(m, e, X)
	a = m.M
	o = a1
	goto z
I:
	G = m.G1
	Fn9652(m, G+62899, 863, G+2501)
	a = m.M
	Fn9653(m, l, b+76, b+56, b+72)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[222])))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if aj == 0 {
		goto J
	}
	a6 = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, c, ai)
	a = m.M
	d = a6
K:
	if d == 0 {
		goto p
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a8 = m.G11
	a9 = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[221])))
	if ak == a8 {
		goto L
	}
	ba = m.G33
	if ak != ba {
		goto M
	}
L:
	bb = Fn9830(m, d, al)
	a = m.M
	H = bb
N:
	if H == 0 {
		goto p
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto q
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	I = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ao = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ao {
		goto r
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ap
	if ap != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
r:
	J = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aq = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aq {
		goto s
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ar
	if ar != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
s:
	K = *(*int32)(unsafe.Add(a, uint32(b)+72))
	as = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < as {
		goto t
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = at
	if at != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
t:
	Fn9654(m, l, f, p, g)
	a = m.M
	i = c
	j = H
	goto b
J:
	a7 = m.Env.PyObject_GetAttr(m, c, ai)
	a = m.M
	d = a7
	goto K
p:
	w = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn9654(m, l, f, p, g)
	a = m.M
	x = 865
	if w == 0 {
		q = x
		h = d
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < au {
		q = x
		h = d
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = av
	if av != 0 {
		q = x
		h = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	q = x
	h = d
	goto d
M:
	bc = m.Env.PyObject_GetItem(m, d, al)
	a = m.M
	H = bc
	goto N
}
func Fn10048(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ax, b, E, ay, n, F, v, G, w, H, x, az, aA, y, I, z int32
	var J, o, aB, aC, aD, A, aE, aF, K, B, C, L, aG, N, O, D int32
	var f, g, aH, aI, aJ, aK, P, j, c, Q, aL, aM, h, R, S, aN int32
	var T, aO, U, aP, aQ, d, p, aR, aS, aT, aU, V, W, X, Y, Z int32
	var aV, aW, q, aa, ab, ac, ad, ae, aX, aY, af, ag, ah, ai, aj, i int32
	var ak, r, al, am, an, e, ao, ap, aq, ar, k, s, aZ, a0, a1, t int32
	var as, at, u, au, av, aw, l int32
	var a2 int64
	_, _ = aD, a1
	ax = m.G0
	b = ax - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ay
	a2 = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a2
	if l3 == 0 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto c
	}
	if n == 0 {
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
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 35618
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 21920
	aB = m.G12
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, o+104287, b)
	a = m.M
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < au {
		goto h
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = av
	if av != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	aw = m.G1
	Fn9920(m, aw+35531, 347, aw+1941)
	a = m.M
	l = 0
e:
	m.G0 = b + 80
	return l
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < as {
		goto d
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = at
	if at != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 35618
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 21920
	aZ = m.G12
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, s+104287, b+32)
	a = m.M
	goto c
v:
	k = f + 2
	goto a
w:
	k = f + 3
	goto a
f:
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Q + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	aL = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	h = m.Env.PyObject_VectorcallMethod(m, aM, b+56, int32(-2147483646), int32(0))
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto l
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if h == 0 {
		goto y
	}
	aN = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[226])))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aO)+72))
	if U == 0 {
		goto z
	}
	aP = m.T0[U].(func(*base.Module, int32, int32) int32)(m, c, T)
	a = m.M
	d = aP
A:
	p = 357
	if d == 0 {
		i = p
		goto b
	}
	aR = m.G9
	if d == aR {
		goto m
	}
	aS = m.G10
	if d == aS {
		goto m
	}
	aT = m.G5
	if d != aT {
		goto B
	}
m:
	aU = m.G9
	W = base.B2i32(d == aU)
C:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto n
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if W == 0 {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Z + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	q = m.Env.PyObject_VectorcallMethod(m, aW, b+56, int32(-2147483646), int32(0))
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto o
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if q != 0 {
		goto E
	}
	i = 358
b:
	ak = m.G1
	Fn9920(m, ak+35531, i, ak+1941)
	a = m.M
	r = 0
F:
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < al {
		e = r
		goto i
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = am
	if am != 0 {
		e = r
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	e = r
i:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto p
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if j == 0 {
		l = e
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aq {
		l = e
		goto e
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ar
	if ar != 0 {
		l = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = e
	goto e
q:
	K = (2 - l2) & 3
	if K == 0 {
		D = l2
		goto G
	}
	B = l2
	C = b + 72 + l2<<2
	L = K
H:
	aG = *(*int32)(unsafe.Add(a, uint32(C)))
	if aG == 0 {
		k = B
		goto a
	}
	N = B + 1
	O = L + -1
	if O != 0 {
		B = N
		C = C + 4
		L = O
		goto H
	}
	D = N
G:
	if uint32(l2+1) < 3 {
		goto f
	}
	f = D
	g = b + 72 + D<<2
I:
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	if aH == 0 {
		k = f
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aI != 0 {
		goto J
	}
	k = f + 1
	goto a
s:
	A = 0
	aE = m.G1
	aF = Fn9995(m, l3, F, b+56, A, b+72, l2, n, aE+35618, A)
	a = m.M
	if aF < A {
		goto c
	}
	goto q
j:
	if l2 != 2 {
		goto u
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < I {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = I + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < J {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = J + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto f
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	x = 0
	az = m.G1
	aA = Fn9995(m, l3, F, b+56, x, b+72, l2, n, az+35618, x)
	a = m.M
	if aA < x {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
t:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
J:
	aJ = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aJ == 0 {
		goto v
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aK == 0 {
		goto w
	}
	P = f + 4
	if P != 2 {
		f = P
		g = g + 16
		goto I
	}
	goto f
y:
	an = m.G1
	Fn9920(m, an+35531, 356, an+1941)
	a = m.M
	e = 0
	goto i
z:
	aQ = m.Env.PyObject_GetAttr(m, c, T)
	a = m.M
	d = aQ
	goto A
O:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		i = p
		goto b
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		i = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = p
	goto b
B:
	V = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if V < 0 {
		goto O
	}
	W = V
	goto C
g:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	af = m.Env.PyObject_VectorcallMethod(m, aY, b+56, int32(-2147483646), int32(0))
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto r
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if af != 0 {
		r = af
		goto F
	}
	i = 359
	goto b
E:
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ac {
		goto g
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ad
	if ad != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto g
}
func Fn10178(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, aF, b, aG, y, z, J, A, aH, aI, g, q, aJ, aK, aL, r int32
	var K, s, L, aM, B, aN, k, N, t, aO, aP, aQ, O, P, Q, aR int32
	var aS, aT, R, S, d, aU, aV, C, D, T, U, V, W, h, l, X int32
	var Y, u, Z, aa, ab, ac, ad, ae, af, aW, E, aX, n, ag, ah, aY int32
	var aZ, a0, ai, c, a1, aj, a2, ak, a3, a4, e, v, al, a5, a6, F int32
	var G, am, an, ao, ap, o, i, aq, ar, w, as, at, au, av, aw, ax int32
	var ay, az, aA, H, aB, f, aC, j, x, aD, aE, p int32
	var a7 int64
	_, _ = aL, aQ
	I = 0
	aF = m.G0
	b = aF - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I
	aG = m.G1
	a7 = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[229])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a7
	if l3 == I {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto b
	}
	if y == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 21183
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 104833
	aO = m.G12
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, t+104287, b)
	a = m.M
b:
	S = m.G1
	Fn10080(m, S+21173, 86, S+2360)
	a = m.M
	p = 0
c:
	m.G0 = b + 64
	return p
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if x == 0 {
		p = j
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aD {
		p = j
		goto c
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aE
	if aE != 0 {
		p = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	p = j
	goto c
a:
	aC = m.G1
	Fn10080(m, aC+21173, f, aC+2360)
	a = m.M
	j = 0
	goto d
e:
	aU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aV = m.G21
	if aU == aV {
		goto w
	}
	h = 0
	l = d
	X = b + 60
	Y = -2147483647
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	u = Fn10092(m, l, X, Y)
	a = m.M
	if h == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		goto f
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aa
	if aa != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
f:
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ab {
		goto k
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ac
	if ac != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	if u != 0 {
		goto y
	}
	f = 93
	goto a
z:
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q == 0 {
		goto l
	}
	aR = m.G16
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_GivenExceptionMatches(m, Q, aS)
	a = m.M
	if aT != 0 {
		goto A
	}
	f = 93
	goto a
B:
	if g == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
g:
	L = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[230])))
	B = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[231])))
	aN = *(*int32)(unsafe.Add(a, uint32(B)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aM, B, aN)
	a = m.M
	if k == 0 {
		goto z
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < N {
		d = k
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = N + 1
	d = k
	goto e
i:
	if l2 != 1 {
		goto v
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < K {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = K + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	s = r
	goto g
j:
	A = 0
	aH = m.G1
	aI = Fn10172(m, l3, l1+l2<<2, b+56, A, b+52, l2, y, aH+21183, A)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aI < A {
		goto B
	}
	if l2 != 0 {
		s = g
		goto g
	}
	if g != 0 {
		s = g
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 21183
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 104833
	aJ = m.G12
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, q+104287, b+32)
	a = m.M
	goto b
u:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < J {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = J + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	goto j
l:
	R = Fn10099(m, B)
	a = m.M
	if R != 0 {
		d = R
		goto e
	}
	f = 93
	goto a
A:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
w:
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < T {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = T + 1
E:
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
F:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto m
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	h = D
	l = C
	X = b + 56
	Y = 2
	goto x
y:
	ad = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ad {
		goto n
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ae
	if ae != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
n:
	af = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[230])))
	E = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[232])))
	aX = *(*int32)(unsafe.Add(a, uint32(E)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aW, E, aX)
	a = m.M
	if n == 0 {
		goto G
	}
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ag {
		c = n
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ag + 1
	c = n
o:
	a1 = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[233])))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(a2)+72))
	if ak == 0 {
		goto H
	}
	a3 = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, c, aj)
	a = m.M
	e = a3
I:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == 0 {
		goto J
	}
	if 1073741823 < v {
		goto p
	}
	al = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a6 = m.G21
	if a5 == a6 {
		goto K
	}
	o = e
	i = 0
	aq = b + 60
	ar = -2147483647
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	w = Fn10092(m, o, aq, ar)
	a = m.M
	if i == 0 {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < as {
		goto h
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = at
	if at != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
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
	if w != 0 {
		goto M
	}
	f = 94
	goto a
G:
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto r
	}
	aY = m.G16
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_GivenExceptionMatches(m, ah, aZ)
	a = m.M
	if a0 != 0 {
		goto N
	}
	f = 94
	goto a
r:
	ai = Fn10099(m, E)
	a = m.M
	if ai != 0 {
		c = ai
		goto o
	}
	f = 94
	goto a
N:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
H:
	a4 = m.Env.PyObject_GetAttr(m, c, aj)
	a = m.M
	e = a4
	goto I
J:
	H = 94
	if 1073741823 < v {
		f = H
		goto a
	}
	aB = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		f = H
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = H
	goto a
K:
	F = *(*int32)(unsafe.Add(a, uint32(e)+8))
	G = *(*int32)(unsafe.Add(a, uint32(e)+12))
	am = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < am {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = am + 1
O:
	an = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < an {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = an + 1
P:
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		goto s
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	o = F
	i = G
	aq = b + 56
	ar = 2
	goto L
M:
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aw {
		goto t
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ax
	if ax != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
t:
	ay = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < az {
		j = ay
		goto d
	}
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(aA))) = az + 1
	j = aA
	goto d
}
func Fn10181(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, aF, b, aG, y, z, J, A, aH, aI, g, q, aJ, aK, aL, r int32
	var K, s, L, aM, B, aN, k, N, t, aO, aP, aQ, O, P, Q, aR int32
	var aS, aT, R, S, d, aU, aV, C, D, T, U, V, W, h, l, X int32
	var Y, u, Z, aa, ab, ac, ad, ae, af, aW, E, aX, n, ag, ah, aY int32
	var aZ, a0, ai, c, a1, aj, a2, ak, a3, a4, e, v, al, a5, a6, F int32
	var G, am, an, ao, ap, o, i, aq, ar, w, as, at, au, av, aw, ax int32
	var ay, az, aA, H, aB, f, aC, j, x, aD, aE, p int32
	var a7 int64
	_, _ = aL, aQ
	I = 0
	aF = m.G0
	b = aF - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I
	aG = m.G1
	a7 = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[229])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a7
	if l3 == I {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto b
	}
	if y == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 21216
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 104833
	aO = m.G12
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, t+104287, b)
	a = m.M
b:
	S = m.G1
	Fn10080(m, S+21206, 109, S+2360)
	a = m.M
	p = 0
c:
	m.G0 = b + 64
	return p
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if x == 0 {
		p = j
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aD {
		p = j
		goto c
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aE
	if aE != 0 {
		p = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	p = j
	goto c
a:
	aC = m.G1
	Fn10080(m, aC+21206, f, aC+2360)
	a = m.M
	j = 0
	goto d
e:
	aU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aV = m.G21
	if aU == aV {
		goto w
	}
	h = 0
	l = d
	X = b + 60
	Y = -2147483647
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	u = Fn10092(m, l, X, Y)
	a = m.M
	if h == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		goto f
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aa
	if aa != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
f:
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ab {
		goto k
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ac
	if ac != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	if u != 0 {
		goto y
	}
	f = 116
	goto a
z:
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q == 0 {
		goto l
	}
	aR = m.G16
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_GivenExceptionMatches(m, Q, aS)
	a = m.M
	if aT != 0 {
		goto A
	}
	f = 116
	goto a
B:
	if g == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
g:
	L = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[230])))
	B = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[234])))
	aN = *(*int32)(unsafe.Add(a, uint32(B)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aM, B, aN)
	a = m.M
	if k == 0 {
		goto z
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < N {
		d = k
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = N + 1
	d = k
	goto e
i:
	if l2 != 1 {
		goto v
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < K {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = K + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	s = r
	goto g
j:
	A = 0
	aH = m.G1
	aI = Fn10172(m, l3, l1+l2<<2, b+56, A, b+52, l2, y, aH+21216, A)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aI < A {
		goto B
	}
	if l2 != 0 {
		s = g
		goto g
	}
	if g != 0 {
		s = g
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 21216
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 104833
	aJ = m.G12
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, q+104287, b+32)
	a = m.M
	goto b
u:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < J {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = J + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	goto j
l:
	R = Fn10099(m, B)
	a = m.M
	if R != 0 {
		d = R
		goto e
	}
	f = 116
	goto a
A:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
w:
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < T {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = T + 1
E:
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
F:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto m
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	h = D
	l = C
	X = b + 56
	Y = 2
	goto x
y:
	ad = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ad {
		goto n
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ae
	if ae != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
n:
	af = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[230])))
	E = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[232])))
	aX = *(*int32)(unsafe.Add(a, uint32(E)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aW, E, aX)
	a = m.M
	if n == 0 {
		goto G
	}
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ag {
		c = n
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ag + 1
	c = n
o:
	a1 = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[235])))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(a2)+72))
	if ak == 0 {
		goto H
	}
	a3 = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, c, aj)
	a = m.M
	e = a3
I:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == 0 {
		goto J
	}
	if 1073741823 < v {
		goto p
	}
	al = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a6 = m.G21
	if a5 == a6 {
		goto K
	}
	o = e
	i = 0
	aq = b + 60
	ar = -2147483647
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	w = Fn10092(m, o, aq, ar)
	a = m.M
	if i == 0 {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < as {
		goto h
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = at
	if at != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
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
	if w != 0 {
		goto M
	}
	f = 117
	goto a
G:
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto r
	}
	aY = m.G16
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_GivenExceptionMatches(m, ah, aZ)
	a = m.M
	if a0 != 0 {
		goto N
	}
	f = 117
	goto a
r:
	ai = Fn10099(m, E)
	a = m.M
	if ai != 0 {
		c = ai
		goto o
	}
	f = 117
	goto a
N:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
H:
	a4 = m.Env.PyObject_GetAttr(m, c, aj)
	a = m.M
	e = a4
	goto I
J:
	H = 117
	if 1073741823 < v {
		f = H
		goto a
	}
	aB = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		f = H
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = H
	goto a
K:
	F = *(*int32)(unsafe.Add(a, uint32(e)+8))
	G = *(*int32)(unsafe.Add(a, uint32(e)+12))
	am = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < am {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = am + 1
O:
	an = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < an {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = an + 1
P:
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		goto s
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	o = F
	i = G
	aq = b + 56
	ar = 2
	goto L
M:
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aw {
		goto t
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ax
	if ax != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
t:
	ay = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < az {
		j = ay
		goto d
	}
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(aA))) = az + 1
	j = aA
	goto d
}
func Fn10273(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, az, b, aA, u, v, B, w, aB, aC, h, n, aD, aE, aF, o int32
	var C, d, aG, D, aH, E, aI, p, aJ, aK, aL, F, G, aM, e, aN int32
	var H, I, aO, aP, aQ, aR, J, q, K, L, aS, N, aT, O, aU, aV int32
	var c, aW, P, Q, aX, aY, aZ, a0, a1, R, x, a2, S, T, a3, a4 int32
	var a5, a6, U, a7, i, V, W, X, Y, Z, aa, ab, a8, ac, a9, ba int32
	var ad, bb, ae, bc, af, bd, be, f, ag, ah, ai, bf, bg, r, aj, y int32
	var ak, al, am, an, ao, ap, aq, ar, s, t, as, at, g, au, z, av int32
	var j, k, aw, ax, ay, l int32
	var bh int64
	var bi, bj, bk float64
	_, _ = aF, aL
	A = 0
	az = m.G0
	b = az - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	aA = m.G1
	bh = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[236])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bh
	if l3 == A {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto b
	}
	if u == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 8326
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 104833
	aJ = m.G12
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, p+104287, b)
	a = m.M
b:
	ay = m.G1
	Fn10080(m, ay+8308, 780, ay+2360)
	a = m.M
	l = 0
d:
	m.G0 = b + 64
	return l
l:
	if e != 0 {
		goto v
	}
	g = 781
a:
	au = m.G1
	Fn10080(m, au+8308, g, au+2360)
	a = m.M
	z = 0
	av = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if av == z {
		l = z
		goto d
	}
	j = av
	k = z
m:
	aw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aw {
		l = k
		goto d
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ax
	if ax != 0 {
		l = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = k
	goto d
w:
	aM = m.Env.PyObject_GetAttr(m, d, D)
	a = m.M
	e = aM
	goto l
x:
	if h == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < F {
		goto b
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = G
	if G != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
f:
	aG = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[237])))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	E = *(*int32)(unsafe.Add(a, uint32(aH)+72))
	if E == 0 {
		goto w
	}
	aI = m.T0[E].(func(*base.Module, int32, int32) int32)(m, d, D)
	a = m.M
	e = aI
	goto l
j:
	if l2 != 1 {
		goto u
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < C {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = C + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	d = o
	goto f
k:
	w = 0
	aB = m.G1
	aC = Fn10172(m, l3, l1+l2<<2, b+56, w, b+52, l2, u, aB+8326, w)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aC < w {
		goto x
	}
	if l2 != 0 {
		d = h
		goto f
	}
	if h != 0 {
		d = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 8326
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 104833
	aD = m.G12
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, n+104287, b+32)
	a = m.M
	goto b
t:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < B {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = B + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	goto k
v:
	aN = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[238])))
	if e != H {
		goto A
	}
	q = 1
g:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto n
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	if q == 0 {
		goto c
	}
	aS = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[239])))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if O == 0 {
		goto B
	}
	aU = m.T0[O].(func(*base.Module, int32, int32) int32)(m, d, N)
	a = m.M
	c = aU
C:
	if c != 0 {
		goto D
	}
	g = 782
	goto a
o:
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < as {
		g = t
		goto a
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = at
	if at != 0 {
		g = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	g = t
	goto a
A:
	I = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aO = m.G28
	if I == aO {
		aP = *(*int32)(unsafe.Add(a, uint32(e)+8))
		q = aP & 1
		goto g
	}
	aQ = m.G29
	if I == aQ {
		bi = *(*float64)(unsafe.Add(a, uint32(e)+8))
		q = base.F64_eq(bi, float64(0))
		goto g
	}
	aR = m.Env.PyObject_RichCompare(m, e, H, int32(2))
	a = m.M
	J = Fn10203(m, aR)
	a = m.M
	if 0 <= J {
		q = J
		goto g
	}
	s = e
	t = 781
	goto o
p:
	s = c
	t = 782
	goto o
c:
	ap = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aq {
		j = d
		k = ap
		goto m
	}
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq + 1
	j = d
	k = ar
	goto m
B:
	aV = m.Env.PyObject_GetAttr(m, d, N)
	a = m.M
	c = aV
	goto C
D:
	aW = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[240])))
	if c == P {
		goto q
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = m.G28
	if Q != aX {
		goto E
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aY&-6 != 10 {
		goto F
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	x = base.B2i32(aZ == 1)
r:
	if x != 0 {
		goto q
	}
F:
	a2 = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[242])))
	if c != S {
		goto G
	}
	i = 1
e:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto s
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if i == 0 {
		goto c
	}
h:
	Z = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[238])))
	ab = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[239])))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(a8)+76))
	if ac == 0 {
		goto H
	}
	a9 = m.T0[ac].(func(*base.Module, int32, int32, int32) int32)(m, d, ab, aa)
	a = m.M
	ad = a9
I:
	if 0 <= ad {
		goto J
	}
	g = 784
	goto a
q:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto h
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto h
E:
	a0 = m.G29
	if Q == a0 {
		bj = *(*float64)(unsafe.Add(a, uint32(c)+8))
		x = base.F64_eq(bj, float64(-1))
		goto r
	}
	a1 = m.Env.PyObject_RichCompare(m, c, P, int32(2))
	a = m.M
	R = Fn10203(m, a1)
	a = m.M
	if R < 0 {
		goto p
	}
	x = R
	goto r
G:
	T = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = m.G28
	if T != a3 {
		goto K
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a4&-6 != 8 {
		i = 0
		goto e
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = base.B2i32(a7 == 1)
	goto e
K:
	a5 = m.G29
	if T == a5 {
		bk = *(*float64)(unsafe.Add(a, uint32(c)+8))
		i = base.F64_eq(bk, float64(1))
		goto e
	}
	a6 = m.Env.PyObject_RichCompare(m, c, S, int32(2))
	a = m.M
	U = Fn10203(m, a6)
	a = m.M
	if U < 0 {
		goto p
	}
	i = U
	goto e
H:
	ba = m.Env.PyObject_SetAttr(m, d, ab, aa)
	a = m.M
	ad = ba
	goto I
J:
	bb = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[241])))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bc)+72))
	if af == 0 {
		goto L
	}
	bd = m.T0[af].(func(*base.Module, int32, int32) int32)(m, d, ae)
	a = m.M
	f = bd
M:
	ag = 785
	if f == 0 {
		g = ag
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ah + 1
N:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ai
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	r = m.Env.PyObject_VectorcallMethod(m, bg, b+56, int32(-2147483647), ai)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		goto i
	}
	y = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	if y != 0 {
		al = y
		goto O
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto i
	}
	al = ak
O:
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	if r == 0 {
		g = ag
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ao
	if ao != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
L:
	be = m.Env.PyObject_GetAttr(m, d, ae)
	a = m.M
	f = be
	goto M
}
func Fn10419(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, ap, d, aq, u, v, I, ar, as, f, q, at, au, av, r, J int32
	var c, K, aw, w, ax, j, L, s, ay, az, aA, N, O, P, aB, aC int32
	var aD, Q, b, k, aE, R, aF, aG, aH, x, aI, aJ, S, aK, aL, T int32
	var aM, t, y, U, V, W, X, l, aN, Y, z, A, B, aO, aP, C int32
	var Z, aQ, D, aR, aS, aa, aT, aU, aV, aW, aX, aY, aZ, ab, a0, a1 int32
	var ac, a2, E, a3, a4, a5, a6, a7, ad, a8, a9, ba, bb, bc, bd, ae int32
	var be, bf, bg, bh, bi, bj, af, F, bk, bl, g, ag, e, ah, ai, aj int32
	var ak, G, al, h, i, am, an, ao, n int32
	var bm int64
	var bn, bo, o, p float64
	_, _ = av, aA
	H = 0
	ap = m.G0
	d = ap - 80
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = H
	aq = m.G1
	bm = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[244])))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = bm
	if l3 == H {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto d
	}
	if u == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(d+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = s + 96278
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = s + 3020
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = s + 104833
	ay = m.G12
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, s+104287, d)
	a = m.M
d:
	ao = m.G1
	Fn10361(m, ao+96272, 143, ao+2178)
	a = m.M
	n = 0
e:
	m.G0 = d + 80
	return n
f:
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < am {
		n = h
		goto e
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = an
	if an != 0 {
		n = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	n = h
	goto e
n:
	Fn10350(m, aj)
	a = m.M
	ak = m.G1
	Fn10361(m, ak+96272, 144, ak+2178)
	a = m.M
	G = 0
	al = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if al == G {
		n = G
		goto e
	}
	h = G
	i = al
	goto f
o:
	aj = 0
	goto n
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = m.G29
	if k != aE {
		goto r
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aF = m.G29
	if R != aF {
		goto s
	}
	bn = *(*float64)(unsafe.Add(a, uint32(b)+8))
	bo = *(*float64)(unsafe.Add(a, uint32(c)+8))
	aG = m.G9
	if base.F64_ne(bo, bn) != 0 {
		goto a
	}
	e = aG
b:
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ah {
		h = e
		i = c
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	if ai != 0 {
		h = e
		i = c
		goto f
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	h = e
	i = c
	goto f
t:
	P = m.Env.PyErr_Occurred(m)
	a = m.M
	if P == 0 {
		goto u
	}
	aB = m.G16
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_GivenExceptionMatches(m, P, aC)
	a = m.M
	if aD == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
u:
	Q = Fn10366(m, w)
	a = m.M
	if Q == 0 {
		goto o
	}
	b = Q
	goto g
v:
	if f == 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		goto d
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto d
h:
	K = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[245])))
	w = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[246])))
	ax = *(*int32)(unsafe.Add(a, uint32(w)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aw, w, ax)
	a = m.M
	if j == 0 {
		goto t
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < L {
		b = j
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = L + 1
	b = j
	goto g
l:
	if l2 != 1 {
		goto q
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < J {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = J + 1
w:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = r
	c = r
	goto h
m:
	ar = m.G1
	as = Fn10407(m, l3, l1+l2<<2, d+64, d+76, l2, u, ar+96278)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if as < 0 {
		goto v
	}
	if l2 != 0 {
		c = f
		goto h
	}
	if f != 0 {
		c = f
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = q + 96278
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = q + 3020
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = q + 104833
	at = m.G12
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, q+104287, d+32)
	a = m.M
	goto d
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
x:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = v
	goto m
i:
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ag {
		e = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ag + 1
	e = g
	goto b
j:
	bl = m.G10
	g = bl
	goto i
k:
	bk = m.G9
	if F == 0 {
		g = bk
		goto i
	}
	goto j
c:
	af = m.Env.PyObject_RichCompare(m, c, b, int32(2))
	a = m.M
	if af == 0 {
		aj = b
		goto n
	}
	e = af
	goto b
y:
	bi = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	F = bi - bj
	goto k
z:
	bc = m.G36
	if k != bc {
		goto c
	}
	bd = m.G9
	if c == b {
		e = bd
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+4))
	be = m.G36
	if ae != be {
		goto A
	}
	bf = Fn10421(m, c, b)
	a = m.M
	e = bf
	goto b
B:
	ba = m.G36
	if ac != ba {
		goto c
	}
	bb = Fn10420(m, c, b)
	a = m.M
	e = bb
	goto b
a:
	a9 = m.G10
	e = a9
	goto b
r:
	aK = m.G28
	if k != aK {
		goto C
	}
	aL = m.G9
	if c == b {
		e = aL
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aM = m.G28
	if T != aM {
		goto D
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if t != y {
		goto E
	}
	l = int32(uint32(t) >> 3)
F:
	aN = m.G9
	if l == 0 {
		g = aN
		goto i
	}
	if l == 1 {
		goto y
	}
	Y = l<<2 + 8
	z = c + Y
	A = l
	B = b + Y
G:
	aO = *(*int32)(unsafe.Add(a, uint32(z)))
	aP = *(*int32)(unsafe.Add(a, uint32(B)))
	C = aO - aP
	if uint32(A) < 2 {
		F = C
		goto k
	}
	Z = -4
	if C == 0 {
		z = z + Z
		A = A + -1
		B = B + Z
		goto G
	}
	F = C
	goto k
s:
	aH = m.G28
	if R != aH {
		goto c
	}
	o = *(*float64)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(x) {
		goto H
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aJ = m.G9
	if base.F64_ne(o, base.F64_convert_i32_s(aI*(1-x&3))) != 0 {
		goto a
	}
	e = aJ
	goto b
H:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(o)<<1) {
		goto a
	}
	S = x & 3
	if base.F64_ge(o, float64(0)) == 0 {
		goto I
	}
	if 1 < uint32(S) {
		goto a
	}
	if base.F64_lt(o, float64(1.073741824e+09)) == 0 {
		goto c
	}
	goto a
I:
	if S == 0 {
		goto a
	}
	if base.F64_gt(o, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto a
C:
	aT = m.G27
	if k != aT {
		goto J
	}
	aU = m.G9
	if c == b {
		e = aU
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aW = m.G27
	if aV != aW {
		goto c
	}
	aX = m.G10
	aY = m.G9
	aZ = m.Env.PyUnicode_Equal(m, c, b)
	a = m.M
	if aZ != 0 {
		goto K
	}
	ab = aX
L:
	e = ab
	goto b
D:
	aQ = m.G29
	if T != aQ {
		goto c
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+8))
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(D) {
		goto M
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aS = m.G9
	if base.F64_ne(p, base.F64_convert_i32_s(aR*(1-D&3))) != 0 {
		goto a
	}
	e = aS
	goto b
E:
	U = 3
	V = t & U
	if V != y&U {
		goto j
	}
	W = 3
	X = int32(uint32(t) >> (uint(W) % 32))
	if base.B2i32(X-int32(uint32(y)>>(uint(W)%32)) != 0)&base.B2i32(V != 1) != 0 {
		goto j
	}
	l = X
	goto F
M:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(p)<<1) {
		goto a
	}
	aa = D & 3
	if base.F64_ge(p, float64(0)) == 0 {
		goto N
	}
	if 1 < uint32(aa) {
		goto a
	}
	if base.F64_lt(p, float64(1.073741824e+09)) != 0 {
		goto a
	}
	goto c
N:
	if aa == 0 {
		goto a
	}
	if base.F64_gt(p, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto a
J:
	a0 = m.G35
	if k != a0 {
		goto z
	}
	a1 = m.G9
	if c == b {
		e = a1
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a2 = m.G35
	if ac != a2 {
		goto B
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if E != a3 {
		goto a
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if a4 != a5 {
		goto a
	}
	a6 = m.G9
	if E == 1 {
		e = a6
		goto b
	}
	a7 = m.G9
	ad = 16
	a8 = m.Env.Memcmp(m, c+ad, b+ad, E)
	a = m.M
	if a8 == 0 {
		e = a7
		goto b
	}
	goto a
K:
	ab = aY
	goto L
A:
	bg = m.G35
	if ae != bg {
		goto c
	}
	bh = Fn10422(m, c, b)
	a = m.M
	e = bh
	goto b
}
func Fn10430(m *base.Module) int32 {
	a := m.M
	var T, b, x, c, l, U, V, W, X, Y, y, g, Z, aa, ab, ac int32
	var ad, ae, z, h, af, ag, ah, ai, aj, ak, A, d, al, am, an, ao int32
	var ap, aq, ar, as, at, u, au, av, aw, ax, B, n, ay, az, aA, aB int32
	var aC, C, o, aD, aE, aF, aG, aH, D, p, aI, aJ, aK, aL, aM, E int32
	var i, aN, aO, aP, aQ, aR, aS, F, q, aT, aU, aV, aW, aX, G, j int32
	var aY, aZ, a0, a1, a2, a3, H, r, a4, a5, a6, a7, a8, I, s, a9 int32
	var ba, bb, bc, bd, J, f, be, bf, bg, bh, bi, bj, bk, bl, bm, bn int32
	var K, e, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, L int32
	var k, bB, bC, bD, bE, bF, bG, N, O, P, v, Q, w, R, S, t int32
	var bH int64
	T = m.G0
	b = T - 128
	m.G0 = b
	x = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		t = x
		goto b
	}
	l = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[249])))
	X = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[250])))
	Y = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[251])))
	y = Fn10449(m, b+60, b+64, W, X, Y, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[252]))) = y
	if y == 0 {
		goto a
	}
	g = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[249])))
	ad = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[250])))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[256])))
	z = Fn10449(m, b+56, b+64, ac, ad, ae, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[257]))) = z
	if z == 0 {
		goto a
	}
	h = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[249])))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[250])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[256])))
	A = Fn10449(m, b+52, b+64, ai, aj, ak, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[259]))) = A
	if A == 0 {
		goto a
	}
	d = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = al
	am = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am
	an = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = as
	at = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = at
	u = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	au = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = au
	av = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[249])))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[270])))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[271])))
	B = Fn10449(m, b+48, b+64, av, aw, ax, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[272]))) = B
	if B == 0 {
		goto a
	}
	n = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[249])))
	aB = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[275])))
	aC = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[276])))
	C = Fn10449(m, b+44, b+64, aA, aB, aC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[277]))) = C
	if C == 0 {
		goto a
	}
	o = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[249])))
	aG = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[275])))
	aH = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[279])))
	D = Fn10449(m, b+40, b+64, aF, aG, aH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[280]))) = D
	if D == 0 {
		goto a
	}
	p = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[249])))
	aL = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[283])))
	aM = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[284])))
	E = Fn10449(m, b+36, b+64, aK, aL, aM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[285]))) = E
	if E == 0 {
		goto a
	}
	i = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[249])))
	aR = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[288])))
	aS = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[289])))
	F = Fn10449(m, b+32, b+64, aQ, aR, aS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[290]))) = F
	if F == 0 {
		goto a
	}
	q = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[249])))
	aW = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[293])))
	aX = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[294])))
	G = Fn10449(m, b+28, b+64, aV, aW, aX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[295]))) = G
	if G == 0 {
		goto a
	}
	j = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[249])))
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[298])))
	a3 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[299])))
	H = Fn10449(m, b+24, b+64, a1, a2, a3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[300]))) = H
	if H == 0 {
		goto a
	}
	r = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[249])))
	a7 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[302])))
	a8 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[303])))
	I = Fn10449(m, b+20, b+64, a6, a7, a8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[304]))) = I
	if I == 0 {
		goto a
	}
	s = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[249])))
	bc = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[306])))
	bd = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[307])))
	J = Fn10449(m, b+16, b+64, bb, bc, bd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[308]))) = J
	if J == 0 {
		goto a
	}
	f = m.G1
	bH = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bH
	be = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[249])))
	bl = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[313])))
	bm = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[314])))
	bn = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bn
	K = Fn10449(m, b+12, b+64, bk, bl, bm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[316]))) = K
	if K == 0 {
		goto a
	}
	e = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[249])))
	bz = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[322])))
	bA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[323])))
	L = Fn10449(m, b+8, b+64, by, bz, bA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[324]))) = L
	if L == 0 {
		goto a
	}
	k = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[249])))
	bF = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[326])))
	bG = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[327])))
	N = Fn10449(m, b+4, b+64, bE, bF, bG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[328]))) = N
	if N == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		t = 0
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	v = 0
	if P == v {
		S = v
		goto c
	}
	t = v
b:
	m.G0 = b + 128
	return t
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	t = S
	goto b
a:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		t = x
		goto b
	}
	w = -1
	R = Q + w
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		t = w
		goto b
	}
	S = w
	goto c
}
func Fn10957(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aC, b, J, aD, q, K, z, L, A, N, B, aE, aF, C, O, D int32
	var P, r, aG, aH, aI, E, aJ, aK, Q, F, G, R, aL, S, T, H int32
	var j, k, aM, aN, aO, aP, U, aQ, V, e, d, aR, W, aS, aT, h int32
	var X, Y, Z, aU, aV, aa, aW, aX, aY, s, aZ, ab, a0, l, ac, a1 int32
	var a2, n, ad, ae, af, a3, ag, c, ah, a4, ai, aj, ak, a5, a6, a7 int32
	var a8, t, al, am, an, ao, ap, aq, a9, I, u, ar, as, f, g, at int32
	var au, i, v, av, aw, o, w, ba, bb, bc, x, ax, ay, y, az, aA int32
	var aB, p int32
	var bd int64
	_, _, _ = aI, a8, bc
	aC = m.G0
	b = aC - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	J = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aD
	bd = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bd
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
	K = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto l
	case 2:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r + 94288
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r + 21920
	aG = m.G12
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, r+104287, b+16)
	a = m.M
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if y == 0 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < az {
		goto g
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aA
	if aA != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	aB = m.G1
	Fn10711(m, aB+94267, 1014, aB+2414)
	a = m.M
	p = 0
e:
	m.G0 = b + 96
	return p
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x == 0 {
		goto d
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
a:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w + 94288
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w + 21920
	ba = m.G12
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, w+104287, b+48)
	a = m.M
	goto c
w:
	o = j + 2
	goto a
x:
	o = j + 3
	goto a
f:
	aQ = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[331])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+92))
	d = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aR)+72))
	if W == 0 {
		goto y
	}
	aS = m.T0[W].(func(*base.Module, int32, int32) int32)(m, d, V)
	a = m.M
	h = aS
z:
	if h == 0 {
		goto h
	}
	X = m.Env.PySequence_Contains(m, h, e)
	a = m.M
	if X < 0 {
		t = h
		goto m
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Y {
		goto n
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Z
	if Z != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	if X != 1 {
		goto A
	}
	aU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+87)))
	if aV&1 == 0 {
		goto B
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(aa) {
		goto C
	}
	aW = *(*int32)(unsafe.Add(a, uint32(e)+12))
	s = aW * (1 - aa&3)
o:
	if s != -1 {
		goto D
	}
	aZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aZ != 0 {
		goto h
	}
D:
	ab = m.Env.PyUnicode_FromOrdinal(m, s)
	a = m.M
	if ab != 0 {
		c = ab
		goto i
	}
h:
	as = m.G1
	Fn10711(m, as+94267, 1016, as+2414)
	a = m.M
	f = 0
	g = d
b:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		i = f
		goto j
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		i = f
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = f
j:
	v = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if v == 0 {
		p = i
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < av {
		p = i
		goto e
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aw
	if aw != 0 {
		p = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	p = i
	goto e
p:
	Q = (2 - l2) & 3
	if Q == 0 {
		H = l2
		goto E
	}
	F = l2
	G = b + 88 + l2<<2
	R = Q
F:
	aL = *(*int32)(unsafe.Add(a, uint32(G)))
	if aL == 0 {
		o = F
		goto a
	}
	S = F + 1
	T = R + -1
	if T != 0 {
		F = S
		G = G + 4
		R = T
		goto F
	}
	H = S
E:
	if uint32(l2+1) < 3 {
		goto f
	}
	j = H
	k = b + 88 + H<<2
G:
	aM = *(*int32)(unsafe.Add(a, uint32(k)))
	if aM == 0 {
		o = j
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if aN != 0 {
		goto H
	}
	o = j + 1
	goto a
t:
	E = 0
	aJ = m.G1
	aK = Fn10842(m, l3, K, b+72, E, b+88, l2, q, aJ+94288, E)
	a = m.M
	if aK < E {
		goto c
	}
	goto p
k:
	if l2 != 2 {
		goto v
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < O {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = O + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < P {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = P + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = D
	goto f
l:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	B = 0
	aE = m.G1
	aF = Fn10842(m, l3, K, b+72, B, b+88, l2, q, aE+94288, B)
	a = m.M
	if aF < B {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto p
u:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
	goto l
H:
	aO = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if aO == 0 {
		goto w
	}
	aP = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if aP == 0 {
		goto x
	}
	U = j + 4
	if U != 2 {
		j = U
		k = k + 16
		goto G
	}
	goto f
y:
	aT = m.Env.PyObject_GetAttr(m, d, V)
	a = m.M
	h = aT
	goto z
q:
	if 1073741823 < I {
		f = u
		g = d
		goto b
	}
	ar = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		f = u
		g = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = u
	g = d
	goto b
M:
	aq = m.G1
	Fn10711(m, aq+94267, 1017, aq+2414)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	I = a9
	u = ah
	goto q
m:
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < al {
		goto r
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = am
	if am != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
r:
	an = m.G1
	Fn10711(m, an+94267, 1016, an+2414)
	a = m.M
	ao = 0
	ap = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ap != 0 {
		f = ao
		g = ap
		goto b
	}
	i = ao
	goto j
N:
	ak = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = ak + 22063
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a5
	a6 = m.G12
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, ak+21685, b)
	a = m.M
	t = n
	goto m
i:
	ah = 0
	a4 = m.Env.PyObject_SetItem(m, d, e, c)
	a = m.M
	if a4 < ah {
		goto M
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if ai <= 1073741823 {
		goto O
	}
	f = c
	g = d
	goto b
A:
	a0 = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[332])))
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ac + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	n = m.Env.PyObject_VectorcallMethod(m, a2, b+72, int32(-2147483646), int32(0))
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ad {
		goto s
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ae
	if ae != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	if n == 0 {
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a3 = m.G27
	if af != a3 {
		goto Q
	}
	c = n
	goto i
B:
	aY = Fn10958(m, e)
	a = m.M
	s = aY
	goto o
C:
	aX = m.Env.PyLong_AsLong(m, e)
	a = m.M
	s = aX
	goto o
Q:
	ag = m.G5
	if n != ag {
		goto N
	}
	c = ag
	goto i
O:
	aj = ai + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	I = aj
	u = c
	goto q
}
func Fn11562(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aH, b, J, aI, p, K, w, L, x, N, y, aJ, aK, z, O, A int32
	var P, q, aL, aM, aN, B, aO, aP, Q, C, D, R, aQ, S, T, E int32
	var e, f, aR, aS, aT, aU, U, aV, V, aW, F, aX, W, aY, aZ, c int32
	var X, a0, G, a1, j, Y, Z, a2, a3, a4, aa, d, a5, a6, H, I int32
	var ab, ac, ad, ae, af, g, k, ag, ah, h, ai, aj, ak, al, a7, am int32
	var an, ao, ap, aq, ar, as, l, at, au, av, aw, ax, i, r, ay, az int32
	var s, aA, aB, n, t, a8, a9, ba, u, aC, aD, v, aE, aF, aG, o int32
	var bb int64
	_, _ = aN, ba
	aH = m.G0
	b = aH - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	J = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aI
	bb = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[335])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bb
	if l3 == 0 {
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto c
	}
	if p == 0 {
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
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 91374
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 21920
	aL = m.G12
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, q+104287, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aE {
		goto g
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aF
	if aF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	aG = m.G1
	Fn11364(m, aG+91166, 322, aG+2380)
	a = m.M
	o = 0
e:
	m.G0 = b + 80
	return o
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aC {
		goto d
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aD
	if aD != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 91374
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 21920
	a8 = m.G12
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, t+104287, b+32)
	a = m.M
	goto c
y:
	n = e + 2
	goto a
z:
	n = e + 3
	goto a
f:
	aV = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[336])))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+76))
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aX = *(*int32)(unsafe.Add(a, uint32(F)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if W == 0 {
		goto A
	}
	aY = m.T0[W].(func(*base.Module, int32, int32) int32)(m, F, V)
	a = m.M
	c = aY
B:
	if c == 0 {
		goto b
	}
	X = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[337])))
	G = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[338])))
	a1 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, a0, G, a1)
	a = m.M
	if j == 0 {
		goto C
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Y {
		d = j
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = Y + 1
	d = j
m:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a6 = m.G21
	if a5 == a6 {
		goto D
	}
	af = b + 60
	g = 0
	k = d
	ag = -2147483647
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	ah = 0
	h = Fn11362(m, k, af, ag, ah)
	a = m.M
	if g == ah {
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ai {
		goto h
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aj
	if aj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ak {
		goto n
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = al
	if al != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	if h == 0 {
		goto i
	}
	a7 = m.Env.PyObject_DelItem(m, c, h)
	a = m.M
	if a7 < 0 {
		l = h
		goto o
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto p
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ao {
		goto q
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	if ap != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	aq = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ar {
		i = aq
		goto r
	}
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(as))) = ar + 1
	i = as
r:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ay {
		goto j
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = az
	if az != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		o = i
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aA {
		o = i
		goto e
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aB
	if aB != 0 {
		o = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	o = i
	goto e
s:
	Q = (2 - l2) & 3
	if Q == 0 {
		E = l2
		goto F
	}
	C = l2
	D = b + 72 + l2<<2
	R = Q
G:
	aQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if aQ == 0 {
		n = C
		goto a
	}
	S = C + 1
	T = R + -1
	if T != 0 {
		C = S
		D = D + 4
		R = T
		goto G
	}
	E = S
F:
	if uint32(l2+1) < 3 {
		goto f
	}
	e = E
	f = b + 72 + E<<2
H:
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if aR == 0 {
		n = e
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aS != 0 {
		goto I
	}
	n = e + 1
	goto a
v:
	B = 0
	aO = m.G1
	aP = Fn11492(m, l3, K, b+56, B, b+72, l2, p, aO+91374, B)
	a = m.M
	if aP < B {
		goto c
	}
	goto s
k:
	if l2 != 2 {
		goto x
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < O {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = O + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = P + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto f
l:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < N {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = N + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = 0
	aJ = m.G1
	aK = Fn11492(m, l3, K, b+56, y, b+72, l2, p, aJ+91374, y)
	a = m.M
	if aK < y {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto s
w:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < L {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = L + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto l
I:
	aT = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aT == 0 {
		goto y
	}
	aU = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aU == 0 {
		goto z
	}
	U = e + 4
	if U != 2 {
		e = U
		f = f + 16
		goto H
	}
	goto f
A:
	aZ = m.Env.PyObject_GetAttr(m, F, V)
	a = m.M
	c = aZ
	goto B
b:
	ax = m.G1
	Fn11364(m, ax+91166, 323, ax+2380)
	a = m.M
	i = 0
	goto r
o:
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
	if l == 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < av {
		goto b
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aw
	if aw != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
i:
	l = 0
	goto o
C:
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		goto N
	}
	a2 = m.G16
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_GivenExceptionMatches(m, Z, a3)
	a = m.M
	if a4 == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	aa = Fn11367(m, G)
	a = m.M
	if aa == 0 {
		goto i
	}
	d = aa
	goto m
D:
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	I = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
O:
	ac = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ac {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ac + 1
P:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto u
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	af = b + 56
	g = I
	k = H
	ag = 2
	goto E
}
