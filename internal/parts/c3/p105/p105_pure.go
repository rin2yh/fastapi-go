//go:build !arm64 && !amd64

package p105

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p104"
	"unsafe"
)

func Fn300(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 49746
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 89434
	aQ = m.G13
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, t+88888, b)
	a = m.M
a:
	aG = m.G1
	Fn250(m, aG+49728, 18, aG+1423)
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
	Fn234(m, R)
	a = m.M
	Fn234(m, Q)
	a = m.M
	aD = m.G1
	Fn250(m, aD+49728, 19, aD+1423)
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
	d = Fn247(m, h, b+60, -2147483647)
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
	aW = m.G10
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
	ba = *(*int32)(unsafe.Add(a, uint32(I+90736+J<<2)))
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
	aT = m.G15
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_GivenExceptionMatches(m, Z, aU)
	a = m.M
	if aV == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	aa = Fn252(m, F)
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
	aK = Fn301(m, l3, l1+l2<<2, b+56, D, b+52, l2, B, aJ+49746, D)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 49746
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 89434
	aL = m.G13
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, r+88888, b+32)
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
	aX = m.G26
	if G != aX {
		goto T
	}
	aY = m.G26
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
	a1 = m.G27
	if G == a1 {
		a2 = m.G27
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
	bj = m.G23
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	m.Env.PyErr_SetString(m, bk, bi+39618)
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
func Fn1152(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 62431
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 18628
	aY = m.G13
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, o+88888, b)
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
	Fn956(m, aI+62398, 391, aI+1451)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 62431
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 18628
	ba = m.G13
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, t+88888, b+32)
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
	d = *(*int32)(unsafe.Add(a, uint32(aj+759572+ak<<2)+2796))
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
	q = Fn1139(m, a5, a4+467, a6, c, a7, a8, a9)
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
	aP = Fn1103(m, S, b+64, z, b+92, aO+62431)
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
	aS = Fn1105(m, l3, b+64, b+80, l2, n, aR+62431, 1)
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
	Fn956(m, au+62398, 391, au+1451)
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
func Fn1155(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 74669
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 89434
	aI = m.G13
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, t+88888, b)
	a = m.M
b:
	ax = m.G1
	Fn956(m, ax+74053, 409, ax+1451)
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
	d = Fn949(m, n, b+64|4, -2147483648, 0)
	a = m.M
	if d != 0 {
		goto u
	}
	R = 0
	h = n
	i = R
	j = R
a:
	Fn926(m, h)
	a = m.M
	Fn926(m, i)
	a = m.M
	Fn926(m, j)
	a = m.M
	au = m.G1
	Fn956(m, au+74053, 410, au+1451)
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
	aB = Fn1094(m, l3, l1+l2<<2, b+64, B, b+60, l2, z, aA+74669, B)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 74669
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 89434
	aC = m.G13
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, r+88888, b+32)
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
	aM = m.G10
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
	aN = m.G26
	if C != aN {
		goto F
	}
	aO = m.G26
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
	aR = m.G27
	if C == aR {
		aS = m.G27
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
	a6 = m.Env.Py_EnterRecursiveCall(m, a5+9520)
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
	bb = m.G10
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
	ap = Fn1098(m, b+64, 4, bq+br+I, al<<(uint(am)%32)>>(uint(an)%32)+int32(uint32(al)>>(uint(I)%32))&ao|(ak<<(uint(am)%32)>>(uint(an)%32)+int32(uint32(ak)>>(uint(I)%32))&ao))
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
	a9 = m.G16
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	m.Env.PyErr_SetString(m, ba, a8+36487)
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
	bc = m.G26
	if G != bc {
		goto M
	}
	bd = m.G26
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
	bg = m.G27
	if G == bg {
		bh = m.G27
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
func Fn1177(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 6640
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 18628
	aD = m.G13
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, o+88888, b)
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
	Fn956(m, ay+6611, 514, ay+1451)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 6640
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 18628
	a0 = m.G13
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, q+88888, b+32)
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
	aV = m.G11
	if d == aV {
		goto n
	}
	aW = m.G12
	if d == aW {
		goto n
	}
	aX = m.G5
	if d != aX {
		goto F
	}
n:
	aY = m.G11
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
	aH = Fn1094(m, l3, G, b+56, y, b+72, l2, n, aG+6640, y)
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
	aC = Fn1094(m, l3, G, b+56, v, b+72, l2, n, aB+6640, v)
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
	Fn956(m, ao+6611, 521, ao+1451)
	a = m.M
	goto s
l:
	an = m.G1
	Fn956(m, an+6611, 520, an+1451)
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
	Fn956(m, am+6611, 521, am+1451)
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
func Fn1416(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 22854
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 89434
	aR = m.G13
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, t+88888, b)
	a = m.M
b:
	aG = m.G1
	Fn1227(m, aG+22831, 280, aG+1069)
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
	a0 = m.G28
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
	d = Fn1223(m, n, X, Y)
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
	a1 = m.G11
	if d == a1 {
		goto l
	}
	a2 = m.G12
	if d == a2 {
		goto l
	}
	a3 = m.G5
	if d != a3 {
		goto y
	}
l:
	a4 = m.G11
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
	Fn1227(m, aD+22831, c, aD+1069)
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
	aO = m.G34
	if K == aO {
		goto C
	}
	aP = m.G34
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
	aK = Fn1354(m, l3, l1+l2<<2, b+56, b+52, l2, x, aJ+22854)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 22854
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 89434
	aL = m.G13
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, r+88888, b+32)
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
	aW = m.G15
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_GivenExceptionMatches(m, R, aX)
	a = m.M
	if aY != 0 {
		goto F
	}
	c = 283
	goto a
