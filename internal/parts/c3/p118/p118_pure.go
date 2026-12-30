//go:build !arm64 && !amd64

package p118

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p117"
	"unsafe"
)

func Fn879(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 55606
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 100125
	aQ = m.G15
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, t+99579, b)
	a = m.M
a:
	aG = m.G1
	Fn829(m, aG+55588, 18, aG+1490)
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
	Fn813(m, R)
	a = m.M
	Fn813(m, Q)
	a = m.M
	aD = m.G1
	Fn829(m, aD+55588, 19, aD+1490)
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
	d = Fn826(m, h, b+60, -2147483647)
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
	aW = m.G14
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
	ba = *(*int32)(unsafe.Add(a, uint32(I+129968+J<<2)))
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
	aT = m.G18
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_GivenExceptionMatches(m, Z, aU)
	a = m.M
	if aV == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	aa = Fn831(m, F)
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
	aK = Fn880(m, l3, l1+l2<<2, b+56, D, b+52, l2, B, aJ+55606, D)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 55606
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 100125
	aL = m.G15
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, r+99579, b+32)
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
	aX = m.G12
	if G != aX {
		goto T
	}
	aY = m.G12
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
	a1 = m.G34
	if G == a1 {
		a2 = m.G34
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
	bj = m.G24
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	m.Env.PyErr_SetString(m, bk, bi+44540)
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
func Fn1731(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aJ, b, O, aK, n, w, P, x, Q, aL, aM, y, R, z, A, B int32
	var S, T, C, U, D, aN, V, W, aO, aP, E, X, F, Y, aQ, Z int32
	var aR, aS, aa, G, H, ab, aT, ac, ad, I, f, g, aU, aV, aW, aX int32
	var ae, J, af, K, ag, o, aY, aZ, a0, ah, p, L, N, ai, a1, aj int32
	var ak, d, a2, a3, al, am, an, ao, c, ap, aq, ar, a4, h, a5, a6 int32
	var a7, a8, a9, q, as, at, i, au, av, aw, ax, ay, az, e, r, aA int32
	var aB, s, aC, aD, j, t, ba, bb, bc, u, aE, aF, v, aG, aH, aI int32
	var k int32
	var bd, l int64
	_, _, _ = a0, a2, bc
	aJ = m.G0
	b = aJ - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	O = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aK
	bd = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bd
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
	switch l2 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 70099
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 20997
	aY = m.G15
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, o+99579, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v == 0 {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aG {
		goto g
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aH
	if aH != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	aI = m.G1
	Fn1535(m, aI+70066, 391, aI+1545)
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
	aE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aE {
		goto c
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aF
	if aF != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 70099
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 20997
	ba = m.G15
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, t+99579, b+32)
	a = m.M
	goto b
r:
	j = f + 2
	goto a
s:
	j = f + 3
	goto a
e:
	ah = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[8])))
	L = *(*int32)(unsafe.Add(a, uint32(b)+84))
	N = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[9])))
	if ai < 1 {
		goto m
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if a1 != 40 {
		goto m
	}
	aj = m.G1
	ak = ai + -1
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[9]))) = ak
	d = *(*int32)(unsafe.Add(a, uint32(aj+846420+ak<<2)+2796))
	l = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(d))) = l
	a2 = m.Env.PyObject_Init(m, d, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	c = d
t:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = N
	ap = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ap {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ap + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = L
	aq = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aq {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aq + 1
v:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ar
	a4 = m.G2
	h = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[10])))
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[11])))
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[12])))
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[13])))
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[14])))
	q = Fn1718(m, a5, a4+799, a6, c, a7, a8, a9)
	a = m.M
	if q == ar {
		i = c
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		e = q
		goto f
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at == 0 {
		ay = q
		az = c
		goto n
	}
	e = q
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if r == 0 {
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aA {
		goto i
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aB
	if aB != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
i:
	s = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if s == 0 {
		k = e
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aC {
		k = e
		goto d
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aD
	if aD != 0 {
		k = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	k = e
	goto d
j:
	if l2 != 2 {
		goto q
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < af {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = af + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ag {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ag + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	goto e
k:
	aL = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+87)))
	if aM&4 == 0 {
		goto y
	}
	y = l2 << 2
	R = l1 + y
	z = b + 64 + y
	A = 0
z:
	B = A << 2
	S = *(*int32)(unsafe.Add(a, uint32(l3+16+B)))
	T = *(*int32)(unsafe.Add(a, uint32(z)))
	if T == 0 {
		goto A
	}
	C = z + 4
	U = T
	D = b + 80 + y
B:
	aN = *(*int32)(unsafe.Add(a, uint32(U)))
	if aN == S {
		goto C
	}
	V = 4
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	if W != 0 {
		C = C + V
		U = W
		D = D + V
		goto B
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aO = m.G1
	aP = Fn1682(m, S, b+64, z, b+92, aO+70099)
	a = m.M
	switch aP + 1 {
	case 0:
		goto b
	default:
	case 2:
		goto D
	}
o:
	Z = A + 1
	if Z != n {
		A = Z
		goto z
	}
E:
	if 1 < l2 {
		goto e
	}
	aa = (2 - l2) & 3
	if aa == 0 {
		I = l2
		goto F
	}
	G = l2
	H = b + 80 + l2<<2
	ab = aa
G:
	aT = *(*int32)(unsafe.Add(a, uint32(H)))
	if aT == 0 {
		j = G
		goto a
	}
	ac = G + 1
	ad = ab + -1
	if ad != 0 {
		G = ac
		H = H + 4
		ab = ad
		goto G
	}
	I = ac
F:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = I
	g = b + 80 + I<<2
H:
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	if aU == 0 {
		j = f
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aV != 0 {
		goto I
	}
	j = f + 1
	goto a
l:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Q {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = Q + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	goto k
p:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = P + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	goto l
y:
	aR = m.G1
	aS = Fn1684(m, l3, b+64, b+80, l2, n, aR+70099, 1)
	a = m.M
	if aS < 0 {
		goto b
	}
	goto E
D:
	F = *(*int32)(unsafe.Add(a, uint32(R+B)))
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
L:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b+80+aQ<<2))) = F
	goto o
C:
	E = *(*int32)(unsafe.Add(a, uint32(R+B)))
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < X {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = X + 1
M:
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	goto o
I:
	aW = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aW == 0 {
		goto r
	}
	aX = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aX == 0 {
		goto s
	}
	ae = f + 4
	if ae != 2 {
		f = ae
		g = g + 16
		goto H
	}
	goto e
n:
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	e = ay
	goto f
h:
	au = m.G1
	Fn1535(m, au+70066, 391, au+1545)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < av {
		e = 0
		goto f
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aw
	ax = 0
	if aw != 0 {
		e = ax
		goto f
	}
	ay = ax
	az = i
	goto n
m:
	a3 = *(*int32)(unsafe.Add(a, uint32(p)+152))
	al = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if al != 0 {
		c = al
		goto t
	}
	am = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
		i = am
		goto h
	}
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(ao))) = an + 1
	i = ao
	goto h
}
func Fn1734(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bs = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[15])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 84038
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 100125
	aI = m.G15
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, t+99579, b)
	a = m.M
b:
	ax = m.G1
	Fn1535(m, ax+83385, 409, ax+1545)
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
	d = Fn1528(m, n, b+64|4, -2147483648, 0)
	a = m.M
	if d != 0 {
		goto u
	}
	R = 0
	h = n
	i = R
	j = R
a:
	Fn1505(m, h)
	a = m.M
	Fn1505(m, i)
	a = m.M
	Fn1505(m, j)
	a = m.M
	au = m.G1
	Fn1535(m, au+83385, 410, au+1545)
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
	N = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[16])))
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
	aB = Fn1673(m, l3, l1+l2<<2, b+64, B, b+60, l2, z, aA+84038, B)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 84038
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 100125
	aC = m.G15
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, r+99579, b+32)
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
	aM = m.G14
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
	X = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[18])))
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
	aN = m.G12
	if C != aN {
		goto F
	}
	aO = m.G12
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
	aR = m.G34
	if C == aR {
		aS = m.G34
		aT = *(*int32)(unsafe.Add(a, uint32(aS)+44))
		aU = m.T0[aT].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		u = aU
		goto l
	}
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[17])))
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
	aa = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[19])))
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(a4)+64))
	if ab == 0 {
		goto H
	}
	a5 = m.G1
	a6 = m.Env.Py_EnterRecursiveCall(m, a5+10430)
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
	bb = m.G14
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
	bo = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[21])))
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
	ap = Fn1677(m, b+64, 4, bq+br+I, al<<(uint(am)%32)>>(uint(an)%32)+int32(uint32(al)>>(uint(I)%32))&ao|(ak<<(uint(am)%32)>>(uint(an)%32)+int32(uint32(ak)>>(uint(I)%32))&ao))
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
	m.Env.PyErr_SetString(m, ba, a8+41256)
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
	bc = m.G12
	if G != bc {
		goto M
	}
	bd = m.G12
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
	bg = m.G34
	if G == bg {
		bh = m.G34
		bi = *(*int32)(unsafe.Add(a, uint32(bh)+44))
		bj = m.T0[bi].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		w = bj
		goto p
	}
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[17])))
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
func Fn1756(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aA = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aA
	a3 = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[23])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 7352
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 20997
	aD = m.G15
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, o+99579, b)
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
	Fn1535(m, ay+7323, 514, ay+1545)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 7352
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 20997
	a0 = m.G15
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, q+99579, b+32)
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
	R = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[24])))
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
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[25])))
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
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[26])))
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
	aH = Fn1673(m, l3, G, b+56, y, b+72, l2, n, aG+7352, y)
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
	aC = Fn1673(m, l3, G, b+56, v, b+72, l2, n, aB+7352, v)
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
	Fn1535(m, ao+7323, 521, ao+1545)
	a = m.M
	goto s
l:
	an = m.G1
	Fn1535(m, an+7323, 520, an+1545)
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
	Fn1535(m, am+7323, 521, am+1545)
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
func Fn1993(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, aG, b, aH, x, y, I, aI, aJ, i, r, aK, aL, aM, s, J int32
	var e, aN, aO, K, t, aP, aQ, aR, L, N, O, aS, z, aT, l, P int32
	var Q, aU, aV, aW, R, f, aX, aY, A, B, S, T, U, V, W, n int32
	var k, X, d, Y, Z, aa, ab, ac, aZ, a0, a1, a2, ad, ae, af, ag int32
	var ah, u, a3, a4, g, a5, ai, a6, aj, a7, a8, h, v, ak, a9, ba int32
	var C, D, al, am, an, ao, ap, o, E, aq, p, ar, as, at, au, av int32
	var aw, ax, ay, az, aA, aB, F, G, c, aC, j, w, aD, aE, aF, q int32
	var bb int64
	_, _ = aM, aR
	H = 0
	aG = m.G0
	b = aG - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	aH = m.G1
	bb = *(*int64)(unsafe.Add(a, uint32(aH)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bb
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 25985
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 100125
	aP = m.G15
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, t+99579, b)
	a = m.M
b:
	aF = m.G1
	Fn1806(m, aF+25962, 262, aF+1136)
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
	aD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aD {
		q = j
		goto c
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aE
	if aE != 0 {
		q = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	q = j
	goto c
u:
	O = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[28])))
	z = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[29])))
	aT = *(*int32)(unsafe.Add(a, uint32(z)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aS, z, aT)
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
	aX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aY = m.G23
	if aX == aY {
		goto w
	}
	W = b + 60
	n = f
	k = 0
	X = -2147483647
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	d = Fn1802(m, n, W, X)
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
	ac = 265
	if d == 0 {
		c = ac
		goto a
	}
	aZ = m.G9
	if d == aZ {
		goto l
	}
	a0 = m.G10
	if d == a0 {
		goto l
	}
	a1 = m.G5
	if d != a1 {
		goto y
	}
l:
	a2 = m.G9
	ae = base.B2i32(d == a2)
z:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto m
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	if ae == 0 {
		goto A
	}
	ah = m.Env.PySequence_List(m, e)
	a = m.M
	if ah != 0 {
		j = ah
		goto d
	}
	c = 266
a:
	aC = m.G1
	Fn1806(m, aC+25962, c, aC+1136)
	a = m.M
	j = 0
	goto d
B:
	if i == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < L {
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = N
	if N != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
f:
	aN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+87)))
	if aO&2 == 0 {
		goto u
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		j = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = K + 1
	j = e
	goto d
h:
	if l2 != 1 {
		goto t
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < J {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = J + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	e = s
	goto f
i:
	aI = m.G1
	aJ = Fn1933(m, l3, l1+l2<<2, b+56, b+52, l2, x, aI+25985)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aJ < 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 25985
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 100125
	aK = m.G15
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, r+99579, b+32)
	a = m.M
	goto b
s:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < I {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = I + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	goto i
v:
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q == 0 {
		goto n
	}
	aU = m.G18
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_GivenExceptionMatches(m, Q, aV)
	a = m.M
	if aW != 0 {
		goto E
	}
	c = 265
	goto a
n:
	R = Fn1809(m, z)
	a = m.M
	if R != 0 {
		f = R
		goto j
	}
	c = 265
	goto a
E:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
w:
	A = *(*int32)(unsafe.Add(a, uint32(f)+8))
	B = *(*int32)(unsafe.Add(a, uint32(f)+12))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
F:
	T = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < T {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = T + 1
G:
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
	c = G
	goto a
H:
	if 1073741823 < v {
		c = u
		goto a
	}
	aA = v + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	aB = 268
	if aA != 0 {
		c = aB
		goto a
	}
	F = g
	G = aB
	goto g
I:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		c = ac
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	az = 265
	if ay == 0 {
		F = d
		G = az
		goto g
	}
	c = az
	goto a
y:
	ad = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if ad < 0 {
		goto I
	}
	ae = ad
	goto z
A:
	u = 268
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[30])))
	g = Fn1799(m, a4)
	a = m.M
	if g == 0 {
		c = u
		goto a
	}
	a5 = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[31])))
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if aj == 0 {
		goto J
	}
	a7 = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, g, ai)
	a = m.M
	h = a7