n:
	S = Fn1230(m, z)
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
	g = Fn1220(m, a6)
	a = m.M
	if g == 0 {
		c = u
		goto a
	}
	a7 = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[31])))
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
	bc = m.G28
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
	p = Fn1223(m, o, aq, ar)
	a = m.M
	Fn1203(m, E)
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
	Fn1264(m, p, au, au)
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
func Fn1942(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, aN, b, K, s, t, L, u, aO, aP, g, aQ, N, aR, O, v int32
	var P, aS, Q, aT, R, w, S, aU, T, aV, U, x, V, aW, aX, aY int32
	var W, y, X, Y, z, l, aZ, Z, a0, a1, A, a2, a3, B, C, h int32
	var a4, aa, ab, a5, a6, a7, ac, ad, n, ae, af, o, ag, ah, ai, D int32
	var E, F, aj, a8, G, a9, i, ak, al, ba, bb, bc, am, d, bd, be int32
	var H, I, an, ao, ap, aq, c, e, ar, as, at, bf, f, au, av, aw int32
	var ax, ay, az, aA, aB, aC, aD, aE, aF, aG, j, p, aH, aI, q, aJ int32
	var aK, r, aL, aM, k int32
	var bg, bh int64
	_ = a7
	J = 0
	aN = m.G0
	b = aN - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	K = m.G1
	bg = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bh
	if l3 == J {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s <= -1 {
		goto b
	}
	if s == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 61300
	a4 = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a4
	if -1 < l2 {
		goto u
	}
	aa = h + 5029
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa
	if -1 < l2 {
		goto w
	}
	ab = h + 18628
x:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ab
	a5 = m.G13
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, h+88888, b)
	a = m.M
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if n == 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ae {
		goto d
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = af
	if af != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if o == 0 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ag {
		goto e
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ah
	if ah != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	ai = m.G1
	Fn1783(m, ai+61274, 1496, ai+2303)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
f:
	aj = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[34])))
	G = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[35])))
	a9 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, a8, G, a9)
	a = m.M
	if i == 0 {
		goto y
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ak {
		d = i
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ak + 1
	d = i
n:
	bd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	be = m.G28
	if bd == be {
		goto z
	}
	c = 0
	e = d
	ar = b + 48 | 4
	as = -2147483648
A:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	at = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bf
	f = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[37])))
	if f == 0 {
		goto B
	}
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < au {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = au + 1
C:
	av = m.Env.PyObject_Vectorcall(m, e, ar, as, f)
	a = m.M
	if c == 0 {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto g
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ay {
		goto o
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = az
	if az != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aA {
		goto p
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aB
	if aB != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	if av == 0 {
		goto a
	}
	j = av
D:
	p = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if p == 0 {
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aH {
		goto h
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aI
	if aI != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
h:
	q = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if q == 0 {
		goto i
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aJ {
		goto i
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aK
	if aK != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if r == 0 {
		k = j
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aL {
		k = j
		goto c
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aM
	if aM != 0 {
		k = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = j
	goto c
E:
	if g == 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		goto b
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	if ad != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
l:
	switch l2 {
	case 0:
		goto F
	case 1:
		goto G
	default:
		goto t
	}
m:
	u = 0
	aO = m.G1
	aP = Fn1888(m, l3, l1+l2<<2, b+48, u, b+32, l2, s, aO+61300, u)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aP < u {
		goto E
	}
	if g != 0 {
		v = g
		goto H
	}
	aQ = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < N {
		goto I
	}
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(aR))) = N + 1
I:
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O
	v = O
H:
	P = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if P != 0 {
		w = P
		goto J
	}
	aS = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < Q {
		goto K
	}
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(aT))) = Q + 1
K:
	R = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R
	w = R
J:
	S = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if S != 0 {
		D = v
		E = S
		F = w
		goto f
	}
	aU = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < T {
		goto L
	}
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(aV))) = T + 1
L:
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = U
	D = v
	E = U
	F = w
	goto f
s:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < L {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = L + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t
	goto m
j:
	C = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = C
	D = B
	E = C
	F = C
	goto f
q:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	if 1073741823 < z {
		goto N
	}
	aZ = m.G5
	Z = z + 1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = Z
	A = Z
O:
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a2
	if 1073741823 < A {
		B = l
		goto j
	}
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a3))) = A + 1
	B = l
	goto j
F:
	aY = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(aY)))
	if W < 1073741824 {
		goto P
	}
	y = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	B = y
	goto j
G:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < V {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = V + 1
Q:
	aW = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	z = aX
	l = x
	goto q
P:
	X = m.G5
	Y = W + 1
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	z = Y
	l = X
	goto q
N:
	a0 = m.G5
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	A = a1
	goto O
u:
	aa = h + 4318
	goto v
w:
	ab = h + 89434
	goto x
a:
	aG = m.G1
	Fn1783(m, aG+61274, 1522, aG+2303)
	a = m.M
	j = 0
	goto D
y:
	al = m.Env.PyErr_Occurred(m)
	a = m.M
	if al == 0 {
		goto R
	}
	ba = m.G15
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_GivenExceptionMatches(m, al, bb)
	a = m.M
	if bc == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
R:
	am = Fn1799(m, G)
	a = m.M
	if am == 0 {
		goto a
	}
	d = am
	goto n
z:
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	I = *(*int32)(unsafe.Add(a, uint32(d)+12))
	an = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < an {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = an + 1
S:
	ao = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ao {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ao + 1
T:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto r
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	c = I
	e = H
	ar = b + 48
	as = 1
	goto A
B:
	if c == 0 {
		goto k
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto k
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto a
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
}
func Fn1964(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 32771
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 18628
	aW = m.G13
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, h+88888, b)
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
	Fn1783(m, au+32745, 2537, au+2303)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 32771
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 18628
	a5 = m.G13
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, o+88888, b+32)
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
	ay = Fn1888(m, l3, l1+l2<<2, b+64, y, b+96, l2, v, ax+32771, y)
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
func Fn1973(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aw = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aw
	a8 = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[45])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 32301
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 18628
	aW = m.G13
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, h+88888, b)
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
	Fn1783(m, au+32275, 2840, au+2303)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 32301
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 18628
	a5 = m.G13
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, o+88888, b+32)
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
	ay = Fn1888(m, l3, l1+l2<<2, b+64, y, b+96, l2, v, ax+32301, y)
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
func Fn2344(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bf = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[47])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 18628
	aO = m.G13
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, l+88888, b)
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
	Fn2215(m, aE+67773, 278, aE+741)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 18628
	bc = m.G13
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, s+88888, b+32)
	a = m.M
	goto e
d:
	aR = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[48])))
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
	Fn2215(m, aq+67773, e, aq+741)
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
	aH = Fn2322(m, l3, l1+l2<<2, b+64, b+80, l2, w, aG+68419)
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
	U = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[49])))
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
	Z = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[50])))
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
	a3 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[51])))
	C = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[52])))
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
	ag = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[53])))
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
	a5 = m.G15
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_GivenExceptionMatches(m, ae, a6)
	a = m.M
	if a7 != 0 {
		goto P
	}
	e = 284
	goto a
q:
	af = Fn2218(m, C)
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
func Fn2347(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aD, b, J, aE, o, K, A, L, B, N, aF, aG, C, O, D, P int32
	var p, aH, aI, aJ, aK, aL, Q, E, F, R, aM, S, T, G, h, i int32
	var aN, aO, aP, aQ, U, aR, V, j, f, aS, W, aT, aU, c, aV, aW int32
	var X, q, Y, aX, aY, aZ, a0, Z, r, aa, ab, ac, ad, ae, a1, H int32
	var a2, k, af, ag, a3, a4, a5, ah, d, a6, ai, a7, aj, a8, a9, ak int32
	var al, am, an, ao, ap, s, t, aq, ar, e, as, I, at, u, v, au int32
	var av, g, w, aw, ax, l, x, ba, bb, bc, y, ay, az, z, aA, aB int32
	var aC, n int32
	var bd int64
	_, _ = aJ, bc
	aD = m.G0
	b = aD - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	J = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aE
	bd = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bd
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
	K = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 59060
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 18628
	aH = m.G13
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, p+88888, b)
	a = m.M
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aA {
		goto h
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aB
	if aB != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	aC = m.G1
	Fn2215(m, aC+58972, 319, aC+741)
	a = m.M
	n = 0
e:
	m.G0 = b + 80
	return n
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ay {
		goto d
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = az
	if az != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 59060
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 18628
	ba = m.G13
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, x+88888, b+32)
	a = m.M
	goto c
v:
	l = h + 2
	goto b
w:
	l = h + 3
	goto b
f:
	aR = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[49])))
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aS)+72))
	if W == 0 {
		goto x
	}
	aT = m.T0[W].(func(*base.Module, int32, int32) int32)(m, f, V)
	a = m.M
	c = aT
y:
	if c != 0 {
		goto z
	}
	e = 329
a:
	as = m.G1
	Fn2215(m, as+58972, e, as+741)
	a = m.M
	I = 0
	at = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if at == I {
		g = I
		goto i
	}
	u = at
	v = I
A:
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < au {
		g = v
		goto i
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = av
	if av != 0 {
		g = v
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	g = v
i:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		n = g
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aw {
		n = g
		goto e
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ax
	if ax != 0 {
		n = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	n = g
	goto e
l:
	Q = (2 - l2) & 3
	if Q == 0 {
		G = l2
		goto B
	}
	E = l2
	F = b + 72 + l2<<2
	R = Q
C:
	aM = *(*int32)(unsafe.Add(a, uint32(F)))
	if aM == 0 {
		l = E
		goto b
	}
	S = E + 1
	T = R + -1
	if T != 0 {
		E = S
		F = F + 4
		R = T
		goto C
	}
	G = S
B:
	if uint32(l2+1) < 3 {
		goto f
	}
	h = G
	i = b + 72 + G<<2
D:
	aN = *(*int32)(unsafe.Add(a, uint32(i)))
	if aN == 0 {
		l = h
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aO != 0 {
		goto E
	}
	l = h + 1
	goto b
s:
	aK = m.G1
	aL = Fn2322(m, l3, K, b+56, b+72, l2, o, aK+59060)
	a = m.M
	if aL < 0 {
		goto c
	}
	goto l
j:
	if l2 != 2 {
		goto u
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < O {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = O + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < P {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = P + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto f
k:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	aF = m.G1
	aG = Fn2322(m, l3, K, b+56, b+72, l2, o, aF+59060)
	a = m.M
	if aG < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto l
t:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto k
E:
	aP = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aP == 0 {
		goto v
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aQ == 0 {
		goto w
	}
	U = h + 4
	if U != 2 {
		h = U
		i = i + 16
		goto D
	}
	goto f
x:
	aU = m.Env.PyObject_GetAttr(m, f, V)
	a = m.M
	c = aU
	goto y
z:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aW = m.G20
	if aV != aW {
		goto J
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+16))
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if X <= q {
		goto m
	}
	if q <= X>>1 {
		goto m
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q + 1
	aX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(aX+q<<2))) = j
g:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto n
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	ae = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[51])))
	H = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[52])))
	a2 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, a1, H, a2)
	a = m.M
	if k == 0 {
		goto L
	}
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < af {
		d = k
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = af + 1
	d = k
o:
	a6 = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[53])))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(a7)+76))
	if aj == 0 {
		goto M
	}
	a8 = m.T0[aj].(func(*base.Module, int32, int32, int32) int32)(m, f, ai, d)
	a = m.M
	ak = a8