K:
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		goto H
	}
	if 1073741823 < v {
		goto p
	}
	ak = v + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	if ak != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ba = m.G23
	if a9 == ba {
		goto L
	}
	ap = b + 60
	o = h
	E = 0
	aq = -2147483648
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	p = Fn1802(m, o, ap, aq)
	a = m.M
	Fn1782(m, E)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ar {
		goto q
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = as
	if as != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	if p == 0 {
		c = u
		goto a
	}
	at = 0
	Fn1843(m, p, at, at)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < au {
		c = u
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = av
	aw = 268
	if av == 0 {
		F = p
		G = aw
		goto g
	}
	c = aw
	goto a
J:
	a8 = m.Env.PyObject_GetAttr(m, g, ai)
	a = m.M
	h = a8
	goto K
L:
	C = *(*int32)(unsafe.Add(a, uint32(h)+8))
	D = *(*int32)(unsafe.Add(a, uint32(h)+12))
	al = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < al {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = al + 1
N:
	am = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < am {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = am + 1
O:
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < an {
		goto r
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ao
	if ao != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	ap = b + 56
	o = C
	E = D
	aq = 1
	goto M
}
func Fn1994(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	be = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[27])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 28646
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 100125
	aQ = m.G15
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, t+99579, b)
	a = m.M
b:
	aG = m.G1
	Fn1806(m, aG+28623, 271, aG+1136)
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
	aT = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[28])))
	z = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[29])))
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
	aZ = m.G23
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
	e = Fn1802(m, n, W, X)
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
	a5 = m.G32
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
	aK = Fn1933(m, l3, l1+l2<<2, b+56, b+52, l2, x, aJ+28646)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 28646
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 100125
	aL = m.G15
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, r+99579, b+32)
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
	Fn1806(m, aD+28623, d, aD+1136)
	a = m.M
	i = 0
	goto c
v:
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q == 0 {
		goto n
	}
	aV = m.G18
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_GivenExceptionMatches(m, Q, aW)
	a = m.M
	if aX != 0 {
		goto F
	}
	d = 274
	goto a
n:
	R = Fn1809(m, z)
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
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[30])))
	g = Fn1799(m, a7)
	a = m.M
	if g == 0 {
		d = u
		goto a
	}
	a8 = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[32])))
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
	bd = m.G23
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
	p = Fn1802(m, o, aq, ar)
	a = m.M
	Fn1782(m, E)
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
	Fn1843(m, p, au, au)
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
func Fn1995(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bd = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[27])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 26189
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 100125
	aR = m.G15
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, t+99579, b)
	a = m.M
b:
	aG = m.G1
	Fn1806(m, aG+26166, 280, aG+1136)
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
	aU = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[28])))
	z = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[29])))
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
	a0 = m.G23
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
	d = Fn1802(m, n, X, Y)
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
	Fn1806(m, aD+26166, c, aD+1136)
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
	aO = m.G44
	if K == aO {
		goto C
	}
	aP = m.G44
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
	aK = Fn1933(m, l3, l1+l2<<2, b+56, b+52, l2, x, aJ+26189)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 26189
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 100125
	aL = m.G15
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, r+99579, b+32)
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
	aW = m.G18
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_GivenExceptionMatches(m, R, aX)
	a = m.M
	if aY != 0 {
		goto F
	}
	c = 283
	goto a
n:
	S = Fn1809(m, z)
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
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[30])))
	g = Fn1799(m, a6)
	a = m.M
	if g == 0 {
		c = u
		goto a
	}
	a7 = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[33])))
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
	bc = m.G23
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
	p = Fn1802(m, o, aq, ar)
	a = m.M
	Fn1782(m, E)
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
	Fn1843(m, p, au, au)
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
func Fn2543(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var av, b, f, aw, v, w, E, x, F, y, ax, ay, G, az, H, aA int32
	var I, g, aB, aC, J, aD, aE, aF, aG, K, aH, aI, aJ, aK, L, aL int32
	var aM, aN, z, aO, A, N, B, O, aP, c, aQ, P, Q, aR, R, aS int32
	var aT, S, C, aU, aV, T, h, aW, aX, aY, d, aZ, U, a0, i, V int32
	var W, j, X, Y, Z, aa, k, ab, ac, l, ad, ae, a1, n, af, a2 int32
	var ag, a3, a4, ah, o, a5, a6, a7, p, ai, aj, q, ak, al, r, am int32
	var an, s, ao, ap, t, aq, ar, u, as, at, au, e int32
	var D, a8, a9, ba int64
	_, _ = aY, a7
	av = m.G0
	b = av - 128
	m.G0 = b
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = D
	f = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aw
	a8 = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ba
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
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 36995
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 20997
	aW = m.G15
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, h+99579, b)
	a = m.M
a:
	q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if q == 0 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		goto e
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = al
	if al != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if r == 0 {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	if an != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if s == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if t == 0 {
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aq {
		goto h
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ar
	if ar != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if u == 0 {
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < as {
		goto i
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = at
	if at != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	au = m.G1
	Fn2362(m, au+36969, 2537, au+2486)
	a = m.M
	e = 0
b:
	m.G0 = b + 128
	return e
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+96))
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
q:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 36995
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 20997
	a5 = m.G15
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, o+99579, b+32)
	a = m.M
	goto d
c:
	aZ = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < U {
		goto v
	}
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a0))) = U + 1
v:
	i = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if i == 0 {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < V {
		goto j
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = W
	if W != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	j = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if j == 0 {
		goto k
	}
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < X {
		goto k
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Y
	if Y != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto r
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	k = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if k == 0 {
		goto l
	}
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ab {
		goto l
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ac
	if ac != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	l = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if l == 0 {
		goto m
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ad {
		goto m
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ae
	if ae != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	a1 = m.G5
	n = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if n == 0 {
		e = a1
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	a2 = m.G5
	if 1073741823 < af {
		e = a2
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ag
	a3 = m.G5
	if ag != 0 {
		e = a3
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	a4 = m.G5
	e = a4
	goto b
n:
	if l2 != 2 {
		goto u
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = B
	aP = m.G5
	c = *(*int32)(unsafe.Add(a, uint32(aP)))
	if c < 1073741824 {
		goto y
	}
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aQ
z:
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Q
	aR = *(*int32)(unsafe.Add(a, uint32(Q)))
	C = aR
A:
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aU
	if 1073741823 < C {
		goto s
	}
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(aV))) = C + 1
s:
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = T
	d = T
	goto c
o:
	y = 0
	ax = m.G1
	ay = Fn2467(m, l3, l1+l2<<2, b+64, y, b+96, l2, v, ax+36995, y)
	a = m.M
	if ay < y {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if G != 0 {
		g = G
		goto B
	}
	az = m.G5
	H = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < H {
		goto C
	}
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(aA))) = H + 1
C:
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = I
	g = I
B:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aB != 0 {
		goto D
	}
	aC = m.G5
	J = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < J {
		goto E
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = J + 1
E:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aE
D:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aF != 0 {
		goto F
	}
	aG = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < K {
		goto G
	}
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(aH))) = K + 1
G:
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aI
F:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aJ != 0 {
		goto H
	}
	aK = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < L {
		goto I
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = L + 1
I:
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aM
H:
	if 1 < uint32(l2) {
		d = g
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aN == 0 {
		ah = l2
		goto q
	}
	z = l2 + 1
	if z == 2 {
		d = g
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b+96+z<<2)))
	if aO == 0 {
		ah = z
		goto q
	}
	d = g
	goto c
p:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < F {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = F + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = x
	goto o
t:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < E {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = E + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = w
	goto p
L:
	R = m.G5
	*(*int32)(unsafe.Add(a, uint32(R))) = c + 2
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
	if c < 1073741822 {
		goto M
	}
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aS
	goto s
y:
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(P))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = P
	if c != 1073741823 {
		goto L
	}
	goto z
M:
	aT = m.G5
	S = c + 3
	*(*int32)(unsafe.Add(a, uint32(aT))) = S
	C = S
	goto A
}
func Fn2552(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var av, b, f, aw, v, w, E, x, F, y, ax, ay, G, az, H, aA int32
	var I, g, aB, aC, J, aD, aE, aF, aG, K, aH, aI, aJ, aK, L, aL int32
	var aM, aN, z, aO, A, N, B, O, aP, c, aQ, P, Q, aR, R, aS int32
	var aT, S, C, aU, aV, T, h, aW, aX, aY, d, aZ, U, a0, i, V int32
	var W, j, X, Y, Z, aa, k, ab, ac, l, ad, ae, a1, n, af, a2 int32
	var ag, a3, a4, ah, o, a5, a6, a7, p, ai, aj, q, ak, al, r, am int32
	var an, s, ao, ap, t, aq, ar, u, as, at, au, e int32
	var D, a8, a9, ba int64
	_, _ = aY, a7
	av = m.G0
	b = av - 128
	m.G0 = b
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = D
	f = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aw
	a8 = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ba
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
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 36525
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 20997
	aW = m.G15
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, h+99579, b)
	a = m.M
a:
	q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if q == 0 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		goto e
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = al
	if al != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if r == 0 {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	if an != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if s == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if t == 0 {
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aq {
		goto h
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ar
	if ar != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if u == 0 {
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < as {
		goto i
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = at
	if at != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	au = m.G1
	Fn2362(m, au+36499, 2840, au+2486)
	a = m.M
	e = 0
b:
	m.G0 = b + 128
	return e
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+96))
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
q:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 36525
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 20997
	a5 = m.G15
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, o+99579, b+32)
	a = m.M
	goto d
c:
	aZ = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < U {
		goto v
	}
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a0))) = U + 1
v:
	i = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if i == 0 {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < V {
		goto j
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = W
	if W != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	j = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if j == 0 {
		goto k
	}
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < X {
		goto k
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Y
	if Y != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto r
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	k = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if k == 0 {
		goto l
	}
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ab {
		goto l
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ac
	if ac != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	l = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if l == 0 {
		goto m
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ad {
		goto m
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ae
	if ae != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	a1 = m.G5
	n = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if n == 0 {
		e = a1
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	a2 = m.G5
	if 1073741823 < af {
		e = a2
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ag
	a3 = m.G5
	if ag != 0 {
		e = a3
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	a4 = m.G5
	e = a4
	goto b
n:
	if l2 != 2 {
		goto u
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = B
	aP = m.G5
	c = *(*int32)(unsafe.Add(a, uint32(aP)))
	if c < 1073741824 {
		goto y
	}
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aQ
z:
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Q
	aR = *(*int32)(unsafe.Add(a, uint32(Q)))
	C = aR
A:
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aU
	if 1073741823 < C {
		goto s
	}
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(aV))) = C + 1
s:
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = T
	d = T
	goto c
o:
	y = 0
	ax = m.G1
	ay = Fn2467(m, l3, l1+l2<<2, b+64, y, b+96, l2, v, ax+36525, y)
	a = m.M
	if ay < y {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if G != 0 {
		g = G
		goto B
	}
	az = m.G5
	H = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < H {
		goto C
	}
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(aA))) = H + 1
C:
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = I
	g = I
B:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aB != 0 {
		goto D
	}
	aC = m.G5
	J = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < J {
		goto E
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = J + 1
E:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aE
D:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aF != 0 {
		goto F
	}
	aG = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < K {
		goto G
	}
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(aH))) = K + 1
G:
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aI
F:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aJ != 0 {
		goto H
	}
	aK = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < L {
		goto I
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = L + 1
I:
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aM
H:
	if 1 < uint32(l2) {
		d = g
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aN == 0 {
		ah = l2
		goto q
	}
	z = l2 + 1
	if z == 2 {
		d = g
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b+96+z<<2)))
	if aO == 0 {
		ah = z
		goto q
	}
	d = g
	goto c
p:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < F {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = F + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = x
	goto o
t:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < E {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = E + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = w
	goto p
L:
	R = m.G5
	*(*int32)(unsafe.Add(a, uint32(R))) = c + 2
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
	if c < 1073741822 {
		goto M
	}
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aS
	goto s
y:
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(P))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = P
	if c != 1073741823 {
		goto L
	}
	goto z
M:
	aT = m.G5
	S = c + 3
	*(*int32)(unsafe.Add(a, uint32(aT))) = S
	C = S
	goto A
}
func Fn2923(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bf = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[43])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 20997
	aO = m.G15
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, l+99579, b)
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
	Fn2794(m, aE+76195, 278, aE+779)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 20997
	bc = m.G15
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, s+99579, b+32)
	a = m.M
	goto e
d:
	aR = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[44])))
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
	Fn2794(m, aq+76195, e, aq+779)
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
	aH = Fn2901(m, l3, l1+l2<<2, b+64, b+80, l2, w, aG+76841)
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
	U = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[45])))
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
	Z = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[46])))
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
	a3 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[47])))
	C = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[48])))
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
	ag = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[49])))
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
	a5 = m.G18
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_GivenExceptionMatches(m, ae, a6)
	a = m.M
	if a7 != 0 {
		goto P
	}
	e = 284
	goto a
q:
	af = Fn2797(m, C)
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
func Fn2974(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bg = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[50])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 100125
	aR = m.G15
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, t+99579, b)
	a = m.M
b:
	Q = m.G1
	Fn2794(m, Q+72882, 677, Q+779)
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
	Fn2794(m, aF+72882, d, aF+779)
	a = m.M
	l = 0
	goto d
e:
	aX = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[52])))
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
	a1 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[47])))
	B = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[53])))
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
	a7 = m.G23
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
	h = Fn2784(m, p, ac, ad, ae)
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
	aU = m.G18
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
	aP = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[47])))
	A = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[51])))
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
	aL = Fn2901(m, l3, l1+l2<<2, b+56, b+52, l2, y, aK+76841)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 100125
	aM = m.G15
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, r+99579, b+32)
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
	P = Fn2797(m, A)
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
	a3 = m.G18
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_GivenExceptionMatches(m, W, a4)
	a = m.M
	if a5 == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	X = Fn2797(m, B)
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
	al = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[54])))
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
	aq = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[55])))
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
func Fn3526(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, b, E, au, p, F, w, G, x, H, av, I, aw, y, J, z int32
	var K, q, ax, ay, az, aA, L, aB, N, A, B, O, aC, P, Q, C int32
	var g, h, aD, aE, aF, aG, R, d, S, k, T, aH, aI, c, U, V int32
	var W, X, aJ, aK, aL, aM, D, aN, aO, aP, aQ, i, Y, Z, aR, aS int32
	var f, aT, r, s, aa, ab, ac, ad, ae, af, ag, j, ah, ai, e, aj int32
	var ak, al, am, l, t, aU, aV, aW, u, an, ao, v, ap, aq, ar, n int32
	var aX int64
	var aY, as, o float64
	_, _ = az, aW
	at = m.G0
	b = at - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	aX = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aX
	if l3 == 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto b
	}
	if p == 0 {
		goto j
	}
	F = l1 + l2<<2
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
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 48898
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 20997
	ax = m.G15
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, q+99579, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ap {
		goto h
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aq
	if aq != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	ar = m.G1
	Fn3334(m, ar+48884, 768, ar+2103)
	a = m.M
	n = 0
d:
	m.G0 = b + 80
	return n
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < an {
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ao
	if ao != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 48898
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 20997
	aU = m.G15
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, t+99579, b+32)
	a = m.M
	goto b
w:
	l = g + 2
	goto a
x:
	l = g + 3
	goto a
e:
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = S + 1
y:
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	aH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	c = m.Env.PyObject_VectorcallMethod(m, aI, b+56, int32(-2147483647), T)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < U {
		goto l
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	if c != 0 {
		goto z
	}
	W = m.G1
	Fn3334(m, W+48884, 772, W+2103)
	a = m.M
	e = 0
f:
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto m
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	if k == 0 {
		n = e
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		n = e
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = am
	if am != 0 {
		n = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	n = e
	goto d
n:
	N = (2 - l2) & 3
	if N == 0 {
		C = l2
		goto A
	}
	A = l2
	B = b + 72 + l2<<2
	O = N
B:
	aC = *(*int32)(unsafe.Add(a, uint32(B)))
	if aC == 0 {
		l = A
		goto a
	}
	P = A + 1
	Q = O + -1
	if Q != 0 {
		A = P
		B = B + 4
		O = Q
		goto B
	}
	C = P
A:
	if uint32(l2+1) < 3 {
		goto e
	}
	g = C
	h = b + 72 + C<<2
C:
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	if aD == 0 {
		l = g
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aE != 0 {
		goto D
	}
	l = g + 1
	goto a
t:
	aA = m.G1
	L = 0
	aB = Fn3419(m, l3, F, b+56, b+72, l2, p, aA+48898, L)
	a = m.M
	if aB < L {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto v
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto e
k:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < H {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = H + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	av = m.G1
	I = 0
	aw = Fn3419(m, l3, F, b+56, b+72, l2, p, av+48898, I)
	a = m.M
	if aw < I {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
u:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto k
D:
	aF = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aF == 0 {
		goto w
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aG == 0 {
		goto x
	}
	R = g + 4
	if R != 2 {
		g = R
		h = h + 16
		goto C
	}
	goto e
z:
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aJ = m.G34
	aK = m.G1
	if X != aJ {
		goto I
	}
	aY = *(*float64)(unsafe.Add(a, uint32(c)+8))
	o = aY
g:
	aP = m.Env.PyFloat_FromDouble(m, base.F64_sub(float64(1), o))
	a = m.M
	i = aP
J:
	if i == 0 {
		goto o
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto p
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[59])))
	f = Fn3520(m, aS, k, float64(-1))
	a = m.M
	if f == 0 {
		goto K
	}
	aT = m.G5
	r = m.Env.PyNumber_Power(m, i, f, aT)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if r == 0 {
		goto L
	}
	if 1073741823 < s {
		j = r
		goto i
	}
	aa = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa != 0 {
		j = r
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = r
i:
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		e = j
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	if ai != 0 {
		e = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	e = j
	goto f
q:
	j = 0
	goto i
K:
	ag = m.G1
	Fn3334(m, ag+48884, 773, ag+2103)
	a = m.M
	goto q
L:
	if 1073741823 < s {
		goto r
	}
	ae = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	if ae != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	af = m.G1
	Fn3334(m, af+48884, 773, af+2103)
	a = m.M
	goto q
o:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto s
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	ad = m.G1
	Fn3334(m, ad+48884, 772, ad+2103)
	a = m.M
	e = 0
	goto f
M:
	aQ = m.Env.PyNumber_Subtract(m, aL, c)
	a = m.M
	i = aQ
	goto J
I:
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[60])))
	aM = m.G12
	if X != aM {
		goto M
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if D&1 != 0 {
		o = float64(0)
		goto g
	}
	if !(15 < uint32(D)) {
		aN = *(*int32)(unsafe.Add(a, uint32(c)+12))
		o = base.F64_convert_i32_s(aN * (1 - D&2))
		goto g
	}
	as = m.Env.PyLong_AsDouble(m, c)
	a = m.M
	if base.F64_ne(as, float64(-1)) != 0 {
		o = as
		goto g
	}
	aO = m.Env.PyErr_Occurred(m)
	a = m.M
	if aO != 0 {
		goto o
	}
	o = float64(-1)
	goto g
}
func Fn4033(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bh, b, bi, w, ab, d, i, ac, bj, bk, bl, ad, bm, bn, ae, af int32
	var ag, x, bo, ah, c, y, E, h, bp, bq, ai, br, F, aj, G, ak int32
	var al, H, I, am, an, bs, bt, bu, ao, ap, J, aq, z, ar, as, at int32
	var bv, K, bw, q, au, av, bx, by, bz, aw, g, bA, bB, L, N, ax int32
	var ay, az, aA, r, aB, n, aC, bC, j, aD, aE, aF, aG, bD, O, bE int32
	var bF, aH, aI, s, k, l, aJ, aK, aL, aM, aN, aO, bG, aP, aQ, bH int32
	var e, bI, f, bJ, bK, bL, bM, aR, bN, aS, P, aT, Q, R, aU, aV int32
	var S, aW, bO, t, aX, T, U, aY, bP, aZ, V, o, bQ, bR, bS, A int32
	var W, a0, X, a1, bT, a2, Y, a3, bU, a4, u, Z, bV, aa, B, a5 int32
	var a6, C, a7, a8, a9, bW, bX, p, v, ba, bb, bY, bZ, bc, bd, be int32
	var bf, D, bg int32
	_ = bl
	bh = m.G0
	b = bh - 48
	m.G0 = b
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if bi != 0 {
		bg = 0
		goto C
	}
	if l2 == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ab = 0
	d = m.Env.PyList_New(m, ab)
	a = m.M
	if d == ab {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if i != 0 {
		goto D
	}
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ac + 93017
	bj = m.G39
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, ac+7102, b+16)
	a = m.M
	s = 0
f:
	k = s
	l = 0
h:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aJ {
		goto p
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	if aK != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	if k == 0 {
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
	if l == 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aN {
		goto b
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aO
	if aO != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
b:
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bG == 0 {
		goto E
	}
	aP = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+88))
	if aQ != 0 {
		goto F
	}
	e = 0
G:
	bI = m.G27
	f = *(*int32)(unsafe.Add(a, uint32(bI)))
	if e == f {
		goto H
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+84))
	if -1 < bK {
		goto j
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if bL&64 == 0 {
		goto j
	}
	bM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(bM)+84))
	if -1 < aR {
		goto q
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if bN&64 == 0 {
		goto q
	}
	aS = 1
	if e == f {
		t = aS
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if P == 0 {
		goto I
	}
	aT = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if 1 <= aT {
		goto J
	}
	aX = 0
K:
	aa = aX
r:
	if aa == 0 {
		goto a
	}
H:
	Fn3912(m, aP, b+32, b+44, b+40)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if B == 0 {
		goto k
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a5 {
		goto k
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a6
	if a6 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
k:
	C = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if C == 0 {
		goto l
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a7 {
		goto l
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a8
	if a8 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
l:
	a9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a9 + 37669
	bW = m.G6
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	p = m.Env.PyObject_CallFunction(m, bX, a9+20997, b)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if p != 0 {
		goto L
	}
	if v == 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ba {
		goto a
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bb
	if bb == 0 {
		be = v
		goto s
	}
a:
	bf = m.G1
	Fn3911(m, bf+25400, 317, bf+720)
	a = m.M
E:
	D = 0
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn3926(m, l0)
	a = m.M
	bg = D
C:
	m.G0 = b + 48
	return bg
D:
	ad = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bm = m.G31
	if ad == bm {
		goto M
	}
	bn = m.G32
	if ad != bn {
		goto N
	}
M:
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if ae <= 1073741823 {
		goto O
	}
	c = i
	y = 0
	E = 0
t:
	h = E
u:
	if y != 0 {
		goto P
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bq = m.G31
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bp != bq {
		goto Q
	}
	if ai <= h {
		goto g
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = *(*int32)(unsafe.Add(a, uint32(br+h<<2)))
	aj = *(*int32)(unsafe.Add(a, uint32(F)))
	if aj < 1073741824 {
		al = aj
		H = F
		goto v
	}
	I = F
w:
	J = h + 1
	aq = I
R:
	z = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = aq
	if z == 0 {
		goto n
	}
	ar = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ar {
		goto n
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = as
	if as != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
n:
	at = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[61])))
	K = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[62])))
	bw = *(*int32)(unsafe.Add(a, uint32(K)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bv, K, bw)
	a = m.M
	if q == 0 {
		goto S
	}
	au = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < au {
		g = q
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = au + 1
	g = q
x:
	bA = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bB = m.G23
	if bA == bB {
		goto T
	}
	r = g
	aB = -2147483647
	n = 0
	aC = b + 36
U:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	bC = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bC
	j = Fn3903(m, r, aC, aB)
	a = m.M
	if n == 0 {
		goto o
	}
	aD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aD {
		goto o
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aE
	if aE != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	aF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aF {
		goto y
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aG
	if aG != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	if j == 0 {
		s = c
		goto f
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d)+16))
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bD <= O {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = O + 1
	bE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(bE+O<<2))) = j
	h = J
	goto u
N:
	ag = 0
	x = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if x != 0 {
		goto W
	}
	k = 0
	l = ag
	goto h
O:
	*(*int32)(unsafe.Add(a, uint32(i))) = ae + 1
	af = 0
	c = i
	y = af
	E = af
	goto t
W:
	bo = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bo)+112))
	if ah == 0 {
		k = x
		l = ag
		goto h
	}
	c = x
	y = ah
	E = -1
	goto t
g:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		D = d
		goto m
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		D = d
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	D = d
	goto m
P:
	am = m.T0[y].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if am != 0 {
		J = h
		aq = am
		goto R
	}
	an = m.Env.PyErr_Occurred(m)
	a = m.M
	if an == 0 {
		goto g
	}
	bs = m.G27
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = Fn3937(m, an, bt)
	a = m.M
	if bu == 0 {
		s = c
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
v:
	*(*int32)(unsafe.Add(a, uint32(H))) = al + 1
	I = H
	goto w
Q:
	if ai <= h {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+16+h<<2)))
	ak = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ak {
		I = G
		goto w
	}
	al = ak
	H = G
	goto v
S:
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		goto X
	}
	bx = m.G18
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_GivenExceptionMatches(m, av, by)
	a = m.M
	if bz == 0 {
		s = c
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
X:
	aw = Fn3920(m, K)
	a = m.M
	if aw == 0 {
		s = c
		goto f
	}
	g = aw
	goto x
T:
	L = *(*int32)(unsafe.Add(a, uint32(g)+8))
	N = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ax {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ax + 1
Y:
	ay = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ay {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ay + 1
Z:
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto z
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	r = L
	aB = 2
	n = N
	aC = b + 32
	goto U
V:
	bF = m.Env.PyList_Append(m, d, j)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aH {
		goto A
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aI
	if aI != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	if bF != 0 {
		k = c
		l = j
		goto h
	}
	h = J
	goto u
F:
	bH = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	e = bH
	goto G
j:
	bV = m.Env.PyErr_GivenExceptionMatches(m, e, f)
	a = m.M
	aa = bV
	goto r
q:
	if aR&67108864 == 0 {
		goto j
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= T {
		goto aa
	}
	Z = 0
B:
	aa = Z
	goto r
c:
	aX = t
	goto K
I:
	S = e
ab:
	if S == 0 {
		goto ac
	}
	aW = *(*int32)(unsafe.Add(a, uint32(S)+128))
	if aW != f {
		S = aW
		goto ab
	}
	t = aS
	goto c
J:
	Q = P + 16
	R = aT + -1
ad:
	aU = *(*int32)(unsafe.Add(a, uint32(Q)))
	aV = base.B2i32(aU == f)
	if aU == f {
		t = aV
		goto c
	}
	if R != 0 {
		Q = Q + 4
		R = R + -1
		goto ad
	}
	t = aV
	goto c
ac:
	bO = m.G21
	t = base.B2i32(f == bO)
	goto c
aa:
	U = f + 16
	aY = T
ae:
	bP = *(*int32)(unsafe.Add(a, uint32(U)))
	if e == bP {
		goto af
	}
	aZ = aY + -1
	if aZ != 0 {
		U = U + 4
		aY = aZ
		goto ae
	}
	V = 0
ag:
	o = *(*int32)(unsafe.Add(a, uint32(f+16+V<<2)))
	bQ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+84))
	if -1 < bR {
		goto d
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if bS&64 == 0 {
		goto d
	}
	A = 1
	if e == o {
		u = A
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if W == 0 {
		goto ah
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if a0 < 1 {
		goto d
	}
	X = W + 16
	a1 = a0
ai:
	bT = *(*int32)(unsafe.Add(a, uint32(X)))
	if bT == o {
		u = A
		goto e
	}
	a2 = a1 + -1
	if a2 == 0 {
		goto d
	}
	X = X + 4
	a1 = a2
	goto ai
af:
	Z = 1
	goto B
e:
	Z = u
	goto B
aj:
	u = 0
	goto e
d:
	a4 = V + 1
	if a4 != T {
		V = a4
		goto ag
	}
	goto aj
ah:
	Y = e
ak:
	if Y == 0 {
		goto al
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(Y)+128))
	if a3 != o {
		Y = a3
		goto ak
	}
	u = A
	goto e
al:
	bU = m.G21
	if o == bU {
		u = A
		goto e
	}
	goto d
s:
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	goto a
L:
	m.Env.PyException_SetCause(m, p, v)
	a = m.M
	bY = m.G6
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	m.Env.PyErr_SetObject(m, bZ, p)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bc {
		goto a
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bd
	if bd != 0 {
		goto a
	}
	be = p
	goto s
}
func Fn4271(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bf = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[63])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t + 29054
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t + 100125
	aR = m.G15
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, t+99579, b+16)
	a = m.M
b:
	aI = m.G1
	Fn4056(m, aI+29032, 685, aI+2134)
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
	Fn4056(m, aF+29032, 687, aF+2134)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = S + 65295
	aW = m.G16
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, S+54049, b)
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
	aQ = m.G62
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
	aM = Fn4199(m, l3, l1+l2<<2, b+80, b+76, l2, x, aL+29054, I)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = q + 29054
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q + 100125
	aN = m.G15
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, q+99579, b+48)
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
	aV = m.G21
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
	a0 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[64])))
	D = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[65])))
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
	Y = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[66])))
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
	ac = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[67])))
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
	a2 = m.G18
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_GivenExceptionMatches(m, W, a3)
	a = m.M
	if a4 == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	X = Fn4080(m, D)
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
	be = m.G23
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
	v = Fn4081(m, l, ai, aj, ak)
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
func Fn4311(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var J, a0, b, c, Y, Z, aa, a1, K, a2, w, ab, ac, a3, a4, a5 int32
	var ad, L, d, a6, ae, a7, a8, a9, af, ba, bb, ag, bc, ah, ai, aj int32
	var ak, s, al, am, bd, be, N, O, an, ao, bf, A, B, x, P, Q int32
	var h, ap, aq, ar, as, C, e, f, bg, i, at, au, av, t, aw, ax int32
	var D, R, E, S, g, ay, az, bh, T, bi, U, aA, aB, F, j, k int32
	var l, n, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, bj, aM, aN, V int32
	var o, p, q, aO, aP, y, aQ, aR, r, u, z, G, aS, aT, H, aU int32
	var aV, aW, aX, aY, bk, I, W, X, aZ, v int32
	_ = a9
	J = 0
	a0 = m.G0
	b = a0 - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J
	c = m.Env.PyList_New(m, J)
	a = m.M
	if c != 0 {
		goto x
	}
	Y = m.G1
	Fn4056(m, Y+13505, 1268, Y+2134)
	a = m.M
	v = J
a:
	m.G0 = b + 32
	return v
x:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Z
	aa = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[64])))
	K = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[68])))
	a2 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, a1, K, a2)
	a = m.M
	if w == Z {
		goto y
	}
	ab = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ab {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ab + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	d = w
A:
	a6 = m.G5
	if d != a6 {
		goto B
	}
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ae + 15672
	a7 = m.G4
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, ae+99830, b)
	a = m.M