N:
	if 0 <= ak {
		goto O
	}
	s = 330
	t = d
P:
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aq {
		e = s
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ar
	if ar != 0 {
		e = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	e = s
	goto a
p:
	s = 329
	t = c
	goto P
J:
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	Z = 0
	r = m.Env.PyObject_VectorcallMethod(m, a0, b+56, int32(-2147483646), Z)
	a = m.M
	if r == Z {
		goto p
	}
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto g
m:
	aY = m.Env.PyList_Append(m, c, j)
	a = m.M
	if 0 <= aY {
		goto g
	}
	goto p
L:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto q
	}
	a3 = m.G15
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_GivenExceptionMatches(m, ag, a4)
	a = m.M
	if a5 != 0 {
		goto Q
	}
	e = 330
	goto a
q:
	ah = Fn2218(m, H)
	a = m.M
	if ah != 0 {
		d = ah
		goto o
	}
	e = 330
	goto a
Q:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
M:
	a9 = m.Env.PyObject_SetAttr(m, f, ai, d)
	a = m.M
	ak = a9
	goto N
O:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto r
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	an = 331
	ao = m.Env.PyObject_Size(m, j)
	a = m.M
	if ao == -1 {
		e = an
		goto a
	}
	ap = m.Env.PyLong_FromSsize_t(m, ao)
	a = m.M
	if ap != 0 {
		u = f
		v = ap
		goto A
	}
	e = an
	goto a
}
func Fn2395(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bg = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[57])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 89434
	aR = m.G13
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, t+88888, b)
	a = m.M
b:
	Q = m.G1
	Fn2215(m, Q+65034, 677, Q+741)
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
	Fn2215(m, aF+65034, d, aF+741)
	a = m.M
	l = 0
	goto d
e:
	aX = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[59])))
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
	a1 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[51])))
	B = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[60])))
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
	a7 = m.G28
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
	h = Fn2205(m, p, ac, ad, ae)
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
	aU = m.G15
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
	aP = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[51])))
	A = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[58])))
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
	aL = Fn2322(m, l3, l1+l2<<2, b+56, b+52, l2, y, aK+68419)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 89434
	aM = m.G13
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, r+88888, b+32)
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
	P = Fn2218(m, A)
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
	a3 = m.G15
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_GivenExceptionMatches(m, W, a4)
	a = m.M
	if a5 == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	X = Fn2218(m, B)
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
	al = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[61])))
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
	aq = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[62])))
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
func Fn2947(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	au = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	aX = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[64])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 43762
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 18628
	ax = m.G13
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, q+88888, b)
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
	Fn2755(m, ar+43748, 768, ar+1948)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 43762
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 18628
	aU = m.G13
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, t+88888, b+32)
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
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[65])))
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
	Fn2755(m, W+43748, 772, W+1948)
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
	aB = Fn2840(m, l3, F, b+56, b+72, l2, p, aA+43762, L)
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
	aw = Fn2840(m, l3, F, b+56, b+72, l2, p, av+43762, I)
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
	aJ = m.G27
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
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[66])))
	f = Fn2941(m, aS, k, float64(-1))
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
	Fn2755(m, ag+43748, 773, ag+1948)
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
	Fn2755(m, af+43748, 773, af+1948)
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
	Fn2755(m, ad+43748, 772, ad+1948)
	a = m.M
	e = 0
	goto f
M:
	aQ = m.Env.PyNumber_Subtract(m, aL, c)
	a = m.M
	i = aQ
	goto J
I:
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[67])))
	aM = m.G26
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
func Fn3101(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, am, b, an, w, x, E, ao, ap, g, p, aq, ar, as, q, F int32
	var c, G, h, at, y, i, au, H, z, r, av, aw, ax, I, J, K int32
	var A, L, ay, l, e, f, j, az, N, s, O, P, Q, R, S, T int32
	var aA, aB, aC, U, V, k, W, X, B, Y, Z, C, aa, ab, t, ac int32
	var ad, n, u, ae, af, v, ag, ah, ai, d, aj, ak, al, o int32
	var aD int64
	_, _ = as, ax
	D = 0
	am = m.G0
	b = am - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	an = m.G1
	aD = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
	if l3 == D {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto a
	}
	if w == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 56843
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 89434
	av = m.G13
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, r+88888, b)
	a = m.M
a:
	al = m.G1
	Fn2990(m, al+56835, 220, al+2285)
	a = m.M
	o = 0
c:
	m.G0 = b + 80
	return o
l:
	j = m.Env.PySequence_List(m, c)
	a = m.M
	if j == 0 {
		goto m
	}
	az = m.Env.PyList_Sort(m, j)
	a = m.M
	if az < 0 {
		goto m
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)+92))
	s = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = l
	if s == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < O {
		goto f
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = P
	if P != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	if e == 0 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		goto g
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if f == 0 {
		d = j
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < S {
		d = j
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		d = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = j
b:
	if c == 0 {
		o = d
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		o = d
		goto c
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		o = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = d
	goto c
s:
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < K {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = K + 1
t:
	A = *(*int32)(unsafe.Add(a, uint32(i)+4))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
u:
	ay = m.Env.PyException_GetTraceback(m, i)
	a = m.M
	l = i
	e = A
	f = ay
	goto l
v:
	if g == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	if J != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
d:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	h = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(h)+92))
	y = at
w:
	i = *(*int32)(unsafe.Add(a, uint32(y)))
	if i == 0 {
		goto x
	}
	au = m.G5
	if i != au {
		goto s
	}
x:
	H = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if H != 0 {
		y = H
		goto w
	}
	z = 0
	l = z
	e = z
	f = z
	goto l
j:
	if l2 != 1 {
		goto r
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < F {
		c = q
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = F + 1
	c = q
	goto d
k:
	ao = m.G1
	ap = Fn3045(m, l3, l1+l2<<2, b+56, b+68, l2, w, ao+56843)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ap < 0 {
		goto v
	}
	if l2 != 0 {
		c = g
		goto d
	}
	if g != 0 {
		c = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 56843
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 89434
	aq = m.G13
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, p+88888, b+32)
	a = m.M
	goto a
q:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < E {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = E + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	goto k
m:
	Fn2973(m, j)
	a = m.M
	aA = m.G15
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = Fn3077(m, h, aB)
	a = m.M
	if aC != 0 {
		goto z
	}
	Fn3055(m, h, e, l, f)
	a = m.M
	n = 225
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ae {
		goto h
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = af
	if af != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto i
	}
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ag {
		goto i
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ah
	if ah != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	ai = m.G1
	Fn2990(m, ai+56835, n, ai+2285)
	a = m.M
	d = 0
	goto b
z:
	U = m.G1
	Fn2990(m, U+56835, 225, U+2285)
	a = m.M
	Fn3054(m, h, b+56, b+76, b+72)
	a = m.M
	V = m.Env.PySequence_List(m, c)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if V == 0 {
		goto A
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Y = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Y {
		goto o
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = Z
	if Z != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
o:
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aa = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aa {
		goto p
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
p:
	Fn3055(m, h, e, l, f)
	a = m.M
	d = V
	goto b
A:
	Fn3055(m, h, e, l, f)
	a = m.M
	t = 227
	if k == 0 {
		n = t
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ac {
		n = t
		goto e
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ad
	if ad != 0 {
		n = t
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	n = t
	goto e
}
func Fn3454(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ac + 82728
	bj = m.G42
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, ac+6390, b+16)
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
	bI = m.G37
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
	Fn3333(m, aP, b+32, b+44, b+40)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = a9 + 33445
	bW = m.G6
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	p = m.Env.PyObject_CallFunction(m, bX, a9+18628, b)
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
	Fn3332(m, bf+22065, 317, bf+682)
	a = m.M
E:
	D = 0
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn3347(m, l0)
	a = m.M
	bg = D
C:
	m.G0 = b + 48
	return bg
D:
	ad = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bm = m.G20
	if ad == bm {
		goto M
	}
	bn = m.G21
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
	bq = m.G20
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
	bv = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[69])))
	K = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[70])))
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
	bB = m.G28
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
	j = Fn3324(m, r, aC, aB)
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
	bs = m.G37
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = Fn3358(m, an, bt)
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
	bx = m.G15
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
	aw = Fn3341(m, K)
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
	bO = m.G18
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
	bU = m.G18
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
func Fn3692(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bf = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[71])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t + 25675
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t + 89434
	aR = m.G13
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, t+88888, b+16)
	a = m.M
b:
	aI = m.G1
	Fn3477(m, aI+25653, 685, aI+1979)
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
	Fn3477(m, aF+25653, 687, aF+1979)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = S + 58239
	aW = m.G19
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, S+48262, b)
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
	aM = Fn3620(m, l3, l1+l2<<2, b+80, b+76, l2, x, aL+25675, I)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = q + 25675
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q + 89434
	aN = m.G13
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, q+88888, b+48)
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
	a0 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[72])))
	D = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[73])))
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
	Y = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[74])))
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
	ac = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[75])))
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
	a2 = m.G15
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_GivenExceptionMatches(m, W, a3)
	a = m.M
	if a4 == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	X = Fn3501(m, D)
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
	be = m.G28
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
	v = Fn3502(m, l, ai, aj, ak)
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
func Fn3732(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3477(m, Y+11852, 1268, Y+1979)
	a = m.M
	v = J
a:
	m.G0 = b + 32
	return v
x:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Z
	aa = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[72])))
	K = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[76])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ae + 13808
	a7 = m.G4
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, ae+89139, b)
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
	Fn3477(m, aY+11852, z, aY+1979)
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
	a3 = m.G15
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
	L = Fn3501(m, K)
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
	ba = m.G9
	bb = m.G1
	if af == ba {
		goto E
	}
	ag = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[77])))
	bc = m.G22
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
	bg = Fn3722(m, h, ap, b+24, b+16, b+20, aq)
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
	R = Fn3680(m, t, D, D)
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
	S = Fn3680(m, t, 3, 0)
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
	bd = m.G21
	if am == bd {
		goto v
	}
	be = m.G20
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
func Fn4815(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aM = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aM
	ba = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[80])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 18628
	aV = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto v
	}
	ae = g + 4318
w:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae
	if l2 < 2 {
		goto x
	}
	af = 4
y:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = af
	aW = m.G13
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, g+88888, b)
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
	Fn4649(m, aJ+66128, 209, aJ+1526)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 18628
	a7 = m.G13
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, v+88888, b+32)
	a = m.M
	goto d
a:
	aZ = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[82])))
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
	Fn4649(m, ar+66128, aq, ar+1526)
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
	aO = Fn4767(m, l3, l1+l2<<2, b+64, G, b+96, l2, B, aN+68419, G)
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
	i = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[81])))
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
	k = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[81])))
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
	p = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[81])))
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
	q = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[81])))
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
	ae = g + 5029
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
	ak = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[83])))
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
func Fn4889(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, aF, b, d, y, z, f, A, B, aG, v, w, C, D, E, aH int32
	var aI, g, F, G, H, I, J, K, L, N, O, P, q, Q, r, aJ int32
	var aK, aL, n, j, aM, aN, aO, R, S, T, s, x, aP, aQ, aR, U int32
	var V, aS, aT, h, W, X, aU, Y, aV, Z, aW, aX, c, aa, ab, e int32
	var aY, ac, aZ, a0, ad, a1, a2, a3, a4, ae, t, af, ag, ah, ai, aj int32
	var ak, al, am, an, k, ao, ap, aq, ar, as, a5, o, p, at, au, av int32
	var aw, ax, ay, az, u, a6, a7, a8, aA, aB, aC, aD, aE, l int32
	var a9 int64
	_, _ = aL, a8
	i = 0
	aF = m.G0
	b = aF - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == i {
		l = i
		goto b
	}
	y = 1
	if y < l2 {
		goto v
	}
	z = y
w:
	f = m.Env.PyTuple_FromArray(m, l1+4, z+-1)
	a = m.M
	if f != 0 {
		goto x
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		l = i
		goto b
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B == 0 {
		az = i
		goto g
	}
	l = i
b:
	m.G0 = b + 80
	return l
a:
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		goto h
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	if aB != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto i
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	aE = m.G1
	Fn4649(m, aE+67904, 511, aE+1526)
	a = m.M
	l = i
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 89434
	a6 = m.G13
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, u+88888, b+32)
	a = m.M
	goto a
g:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = az
	goto b
x:
	aG = m.G1
	a9 = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a9
	if l3 == 0 {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto a
	}
	if v == 0 {
		goto k
	}
	if l2 == 0 {
		goto y
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < C {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = C + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
y:
	D = 1
	if l2 < D {
		goto A
	}
	E = D
B:
	aH = m.G1
	aI = Fn4767(m, l3, l1+l2<<2, b+64, d, b+60, E, v, aH+68419, 1)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aI < 0 {
		goto C
	}
	if 0 < l2 {
		n = g
		goto e
	}
	F = (1 - l2) & 7
	if F == 0 {
		K = l2
		goto D
	}
	G = l2
	H = F
E:
	if g == 0 {
		goto j
	}
	I = G + 1
	J = H + -1
	if J != 0 {
		G = I
		H = J
		goto E
	}
	K = I
D:
	if uint32(l2+6) < 7 {
		n = g
		goto e
	}
	L = K + -1
F:
	if g == 0 {
		goto j
	}
	N = L + 8
	if N != 0 {
		L = N
		goto F
	}
	n = g
e:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto G
	}
	aM = m.G1
	aN = m.G6
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	m.Env.PyErr_SetString(m, aO, aM+36336)
	a = m.M
c:
	as = m.G1
	Fn4649(m, as+67904, 516, as+1526)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	o = a5
	p = 0
l:
	if o == 0 {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < at {
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = au
	if au != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto m
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		l = p
		goto b
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		l = p
		goto b
	}
	az = p
	goto g
v:
	z = l2
	goto w
k:
	if l2 < 1 {
		goto H
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Q {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = Q + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	n = q
	goto e
A:
	E = l2
	goto B
C:
	if g == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 89434
	aJ = m.G13
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, r+88888, b)
	a = m.M
	goto a
G:
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < R {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = R + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	S = b + 68
	T = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[85])))
	x = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[86])))
	if x != aP {
		goto K
	}
	U = 24
L:
	V = *(*int32)(unsafe.Add(a, uint32(s+U)))
	if V == 0 {
		goto n
	}
	aS = m.T0[V].(func(*base.Module, int32, int32, int32, int32) int32)(m, s, S, -2147483646, 0)
	a = m.M
	h = aS
M:
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		goto o
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = X
	if X != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	if h == 0 {
		goto c
	}
	aU = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[87])))
	aV = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(aV)+72))
	if Z == 0 {
		goto N
	}
	aW = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, h, Y)
	a = m.M
	c = aW
O:
	if c == 0 {
		k = h
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aa {
		goto p
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	e = m.Env.PyDict_Copy(m, d)
	a = m.M
	if e == 0 {
		goto P
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(aY)+64))
	if ac == 0 {
		goto Q
	}
	aZ = m.G1
	a0 = m.Env.Py_EnterRecursiveCall(m, aZ+9520)
	a = m.M
	if a0 != 0 {
		k = e
		goto d
	}
	ad = m.T0[ac].(func(*base.Module, int32, int32, int32) int32)(m, c, f, e)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ad != 0 {
		t = ad
		goto q
	}
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 != 0 {
		k = e
		goto d
	}
	a2 = m.G1
	a3 = m.G16
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	m.Env.PyErr_SetString(m, a4, a2+36487)
	a = m.M
	k = e
d:
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ao {
		goto r
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ap
	if ap != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	if c == 0 {
		goto c
	}
P:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto c
n:
	aT = m.Env.PyObject_VectorcallDict(m, s, S, int32(-2147483646), int32(0))
	a = m.M
	h = aT
	goto M
K:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(x)+85)))
	if aQ&8 == 0 {
		goto n
	}
	aR = *(*int32)(unsafe.Add(a, uint32(x)+28))
	U = aR
	goto L