o:
	V = 0
p:
	o = V
	p = 0
	q = 1269
b:
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto q
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if aP != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	y = 0
	if p == y {
		r = o
		u = y
		z = q
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aQ {
		r = o
		u = y
		z = q
		goto c
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aR
	if aR != 0 {
		r = o
		u = y
		z = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	r = o
	u = y
	z = q
c:
	G = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if G == 0 {
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aS {
		goto f
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aT
	if aT != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
f:
	H = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if H == 0 {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aU {
		goto g
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aV
	if aV != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
g:
	if r == 0 {
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aW {
		goto h
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aX
	if aX != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	aY = m.G1
	Fn4056(m, aY+13505, z, aY+2134)
	a = m.M
	if u != 0 {
		goto C
	}
	v = 0
	goto a
r:
	if 1073741823 < X {
		v = I
		goto a
	}
	aZ = X + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = aZ
	if aZ != 0 {
		v = I
		goto a
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	v = I
	goto a
y:
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto s
	}
	a3 = m.G18
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_GivenExceptionMatches(m, ac, a4)
	a = m.M
	if a5 != 0 {
		goto D
	}
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ad
	V = ad
	goto p
s:
	L = Fn4080(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = L
	if L == 0 {
		goto o
	}
	d = L
	goto A
D:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
B:
	af = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ba = m.G11
	bb = m.G1
	if af == ba {
		goto E
	}
	ag = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[69])))
	bc = m.G33
	if af != bc {
		goto F
	}
E:
	ah = m.Env.PyDict_Size(m, d)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if ai <= 1073741823 {
		goto G
	}
	x = d
	P = ah
	Q = 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	if x == 0 {
		goto o
	}
	h = x
	ap = P
	aq = Q
H:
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
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
	e = C
	f = C
I:
	bg = Fn4301(m, h, ap, b+24, b+16, b+20, aq)
	a = m.M
	switch bg + 1 {
	case 0:
		j = 0
		k = e
		l = f
		n = 1269
		goto d
	case 1:
		goto J
	default:
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if e == 0 {
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < at {
		goto i
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	if au != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = av
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if f == av {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		goto j
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ax
	if ax != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	D = 0
	R = Fn4259(m, t, D, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = R
	E = 1268
	if R == D {
		j = D
		k = i
		l = t
		n = E
		goto d
	}
	S = Fn4259(m, t, 3, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = S
	if S != 0 {
		goto K
	}
	j = 0
	k = i
	l = t
	n = E
d:
	if l == 0 {
		goto k
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aC {
		goto k
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aD
	if aD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	if k == 0 {
		o = j
		p = h
		q = n
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aE {
		o = j
		p = h
		q = n
		goto b
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aF
	if aF != 0 {
		o = j
		p = h
		q = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	o = j
	p = h
	q = n
	goto b
v:
	h = s
	ap = 0
	aq = ak
	goto H
F:
	if ag == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	ak = 0
	s = m.Env.PyObject_VectorcallMethod(m, ag, b+28, int32(-2147483647), ak)
	a = m.M
	if s != 0 {
		goto M
	}
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = al
	V = al
	goto p
G:
	aj = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai + aj
	x = d
	P = ah
	Q = aj
	goto t
e:
	x = A
	P = B
	Q = 0
	goto t
L:
	bf = m.Env.PyObject_GetIter(m, d)
	a = m.M
	A = bf
	B = 0
	goto e
M:
	am = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bd = m.G32
	if am == bd {
		goto v
	}
	be = m.G31
	if am == be {
		goto v
	}
	N = m.Env.PyObject_GetIter(m, s)
	a = m.M
	O = 0
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < an {
		A = N
		B = O
		goto e
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ao
	if ao != 0 {
		A = N
		B = O
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	A = N
	B = O
	goto e
J:
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		goto w
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aH
	if aH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	if f == 0 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aI {
		goto l
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ
	if aJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if e == 0 {
		goto m
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto m
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	if aL != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	bj = m.Env.PyList_Sort(m, c)
	a = m.M
	if bj != -1 {
		goto N
	}
	r = 0
	u = c
	z = 1270
	goto c
O:
	j = g
	k = i
	l = t
	n = E
	goto d
K:
	g = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if g == 0 {
		j = 0
		k = i
		l = t
		n = E
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ay {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ay + 1
P:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = S
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = R
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = i
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = az
	bh = *(*int32)(unsafe.Add(a, uint32(c)+16))
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bh <= T {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = T + 1
	bi = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(bi+T<<2))) = g
	F = 0
n:
	if F == 0 {
		e = i
		f = t
		goto I
	}
	goto O
Q:
	U = m.Env.PyList_Append(m, c, g)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aA {
		F = U
		goto n
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aB
	if aB != 0 {
		F = U
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	F = U
	goto n
N:
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(aM <= 1073741823) {
		v = c
		goto a
	}
	aN = aM + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	I = c
	W = c
	X = aN
	goto r
C:
	bk = *(*int32)(unsafe.Add(a, uint32(u)))
	I = 0
	W = u
	X = bk
	goto r
}
func Fn4608(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bc = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[70])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 53879
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 100125
	aN = m.G15
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, t+99579, b)
	a = m.M
b:
	aD = m.G1
	Fn4474(m, aD+53654, 538, aD+858)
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
	Fn4474(m, aA+53654, 542, aA+858)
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
	m.Env.PyErr_SetString(m, aV, aT+41105)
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
	aQ = m.G18
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_GivenExceptionMatches(m, L, aR)
	a = m.M
	if aS == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
z:
	N = Fn4498(m, z)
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
	aL = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[71])))
	z = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[72])))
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
	aH = Fn4553(m, l3, l1+l2<<2, b+64, b+60, l2, w, aG+53879)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 53879
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 100125
	aI = m.G15
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, r+99579, b+32)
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
	u = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[73])))
	A = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[74])))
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
	X = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[75])))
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
	a5 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[71])))
	B = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[76])))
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
	bb = m.G23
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
	al = Fn4480(m, o, aj, ak)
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
	a7 = m.G18
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_GivenExceptionMatches(m, ad, a8)
	a = m.M
	if a9 == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	ae = Fn4498(m, B)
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
func Fn5589(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aL, b, A, aM, B, C, P, D, Q, E, R, F, S, G, aN, aO int32
	var T, aP, i, U, j, V, aQ, k, W, l, aR, H, aS, I, n, X int32
	var Y, o, Z, J, K, L, aa, N, ab, aT, p, ac, O, aU, q, ad int32
	var g, aV, ae, af, aW, aX, aY, c, d, aZ, ag, e, a0, ah, a1, a2 int32
	var ai, aj, a3, ak, a4, al, a5, a6, am, an, ao, ap, aq, ar, f, r int32
	var as, at, s, au, av, t, aw, ax, u, ay, az, aA, v, a7, a8, a9 int32
	var w, aB, aC, x, aD, aE, y, aF, aG, z, aH, aI, aJ, h int32
	var aK, ba, bb int64
	_, _, _ = aV, aY, a9
	aL = m.G0
	b = aL - 112
	m.G0 = b
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aK
	A = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aM
	ba = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bb
	if l3 == 0 {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto d
	}
	if B == 0 {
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
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 20997
	aV = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto v
	}
	ae = g + 4790
w:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae
	if l2 < 2 {
		goto x
	}
	af = 4
y:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = af
	aW = m.G15
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, g+99579, b)
	a = m.M
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if x == 0 {
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aD {
		goto e
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aE
	if aE != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if y == 0 {
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aF {
		goto f
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aG
	if aG != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if z == 0 {
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aH {
		goto g
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aI
	if aI != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	aJ = m.G1
	Fn5423(m, aJ+74248, 209, aJ+1681)
	a = m.M
	h = 0
c:
	m.G0 = b + 112
	return h
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if w == 0 {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		goto b
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	if aC != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 20997
	a7 = m.G15
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, v+99579, b+32)
	a = m.M
	goto d
a:
	aZ = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[81])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+96))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(a0)+76))
	if ah == 0 {
		goto z
	}
	a1 = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, e, ag, d)
	a = m.M
	ai = a1
A:
	aj = 0
	if aj <= ai {
		goto B
	}
	aq = 210
C:
	ar = m.G1
	Fn5423(m, ar+74248, aq, ar+1681)
	a = m.M
	f = aj
q:
	r = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if r == 0 {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < as {
		goto h
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = at
	if at != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	s = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if s == 0 {
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < au {
		goto i
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = av
	if av != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	t = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if t == 0 {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aw {
		goto j
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ax
	if ax != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	u = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if u == 0 {
		h = f
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ay {
		h = f
		goto c
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = az
	if az != 0 {
		h = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	h = f
	goto c
k:
	I = 0
	switch l2 + -2 {
	case 0:
		J = I
		K = I
		goto r
	case 1:
		Y = I
		goto s
	case 2:
		goto D
	default:
		goto u
	}
l:
	G = 0
	aN = m.G1
	aO = Fn5541(m, l3, l1+l2<<2, b+64, G, b+96, l2, B, aN+76841, G)
	a = m.M
	if aO < G {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if T != 0 {
		j = T
		goto E
	}
	aP = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[80])))
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < U {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = U + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = i
	j = i
E:
	V = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if V != 0 {
		l = V
		goto G
	}
	aQ = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[80])))
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < W {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = W + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = k
	l = k
G:
	if 1 < uint32(l2) {
		c = l
		d = j
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aR == 0 {
		aA = l2
		goto p
	}
	H = l2 + 1
	if H == 2 {
		c = l
		d = j
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b+96+H<<2)))
	if aS == 0 {
		aA = H
		goto p
	}
	c = l
	d = j
	goto a
m:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < S {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = S + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	goto l
n:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < R {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = R + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = E
	goto m
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = D
	goto n
t:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C
	goto o
r:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aa {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aa + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ab {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ab + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = N
	if K != 0 {
		O = K
		goto O
	}
	aT = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[80])))
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ac + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = p
	O = p
O:
	if J != 0 {
		c = J
		d = O
		goto a
	}
	aU = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[80])))
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ad {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ad + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	c = q
	d = O
	goto a
s:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Z {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = Z + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = o
	J = Y
	K = o
	goto r
D:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < X {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = X + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = n
	Y = n
	goto s
v:
	ae = g + 5543
	goto w
x:
	af = 2
	goto y
z:
	a2 = m.Env.PyObject_SetAttr(m, e, ag, d)
	a = m.M
	ai = a2
	goto A
B:
	a3 = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[82])))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	al = *(*int32)(unsafe.Add(a, uint32(a4)+76))
	if al == 0 {
		goto T
	}
	a5 = m.T0[al].(func(*base.Module, int32, int32, int32) int32)(m, e, ak, c)
	a = m.M
	am = a5
U:
	if 0 <= am {
		goto V
	}
	aq = 211
	goto C
T:
	a6 = m.Env.PyObject_SetAttr(m, e, ak, c)
	a = m.M
	am = a6
	goto U
V:
	an = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ao {
		f = an
		goto q
	}
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(ap))) = ao + 1
	f = ap
	goto q
}
func Fn6320(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var az, b, H, aA, o, I, y, J, z, K, aB, aC, A, L, B, N int32
	var p, aD, aE, aF, aG, aH, O, C, D, P, aI, Q, R, E, g, h int32
	var aJ, aK, aL, aM, S, aN, T, e, aO, aP, aQ, U, V, aR, aS, d int32
	var W, X, i, aT, aU, aV, Y, Z, aa, aW, q, F, ab, c, G, aX int32
	var aY, r, ac, aZ, a0, a1, a2, j, ad, ae, a3, a4, a5, af, ag, ah int32
	var ai, aj, ak, al, s, am, an, ao, f, ap, k, t, aq, ar, u, as int32
	var at, l, v, a6, a7, a8, w, au, av, x, aw, ax, ay, n int32
	var a9 int64
	_, _ = aF, a8
	az = m.G0
	b = az - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	H = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aA
	a9 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a9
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
	I = l1 + l2<<2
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 38878
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 20997
	aD = m.G15
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, p+99579, b)
	a = m.M
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aw {
		goto g
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ax
	if ax != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	ay = m.G1
	Fn6196(m, ay+38837, 174, ay+1207)
	a = m.M
	n = 0
e:
	m.G0 = b + 80
	return n
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < au {
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = av
	if av != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 38878
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 20997
	a6 = m.G15
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, v+99579, b+32)
	a = m.M
	goto c
w:
	l = g + 2
	goto b
x:
	l = g + 3
	goto b
f:
	aN = m.G1
	T = 0
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[85])))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aQ = m.Env.PyObject_SetItem(m, e, aO, aP)
	a = m.M
	if T <= aQ {
		goto y
	}
	f = 176
a:
	ap = m.G1
	Fn6196(m, ap+38837, f, ap+1207)
	a = m.M
	k = T
l:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aq {
		goto h
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ar
	if ar != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		n = k
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < as {
		n = k
		goto e
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = at
	if at != 0 {
		n = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	n = k
	goto e
m:
	O = (2 - l2) & 3
	if O == 0 {
		E = l2
		goto z
	}
	C = l2
	D = b + 72 + l2<<2
	P = O
A:
	aI = *(*int32)(unsafe.Add(a, uint32(D)))
	if aI == 0 {
		l = C
		goto b
	}
	Q = C + 1
	R = P + -1
	if R != 0 {
		C = Q
		D = D + 4
		P = R
		goto A
	}
	E = Q
z:
	if uint32(l2+1) < 3 {
		goto f
	}
	g = E
	h = b + 72 + E<<2
B:
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if aJ == 0 {
		l = g
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aK != 0 {
		goto C
	}
	l = g + 1
	goto b
t:
	aG = m.G1
	aH = Fn6296(m, l3, I, b+56, b+72, l2, o, aG+38878)
	a = m.M
	if aH < 0 {
		goto c
	}
	goto m
j:
	if l2 != 2 {
		goto v
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto f
k:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	aB = m.G1
	aC = Fn6296(m, l3, I, b+56, b+72, l2, o, aB+38878)
	a = m.M
	if aC < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto m
u:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto k
C:
	aL = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aL == 0 {
		goto w
	}
	aM = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aM == 0 {
		goto x
	}
	S = g + 4
	if S != 2 {
		g = S
		h = h + 16
		goto B
	}
	goto f
y:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = U + 1
H:
	V = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	d = m.Env.PyObject_VectorcallMethod(m, aS, b+56, int32(-2147483646), int32(0))
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	i = 177
	if d == 0 {
		f = i
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aU = m.G31
	if aT != aU {
		goto o
	}
	aV = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, d)
	a = m.M
	if aV == 0 {
		goto o
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if Y <= 1073741823 {
		goto I
	}
	c = d
i:
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aY = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[88])))
	if aX <= G {
		goto J
	}
	ac = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ac {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ac + 1
K:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G + 1
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(aZ+G<<2))) = r
L:
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[89])))
	j = m.Env.PyUnicode_Join(m, a2, c)
	a = m.M
	if j == 0 {
		goto p
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto q
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[86])))
	a5 = m.Env.PyObject_SetItem(m, e, a4, j)
	a = m.M
	if 0 <= a5 {
		goto M
	}
	s = j
N:
	am = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < am {
		f = i
		goto a
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = an
	if an != 0 {
		f = i
		goto a
	}
	ao = s
O:
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	f = i
	goto a
r:
	if 1073741823 < F {
		c = q
		goto i
	}
	ab = F + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		c = q
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = q
	goto i
o:
	aa = m.Env.PySequence_List(m, d)
	a = m.M
	if aa != 0 {
		goto P
	}
	s = d
	goto N
I:
	Z = Y + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	q = d
	F = Z
	goto r
P:
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	q = aa
	F = aW
	goto r
p:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		f = i
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		f = i
		goto a
	}
	ao = c
	goto O
J:
	a0 = m.Env.PyList_Append(m, c, r)
	a = m.M
	if a0 < 0 {
		goto p
	}
	goto L