N:
	aX = m.Env.PyObject_GetAttr(m, h, Y)
	a = m.M
	c = aX
	goto O
q:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto s
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		goto t
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aj {
		goto u
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ak
	if ak != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	al = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < am {
		o = n
		p = al
		goto l
	}
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(an))) = am + 1
	o = n
	p = an
	goto l
Q:
	ae = m.Env.PyObject_Call(m, c, f, e)
	a = m.M
	if ae == 0 {
		k = e
		goto d
	}
	t = ae
	goto q
}
func Fn5546(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aA = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aA
	a9 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[89])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 34612
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 18628
	aD = m.G13
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, p+88888, b)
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
	Fn5422(m, ay+34571, 174, ay+1140)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 34612
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 18628
	a6 = m.G13
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, v+88888, b+32)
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
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[90])))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aQ = m.Env.PyObject_SetItem(m, e, aO, aP)
	a = m.M
	if T <= aQ {
		goto y
	}
	f = 176
a:
	ap = m.G1
	Fn5422(m, ap+34571, f, ap+1140)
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
	aH = Fn5522(m, l3, I, b+56, b+72, l2, o, aG+34612)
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
	aC = Fn5522(m, l3, I, b+56, b+72, l2, o, aB+34612)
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
	aR = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[92])))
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
	aU = m.G20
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
	r = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[93])))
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
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[94])))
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
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[91])))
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
func Fn5852(m *base.Module) int32 {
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
	S = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = U
	V = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = V
	W = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = W
	X = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[102])))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[103])))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[104])))
	w = Fn5876(m, b+60, b+64, Z, aa, ab, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[105]))) = w
	if w == 0 {
		goto a
	}
	h = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[102])))
	ai = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[103])))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[104])))
	x = Fn5876(m, b+56, b+64, ah, ai, aj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[107]))) = x
	if x == 0 {
		goto a
	}
	e = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	bF = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = bF
	al = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = al
	bG = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bG
	am = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = am
	an = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[102])))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[113])))
	ar = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[114])))
	y = Fn5876(m, b+52, b+64, ap, aq, ar, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[115]))) = y
	if y == 0 {
		goto a
	}
	k = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	at = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = at
	au = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = au
	av = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[102])))
	ax = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[117])))
	ay = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[118])))
	z = Fn5876(m, b+48, b+64, aw, ax, ay, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[119]))) = z
	if z == 0 {
		goto a
	}
	i = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[102])))
	aF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[117])))
	aG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[118])))
	A = Fn5876(m, b+44, b+64, aE, aF, aG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[122]))) = A
	if A == 0 {
		goto a
	}
	o = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[102])))
	aK = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[124])))
	aL = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[125])))
	B = Fn5876(m, b+40, b+64, aJ, aK, aL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[126]))) = B
	if B == 0 {
		goto a
	}
	p = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[102])))
	aP = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[129])))
	aQ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[130])))
	C = Fn5876(m, b+36, b+64, aO, aP, aQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[131]))) = C
	if C == 0 {
		goto a
	}
	q = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[102])))
	aU = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[133])))
	aV = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[134])))
	D = Fn5876(m, b+32, b+64, aT, aU, aV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[135]))) = D
	if D == 0 {
		goto a
	}
	f = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[102])))
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[142])))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[143])))
	E = Fn5876(m, b+28, b+64, a3, a4, a5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[144]))) = E
	if E == 0 {
		goto a
	}
	j = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[102])))
	bc = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[142])))
	bd = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[146])))
	F = Fn5876(m, b+24, b+64, bb, bc, bd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[147]))) = F
	if F == 0 {
		goto a
	}
	g = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[102])))
	bm = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[142])))
	bn = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[149])))
	G = Fn5876(m, b+20, b+64, bl, bm, bn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[150]))) = G
	if G == 0 {
		goto a
	}
	r = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[102])))
	br = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[152])))
	bs = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[153])))
	H = Fn5876(m, b+16, b+64, bq, br, bs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[154]))) = H
	if H == 0 {
		goto a
	}
	l = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[102])))
	by = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[156])))
	bz = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[157])))
	I = Fn5876(m, b+12, b+64, bx, by, bz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[158]))) = I
	if I == 0 {
		goto a
	}
	n = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bA
	J = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	bB = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[102])))
	bD = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[161])))
	bE = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[162])))
	K = Fn5876(m, b+8, b+64, bC, bD, bE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[163]))) = K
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
func Fn6533(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a7 = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[165])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 29574
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 18628
	aL = m.G13
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, n+88888, b)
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
	Fn6328(m, aH+29539, 58, aH+2057)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 29574
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 18628
	a4 = m.G13
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, t+88888, b+32)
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
	o = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[166])))
	K = *(*int32)(unsafe.Add(a, uint32(b)+88))
	L = *(*int32)(unsafe.Add(a, uint32(b)+84))
	N = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[167])))
	if ac < 1 {
		goto o
	}
	aV = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aV != 32 {
		goto o
	}
	ad = m.G1
	ae = ac + -1
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[167]))) = ae
	e = *(*int32)(unsafe.Add(a, uint32(ad+806180+ae<<2)+2504))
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
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[168])))
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[169])))
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[170])))
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[171])))
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[172])))
	p = Fn6535(m, aZ, aY+3443, a0, c, a1, a2, a3)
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
	aP = Fn6525(m, l3, R, b+64, F, b+80, l2, l, aO+29574, F)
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
	aK = Fn6525(m, l3, R, b+64, B, b+80, l2, l, aJ+29574, B)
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
	Fn6328(m, ap+29539, 58, ap+2057)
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
func Fn6540(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a7 = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[165])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 29574
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 18628
	aL = m.G13
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, n+88888, b)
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
	Fn6328(m, aH+29456, 61, aH+2057)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 29574
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 18628
	a4 = m.G13
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, t+88888, b+32)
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
	o = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[173])))
	J = *(*int32)(unsafe.Add(a, uint32(b)+88))
	K = *(*int32)(unsafe.Add(a, uint32(b)+84))
	L = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[174])))
	if ac < 1 {
		goto o
	}
	aV = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aV != 28 {
		goto o
	}
	ad = m.G1
	ae = ac + -1
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[174]))) = ae
	e = *(*int32)(unsafe.Add(a, uint32(ad+806180+ae<<2)+2540))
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
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[168])))
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[175])))
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[170])))
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[176])))
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[172])))
	p = Fn6535(m, aZ, aY+3444, a0, c, a1, a2, a3)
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
	aP = Fn6525(m, l3, R, b+64, E, b+80, l2, l, aO+29574, E)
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
	aK = Fn6525(m, l3, R, b+64, A, b+80, l2, l, aJ+29574, A)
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
	Fn6328(m, ap+29456, 61, ap+2057)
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
func Fn6543(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a7 = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[165])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 29574
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 18628
	aL = m.G13
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, n+88888, b)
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
	Fn6328(m, aH+29499, 78, aH+2057)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 29574
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 18628
	a4 = m.G13
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, t+88888, b+32)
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
	o = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[177])))
	K = *(*int32)(unsafe.Add(a, uint32(b)+88))
	L = *(*int32)(unsafe.Add(a, uint32(b)+84))
	N = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[178])))
	if ac < 1 {
		goto o
	}
	aV = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aV != 32 {
		goto o
	}
	ad = m.G1
	ae = ac + -1
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[178]))) = ae
	e = *(*int32)(unsafe.Add(a, uint32(ad+806180+ae<<2)+2612))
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
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[168])))
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[179])))
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[170])))
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[180])))
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[172])))
	p = Fn6535(m, aZ, aY+3445, a0, c, a1, a2, a3)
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
	aP = Fn6525(m, l3, R, b+64, F, b+80, l2, l, aO+29574, F)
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
	aK = Fn6525(m, l3, R, b+64, B, b+80, l2, l, aJ+29574, B)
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
	Fn6328(m, ap+29499, 78, ap+2057)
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
func Fn6545(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a7 = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[165])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 29574
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 18628
	aL = m.G13
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, n+88888, b)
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
	Fn6328(m, aH+29412, 81, aH+2057)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 29574
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 18628
	a4 = m.G13
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, t+88888, b+32)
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
	o = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[181])))
	J = *(*int32)(unsafe.Add(a, uint32(b)+88))
	K = *(*int32)(unsafe.Add(a, uint32(b)+84))
	L = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[182])))
	if ac < 1 {
		goto o
	}
	aV = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aV != 24 {
		goto o
	}
	ad = m.G1
	ae = ac + -1
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[182]))) = ae
	g = *(*int32)(unsafe.Add(a, uint32(ad+806180+ae<<2)+2648))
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
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[168])))
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[183])))
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[170])))
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[184])))
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[172])))
	p = Fn6535(m, aZ, aY+3446, a0, c, a1, a2, a3)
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
	aP = Fn6525(m, l3, R, b+64, E, b+80, l2, l, aO+29574, E)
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
	aK = Fn6525(m, l3, R, b+64, A, b+80, l2, l, aJ+29574, A)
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
	Fn6328(m, ap+29412, 81, ap+2057)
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
func Fn7123(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bf = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[186])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 68419
	aZ = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto w
	}
	ae = f + 4318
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
	ag = f + 18628
B:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ag
	a0 = m.G13
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, f+88888, b)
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
	Fn6933(m, al+63959, 21, al+944)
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
	Fn6933(m, aC+63959, g, aC+944)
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
	ac = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[188])))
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
	aL = Fn7124(m, l3, l1+l2<<2, b+64, b+80, l2, y, aK+68419)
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
	l = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[187])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 89434
	aQ = m.G13
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, n+88888, b+32)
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
	r = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[187])))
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
	ae = f + 5029
	goto x
y:
	af = 1
	goto z
A:
	ag = f + 89434
	goto B
C:
	a4 = m.G11
	if c == a4 {
		goto s
	}
	a5 = m.G12
	if c == a5 {
		goto s
	}
	a6 = m.G5
	if c != a6 {
		goto S
	}
s:
	a7 = m.G11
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
	as = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[190])))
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
	I = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[189])))
	ar = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ar {
		d = I
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ar + 1
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[189])))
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
func Fn7184(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bf = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[186])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 68419
	aZ = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto w
	}
	ae = f + 4318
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
	ag = f + 18628
B:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ag
	a0 = m.G13
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, f+88888, b)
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
	Fn6933(m, al+66696, 197, al+944)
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
	Fn6933(m, aC+66696, g, aC+944)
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
	ac = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[188])))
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
	aL = Fn7124(m, l3, l1+l2<<2, b+64, b+80, l2, y, aK+68419)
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
	l = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[187])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 89434
	aQ = m.G13
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, n+88888, b+32)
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
	r = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[187])))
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
	ae = f + 5029
	goto x
y:
	af = 1
	goto z
A:
	ag = f + 89434
	goto B
C:
	a4 = m.G11
	if c == a4 {
		goto s
	}
	a5 = m.G12
	if c == a5 {
		goto s
	}
	a6 = m.G5
	if c != a6 {
		goto S
	}
s:
	a7 = m.G11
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
	as = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[190])))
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
	I = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[189])))
	ar = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ar {
		d = I
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ar + 1
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[189])))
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
func Fn7700(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aG = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aG
	a2 = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[193])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 63478
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 18628
	aJ = m.G13
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, k+88888, b)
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
	Fn7499(m, aD+63423, 818, aD+2191)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 63478
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 18628
	aZ = m.G13
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, q+88888, b+32)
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
	Z = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[194])))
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
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[195])))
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
	aN = Fn7624(m, l3, I, b+64, b+96, l2, j, aM+63478)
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
	aI = Fn7624(m, l3, I, b+64, b+96, l2, j, aH+63478)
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
	Fn7499(m, am+63423, 819, am+2191)
	a = m.M
	g = 0
	goto r
}
func Fn8023(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a7 = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[196])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 17897
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 89434
	aO = m.G13
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, t+88888, b)
	a = m.M
b:
	S = m.G1
	Fn7925(m, S+17887, 86, S+2114)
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
	Fn7925(m, aC+17887, f, aC+2114)
	a = m.M
	j = 0
	goto d
e:
	aU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aV = m.G28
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
	u = Fn7937(m, l, X, Y)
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
	aR = m.G15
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
	aM = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[197])))
	B = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[198])))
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
	aI = Fn8017(m, l3, l1+l2<<2, b+56, A, b+52, l2, y, aH+17897, A)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 17897
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 89434
	aJ = m.G13
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, q+88888, b+32)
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
	R = Fn7944(m, B)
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
	aW = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[197])))
	E = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[199])))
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
	aj = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[200])))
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
	a6 = m.G28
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
	w = Fn7937(m, o, aq, ar)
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
	aY = m.G15
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_GivenExceptionMatches(m, ah, aZ)
	a = m.M
	if a0 != 0 {
		goto N
	}
	f = 94
	goto a
r:
	ai = Fn7944(m, E)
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
func Fn8026(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a7 = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[196])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 17930
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 89434
	aO = m.G13
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, t+88888, b)
	a = m.M
b:
	S = m.G1
	Fn7925(m, S+17920, 109, S+2114)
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
	Fn7925(m, aC+17920, f, aC+2114)
	a = m.M
	j = 0
	goto d
e:
	aU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aV = m.G28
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
	u = Fn7937(m, l, X, Y)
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
	aR = m.G15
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
	aM = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[197])))
	B = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[201])))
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
	aI = Fn8017(m, l3, l1+l2<<2, b+56, A, b+52, l2, y, aH+17930, A)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 17930
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 89434
	aJ = m.G13
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, q+88888, b+32)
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
	R = Fn7944(m, B)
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
	aW = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[197])))
	E = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[199])))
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
	aj = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[202])))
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
	a6 = m.G28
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
	w = Fn7937(m, o, aq, ar)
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
	aY = m.G15
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_GivenExceptionMatches(m, ah, aZ)
	a = m.M
	if a0 != 0 {
		goto N
	}
	f = 117
	goto a
r:
	ai = Fn7944(m, E)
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
func Fn8159(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, as, b, at, v, w, B, x, au, av, k, q, aw, ax, ay, r int32
	var C, d, az, aA, aB, D, aC, E, aD, s, aE, aF, aG, F, G, aH int32
	var e, o, aI, aJ, aK, aL, H, I, J, K, aM, aN, aO, aP, aQ, L int32
	var aR, N, aS, aT, g, l, O, P, aU, aV, c, Q, y, R, S, T int32
	var aW, aX, aY, aZ, U, V, n, W, a0, X, a1, Y, a2, a3, h, Z int32
	var aa, a4, a5, i, ab, z, ac, ad, ae, a6, a7, a8, a9, af, ag, ah int32
	var ai, ba, bb, p, aj, ak, al, t, am, an, f, ao, j, ap, aq, ar int32
	var u int32
	var bc int64
	_, _ = ay, aG
	A = 0
	as = m.G0
	b = as - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	at = m.G1
	bc = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bc
	if l3 == A {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto c
	}
	if v == 0 {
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
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 41304
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 89434
	aE = m.G13
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, s+88888, b)
	a = m.M
c:
	ar = m.G1
	Fn7925(m, ar+41287, 1314, ar+2114)
	a = m.M
	u = 0
e:
	m.G0 = b + 64
	return u
b:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		u = j
		goto e
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		u = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	u = j
	goto e
a:
	ao = m.G1
	Fn7925(m, ao+41287, f, ao+2114)
	a = m.M
	j = 0
	goto b
j:
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		f = l
		goto a
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		f = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	f = l
	goto a
u:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		f = o
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		f = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = o
	goto a
k:
	aQ = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[205])))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aR)+72))
	if N == 0 {
		goto v
	}
	aS = m.T0[N].(func(*base.Module, int32, int32) int32)(m, d, L)
	a = m.M
	g = aS