M:
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < af {
		goto s
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ag
	if ag != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	ah = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ai {
		k = ah
		goto l
	}
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai + 1
	k = aj
	goto l
}
func Fn6626(m *base.Module) int32 {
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
	S = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = U
	V = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = V
	W = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = W
	X = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[97])))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[98])))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[99])))
	w = Fn6650(m, b+60, b+64, Z, aa, ab, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[100]))) = w
	if w == 0 {
		goto a
	}
	h = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[97])))
	ai = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[98])))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[99])))
	x = Fn6650(m, b+56, b+64, ah, ai, aj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[102]))) = x
	if x == 0 {
		goto a
	}
	e = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	bF = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = bF
	al = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = al
	bG = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bG
	am = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = am
	an = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[97])))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[108])))
	ar = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[109])))
	y = Fn6650(m, b+52, b+64, ap, aq, ar, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[110]))) = y
	if y == 0 {
		goto a
	}
	k = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	at = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = at
	au = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = au
	av = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[97])))
	ax = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[112])))
	ay = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[113])))
	z = Fn6650(m, b+48, b+64, aw, ax, ay, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[114]))) = z
	if z == 0 {
		goto a
	}
	i = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[97])))
	aF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[112])))
	aG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[113])))
	A = Fn6650(m, b+44, b+64, aE, aF, aG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[117]))) = A
	if A == 0 {
		goto a
	}
	o = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[97])))
	aK = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[119])))
	aL = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[120])))
	B = Fn6650(m, b+40, b+64, aJ, aK, aL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[121]))) = B
	if B == 0 {
		goto a
	}
	p = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[97])))
	aP = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[124])))
	aQ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[125])))
	C = Fn6650(m, b+36, b+64, aO, aP, aQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[126]))) = C
	if C == 0 {
		goto a
	}
	q = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[97])))
	aU = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[128])))
	aV = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[129])))
	D = Fn6650(m, b+32, b+64, aT, aU, aV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[130]))) = D
	if D == 0 {
		goto a
	}
	f = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[97])))
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[137])))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[138])))
	E = Fn6650(m, b+28, b+64, a3, a4, a5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[139]))) = E
	if E == 0 {
		goto a
	}
	j = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[97])))
	bc = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[137])))
	bd = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[141])))
	F = Fn6650(m, b+24, b+64, bb, bc, bd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[142]))) = F
	if F == 0 {
		goto a
	}
	g = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[97])))
	bm = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[137])))
	bn = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[144])))
	G = Fn6650(m, b+20, b+64, bl, bm, bn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[145]))) = G
	if G == 0 {
		goto a
	}
	r = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[97])))
	br = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[147])))
	bs = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[148])))
	H = Fn6650(m, b+16, b+64, bq, br, bs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[149]))) = H
	if H == 0 {
		goto a
	}
	l = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[97])))
	by = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[151])))
	bz = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[152])))
	I = Fn6650(m, b+12, b+64, bx, by, bz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[153]))) = I
	if I == 0 {
		goto a
	}
	n = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bA
	J = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	bB = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[97])))
	bD = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[156])))
	bE = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[157])))
	K = Fn6650(m, b+8, b+64, bC, bD, bE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[158]))) = K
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
func Fn7322(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aM = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aM
	bb = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[161])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 39751
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 100125
	a1 = m.G15
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, v+99579, b)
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
	Fn7086(m, al+39724, 272, al+964)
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
	Fn7086(m, aw+39724, 272, aw+964)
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
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[166])))
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[167])))
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[168])))
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[169])))
	ba = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[170])))
	z = Fn7305(m, a6, a5+3877, a7, c, a8, a9, ba)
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
	t = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[164])))
	N = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[165])))
	if ac < 1 {
		goto q
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if aZ != 96 {
		goto q
	}
	ad = m.G1
	ae = ac + -1
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[165]))) = ae
	u = *(*int32)(unsafe.Add(a, uint32(ad+894756+ae<<2)+1816))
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
	q = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[162])))
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Y {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = Y + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = q
	aX = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[162])))
	Z = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Z {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = Z + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = r
	aY = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[163])))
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
	aO = Fn7271(m, l3, l1+l2<<2, b+64, H, b+96, l2, F, aN+39751, H)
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
	k = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[162])))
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
	l = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[162])))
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
	n = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[163])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 39751
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 100125
	aT = m.G15
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, o+99579, b+32)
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
func Fn7951(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a7 = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[172])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 33438
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 20997
	aL = m.G15
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, n+99579, b)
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
	Fn7746(m, aH+33403, 58, aH+2212)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 33438
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 20997
	a4 = m.G15
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, t+99579, b+32)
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
	o = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[173])))
	K = *(*int32)(unsafe.Add(a, uint32(b)+88))
	L = *(*int32)(unsafe.Add(a, uint32(b)+84))
	N = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[174])))
	if ac < 1 {
		goto o
	}
	aV = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aV != 32 {
		goto o
	}
	ad = m.G1
	ae = ac + -1
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[174]))) = ae
	e = *(*int32)(unsafe.Add(a, uint32(ad+901156+ae<<2)+2504))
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
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[175])))
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[176])))
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[177])))
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[178])))
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[179])))
	p = Fn7953(m, aZ, aY+4290, a0, c, a1, a2, a3)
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
	aP = Fn7943(m, l3, R, b+64, F, b+80, l2, l, aO+33438, F)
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
	aK = Fn7943(m, l3, R, b+64, B, b+80, l2, l, aJ+33438, B)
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
	Fn7746(m, ap+33403, 58, ap+2212)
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
func Fn7958(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a7 = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[172])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 33438
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 20997
	aL = m.G15
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, n+99579, b)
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
	Fn7746(m, aH+33282, 61, aH+2212)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 33438
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 20997
	a4 = m.G15
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, t+99579, b+32)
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
	o = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[180])))
	J = *(*int32)(unsafe.Add(a, uint32(b)+88))
	K = *(*int32)(unsafe.Add(a, uint32(b)+84))
	L = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[181])))
	if ac < 1 {
		goto o
	}
	aV = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aV != 28 {
		goto o
	}
	ad = m.G1
	ae = ac + -1
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[181]))) = ae
	e = *(*int32)(unsafe.Add(a, uint32(ad+901156+ae<<2)+2540))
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
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[175])))
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[182])))
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[177])))
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[183])))
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[179])))
	p = Fn7953(m, aZ, aY+4291, a0, c, a1, a2, a3)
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
	aP = Fn7943(m, l3, R, b+64, E, b+80, l2, l, aO+33438, E)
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
	aK = Fn7943(m, l3, R, b+64, A, b+80, l2, l, aJ+33438, A)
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
	Fn7746(m, ap+33282, 61, ap+2212)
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
func Fn7961(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a7 = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[172])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 33438
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 20997
	aL = m.G15
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, n+99579, b)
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
	Fn7746(m, aH+33363, 78, aH+2212)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 33438
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 20997
	a4 = m.G15
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, t+99579, b+32)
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
	o = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[184])))
	K = *(*int32)(unsafe.Add(a, uint32(b)+88))
	L = *(*int32)(unsafe.Add(a, uint32(b)+84))
	N = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[185])))
	if ac < 1 {
		goto o
	}
	aV = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aV != 32 {
		goto o
	}
	ad = m.G1
	ae = ac + -1
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[185]))) = ae
	e = *(*int32)(unsafe.Add(a, uint32(ad+901156+ae<<2)+2612))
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
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[175])))
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[186])))
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[177])))
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[187])))
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[179])))
	p = Fn7953(m, aZ, aY+4292, a0, c, a1, a2, a3)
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
	aP = Fn7943(m, l3, R, b+64, F, b+80, l2, l, aO+33438, F)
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
	aK = Fn7943(m, l3, R, b+64, B, b+80, l2, l, aJ+33438, B)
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
	Fn7746(m, ap+33363, 78, ap+2212)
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
func Fn7963(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a7 = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[172])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 33438
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 20997
	aL = m.G15
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, n+99579, b)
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
	Fn7746(m, aH+33238, 81, aH+2212)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 33438
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 20997
	a4 = m.G15
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, t+99579, b+32)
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
	o = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[188])))
	J = *(*int32)(unsafe.Add(a, uint32(b)+88))
	K = *(*int32)(unsafe.Add(a, uint32(b)+84))
	L = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[189])))
	if ac < 1 {
		goto o
	}
	aV = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aV != 24 {
		goto o
	}
	ad = m.G1
	ae = ac + -1
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[189]))) = ae
	g = *(*int32)(unsafe.Add(a, uint32(ad+901156+ae<<2)+2648))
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
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[175])))
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[190])))
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[177])))
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[191])))
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[179])))
	p = Fn7953(m, aZ, aY+4293, a0, c, a1, a2, a3)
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
	aP = Fn7943(m, l3, R, b+64, E, b+80, l2, l, aO+33438, E)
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
	aK = Fn7943(m, l3, R, b+64, A, b+80, l2, l, aJ+33438, A)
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
	Fn7746(m, ap+33238, 81, ap+2212)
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
func Fn8541(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bf = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[193])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 76841
	aZ = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto w
	}
	ae = f + 4790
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
	ag = f + 20997
B:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ag
	a0 = m.G15
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, f+99579, b)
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
	Fn8351(m, al+71807, 21, al+1011)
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
	g = 22
a:
	aC = m.G1
	Fn8351(m, aC+71807, g, aC+1011)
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
	ac = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[195])))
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
	aL = Fn8542(m, l3, l1+l2<<2, b+64, b+80, l2, y, aK+76841)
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
	l = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[194])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 100125
	aQ = m.G15
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, n+99579, b+32)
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
	r = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[194])))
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
	ae = f + 5543
	goto x
y:
	af = 1
	goto z
A:
	ag = f + 100125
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
	as = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[197])))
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
	g = 23
	goto a
U:
	a8 = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[196])))
	ar = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ar {
		d = I
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ar + 1
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[196])))
	d = ba
	goto j
V:
	be = m.Env.PyObject_SetAttr(m, e, as, d)
	a = m.M
	au = be
	goto W
X:
	u = 23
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
func Fn8602(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bf = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[193])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 76841
	aZ = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto w
	}
	ae = f + 4790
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
	ag = f + 20997
B:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ag
	a0 = m.G15
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, f+99579, b)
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
	Fn8351(m, al+74816, 197, al+1011)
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
	Fn8351(m, aC+74816, g, aC+1011)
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
	ac = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[195])))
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
	aL = Fn8542(m, l3, l1+l2<<2, b+64, b+80, l2, y, aK+76841)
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
	l = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[194])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 100125
	aQ = m.G15
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, n+99579, b+32)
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
	r = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[194])))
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
	ae = f + 5543
	goto x
y:
	af = 1
	goto z
A:
	ag = f + 100125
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
	as = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[197])))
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
	I = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[196])))
	ar = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ar {
		d = I
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ar + 1
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[196])))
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
func Fn9118(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aF, b, v, aG, j, I, w, J, x, K, y, L, z, N, aH, aI int32
	var A, O, B, P, C, Q, D, R, k, aJ, aK, aL, aM, aN, S, T int32
	var E, U, F, aO, V, W, G, d, e, aP, aQ, aR, aS, X, Y, aT int32
	var Z, f, aU, aa, aV, aW, c, ab, ac, aX, aY, l, ad, H, ae, af int32
	var ag, ah, ai, aj, ak, al, am, g, an, ao, n, ap, aq, o, ar, as int32
	var p, at, au, h, q, aZ, a0, a1, r, av, aw, s, ax, ay, t, az int32
	var aA, u, aB, aC, aD, i int32
	var aE, a2, a3 int64
	_, _ = aL, a1
	aF = m.G0
	b = aF - 112
	m.G0 = b
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aE
	v = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aG
	a2 = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[199])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[200])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a3
	if l3 == 0 {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto b
	}
	if j == 0 {
		goto l
	}
	I = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	case 4:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 71290
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 20997
	aJ = m.G15
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, k+99579, b)
	a = m.M
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if s == 0 {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ax {
		goto f
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ay
	if ay != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if t == 0 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < az {
		goto g
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aA
	if aA != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if u == 0 {
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aB {
		goto h
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aC
	if aC != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	aD = m.G1
	Fn8917(m, aD+71235, 818, aD+2374)
	a = m.M
	i = 0
d:
	m.G0 = b + 112
	return i
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if r == 0 {
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < av {
		goto c
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aw
	if aw != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 71290
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 20997
	aZ = m.G15
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, q+99579, b+32)
	a = m.M
	goto b
x:
	h = e + 2
	goto a
y:
	h = e + 3
	goto a
e:
	aT = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[201])))
	f = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(aU)+72))
	if aa == 0 {
		goto z
	}
	aV = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, f, Z)
	a = m.M
	c = aV
A:
	if c == 0 {
		goto p
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ab + 1
B:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	l = m.Env.PyObject_VectorcallMethod(m, aY, b+64, int32(-2147483647), ac)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto i
	}
	H = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		af = H
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto i
	}
	af = ae
C:
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if l == 0 {
		goto p
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ah {
		goto q
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ai
	if ai != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	aj = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ak {
		g = aj
		goto r
	}
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(al))) = ak + 1
	g = al
r:
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < an {
		goto s
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	if ao != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	n = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if n == 0 {
		goto j
	}
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ap {
		goto j
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aq
	if aq != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	o = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if o == 0 {
		goto k
	}
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ar {
		goto k
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = as
	if as != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	p = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if p == 0 {
		i = g
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < at {
		i = g
		goto d
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = au
	if au != 0 {
		i = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	i = g
	goto d
t:
	S = 0
	T = (S - l2) & 3
	if T == S {
		G = l2
		goto D
	}
	E = b + 96 + l2<<2
	U = T
	F = l2
E:
	aO = *(*int32)(unsafe.Add(a, uint32(E)))
	if aO == 0 {
		h = F
		goto a
	}
	V = F + 1
	W = U + -1
	if W != 0 {
		E = E + 4
		U = W
		F = V
		goto E
	}
	G = V
D:
	if uint32(l2+-1) < 3 {
		goto e
	}
	d = b + 96 + G<<2
	e = G
F:
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if aP == 0 {
		h = e
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aQ != 0 {
		goto G
	}
	h = e + 1
	goto a
u:
	aM = m.G1
	aN = Fn9042(m, l3, I, b+64, b+96, l2, j, aM+71290)
	a = m.M
	if aN < 0 {
		goto b
	}
	goto t
l:
	if l2 != 4 {
		goto w
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
	goto e
m:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	aH = m.G1
	aI = Fn9042(m, l3, I, b+64, b+96, l2, j, aH+71290)
	a = m.M
	if aI < 0 {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto t
n:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y
	goto m
o:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	goto n
v:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w
	goto o
G:
	aR = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if aR == 0 {
		goto x
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if aS == 0 {
		goto y
	}
	X = 4
	Y = e + X
	if Y != X {
		d = d + 16
		e = Y
		goto F
	}
	goto e
z:
	aW = m.Env.PyObject_GetAttr(m, f, Z)
	a = m.M
	c = aW
	goto A
p:
	am = m.G1
	Fn8917(m, am+71235, 819, am+2374)
	a = m.M
	g = 0
	goto r
}
func Fn9441(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a7 = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[203])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 20266
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 100125
	aO = m.G15
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, t+99579, b)
	a = m.M
b:
	S = m.G1
	Fn9343(m, S+20256, 86, S+2269)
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
	Fn9343(m, aC+20256, f, aC+2269)
	a = m.M
	j = 0
	goto d
e:
	aU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aV = m.G23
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
	u = Fn9355(m, l, X, Y)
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
	aR = m.G18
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
	aM = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[204])))
	B = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[205])))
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
	aI = Fn9435(m, l3, l1+l2<<2, b+56, A, b+52, l2, y, aH+20266, A)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 20266
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 100125
	aJ = m.G15
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, q+99579, b+32)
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
	R = Fn9362(m, B)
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
	aW = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[204])))
	E = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[206])))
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
	aj = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[207])))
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
	a6 = m.G23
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
	w = Fn9355(m, o, aq, ar)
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
	aY = m.G18
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_GivenExceptionMatches(m, ah, aZ)
	a = m.M
	if a0 != 0 {
		goto N
	}
	f = 94
	goto a
r:
	ai = Fn9362(m, E)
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
func Fn9444(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a7 = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[203])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 20299
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 100125
	aO = m.G15
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, t+99579, b)
	a = m.M
b:
	S = m.G1
	Fn9343(m, S+20289, 109, S+2269)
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
	Fn9343(m, aC+20289, f, aC+2269)
	a = m.M
	j = 0
	goto d
e:
	aU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aV = m.G23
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
	u = Fn9355(m, l, X, Y)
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
	aR = m.G18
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
	aM = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[204])))
	B = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[208])))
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
	aI = Fn9435(m, l3, l1+l2<<2, b+56, A, b+52, l2, y, aH+20299, A)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 20299
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 100125
	aJ = m.G15
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, q+99579, b+32)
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
	R = Fn9362(m, B)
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
	aW = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[204])))
	E = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[206])))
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
	aj = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[209])))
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
	a6 = m.G23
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
	w = Fn9355(m, o, aq, ar)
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
	aY = m.G18
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_GivenExceptionMatches(m, ah, aZ)
	a = m.M
	if a0 != 0 {
		goto N
	}
	f = 117
	goto a
r:
	ai = Fn9362(m, E)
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
func Fn9536(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bh = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[210])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 7923
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 100125
	aJ = m.G15
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, p+99579, b)
	a = m.M
b:
	ay = m.G1
	Fn9343(m, ay+7905, 780, ay+2269)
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
	Fn9343(m, au+7905, g, au+2269)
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
	D = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[211])))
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
	aC = Fn9435(m, l3, l1+l2<<2, b+56, w, b+52, l2, u, aB+7923, w)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 7923
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 100125
	aD = m.G15
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, n+99579, b+32)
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
	H = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[212])))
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
	N = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[213])))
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
	aO = m.G12
	if I == aO {
		aP = *(*int32)(unsafe.Add(a, uint32(e)+8))
		q = aP & 1
		goto g
	}
	aQ = m.G34
	if I == aQ {
		bi = *(*float64)(unsafe.Add(a, uint32(e)+8))
		q = base.F64_eq(bi, float64(0))
		goto g
	}
	aR = m.Env.PyObject_RichCompare(m, e, H, int32(2))
	a = m.M
	J = Fn9466(m, aR)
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
	P = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[214])))
	if c == P {
		goto q
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = m.G12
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
	S = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[216])))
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
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[212])))
	ab = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[213])))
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
	a0 = m.G34
	if Q == a0 {
		bj = *(*float64)(unsafe.Add(a, uint32(c)+8))
		x = base.F64_eq(bj, float64(-1))
		goto r
	}
	a1 = m.Env.PyObject_RichCompare(m, c, P, int32(2))
	a = m.M
	R = Fn9466(m, a1)
	a = m.M
	if R < 0 {
		goto p
	}
	x = R
	goto r
G:
	T = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = m.G12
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
	a5 = m.G34
	if T == a5 {
		bk = *(*float64)(unsafe.Add(a, uint32(c)+8))
		i = base.F64_eq(bk, float64(1))
		goto e
	}
	a6 = m.Env.PyObject_RichCompare(m, c, S, int32(2))
	a = m.M
	U = Fn9466(m, a6)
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
	ae = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[215])))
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
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[217])))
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
func Fn9682(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bm = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[218])))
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
	*(*int32)(unsafe.Add(a, uint32(d))) = s + 91964
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = s + 2893
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = s + 100125
	ay = m.G15
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, s+99579, d)
	a = m.M
d:
	ao = m.G1
	Fn9624(m, ao+91958, 143, ao+2087)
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
	Fn9613(m, aj)
	a = m.M
	ak = m.G1
	Fn9624(m, ak+91958, 144, ak+2087)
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
	aE = m.G34
	if k != aE {
		goto r
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aF = m.G34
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
	aB = m.G18
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_GivenExceptionMatches(m, P, aC)
	a = m.M
	if aD == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
u:
	Q = Fn9629(m, w)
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
	aw = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[219])))
	w = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[220])))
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
	as = Fn9670(m, l3, l1+l2<<2, d+64, d+76, l2, u, ar+91964)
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
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = q + 91964
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = q + 2893
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = q + 100125
	at = m.G15
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, q+99579, d+32)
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
	bf = Fn9684(m, c, b)
	a = m.M
	e = bf
	goto b
B:
	ba = m.G36
	if ac != ba {
		goto c
	}
	bb = Fn9683(m, c, b)
	a = m.M
	e = bb
	goto b
a:
	a9 = m.G10
	e = a9
	goto b
r:
	aK = m.G12
	if k != aK {
		goto C
	}
	aL = m.G9
	if c == b {
		e = aL
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aM = m.G12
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
	aH = m.G12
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
	aT = m.G14
	if k != aT {
		goto J
	}
	aU = m.G9
	if c == b {
		e = aU
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aW = m.G14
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
	aQ = m.G34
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
	a0 = m.G13
	if k != a0 {
		goto z
	}
	a1 = m.G9
	if c == b {
		e = a1
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a2 = m.G13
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
	bg = m.G13
	if ae != bg {
		goto c
	}
	bh = Fn9685(m, c, b)
	a = m.M
	e = bh
	goto b
}
func Fn10218(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aD = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aD
	bd = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[222])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r + 90123
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r + 20997
	aG = m.G15
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, r+99579, b+16)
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
	Fn9973(m, aB+90102, 1014, aB+2323)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w + 90123
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w + 20997
	ba = m.G15
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, w+99579, b+48)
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
	V = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[223])))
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
	Fn9973(m, as+90102, 1016, as+2323)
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
	aK = Fn10103(m, l3, K, b+72, E, b+88, l2, q, aJ+90123, E)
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
	aF = Fn10103(m, l3, K, b+72, B, b+88, l2, q, aE+90123, B)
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
	Fn9973(m, aq+90102, 1017, aq+2323)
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
	Fn9973(m, an+90102, 1016, an+2323)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ak + 21140
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a5
	a6 = m.G15
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, ak+20768, b)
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
	l = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[224])))
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ac + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[225])))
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
	a3 = m.G14
	if af != a3 {
		goto Q
	}
	c = n
	goto i
B:
	aY = Fn10219(m, e)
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
func Fn10821(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aI = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aI
	bb = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[227])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 87479
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 20997
	aL = m.G15
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, q+99579, b)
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
	Fn10624(m, aG+87271, 322, aG+2289)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 87479
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 20997
	a8 = m.G15
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, t+99579, b+32)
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
	V = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[228])))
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
	a0 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[229])))
	G = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[230])))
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
	a6 = m.G23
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
	h = Fn10622(m, k, af, ag, ah)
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
	aP = Fn10751(m, l3, K, b+56, B, b+72, l2, p, aO+87479, B)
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
	aK = Fn10751(m, l3, K, b+56, y, b+72, l2, p, aJ+87479, y)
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
	Fn10624(m, ax+87271, 323, ax+2289)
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
	a2 = m.G18
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_GivenExceptionMatches(m, Z, a3)
	a = m.M
	if a4 == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	aa = Fn10627(m, G)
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
func Fn10851(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aE, b, K, aF, o, L, x, N, y, O, z, aG, aH, A, P, B int32
	var Q, p, aI, aJ, aK, C, aL, aM, R, D, E, S, aN, T, U, F int32
	var f, g, aO, aP, aQ, aR, V, aS, W, j, q, aT, X, aU, aV, d int32
	var Y, Z, aW, aX, aa, c, ab, G, ac, ad, ae, aY, aZ, a0, a1, af int32
	var ag, a2, a3, a4, a5, ah, ai, a6, a7, e, aj, a8, ak, a9, al, ba int32
	var bb, am, r, an, ao, ap, aq, H, ar, k, I, J, as, h, i, at int32
	var au, s, av, aw, t, ax, ay, l, u, bc, bd, be, v, az, aA, w int32
	var aB, aC, aD, n int32
	var bf int64
	_, _ = aK, be
	aE = m.G0
	b = aE - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	K = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aF
	bf = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bf
	if l3 == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto c
	}
	if o == 0 {
		goto l
	}
	L = l1 + l2<<2
	switch l2 {
	case 0:
		goto s
	case 1:
		goto m
	case 2:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 7864
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 20997
	aI = m.G15
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, p+99579, b)
	a = m.M
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		goto g
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	if aC != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	aD = m.G1
	Fn10624(m, aD+7847, 521, aD+2289)
	a = m.M
	n = 0
e:
	m.G0 = b + 80
	return n
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto d
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 7864
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 20997
	bc = m.G15
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, u+99579, b+32)
	a = m.M
	goto c
v:
	l = f + 2
	goto a
w:
	l = f + 3
	goto a