w:
	l = 1323
	if g == 0 {
		f = l
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = O + 1
x:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	c = m.Env.PyObject_VectorcallMethod(m, aV, b+56, int32(-2147483647), P)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Q {
		goto f
	}
	y = Q + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	if y != 0 {
		S = y
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < R {
		goto f
	}
	S = R
y:
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	if T != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	if c == 0 {
		f = l
		goto a
	}
	aW = m.G11
	if c == aW {
		goto l
	}
	aX = m.G12
	if c == aX {
		goto l
	}
	aY = m.G5
	if c != aY {
		goto z
	}
l:
	aZ = m.G11
	V = base.B2i32(c == aZ)
A:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if V == 0 {
		goto B
	}
	if 1073741823 < n {
		goto m
	}
	W = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	a0 = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[207])))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if Y == 0 {
		goto C
	}
	a2 = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, d, X)
	a = m.M
	h = a2
D:
	if h == 0 {
		f = l
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = Z + 1
E:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	i = m.Env.PyObject_VectorcallMethod(m, a5, b+56, int32(-2147483647), aa)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto g
	}
	z = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = z
	if z != 0 {
		ad = z
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		goto g
	}
	ad = ac
F:
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	if i == 0 {
		f = l
		goto a
	}
	a6 = m.G11
	if i == a6 {
		goto n
	}
	a7 = m.G12
	if i == a7 {
		goto n
	}
	a8 = m.G5
	if i != a8 {
		goto G
	}
n:
	a9 = m.G11
	ag = base.B2i32(i == a9)
H:
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		goto o
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	if ai != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	ba = m.G11
	bb = m.G12
	if ag != 0 {
		goto I
	}
	p = ba
J:
	aj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aj {
		j = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aj + 1
	j = p
	goto b
p:
	o = 1322
	if e == 0 {
		f = o
		goto a
	}
	aI = m.G11
	if e == aI {
		goto q
	}
	aJ = m.G12
	if e == aJ {
		goto q
	}
	aK = m.G5
	if e != aK {
		goto K
	}
q:
	aL = m.G11
	I = base.B2i32(e == aL)
L:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto r
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	if I != 0 {
		goto k
	}
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[209])))
	aO = m.G50
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	Fn8051(m, aP, aN)
	a = m.M
	f = o
	goto a
M:
	aH = m.Env.PyObject_GetAttr(m, d, D)
	a = m.M
	e = aH
	goto p
N:
	if k == 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < F {
		goto c
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = G
	if G != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto c
d:
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[204])))
	if aA == 0 {
		goto k
	}
	aB = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[210])))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	E = *(*int32)(unsafe.Add(a, uint32(aC)+72))
	if E == 0 {
		goto M
	}
	aD = m.T0[E].(func(*base.Module, int32, int32) int32)(m, d, D)
	a = m.M
	e = aD
	goto p
h:
	if l2 != 1 {
		goto t
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < C {
		d = r
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = C + 1
	d = r
	goto d
i:
	x = 0
	au = m.G1
	av = Fn8017(m, l3, l1+l2<<2, b+56, x, b+52, l2, v, au+41304, x)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if av < x {
		goto N
	}
	if l2 != 0 {
		d = k
		goto d
	}
	if k != 0 {
		d = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 41304
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 89434
	aw = m.G13
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, q+88888, b+32)
	a = m.M
	goto c
s:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < B {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = B + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	goto i
K:
	H = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if H < 0 {
		goto u
	}
	I = H
	goto L
v:
	aT = m.Env.PyObject_GetAttr(m, d, L)
	a = m.M
	g = aT
	goto w
z:
	U = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if U < 0 {
		t = c
		goto j
	}
	V = U
	goto A
G:
	af = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if af < 0 {
		t = i
		goto j
	}
	ag = af
	goto H
B:
	if 1073741823 < n {
		j = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n + 1
	if n == 1073741823 {
		j = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		j = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = c
	goto b
C:
	a3 = m.Env.PyObject_GetAttr(m, d, X)
	a = m.M
	h = a3
	goto D
I:
	p = bb
	goto J
}
func Fn8264(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bm = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[211])))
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
	*(*int32)(unsafe.Add(a, uint32(d))) = s + 81735
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = s + 2681
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = s + 89434
	ay = m.G13
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, s+88888, d)
	a = m.M
d:
	ao = m.G1
	Fn8206(m, ao+81729, 143, ao+1932)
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
	Fn8195(m, aj)
	a = m.M
	ak = m.G1
	Fn8206(m, ak+81729, 144, ak+1932)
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
	aE = m.G27
	if k != aE {
		goto r
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aF = m.G27
	if R != aF {
		goto s
	}
	bn = *(*float64)(unsafe.Add(a, uint32(b)+8))
	bo = *(*float64)(unsafe.Add(a, uint32(c)+8))
	aG = m.G11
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
	aB = m.G15
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_GivenExceptionMatches(m, P, aC)
	a = m.M
	if aD == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
u:
	Q = Fn8211(m, w)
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
	aw = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[212])))
	w = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[213])))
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
	as = Fn8252(m, l3, l1+l2<<2, d+64, d+76, l2, u, ar+81735)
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
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = q + 81735
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = q + 2681
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = q + 89434
	at = m.G13
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, q+88888, d+32)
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
	bl = m.G12
	g = bl
	goto i
k:
	bk = m.G11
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
	bc = m.G41
	if k != bc {
		goto c
	}
	bd = m.G11
	if c == b {
		e = bd
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+4))
	be = m.G41
	if ae != be {
		goto A
	}
	bf = Fn8266(m, c, b)
	a = m.M
	e = bf
	goto b
B:
	ba = m.G41
	if ac != ba {
		goto c
	}
	bb = Fn8265(m, c, b)
	a = m.M
	e = bb
	goto b
a:
	a9 = m.G12
	e = a9
	goto b
r:
	aK = m.G26
	if k != aK {
		goto C
	}
	aL = m.G11
	if c == b {
		e = aL
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aM = m.G26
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
	aN = m.G11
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
	aH = m.G26
	if R != aH {
		goto c
	}
	o = *(*float64)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(x) {
		goto H
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aJ = m.G11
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
	aT = m.G10
	if k != aT {
		goto J
	}
	aU = m.G11
	if c == b {
		e = aU
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aW = m.G10
	if aV != aW {
		goto c
	}
	aX = m.G12
	aY = m.G11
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
	aQ = m.G27
	if T != aQ {
		goto c
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+8))
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(D) {
		goto M
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aS = m.G11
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
	a0 = m.G32
	if k != a0 {
		goto z
	}
	a1 = m.G11
	if c == b {
		e = a1
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a2 = m.G32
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
	a6 = m.G11
	if E == 1 {
		e = a6
		goto b
	}
	a7 = m.G11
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
	bg = m.G32
	if ae != bg {
		goto c
	}
	bh = Fn8267(m, c, b)
	a = m.M
	e = bh
	goto b
}
func Fn8800(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aD = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aD
	bd = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[215])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r + 80198
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r + 18628
	aG = m.G13
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, r+88888, b+16)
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
	Fn8555(m, aB+80177, 1014, aB+2168)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w + 80198
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w + 18628
	ba = m.G13
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, w+88888, b+48)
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
	V = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[216])))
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
	Fn8555(m, as+80177, 1016, as+2168)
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
	aK = Fn8685(m, l3, K, b+72, E, b+88, l2, q, aJ+80198, E)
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
	aF = Fn8685(m, l3, K, b+72, B, b+88, l2, q, aE+80198, B)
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
	Fn8555(m, aq+80177, 1017, aq+2168)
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
	Fn8555(m, an+80177, 1016, an+2168)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ak + 18771
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a5
	a6 = m.G13
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, ak+18399, b)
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
	l = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[217])))
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ac + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[218])))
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
	a3 = m.G10
	if af != a3 {
		goto Q
	}
	c = n
	goto i