f:
	aS = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[233])))
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aT = *(*int32)(unsafe.Add(a, uint32(q)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if X == 0 {
		goto x
	}
	aU = m.T0[X].(func(*base.Module, int32, int32) int32)(m, q, W)
	a = m.M
	d = aU
y:
	Y = 523
	if d != 0 {
		goto z
	}
	I = 0
	J = Y
n:
	as = m.G1
	Fn10624(m, as+7847, J, as+2289)
	a = m.M
	h = 0
	i = I
o:
	if i == 0 {
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < at {
		goto h
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = au
	if au != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto i
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		n = h
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		n = h
		goto e
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		n = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	n = h
	goto e
p:
	R = (2 - l2) & 3
	if R == 0 {
		F = l2
		goto A
	}
	D = l2
	E = b + 72 + l2<<2
	S = R
B:
	aN = *(*int32)(unsafe.Add(a, uint32(E)))
	if aN == 0 {
		l = D
		goto a
	}
	T = D + 1
	U = S + -1
	if U != 0 {
		D = T
		E = E + 4
		S = U
		goto B
	}
	F = T
A:
	if uint32(l2+1) < 3 {
		goto f
	}
	f = F
	g = b + 72 + F<<2
C:
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	if aO == 0 {
		l = f
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aP != 0 {
		goto D
	}
	l = f + 1
	goto a
s:
	C = 0
	aL = m.G1
	aM = Fn10751(m, l3, L, b+56, C, b+72, l2, o, aL+7864, C)
	a = m.M
	if aM < C {
		goto c
	}
	goto p
l:
	if l2 != 2 {
		goto u
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < P {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = P + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto f
m:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < O {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = O + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = 0
	aG = m.G1
	aH = Fn10751(m, l3, L, b+56, z, b+72, l2, o, aG+7864, z)
	a = m.M
	if aH < z {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto p
t:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < N {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = N + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto m
D:
	aQ = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aQ == 0 {
		goto v
	}
	aR = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aR == 0 {
		goto w
	}
	V = f + 4
	if V != 2 {
		f = V
		g = g + 16
		goto C
	}
	goto f
x:
	aV = m.Env.PyObject_GetAttr(m, q, W)
	a = m.M
	d = aV
	goto y
z:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Z + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	aW = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	aa = 0
	c = m.Env.PyObject_VectorcallMethod(m, aX, b+56, int32(-2147483646), aa)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto j
	}
	G = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	if G != 0 {
		ad = G
		goto J
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto j
	}
	ad = ac
J:
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if c == 0 {
		I = aa
		J = Y
		goto n
	}
	aY = m.G9
	if c == aY {
		goto q
	}
	aZ = m.G10
	if c == aZ {
		goto q
	}
	a0 = m.G5
	if c != a0 {
		goto K
	}
q:
	a1 = m.G9
	ag = base.B2i32(c == a1)
L:
	if ag == 0 {
		goto k
	}
	a2 = m.G9
	if j == a2 {
		goto r
	}
	a3 = m.G10
	if j == a3 {
		goto r
	}
	a4 = m.G5
	if j != a4 {
		goto M
	}
r:
	a5 = m.G9
	ai = base.B2i32(j == a5)
N:
	a6 = m.G10
	a7 = m.G9
	if ai != 0 {
		goto O
	}
	e = a6
P:
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aj + 1
Q:
	a8 = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[235])))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = *(*int32)(unsafe.Add(a, uint32(a9)+76))
	if al == 0 {
		goto R
	}
	ba = m.T0[al].(func(*base.Module, int32, int32, int32) int32)(m, c, ak, e)
	a = m.M
	am = ba
S:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if am < 0 {
		goto T
	}
	if 1073741823 < r {
		goto k
	}
	an = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	ao = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if ap <= 1073741823 {
		goto U
	}
	h = ao
	i = c
	goto o
b:
	I = c
	J = k
	goto n
K:
	af = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= af {
		ag = af
		goto L
	}
	k = 524
	goto b
T:
	H = 525
	if 1073741823 < r {
		k = H
		goto b
	}
	ar = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		k = H
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	k = H
	goto b
M:
	ah = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= ah {
		ai = ah
		goto N
	}
	k = 525
	goto b
O:
	e = a7
	goto P
R:
	bb = m.Env.PyObject_SetAttr(m, c, ak, e)
	a = m.M
	am = bb
	goto S
U:
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap + 1
	h = aq
	i = c
	goto o
}
func Fn11170(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ax, b, G, ay, n, H, x, I, y, J, az, aA, z, K, A, L int32
	var o, aB, aC, aD, aE, aF, N, B, C, O, aG, P, Q, D, i, j int32
	var aH, aI, aJ, aK, R, aL, S, aM, d, aN, T, aO, aP, c, U, aQ int32
	var aR, e, V, E, W, X, Y, aS, Z, aT, aa, aU, aV, f, g, p int32
	var ab, aW, ac, aX, ad, aY, aZ, ae, q, af, ag, ah, ai, aj, ak, al int32
	var a0, F, r, am, an, h, s, ao, ap, t, aq, ar, k, u, a1, a2 int32
	var a3, v, as, at, w, au, av, aw, l int32
	var a4 int64
	_, _ = aD, a3
	ax = m.G0
	b = ax - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	G = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ay
	a4 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[237])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a4
	if l3 == 0 {
		goto k
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto c
	}
	if n == 0 {
		goto k
	}
	H = l1 + l2<<2
	switch l2 {
	case 0:
		goto s
	case 1:
		goto l
	case 2:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 48604
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 20997
	aB = m.G15
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, o+99579, b)
	a = m.M
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < au {
		goto h
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = av
	if av != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	aw = m.G1
	Fn10885(m, aw+48505, 949, aw+2805)
	a = m.M
	l = 0
e:
	m.G0 = b + 80
	return l
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < as {
		goto d
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = at
	if at != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 48604
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 20997
	a1 = m.G15
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, u+99579, b+32)
	a = m.M
	goto c
v:
	k = i + 2
	goto b
w:
	k = i + 3
	goto b
f:
	aL = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[238])))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aN)+72))
	if T == 0 {
		goto x
	}
	aO = m.T0[T].(func(*base.Module, int32, int32) int32)(m, d, S)
	a = m.M
	c = aO
y:
	if c == 0 {
		goto m
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = U + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aM
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	e = m.Env.PyObject_VectorcallMethod(m, aR, b+56, int32(-2147483646), int32(0))
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto i
	}
	E = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		X = E
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto i
	}
	X = W
A:
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if e == 0 {
		goto m
	}
	aS = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[240])))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if aa == 0 {
		goto B
	}
	aU = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, d, Z)
	a = m.M
	f = aU
C:
	if f == 0 {
		goto a
	}
	g = Fn11085(m, f, e, 1)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if g == 0 {
		goto D
	}
	if 1073741823 < p {
		goto n
	}
	ab = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	aW = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[240])))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(aX)+76))
	if ad == 0 {
		goto E
	}
	aY = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, d, ac, g)
	a = m.M
	ae = aY
F:
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if ae < 0 {
		goto G
	}
	if 1073741823 < q {
		goto o
	}
	af = q + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if ag <= 1073741823 {
		goto H
	}
	h = e
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto j
	}
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ao {
		goto j
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ap
	if ap != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
j:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		l = h
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aq {
		l = h
		goto e
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ar
	if ar != 0 {
		l = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	l = h
	goto e
p:
	N = (2 - l2) & 3
	if N == 0 {
		D = l2
		goto I
	}
	B = l2
	C = b + 72 + l2<<2
	O = N
J:
	aG = *(*int32)(unsafe.Add(a, uint32(C)))
	if aG == 0 {
		k = B
		goto b
	}
	P = B + 1
	Q = O + -1
	if Q != 0 {
		B = P
		C = C + 4
		O = Q
		goto J
	}
	D = P
I:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = D
	j = b + 72 + D<<2
K:
	aH = *(*int32)(unsafe.Add(a, uint32(j)))
	if aH == 0 {
		k = i
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if aI != 0 {
		goto L
	}
	k = i + 1
	goto b
s:
	aE = m.G1
	aF = Fn11038(m, l3, H, b+56, b+72, l2, n, aE+48604)
	a = m.M
	if aF < 0 {
		goto c
	}
	goto p
k:
	if l2 != 2 {
		goto u
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto f
l:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	az = m.G1
	aA = Fn11038(m, l3, H, b+56, b+72, l2, n, az+48604)
	a = m.M
	if aA < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto p
t:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto l
L:
	aJ = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if aJ == 0 {
		goto v
	}
	aK = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if aK == 0 {
		goto w
	}
	R = i + 4
	if R != 2 {
		i = R
		j = j + 16
		goto K
	}
	goto f
x:
	aP = m.Env.PyObject_GetAttr(m, d, S)
	a = m.M
	c = aP
	goto y
m:
	an = m.G1
	Fn10885(m, an+48505, 950, an+2805)
	a = m.M
	h = 0
	goto g
B:
	aV = m.Env.PyObject_GetAttr(m, d, Z)
	a = m.M
	f = aV
	goto C
q:
	if 1073741823 < F {
		h = r
		goto g
	}
	am = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	if am != 0 {
		h = r
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = r
	goto g
a:
	al = m.G1
	Fn10885(m, al+48505, 951, al+2805)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(e)))
	F = a0
	r = 0
	goto q
r:
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	goto a
G:
	if 1073741823 < q {
		goto a
	}
	aj = q + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aj
	if aj != 0 {
		goto a
	}
	ak = g
	goto r
D:
	if 1073741823 < p {
		goto a
	}
	ai = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	if ai == 0 {
		ak = f
		goto r
	}
	goto a
E:
	aZ = m.Env.PyObject_SetAttr(m, d, ac, g)
	a = m.M
	ae = aZ
	goto F
H:
	ah = ag + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	F = ah
	r = e
	goto q
}
func Fn11625(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, V, b, W, o, p, v, X, Y, e, i, Z, aa, ab, j, w int32
	var d, x, y, ac, ad, c, z, A, B, k, ae, af, ag, C, D, ah int32
	var E, ai, aj, ak, al, g, q, F, G, am, H, an, ao, ap, aq, ar int32
	var I, as, J, at, h, K, au, L, av, r, N, aw, ax, O, s, ay int32
	var P, Q, l, t, R, f, S, T, U, n int32
	var az int64
	_, _ = ab, ag
	u = 0
	V = m.G0
	b = V - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	W = m.G1
	az = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[241])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
	if l3 == u {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto a
	}
	if o == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 7270
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 100125
	ae = m.G15
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, k+99579, b)
	a = m.M
a:
	U = m.G1
	Fn11523(m, U+7225, 96, U+2439)
	a = m.M
	n = 0
e:
	m.G0 = b + 64
	return n
b:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		n = f
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		n = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	n = f
	goto e
o:
	ah = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[244])))
	if c == E {
		goto f
	}
	ai = m.G5
	if c == ai {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = m.G14
	if aj != ak {
		goto p
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if al != 1 {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+16))
	q = g & 32
	F = int32(uint32(g)>>2) & 7
	if F == 1 {
		goto q
	}
	if F != 2 {
		goto r
	}
	if q == 0 {
		goto s
	}
	if g&64 != 0 {
		goto t
	}
	G = 28
u:
	am = int32(*(*uint16)(unsafe.Add(a, uint32(c+G))))
	h = am
c:
	if h == 42 {
		goto f
	}
g:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if P <= 1073741823 {
		goto v
	}
	f = c
	goto b
w:
	if e == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < C {
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	if D != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
d:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
x:
	y = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	c = m.Env.PyObject_VectorcallMethod(m, ad, b+56, int32(-2147483646), int32(0))
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		goto k
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if c != 0 {
		goto o
	}
	B = m.G1
	Fn11523(m, B+7225, 97, B+2439)
	a = m.M
	f = 0
	goto b
i:
	if l2 != 1 {
		goto n
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < w {
		d = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = w + 1
	d = j
	goto d
j:
	X = m.G1
	Y = Fn11608(m, l3, l1+l2<<2, b+56, b+52, l2, o, X+7270)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if Y < 0 {
		goto w
	}
	if l2 != 0 {
		d = e
		goto d
	}
	if e != 0 {
		d = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 7270
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 100125
	Z = m.G15
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, i+99579, b+32)
	a = m.M
	goto a
m:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < v {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = v + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	goto j
l:
	if 1073741823 < t {
		f = l
		goto b
	}
	R = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		f = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = l
	goto b
h:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	l = s
	t = ay
	goto l
z:
	O = m.G1
	Fn11523(m, O+7225, 98, O+2439)
	a = m.M
	s = K
	goto h
f:
	av = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[245])))
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < N {
		s = r
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = N + 1
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[245])))
	s = ax
	goto h
p:
	K = 0
	au = m.Env.PyObject_RichCompare(m, c, E, int32(2))
	a = m.M
	L = Fn11609(m, au)
	a = m.M
	if L < K {
		goto z
	}
	if L == 0 {
		goto g
	}
	goto f
r:
	if q == 0 {
		goto A
	}
	if g&64 != 0 {
		goto B
	}
	I = 28
C:
	J = c + I
D:
	at = *(*int32)(unsafe.Add(a, uint32(J)))
	h = at
	goto c
s:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(aq))))
	h = ar
	goto c
q:
	if q == 0 {
		goto E
	}
	if g&64 != 0 {
		goto F
	}
	H = 28
G:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c+H))))
	h = an
	goto c
t:
	G = 20
	goto u
E:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	h = ap
	goto c
F:
	H = 20
	goto G
A:
	as = *(*int32)(unsafe.Add(a, uint32(c)+28))
	J = as
	goto D
B:
	I = 20
	goto C
v:
	Q = P + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	l = c
	t = Q
	goto l
}