B:
	aY = Fn8801(m, e)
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
func Fn9403(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aI = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aI
	bb = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[220])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 77831
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 18628
	aL = m.G13
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, q+88888, b)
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
	Fn9206(m, aG+77623, 322, aG+2134)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 77831
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 18628
	a8 = m.G13
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, t+88888, b+32)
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
	V = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[221])))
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
	a0 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[222])))
	G = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[223])))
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
	a6 = m.G28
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
	h = Fn9204(m, k, af, ag, ah)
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
	aP = Fn9333(m, l3, K, b+56, B, b+72, l2, p, aO+77831, B)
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
	aK = Fn9333(m, l3, K, b+56, y, b+72, l2, p, aJ+77831, y)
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
	Fn9206(m, ax+77623, 323, ax+2134)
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
	a2 = m.G15
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_GivenExceptionMatches(m, Z, a3)
	a = m.M
	if a4 == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	aa = Fn9209(m, G)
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
func Fn9433(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aF = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aF
	bf = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[225])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 7077
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 18628
	aI = m.G13
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, p+88888, b)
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
	Fn9206(m, aD+7060, 521, aD+2134)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 7077
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 18628
	bc = m.G13
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, u+88888, b+32)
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
	W = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[226])))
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
	Fn9206(m, as+7060, J, as+2134)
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
	aM = Fn9333(m, l3, L, b+56, C, b+72, l2, o, aL+7077, C)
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
	aH = Fn9333(m, l3, L, b+56, z, b+72, l2, o, aG+7077, z)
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
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[227])))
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
	aY = m.G11
	if c == aY {
		goto q
	}
	aZ = m.G12
	if c == aZ {
		goto q
	}
	a0 = m.G5
	if c != a0 {
		goto K
	}
q:
	a1 = m.G11
	ag = base.B2i32(c == a1)
L:
	if ag == 0 {
		goto k
	}
	a2 = m.G11
	if j == a2 {
		goto r
	}
	a3 = m.G12
	if j == a3 {
		goto r
	}
	a4 = m.G5
	if j != a4 {
		goto M
	}
r:
	a5 = m.G11
	ai = base.B2i32(j == a5)
N:
	a6 = m.G12
	a7 = m.G11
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
	ak = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[228])))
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
func Fn9752(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ay = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ay
	a4 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[230])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 43508
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 18628
	aB = m.G13
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, o+88888, b)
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
	Fn9467(m, aw+43409, 949, aw+2593)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 43508
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 18628
	a1 = m.G13
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, u+88888, b+32)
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
	S = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[231])))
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
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[232])))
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
	Z = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[233])))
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
	g = Fn9667(m, f, e, 1)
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
	ac = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[233])))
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
	aF = Fn9620(m, l3, H, b+56, b+72, l2, n, aE+43508)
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
	aA = Fn9620(m, l3, H, b+56, b+72, l2, n, az+43508)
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
	Fn9467(m, an+43409, 950, an+2593)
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
	Fn9467(m, al+43409, 951, al+2593)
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
func Fn9969(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, aF, b, d, y, z, f, A, B, aG, v, w, C, D, E, aH int32
	var aI, g, F, G, H, I, J, K, L, N, O, P, q, Q, r, aJ int32
	var aK, aL, n, j, aM, aN, aO, R, S, T, s, x, aP, aQ, aR, U int32
	var V, aS, aT, h, W, X, aU, Y, aV, Z, aW, aX, c, aa, ab, e int32
	var aY, ac, aZ, a0, ad, a1, a2, a3, a4, ae, t, af, ag, ah, ai, aj int32
	var ak, al, am, an, k, ao, ap, aq, ar, as, a5, o, p, at, au, av int32
	var aw, ax, ay, az, u, a6, a7, a8, aA, aB, aC, aD, aE, l int32
	var a9 int64
	_, _ = aL, a8
	i = 0
	aF = m.G0
	b = aF - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == i {
		l = i
		goto b
	}
	y = 1
	if y < l2 {
		goto v
	}
	z = y
w:
	f = m.Env.PyTuple_FromArray(m, l1+4, z+-1)
	a = m.M
	if f != 0 {
		goto x
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		l = i
		goto b
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B == 0 {
		az = i
		goto g
	}
	l = i
b:
	m.G0 = b + 80
	return l
a:
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		goto h
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	if aB != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto i
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	aE = m.G1
	Fn9872(m, aE+66591, 89, aE+2403)
	a = m.M
	l = i
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 89434
	a6 = m.G13
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, u+88888, b+32)
	a = m.M
	goto a
g:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = az
	goto b
x:
	aG = m.G1
	a9 = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a9
	if l3 == 0 {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto a
	}
	if v == 0 {
		goto k
	}
	if l2 == 0 {
		goto y
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < C {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = C + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
y:
	D = 1
	if l2 < D {
		goto A
	}
	E = D
B:
	aH = m.G1
	aI = Fn9955(m, l3, l1+l2<<2, b+64, d, b+60, E, v, aH+68419, 1)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aI < 0 {
		goto C
	}
	if 0 < l2 {
		n = g
		goto e
	}
	F = (1 - l2) & 7
	if F == 0 {
		K = l2
		goto D
	}
	G = l2
	H = F
E:
	if g == 0 {
		goto j
	}
	I = G + 1
	J = H + -1
	if J != 0 {
		G = I
		H = J
		goto E
	}
	K = I
D:
	if uint32(l2+6) < 7 {
		n = g
		goto e
	}
	L = K + -1
F:
	if g == 0 {
		goto j
	}
	N = L + 8
	if N != 0 {
		L = N
		goto F
	}
	n = g
e:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto G
	}
	aM = m.G1
	aN = m.G6
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	m.Env.PyErr_SetString(m, aO, aM+36336)
	a = m.M
c:
	as = m.G1
	Fn9872(m, as+66591, 91, as+2403)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	o = a5
	p = 0
l:
	if o == 0 {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < at {
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = au
	if au != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto m
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		l = p
		goto b
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		l = p
		goto b
	}
	az = p
	goto g
v:
	z = l2
	goto w
k:
	if l2 < 1 {
		goto H
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Q {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = Q + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	n = q
	goto e
A:
	E = l2
	goto B
C:
	if g == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 89434
	aJ = m.G13
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, r+88888, b)
	a = m.M
	goto a
G:
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < R {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = R + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	S = b + 68
	T = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[235])))
	x = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[236])))
	if x != aP {
		goto K
	}
	U = 24
L:
	V = *(*int32)(unsafe.Add(a, uint32(s+U)))
	if V == 0 {
		goto n
	}
	aS = m.T0[V].(func(*base.Module, int32, int32, int32, int32) int32)(m, s, S, -2147483646, 0)
	a = m.M
	h = aS
M:
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		goto o
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = X
	if X != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	if h == 0 {
		goto c
	}
	aU = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[237])))
	aV = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(aV)+72))
	if Z == 0 {
		goto N
	}
	aW = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, h, Y)
	a = m.M
	c = aW
O:
	if c == 0 {
		k = h
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aa {
		goto p
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	e = m.Env.PyDict_Copy(m, d)
	a = m.M
	if e == 0 {
		goto P
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(aY)+64))
	if ac == 0 {
		goto Q
	}
	aZ = m.G1
	a0 = m.Env.Py_EnterRecursiveCall(m, aZ+9520)
	a = m.M
	if a0 != 0 {
		k = e
		goto d
	}
	ad = m.T0[ac].(func(*base.Module, int32, int32, int32) int32)(m, c, f, e)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ad != 0 {
		t = ad
		goto q
	}
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 != 0 {
		k = e
		goto d
	}
	a2 = m.G1
	a3 = m.G16
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	m.Env.PyErr_SetString(m, a4, a2+36487)
	a = m.M
	k = e
d:
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ao {
		goto r
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ap
	if ap != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	if c == 0 {
		goto c
	}
P:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto c
n:
	aT = m.Env.PyObject_VectorcallDict(m, s, S, int32(-2147483646), int32(0))
	a = m.M
	h = aT
	goto M
K:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(x)+85)))
	if aQ&8 == 0 {
		goto n
	}
	aR = *(*int32)(unsafe.Add(a, uint32(x)+28))
	U = aR
	goto L
N:
	aX = m.Env.PyObject_GetAttr(m, h, Y)
	a = m.M
	c = aX
	goto O
q:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto s
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		goto t
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aj {
		goto u
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ak
	if ak != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	al = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < am {
		o = n
		p = al
		goto l
	}
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(an))) = am + 1
	o = n
	p = an
	goto l
Q:
	ae = m.Env.PyObject_Call(m, c, f, e)
	a = m.M
	if ae == 0 {
		k = e
		goto d
	}
	t = ae
	goto q
}
