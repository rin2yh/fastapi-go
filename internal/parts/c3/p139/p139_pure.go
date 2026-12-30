//go:build !arm64 && !amd64

package p139

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p138"
	"unsafe"
)

func Fn390(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, at, au, av, aw, ax, c, E, ay, d, az, aA, aB, aC, F int32
	var aD, G, r, H, s, t, I, J, u, K, aE, g, L, v, w, N int32
	var aF, O, x, f, aG, aH, aI, l, y, P, z, Q, aJ, R, A, S int32
	var aK, T, h, B, aL, C, aM, U, V, W, n, X, Y, aN, aO, aP int32
	var Z, aQ, aR, aS, i, aa, ab, aT, ac, ad, ae, o, af, ag, j, ah int32
	var ai, aU, D, p, aj, ak, aV, aW, k, al, am, an, ao, ap, q, aq int32
	var ar, e int32
	_, _ = aS, aW
	as = m.G0
	b = as - 32
	m.G0 = b
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	au = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(au)
	if at == 0 {
		goto q
	}
	av = m.G1
	aw = m.G35
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	m.Env.PyErr_SetString(m, ax, av+45484)
	a = m.M
	e = 0
a:
	m.G0 = b + 32
	return e
q:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = E + 1
r:
	ay = m.G40
	d = *(*int32)(unsafe.Add(a, uint32(ay)))
	if l1 == d {
		goto s
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+84))
	if -1 < aA {
		goto f
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if aB&64 == 0 {
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	F = *(*int32)(unsafe.Add(a, uint32(aC)+84))
	if -1 < F {
		goto k
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aD&64 == 0 {
		goto k
	}
	G = 1
	if l1 == d {
		g = G
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if r == 0 {
		goto t
	}
	H = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if 1 <= H {
		goto u
	}
	L = 0
v:
	C = L
l:
	if C == 0 {
		goto w
	}
s:
	aM = Fn393(m, c)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto m
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = W
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n == W {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < X {
		goto g
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Y
	if Y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	if 0 <= aM {
		goto e
	}
x:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	aq = Fn375(m, l0, q, b)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(q)
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	if aq != 1 {
		goto y
	}
	e = ar
	goto a
e:
	Fn394(m, l1, l2, l3, 0)
	a = m.M
	goto x
w:
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[0])))
	if aO != aP {
		goto z
	}
	Z = Fn390(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Z
	j = Z
h:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto n
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if j == 0 {
		goto A
	}
	aU = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aU)
	e = j
	goto a
f:
	aL = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	C = aL
	goto l
k:
	if F&67108864 == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= v {
		goto B
	}
	B = 0
o:
	C = B
	goto l
b:
	L = g
	goto v
t:
	u = l1
C:
	if u == 0 {
		goto D
	}
	K = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if K != d {
		u = K
		goto C
	}
	g = G
	goto b
u:
	s = r + 16
	t = H + -1
E:
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	J = base.B2i32(I == d)
	if I == d {
		g = J
		goto b
	}
	if t != 0 {
		s = s + 4
		t = t + -1
		goto E
	}
	g = J
	goto b
D:
	aE = m.G20
	g = base.B2i32(d == aE)
	goto b
B:
	w = d + 16
	N = v
F:
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	if l1 == aF {
		goto G
	}
	O = N + -1
	if O != 0 {
		w = w + 4
		N = O
		goto F
	}
	x = 0
H:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+x<<2)))
	aG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+84))
	if -1 < aH {
		goto c
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aI&64 == 0 {
		goto c
	}
	l = 1
	if l1 == f {
		h = l
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if y == 0 {
		goto I
	}
	P = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if P < 1 {
		goto c
	}
	z = y + 16
	Q = P
J:
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if aJ == f {
		h = l
		goto d
	}
	R = Q + -1
	if R == 0 {
		goto c
	}
	z = z + 4
	Q = R
	goto J
G:
	B = 1
	goto o
d:
	B = h
	goto o
K:
	h = 0
	goto d
c:
	T = x + 1
	if T != v {
		x = T
		goto H
	}
	goto K
I:
	A = l1
L:
	if A == 0 {
		goto M
	}
	S = *(*int32)(unsafe.Add(a, uint32(A)+128))
	if S != f {
		A = S
		goto L
	}
	h = l
	goto d
M:
	aK = m.G20
	if f == aK {
		h = l
		goto d
	}
	goto c
N:
	Fn380(m, l0)
	a = m.M
	goto e
z:
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[1])))
	aS = m.Env.PyObject_GetOptionalAttr(m, c, aR, b)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i != 0 {
		goto O
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto p
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	aT = m.Env.PyErr_Occurred(m)
	a = m.M
	if aT == 0 {
		goto N
	}
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ac)
	e = ac
	goto a
O:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto P
	}
	ad = 1
Q:
	ae = 0
	o = Fn345(m, i, b|4, ad+base.B2i32(l3 != ae)|-2147483648, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < af {
		j = o
		goto h
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ag
	if ag != 0 {
		j = o
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = o
	goto h
P:
	ad = 2
	goto Q
A:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p == D {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	aV = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aW = Fn382(m, aV, b)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	al = Fn375(m, l0, k, b+28)
	a = m.M
	if k == 0 {
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < am {
		goto j
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = an
	if an != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ao)
	ap = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if al == 1 {
		e = ap
		goto a
	}
	Fn376(m, al, ap, 0)
	a = m.M
	e = ao
	goto a
y:
	Fn376(m, aq, ar, 0)
	a = m.M
	e = q
	goto a
}
func Fn580(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, G, c, H, I, J, l, K, L, N, O, n, g, P, o, Q int32
	var R, b, h, p, q, S, T, e, r, i, s, t, u, v, w, x int32
	var j, y, z, f, A, B, d, U, C, D, E, V, W, F int32
	k = 0
	G = m.G0
	c = G - 16
	m.G0 = c
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	I = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch I {
	case 0:
		goto h
	case 1:
		goto i
	default:
		F = k
	}
j:
	m.G0 = c + 16
	return F
f:
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = W
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn370(m, l0)
	a = m.M
	goto f
c:
	D = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < E {
		goto b
	}
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(V))) = E + 1
	goto b
a:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if U == 0 {
		goto b
	}
	C = m.G1
	Fn530(m)
	a = m.M
	Fn359(m, C+87853, d, C+2146)
	a = m.M
	goto b
i:
	if l2 != 0 {
		goto c
	}
	d = 843
	goto a
h:
	J = m.G5
	if l2 == J {
		goto k
	}
	l = 839
	if l2 == 0 {
		d = l
		goto a
	}
	K = m.G1
	L = m.G15
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	m.Env.PyErr_SetString(m, N, K+26685)
	a = m.M
	d = l
	goto a
k:
	O = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[2])))
	g = *(*int32)(unsafe.Add(a, uint32(H)+8))
	P = *(*int32)(unsafe.Add(a, uint32(g)+4))
	o = *(*int32)(unsafe.Add(a, uint32(P)+72))
	if o == 0 {
		goto l
	}
	Q = m.T0[o].(func(*base.Module, int32, int32) int32)(m, g, n)
	a = m.M
	b = Q
m:
	h = 843
	if b == 0 {
		d = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 1
n:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	S = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	e = m.Env.PyObject_VectorcallMethod(m, T, c+4, int32(-2147483647), q)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto d
	}
	i = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		t = i
		goto o
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		goto d
	}
	t = s
o:
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if u != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	if e == 0 {
		d = h
		goto a
	}
	v = Fn581(m, l0, e, c+12)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		goto g
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if v == 1 {
		goto p
	}
	if v != 0 {
		d = h
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto c
l:
	R = m.Env.PyObject_GetAttr(m, g, n)
	a = m.M
	b = R
	goto m
p:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < A {
		goto e
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	if B != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto f
}
func Fn1184(m *base.Module) int32 {
	a := m.M
	var B, b, o, e, j, C, D, E, F, G, p, i, H, I, J, K int32
	var L, q, f, N, O, P, Q, R, S, T, U, r, c, V, W, X int32
	var Y, Z, aa, ab, ac, ad, ae, af, ag, ah, s, d, ai, aj, ak, al int32
	var am, an, ao, ap, aq, ar, as, at, au, t, g, av, aw, ax, ay, az int32
	var aA, aB, u, h, aC, aD, aE, aF, aG, aH, aI, v, w, x, l, y int32
	var n, z, A, k int32
	var aJ int64
	B = m.G0
	b = B - 80
	m.G0 = b
	o = -1
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == 0 {
		k = o
		goto b
	}
	j = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C
	D = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	E = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[6])))
	F = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[7])))
	G = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[8])))
	p = Fn1197(m, b+28, b+32, E, F, G, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[9]))) = p
	if p == 0 {
		goto a
	}
	i = m.G1
	aJ = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aJ
	H = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = H
	I = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = I
	J = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[6])))
	K = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[12])))
	L = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[13])))
	q = Fn1197(m, b+24, b+32, J, K, L, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[14]))) = q
	if q == 0 {
		goto a
	}
	f = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N
	O = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O
	P = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = R
	S = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[6])))
	T = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[19])))
	U = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[20])))
	r = Fn1197(m, b+20, b+32, S, T, U, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[21]))) = r
	if r == 0 {
		goto a
	}
	c = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V
	W = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = W
	X = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[6])))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29])))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[30])))
	s = Fn1197(m, b+16, b+32, af, ag, ah, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[31]))) = s
	if s == 0 {
		goto a
	}
	d = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = al
	am = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = am
	an = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[6])))
	at = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[34])))
	au = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[35])))
	t = Fn1197(m, b+12, b+32, as, at, au, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[36]))) = t
	if t == 0 {
		goto a
	}
	g = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[6])))
	aA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[40])))
	aB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[41])))
	u = Fn1197(m, b+8, b+32, az, aA, aB, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[42]))) = u
	if u == 0 {
		goto a
	}
	h = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[6])))
	aH = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[45])))
	aI = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[46])))
	v = Fn1197(m, b+4, b+32, aG, aH, aI, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[47]))) = v
	if v == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		k = 0
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	l = 0
	if x == l {
		A = l
		goto c
	}
	k = l
b:
	m.G0 = b + 80
	return k
c:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	k = A
	goto b
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		k = o
		goto b
	}
	n = -1
	z = y + n
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		k = n
		goto b
	}
	A = n
	goto c
}
func Fn1593(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var X, Y, u, Z, aa, ab, v, ac, l, ad, c, w, x, ae, af, ag int32
	var y, z, ah, n, ai, d, A, B, aj, ak, al, C, D, am, o, an int32
	var e, E, F, ao, ap, aq, G, ar, as, H, p, at, I, au, av, q int32
	var f, J, K, L, N, O, r, g, P, Q, s, h, R, S, t, i int32
	var T, U, b, j, aw, V, k, W int32
	X = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch X {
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
	default:
		W = 0
	}
r:
	return W
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1328(m, l0)
	a = m.M
	W = k
	goto r
a:
	j = 0
	Fn1261(m, j)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aw == j {
		k = j
		goto b
	}
	V = m.G1
	Fn1532(m)
	a = m.M
	Fn1309(m, V+82517, b, V+1774)
	a = m.M
	k = j
	goto b
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if i == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		goto d
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = U
	if U != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	return t
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < R {
		goto f
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = S
	if S != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	return s
g:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto h
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	return r
q:
	if l2 != 0 {
		goto s
	}
	b = 700
	goto a
p:
	if l2 != 0 {
		goto t
	}
	b = 699
	goto a
o:
	if l2 != 0 {
		goto u
	}
	b = 698
	goto a
n:
	if l2 != 0 {
		goto v
	}
	b = 697
	goto a
m:
	Y = m.G5
	if l2 == Y {
		goto w
	}
	u = 695
	if l2 == 0 {
		b = u
		goto a
	}
	Z = m.G1
	aa = m.G15
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	m.Env.PyErr_SetString(m, ab, Z+26685)
	a = m.M
	b = u
	goto a
w:
	v = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[48])))
	l = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[49])))
	ad = *(*int32)(unsafe.Add(a, uint32(l)+12))
	c = m.Env.X_PyDict_GetItem_KnownHash(m, ac, l, ad)
	a = m.M
	if c == 0 {
		goto x
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		t = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = w + 1
	t = c
	goto c
x:
	x = m.Env.PyErr_Occurred(m)
	a = m.M
	if x == 0 {
		goto j
	}
	ae = m.G17
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_GivenExceptionMatches(m, x, af)
	a = m.M
	if ag != 0 {
		goto y
	}
	b = 697
	goto a
j:
	y = Fn1312(m, l)
	a = m.M
	if y != 0 {
		t = y
		goto c
	}
	b = 697
	goto a
y:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
v:
	z = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[48])))
	n = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[50])))
	ai = *(*int32)(unsafe.Add(a, uint32(n)+12))
	d = m.Env.X_PyDict_GetItem_KnownHash(m, ah, n, ai)
	a = m.M
	if d == 0 {
		goto z
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		s = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = A + 1
	s = d
	goto e
z:
	B = m.Env.PyErr_Occurred(m)
	a = m.M
	if B == 0 {
		goto k
	}
	aj = m.G17
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_GivenExceptionMatches(m, B, ak)
	a = m.M
	if al != 0 {
		goto A
	}
	b = 698
	goto a
k:
	C = Fn1312(m, n)
	a = m.M
	if C != 0 {
		s = C
		goto e
	}
	b = 698
	goto a
A:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
u:
	D = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[48])))
	o = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[51])))
	an = *(*int32)(unsafe.Add(a, uint32(o)+12))
	e = m.Env.X_PyDict_GetItem_KnownHash(m, am, o, an)
	a = m.M
	if e == 0 {
		goto B
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		r = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = E + 1
	r = e
	goto g
B:
	F = m.Env.PyErr_Occurred(m)
	a = m.M
	if F == 0 {
		goto l
	}
	ao = m.G17
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_GivenExceptionMatches(m, F, ap)
	a = m.M
	if aq != 0 {
		goto C
	}
	b = 699
	goto a
l:
	G = Fn1312(m, o)
	a = m.M
	if G != 0 {
		r = G
		goto g
	}
	b = 699
	goto a
C:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
t:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	as = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[52])))
	p = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	at = *(*int32)(unsafe.Add(a, uint32(p)+4))
	I = *(*int32)(unsafe.Add(a, uint32(at)+72))
	if I == 0 {
		goto D
	}
	au = m.T0[I].(func(*base.Module, int32, int32) int32)(m, p, H)
	a = m.M
	q = au
E:
	if q != 0 {
		goto F
	}
	b = 700
	goto a
D:
	av = m.Env.PyObject_GetAttr(m, p, H)
	a = m.M
	q = av
	goto E
F:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		goto i
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	return q
s:
	L = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < N {
		k = L
		goto b
	}
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(O))) = N + 1
	k = O
	goto b
}
func Fn1848(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, T, b, U, o, p, v, V, W, d, j, X, Y, Z, k, w int32
	var q, x, aa, r, ab, f, y, l, ac, ad, ae, z, A, B, af, ag int32
	var ah, C, c, ai, aj, s, t, D, E, F, G, e, g, H, I, J int32
	var K, L, N, O, P, h, n, Q, R, S, i int32
	var ak int64
	_, _ = Z, ae
	u = 0
	T = m.G0
	b = T - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	U = m.G1
	ak = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	if l3 == u {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto a
	}
	if o == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 18246
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 102944
	ac = m.G15
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, l+102398, b)
	a = m.M
a:
	S = m.G1
	Fn1708(m, S+18227, 440, S+2326)
	a = m.M
	i = 0
b:
	m.G0 = b + 64
	return i
i:
	n = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if n == 0 {
		i = h
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		i = h
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	if R != 0 {
		i = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	i = h
	goto b
c:
	P = m.G1
	Fn1708(m, P+18227, 441, P+2326)
	a = m.M
	h = 0
	goto i
d:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = m.G28
	if ai == aj {
		goto n
	}
	e = 0
	g = c
	H = b + 60
	I = -2147483647
o:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	J = Fn1714(m, g, H, I)
	a = m.M
	if e == 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto e
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		goto j
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	if O != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	if J != 0 {
		h = J
		goto i
	}
	goto c
p:
	B = m.Env.PyErr_Occurred(m)
	a = m.M
	if B == 0 {
		goto q
	}
	af = m.G17
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_GivenExceptionMatches(m, B, ag)
	a = m.M
	if ah == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
q:
	C = Fn1720(m, r)
	a = m.M
	if C == 0 {
		goto c
	}
	c = C
	goto d
r:
	if d == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
f:
	x = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[54])))
	r = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[55])))
	ab = *(*int32)(unsafe.Add(a, uint32(r)+12))
	f = m.Env.X_PyDict_GetItem_KnownHash(m, aa, r, ab)
	a = m.M
	if f == 0 {
		goto p
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		c = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = y + 1
	c = f
	goto d
g:
	if l2 != 1 {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < w {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = w + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	q = k
	goto f
h:
	V = m.G1
	W = Fn1806(m, l3, l1+l2<<2, b+56, b+52, l2, o, V+18246)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if W < 0 {
		goto r
	}
	if l2 != 0 {
		q = d
		goto f
	}
	if d != 0 {
		q = d
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 18246
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 102944
	X = m.G15
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, j+102398, b+32)
	a = m.M
	goto a
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < v {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = v + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	goto h
n:
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
u:
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < E {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = E + 1
v:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		goto k
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	e = t
	g = s
	H = b + 56
	I = 2
	goto o
}
func Fn2084(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ag, e, ah, l, z, c, f, A, ai, aj, ak, B, al, am, C, D int32
	var E, n, an, F, b, o, q, d, ao, ap, G, aq, r, H, s, I int32
	var J, t, u, K, L, ar, as, at, N, O, v, P, p, Q, R, j int32
	var S, T, au, av, g, U, V, aw, w, ax, ay, W, X, x, h, i int32
	var Y, Z, aa, ab, ac, ad, y, az, ae, k, af int32
	_ = ak
	ag = m.G0
	e = ag - 16
	m.G0 = e
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if ah != 0 {
		af = 0
		goto o
	}
	if l2 == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = 0
	c = m.Env.PyList_New(m, z)
	a = m.M
	if c == z {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if f != 0 {
		goto p
	}
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(e))) = A + 95682
	ai = m.G43
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, A+7274, e)
	a = m.M
	x = 0
g:
	h = x
	i = 0
d:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto h
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	if h == 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aa {
		goto e
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	if ab != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
e:
	if i == 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a:
	y = 0
	az = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if az == y {
		k = y
		goto b
	}
	ae = m.G1
	Fn2086(m)
	a = m.M
	Fn1902(m, ae+26275, 315, ae+1577)
	a = m.M
	k = y
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1915(m, l0)
	a = m.M
	af = k
o:
	m.G0 = e + 16
	return af
p:
	B = *(*int32)(unsafe.Add(a, uint32(f)+4))
	al = m.G12
	if B == al {
		goto q
	}
	am = m.G29
	if B != am {
		goto r
	}
q:
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if C <= 1073741823 {
		goto s
	}
	b = f
	o = 0
	q = 0
i:
	d = q
j:
	if o != 0 {
		goto t
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ap = m.G12
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ao != ap {
		goto u
	}
	if G <= d {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	r = *(*int32)(unsafe.Add(a, uint32(aq+d<<2)))
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	if H < 1073741824 {
		J = H
		t = r
		goto k
	}
	u = r
l:
	v = d + 1
	P = u
v:
	p = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = P
	if p == 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Q {
		goto f
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = R
	if R != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	j = *(*int32)(unsafe.Add(a, uint32(l)+12))
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = S + 1
w:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = T
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
	g = m.Env.PyObject_VectorcallMethod(m, av, e+8, int32(-2147483647), T)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		goto m
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	if V != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	if g == 0 {
		x = b
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aw <= w {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w + 1
	ax = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(ax+w<<2))) = g
	d = v
	goto j
r:
	E = 0
	n = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if n != 0 {
		goto y
	}
	h = 0
	i = E
	goto d
s:
	*(*int32)(unsafe.Add(a, uint32(f))) = C + 1
	D = 0
	b = f
	o = D
	q = D
	goto i
y:
	an = *(*int32)(unsafe.Add(a, uint32(n)+4))
	F = *(*int32)(unsafe.Add(a, uint32(an)+112))
	if F == 0 {
		h = n
		i = E
		goto d
	}
	b = n
	o = F
	q = -1
	goto i
c:
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < N {
		k = c
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	if O != 0 {
		k = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	k = c
	goto b
t:
	K = m.T0[o].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if K != 0 {
		v = d
		P = K
		goto v
	}
	L = m.Env.PyErr_Occurred(m)
	a = m.M
	if L == 0 {
		goto c
	}
	ar = m.G30
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = Fn1927(m, L, as)
	a = m.M
	if at == 0 {
		x = b
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(t))) = J + 1
	u = t
	goto l
u:
	if G <= d {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(b+16+d<<2)))
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < I {
		u = s
		goto l
	}
	J = I
	t = s
	goto k
x:
	ay = m.Env.PyList_Append(m, c, g)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if ay != 0 {
		h = b
		i = g
		goto d
	}
	d = v
	goto j
}
func Fn2143(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, b, y, U, i, z, p, A, q, B, r, V, W, s, C, t int32
	var D, j, X, Y, Z, u, aa, ab, E, v, w, F, ac, G, H, x int32
	var c, d, ad, ae, af, ag, I, e, f, k, J, K, L, N, g, l int32
	var ah, ai, aj, n, O, P, o, Q, R, S, h int32
	var ak int64
	_, _ = Z, aj
	T = m.G0
	b = T - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	ak = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	if l3 == 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto c
	}
	if i == 0 {
		goto h
	}
	z = l1 + l2<<2
	switch l2 {
	case 0:
		goto k
	case 1:
		goto i
	case 2:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 18279
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 21592
	X = m.G15
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, j+102398, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Q {
		goto f
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = R
	if R != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	S = m.G1
	Fn1902(m, S+18261, 760, S+1577)
	a = m.M
	h = 0
e:
	m.G0 = b + 80
	return h
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < O {
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = P
	if P != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 18279
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 21592
	ah = m.G15
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, l+102398, b+32)
	a = m.M
	goto c
n:
	g = c + 2
	goto a
o:
	g = c + 3
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	k = Fn2144(m, e, f)
	a = m.M
	if e == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto g
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if f == 0 {
		h = k
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		h = k
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N != 0 {
		h = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = k
	goto e
j:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto p
	}
	v = l2
	w = b + 72 + l2<<2
	F = E
q:
	ac = *(*int32)(unsafe.Add(a, uint32(w)))
	if ac == 0 {
		g = v
		goto a
	}
	G = v + 1
	H = F + -1
	if H != 0 {
		v = G
		w = w + 4
		F = H
		goto q
	}
	x = G
p:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = x
	d = b + 72 + x<<2
r:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if ad == 0 {
		g = c
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ae != 0 {
		goto s
	}
	g = c + 1
	goto a
k:
	u = 0
	aa = m.G1
	ab = Fn2040(m, l3, z, b+56, u, b+72, l2, i, aa+18279, u)
	a = m.M
	if ab < u {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto b
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < B {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	r = 0
	V = m.G1
	W = Fn2040(m, l3, z, b+56, r, b+72, l2, i, V+18279, r)
	a = m.M
	if W < r {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto i
s:
	af = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if af == 0 {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ag == 0 {
		goto o
	}
	I = c + 4
	if I != 2 {
		c = I
		d = d + 16
		goto r
	}
	goto b
	goto b
}
func Fn3820(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, R, u, S, T, n, v, U, w, x, V, y, z, W, g, o int32
	var A, p, B, C, D, E, h, F, q, r, s, X, Y, t, G, Z int32
	var aa, ab, ac, ad, H, I, ae, af, J, ag, ah, ai, aj, ak, K, al int32
	var am, an, ao, c, ap, aq, ar, as, at, j, L, N, au, av, i, O int32
	var k, d, aw, ax, ay, az, aA, l, P, Q, b int32
	var aB, aC, e float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = m.G22
	if f != R {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = m.G22
	if u != S {
		goto j
	}
	aB = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aC = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_ge(aB, aC) != 0 {
		return 1
	}
c:
	return 0
a:
	return b
f:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(5))
	a = m.M
	if d != 0 {
		goto k
	}
	return -1
d:
	return int32(uint32(k^-1) >> 31)
e:
	if i != 0 {
		goto l
	}
	return 1
m:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	av = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = au - av
	goto e
b:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(5))
	a = m.M
	if c != 0 {
		goto n
	}
	return -1
i:
	V = m.G25
	if f != V {
		goto o
	}
	y = 1
	if l0 == l1 {
		b = y
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = m.G25
	if z != W {
		goto p
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g != o {
		goto q
	}
	h = int32(uint32(g) >> 3)
r:
	if h == 0 {
		b = y
		goto a
	}
	if h == 1 {
		goto m
	}
	F = h<<2 + 8
	q = l0 + F
	r = l1 + F
	s = h
s:
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	t = X - Y
	if uint32(s) < 2 {
		i = t
		goto e
	}
	G = -4
	if t == 0 {
		q = q + G
		r = r + G
		s = s + -1
		goto s
	}
	i = t
	goto e
j:
	T = m.G25
	if u != T {
		goto b
	}
	e = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(n) {
		goto t
	}
	v = 1
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_ge(e, base.F64_convert_i32_s(U*(v-n&3))) != 0 {
		b = v
		goto a
	}
	goto c
t:
	if uint64(base.I64_reinterpret_f64(e)<<1) < 18437736874454810624 {
		goto u
	}
	if base.F64_ge(e, float64(0)) == 0 {
		goto c
	}
	return 1
u:
	w = n & 3
	if base.F64_ge(e, float64(0)) == 0 {
		goto v
	}
	x = 1
	if uint32(x) < uint32(w) {
		b = x
		goto a
	}
	if base.F64_lt(e, float64(1.073741824e+09)) != 0 {
		goto c
	}
	goto f
v:
	if w == 0 {
		goto c
	}
	if base.F64_gt(e, float64(-1.073741824e+09)) == 0 {
		goto f
	}
	return 1
o:
	ab = m.G11
	if f != ab {
		goto w
	}
	if l0 != l1 {
		goto x
	}
	return 1
p:
	Z = m.G22
	if z != Z {
		goto b
	}
	aa = Fn3821(m, l0, l1)
	a = m.M
	return aa
q:
	A = 3
	p = g & A
	B = o & A
	if !(uint32(p) <= uint32(B)) {
		k = -1
		goto d
	}
	if !(uint32(B) <= uint32(p)) {
		k = 1
		goto d
	}
	C = 3
	D = int32(uint32(g) >> (uint(C) % 32))
	E = (D - int32(uint32(o)>>(uint(C)%32))) * (1 - p)
	if E != 0 {
		k = E
		goto d
	}
	h = D
	goto r
w:
	af = m.G10
	if f != af {
		goto y
	}
	if l0 != l1 {
		goto z
	}
	return 1
x:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = m.G11
	if ac != ad {
		goto b
	}
	H = -1
	I = m.Env.PyUnicode_Compare(m, l0, l1)
	a = m.M
	if I != H {
		goto A
	}
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae != 0 {
		b = H
		goto a
	}
A:
	return int32(uint32(I^-1) >> 31)
y:
	ak = m.G26
	if f != ak {
		goto b
	}
	if l0 != l1 {
		goto B
	}
	return 1
z:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = m.G10
	if J == ag {
		ah = Fn3822(m, l0, l1)
		a = m.M
		return ah
	}
	ai = m.G26
	if J != ai {
		goto b
	}
	aj = Fn3823(m, l0, l1)
	a = m.M
	return aj
B:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = m.G26
	if K == al {
		am = Fn3824(m, l0, l1)
		a = m.M
		return am
	}
	an = m.G10
	if K != an {
		goto b
	}
	ao = Fn3825(m, l0, l1)
	a = m.M
	return ao
n:
	ap = m.G23
	if c == ap {
		goto g
	}
	aq = m.G24
	if c == aq {
		goto g
	}
	ar = m.G5
	if c != ar {
		goto C
	}
g:
	as = m.G23
	j = base.B2i32(c == as)
D:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		b = j
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		b = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = j
	goto a
C:
	at = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = at
	goto D
l:
	if g&2 != 0 {
		goto E
	}
	O = i
F:
	k = O
	goto d
E:
	O = 0 - i
	goto F
k:
	aw = m.G23
	if d == aw {
		goto h
	}
	ax = m.G24
	if d == ax {
		goto h
	}
	ay = m.G5
	if d != ay {
		goto G
	}
h:
	az = m.G23
	l = base.B2i32(d == az)
H:
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		b = l
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		b = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return l
G:
	aA = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	l = aA
	goto H
}
func Fn4203(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, X, b, p, q, e, Y, n, o, r, s, t, Z, aa, d, u int32
	var v, w, x, y, z, A, B, h, C, c, D, E, ab, ac, i, F int32
	var G, H, I, J, K, L, j, ad, ae, af, N, O, P, f, Q, R int32
	var S, T, k, ag, ah, ai, U, V, W, g int32
	var aj int64
	_, _ = af, ai
	l = 0
	X = m.G0
	b = X - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	p = 1
	if p < l2 {
		goto k
	}
	q = p
l:
	e = m.Env.PyTuple_FromArray(m, l1+4, q+-1)
	a = m.M
	if e == 0 {
		g = l
		goto b
	}
	Y = m.G1
	aj = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
	if l3 == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto a
	}
	if n == 0 {
		goto d
	}
	if l2 == 0 {
		goto m
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < r {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = r + 1
n:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
m:
	s = 1
	if l2 < s {
		goto o
	}
	t = s
p:
	Z = m.G1
	aa = Fn4171(m, l3, l1+l2<<2, b+56, b+52, t, n, Z+73147)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aa < 0 {
		goto q
	}
	if 0 < l2 {
		c = d
		goto c
	}
	u = (1 - l2) & 7
	if u == 0 {
		z = l2
		goto r
	}
	v = l2
	w = u
s:
	if d == 0 {
		goto e
	}
	x = v + 1
	y = w + -1
	if y != 0 {
		v = x
		w = y
		goto s
	}
	z = x
r:
	if uint32(l2+6) < 7 {
		c = d
		goto c
	}
	A = z + -1
t:
	if d == 0 {
		goto e
	}
	B = A + 8
	if B != 0 {
		A = B
		goto t
	}
	c = d
c:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = D + 1
u:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	i = m.Env.PyObject_VectorcallMethod(m, ac, b+56, int32(-2147483647), E)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		goto f
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	if i == 0 {
		goto v
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < H {
		goto g
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	if I != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	J = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < K {
		f = J
		goto h
	}
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(L))) = K + 1
	f = L
h:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto i
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < S {
		g = f
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	if T != 0 {
		g = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = f
b:
	m.G0 = b + 64
	return g
k:
	q = l2
	goto l
a:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		goto j
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	W = m.G1
	Fn4131(m, W+72912, 206, W+1148)
	a = m.M
	g = l
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 73147
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 102944
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, k+102398, b+32)
	a = m.M
	goto a
v:
	P = m.G1
	Fn4131(m, P+72912, 207, P+1148)
	a = m.M
	f = 0
	goto h
q:
	if d == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if O != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 73147
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 102944
	ad = m.G15
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, j+102398, b)
	a = m.M
	goto a
d:
	if l2 < 1 {
		goto w
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < C {
		c = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = C + 1
	c = h
	goto c
o:
	t = l2
	goto p
}
func Fn4220(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, R, b, S, l, n, r, T, U, e, g, V, W, X, h, s int32
	var c, Y, t, Z, u, aa, i, ab, ac, ad, v, w, ae, d, x, y int32
	var z, af, ag, j, A, o, B, C, D, E, F, ah, G, ai, H, aj int32
	var ak, al, am, I, p, J, K, L, N, f, O, P, Q, k int32
	var an int64
	_, _ = X, ad
	q = 0
	R = m.G0
	b = R - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	S = m.G1
	an = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = an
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
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 53166
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 102944
	ab = m.G15
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.Env.PyErr_Format(m, ac, i+102398, b)
	a = m.M
a:
	Q = m.G1
	Fn4131(m, Q+52754, 272, Q+1148)
	a = m.M
	k = 0
c:
	m.G0 = b + 64
	return k
g:
	x = 273
	if d == 0 {
		p = x
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = y + 1
m:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	af = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	j = m.Env.PyObject_VectorcallMethod(m, ag, b+56, int32(-2147483647), z)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto d
	}
	o = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		C = o
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < B {
		goto d
	}
	C = B
n:
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	if j == 0 {
		p = x
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < E {
		goto i
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = F
	if F != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	ah = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[63])))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = *(*int32)(unsafe.Add(a, uint32(ai)+76))
	if H == 0 {
		goto o
	}
	aj = m.G5
	ak = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, c, G, aj)
	a = m.M
	I = ak
p:
	if 0 <= I {
		goto q
	}
	p = 274
h:
	J = m.G1
	Fn4131(m, J+52754, p, J+1148)
	a = m.M
	f = 0
j:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		k = f
		goto c
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		k = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = f
	goto c
r:
	ae = m.Env.PyObject_GetAttr(m, c, t)
	a = m.M
	d = ae
	goto g
s:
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
b:
	Y = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[61])))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	u = *(*int32)(unsafe.Add(a, uint32(Z)+72))
	if u == 0 {
		goto r
	}
	aa = m.T0[u].(func(*base.Module, int32, int32) int32)(m, c, t)
	a = m.M
	d = aa
	goto g
e:
	if l2 != 1 {
		goto l
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < s {
		c = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = s + 1
	c = h
	goto b
f:
	T = m.G1
	U = Fn4171(m, l3, l1+l2<<2, b+56, b+52, l2, l, T+53166)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if U < 0 {
		goto s
	}
	if l2 != 0 {
		c = e
		goto b
	}
	if e != 0 {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 53166
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 102944
	V = m.G15
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, g+102398, b+32)
	a = m.M
	goto a
k:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < r {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = r + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	goto f
q:
	K = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < L {
		f = K
		goto j
	}
	N = m.G5
	*(*int32)(unsafe.Add(a, uint32(N))) = L + 1
	f = N
	goto j
o:
	al = m.G5
	am = m.Env.PyObject_SetAttr(m, c, G, al)
	a = m.M
	I = am
	goto p
}
func Fn4616(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, S, b, T, p, q, t, U, u, V, e, k, W, X, Y, l int32
	var v, h, w, Z, aa, r, ab, i, x, n, ac, ad, ae, y, z, A int32
	var af, ag, ah, B, d, c, C, ai, aj, ak, D, al, E, F, o, G int32
	var H, I, J, K, L, N, O, am, f, g, P, Q, R, j int32
	var an int64
	_, _, _ = Y, ae, ak
	s = 0
	S = m.G0
	b = S - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s
	T = m.G1
	an = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = an
	if l3 == s {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto a
	}
	if p == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n + 33893
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n + 102944
	ac = m.G15
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, n+102398, b+16)
	a = m.M
a:
	R = m.G1
	Fn4423(m, R+33877, 430, R+2220)
	a = m.M
	j = 0
b:
	m.G0 = b + 96
	return j
c:
	if g == 0 {
		j = f
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		j = f
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		j = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = f
	goto b
h:
	Fn4405(m, N)
	a = m.M
	Fn4405(m, L)
	a = m.M
	O = m.G1
	Fn4423(m, O+33877, 431, O+2220)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(b)+92))
	f = 0
	g = am
	goto c
i:
	L = 0
	N = K
	goto h
j:
	K = 0
	goto i
d:
	c = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if c != 0 {
		goto n
	}
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 34678
	ai = m.G18
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, C+55644, b)
	a = m.M
	K = d
	goto i
o:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A == 0 {
		goto p
	}
	af = m.G17
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_GivenExceptionMatches(m, A, ag)
	a = m.M
	if ah == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
p:
	B = Fn4447(m, r)
	a = m.M
	if B == 0 {
		goto j
	}
	d = B
	goto d
q:
	if e == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
e:
	w = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aa = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[65])))
	r = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[66])))
	ab = *(*int32)(unsafe.Add(a, uint32(r)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aa, r, ab)
	a = m.M
	if i == 0 {
		goto o
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < x {
		d = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = x + 1
	d = i
	goto d
f:
	if l2 != 1 {
		goto m
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < v {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = v + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	h = l
	goto e
g:
	U = m.G1
	u = 0
	V = Fn4566(m, l3, l1+l2<<2, b+80, b+92, l2, p, U+33893, u)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if V < u {
		goto q
	}
	if l2 != 0 {
		h = e
		goto e
	}
	if e != 0 {
		h = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k + 33893
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k + 102944
	W = m.G15
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = m.Env.PyErr_Format(m, X, k+102398, b+48)
	a = m.M
	goto a
l:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < t {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = t + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = q
	goto g
n:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = D + 1
t:
	al = m.Env.PyObject_GetOptionalAttr(m, d, h, b+80)
	a = m.M
	if al != 0 {
		goto u
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = E + 1
v:
	o = c
w:
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < G {
		goto k
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		f = o
		g = h
		goto c
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		f = o
		g = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = o
	g = h
	goto c
u:
	F = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if F == 0 {
		L = c
		N = d
		goto h
	}
	o = F
	goto w
}
func Fn4644(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, b, w, U, i, x, p, y, q, z, V, A, W, r, B, s int32
	var C, j, X, Y, Z, aa, D, ab, E, t, u, F, ac, G, H, v int32
	var c, d, ad, ae, af, ag, I, e, f, k, J, K, L, N, g, l int32
	var ah, ai, aj, n, O, P, o, Q, R, S, h int32
	var ak int64
	_, _ = Z, aj
	T = m.G0
	b = T - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	ak = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	if l3 == 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto c
	}
	if i == 0 {
		goto h
	}
	x = l1 + l2<<2
	switch l2 {
	case 0:
		goto k
	case 1:
		goto i
	case 2:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 34928
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 21592
	X = m.G15
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, j+102398, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Q {
		goto f
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = R
	if R != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	S = m.G1
	Fn4423(m, S+34921, 733, S+2220)
	a = m.M
	h = 0
e:
	m.G0 = b + 80
	return h
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < O {
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = P
	if P != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 34928
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 21592
	ah = m.G15
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, l+102398, b+32)
	a = m.M
	goto c
n:
	g = c + 2
	goto a
o:
	g = c + 3
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	k = Fn4645(m, e, f)
	a = m.M
	if e == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto g
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if f == 0 {
		h = k
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		h = k
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N != 0 {
		h = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = k
	goto e
j:
	E = (2 - l2) & 3
	if E == 0 {
		v = l2
		goto p
	}
	t = l2
	u = b + 72 + l2<<2
	F = E
q:
	ac = *(*int32)(unsafe.Add(a, uint32(u)))
	if ac == 0 {
		g = t
		goto a
	}
	G = t + 1
	H = F + -1
	if H != 0 {
		t = G
		u = u + 4
		F = H
		goto q
	}
	v = G
p:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = v
	d = b + 72 + v<<2
r:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if ad == 0 {
		g = c
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ae != 0 {
		goto s
	}
	g = c + 1
	goto a
k:
	aa = m.G1
	D = 0
	ab = Fn4566(m, l3, x, b+56, b+72, l2, i, aa+34928, D)
	a = m.M
	if ab < D {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto b
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	V = m.G1
	A = 0
	W = Fn4566(m, l3, x, b+56, b+72, l2, i, V+34928, A)
	a = m.M
	if W < A {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto i
s:
	af = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if af == 0 {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ag == 0 {
		goto o
	}
	I = c + 4
	if I != 2 {
		c = I
		d = d + 16
		goto r
	}
	goto b
	goto b
}
func Fn4692(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var I, c, h, J, d, K, L, N, i, O, j, k, P, Q, R, S int32
	var l, n, T, o, p, U, q, V, r, W, s, X, Y, Z, aa, ab int32
	var ac, ad, ae, af, ag, e, ah, t, u, ai, v, w, aj, ak, al, x int32
	var am, y, z, an, ao, A, ap, aq, B, C, ar, D, as, E, at, F int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, b int32
	var aF, aG, G, f, aH, H, g, aI float64
	_, _ = af, aC
	I = m.G0
	c = I - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = m.G22
	if h != J {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = m.G22
	if d != K {
		goto j
	}
	aF = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aG = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	L = m.Env.PyFloat_FromDouble(m, base.F64_sub(aF, aG))
	a = m.M
	b = L
a:
	m.G0 = c + 32
	return b
i:
	ag = m.G25
	if h != ag {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = m.G25
	if e != ah {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto m
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(u) {
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	v = ai * (1 - u&3)
	if v != 0 {
		goto n
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if w <= 1073741823 {
		goto o
	}
	b = l0
	goto a
j:
	N = m.G25
	if d != N {
		goto p
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(i) {
		goto q
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = O * (1 - i&3)
	if j != 0 {
		goto r
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k <= 1073741823 {
		goto s
	}
	b = l0
	goto a
p:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if R&1 == 0 {
		goto d
	}
	S = m.G22
	l = *(*int32)(unsafe.Add(a, uint32(S)+48))
	if l == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if n == 0 {
		goto d
	}
	T = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = T
	goto a
e:
	aH = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	Q = m.Env.PyFloat_FromDouble(m, base.F64_sub(aH, f))
	a = m.M
	b = Q
	goto a
r:
	f = base.F64_convert_i32_s(j)
	goto e
q:
	G = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(G, float64(-1)) != 0 {
		f = G
		goto e
	}
	P = m.Env.PyErr_Occurred(m)
	a = m.M
	if P == 0 {
		f = float64(-1)
		goto e
	}
	b = 0
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
d:
	o = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if o == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if p == 0 {
		goto b
	}
	U = m.G42
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if U != q {
		b = q
		goto a
	}
	V = m.G42
	r = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < r {
		goto b
	}
	W = m.G42
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = s
	if s != 0 {
		goto b
	}
	X = m.G42
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 45
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Z
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	ad = m.G15
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, ac+102789, c)
	a = m.M
	b = 0
	goto a
f:
	aI = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aE = m.Env.PyFloat_FromDouble(m, base.F64_sub(g, aI))
	a = m.M
	b = aE
	goto a
k:
	aD = m.Env.PyNumber_Subtract(m, l0, l1)
	a = m.M
	b = aD
	goto a
g:
	B = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if B == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if C == 0 {
		goto c
	}
	ar = m.G42
	D = m.T0[C].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if ar != D {
		b = D
		goto a
	}
	as = m.G42
	E = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < E {
		goto c
	}
	at = m.G42
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = F
	if F != 0 {
		goto c
	}
	au = m.G42
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 45
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ay
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aw
	az = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	aA = m.G15
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, az+102789, c+16)
	a = m.M
	b = 0
	goto a
l:
	ao = m.G22
	if e != ao {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(A) {
		goto t
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = base.F64_convert_i32_s(ap * (1 - A&3))
	goto f
h:
	am = m.G25
	y = *(*int32)(unsafe.Add(a, uint32(am)+48))
	if y == 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if z == 0 {
		goto g
	}
	an = m.T0[z].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = an
	goto a
m:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if al&1 == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if x <= 1073741823 {
		goto u
	}
	b = l0
	goto a
n:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ak = m.Env.PyLong_FromSsize_t(m, aj*(1-t&3)-v)
	a = m.M
	b = ak
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = w + 1
	b = l0
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(l0))) = x + 1
	b = l0
	goto a
t:
	H = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	if base.F64_ne(H, float64(-1)) != 0 {
		g = H
		goto f
	}
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq == 0 {
		g = float64(-1)
		goto f
	}
	b = 0
	goto a
}
func Fn5001(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, U, b, V, p, q, v, W, X, e, i, Y, Z, aa, j, w int32
	var d, ab, x, ac, y, ad, k, ae, af, ag, z, A, ah, c, B, C int32
	var ai, aj, ak, al, D, E, F, G, r, am, an, l, ao, ap, h, n int32
	var H, I, aq, J, ar, K, as, at, s, L, f, g, N, O, P, Q int32
	var o, R, S, T, t int32
	var au int64
	_, _ = aa, ag
	u = 0
	U = m.G0
	b = U - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	V = m.G1
	au = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = au
	if l3 == u {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto a
	}
	if p == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 60174
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 102944
	ae = m.G15
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, k+102398, b)
	a = m.M
a:
	T = m.G1
	Fn4841(m, T+60158, 763, T+890)
	a = m.M
	t = 0
f:
	m.G0 = b + 64
	return t
g:
	B = 766
	C = 0
	if c == C {
		L = B
		goto h
	}
	ai = m.G23
	if c == ai {
		goto i
	}
	aj = m.G24
	if c == aj {
		goto i
	}
	ak = m.G5
	if c != ak {
		goto n
	}
i:
	al = m.G23
	E = base.B2i32(c == al)
o:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		goto j
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if E == 0 {
		goto p
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = an
	l = 767
	ao = m.G35
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	h = Fn4847(m, ap, b+60, -2147483647)
	a = m.M
	if h == r {
		f = r
		g = l
		goto b
	}
	n = 0
	Fn4940(m, h, n)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < H {
		f = n
		g = l
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	if I != 0 {
		f = n
		g = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	f = n
	g = l
b:
	Fn4827(m, f)
	a = m.M
	N = m.G1
	Fn4841(m, N+60158, g, N+890)
	a = m.M
	O = 0
	P = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if P == O {
		t = C
		goto f
	}
	Q = O
	o = P
q:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	t = Q
	goto f
r:
	ah = m.Env.PyObject_GetAttr(m, d, x)
	a = m.M
	c = ah
	goto g
s:
	if e == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
c:
	ab = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[70])))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+4))
	y = *(*int32)(unsafe.Add(a, uint32(ac)+72))
	if y == 0 {
		goto r
	}
	ad = m.T0[y].(func(*base.Module, int32, int32) int32)(m, d, x)
	a = m.M
	c = ad
	goto g
d:
	if l2 != 1 {
		goto m
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < w {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = w + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j
	d = j
	goto c
e:
	W = m.G1
	X = Fn4920(m, l3, l1+l2<<2, b+56, b+52, l2, p, W+60174)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if X < 0 {
		goto s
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
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 60174
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 102944
	Y = m.G15
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, i+102398, b+32)
	a = m.M
	goto a
l:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < v {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = v + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	goto e
h:
	f = 0
	g = L
	goto b
n:
	D = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if D < 0 {
		f = c
		g = B
		goto b
	}
	E = D
	goto o
p:
	aq = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[71])))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+4))
	K = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if K == 0 {
		goto v
	}
	as = m.T0[K].(func(*base.Module, int32, int32) int32)(m, d, J)
	a = m.M
	s = as
w:
	if s != 0 {
		Q = s
		o = d
		goto q
	}
	L = 768
	goto h
v:
	at = m.Env.PyObject_GetAttr(m, d, J)
	a = m.M
	s = at
	goto w
}
func Fn5002(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, U, b, V, p, q, v, W, X, e, i, Y, Z, aa, j, w int32
	var d, ab, x, ac, y, ad, k, ae, af, ag, z, A, ah, c, B, C int32
	var ai, aj, ak, al, D, E, F, G, r, am, an, l, ao, ap, h, n int32
	var H, I, aq, J, ar, K, as, at, s, L, f, g, N, O, P, Q int32
	var o, R, S, T, t int32
	var au int64
	_, _ = aa, ag
	u = 0
	U = m.G0
	b = U - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	V = m.G1
	au = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = au
	if l3 == u {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto a
	}
	if p == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 59751
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 102944
	ae = m.G15
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, k+102398, b)
	a = m.M
a:
	T = m.G1
	Fn4841(m, T+59735, 770, T+890)
	a = m.M
	t = 0
f:
	m.G0 = b + 64
	return t
g:
	B = 773
	C = 0
	if c == C {
		L = B
		goto h
	}
	ai = m.G23
	if c == ai {
		goto i
	}
	aj = m.G24
	if c == aj {
		goto i
	}
	ak = m.G5
	if c != ak {
		goto n
	}
i:
	al = m.G23
	E = base.B2i32(c == al)
o:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		goto j
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if E == 0 {
		goto p
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = an
	l = 774
	ao = m.G35
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	h = Fn4847(m, ap, b+60, -2147483647)
	a = m.M
	if h == r {
		f = r
		g = l
		goto b
	}
	n = 0
	Fn4940(m, h, n)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < H {
		f = n
		g = l
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	if I != 0 {
		f = n
		g = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	f = n
	g = l
b:
	Fn4827(m, f)
	a = m.M
	N = m.G1
	Fn4841(m, N+59735, g, N+890)
	a = m.M
	O = 0
	P = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if P == O {
		t = C
		goto f
	}
	Q = O
	o = P
q:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	t = Q
	goto f
r:
	ah = m.Env.PyObject_GetAttr(m, d, x)
	a = m.M
	c = ah
	goto g
s:
	if e == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
c:
	ab = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[70])))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+4))
	y = *(*int32)(unsafe.Add(a, uint32(ac)+72))
	if y == 0 {
		goto r
	}
	ad = m.T0[y].(func(*base.Module, int32, int32) int32)(m, d, x)
	a = m.M
	c = ad
	goto g
d:
	if l2 != 1 {
		goto m
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < w {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = w + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j
	d = j
	goto c
e:
	W = m.G1
	X = Fn4920(m, l3, l1+l2<<2, b+56, b+52, l2, p, W+59751)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if X < 0 {
		goto s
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
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 59751
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 102944
	Y = m.G15
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, i+102398, b+32)
	a = m.M
	goto a
l:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < v {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = v + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	goto e
h:
	f = 0
	g = L
	goto b
n:
	D = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if D < 0 {
		f = c
		g = B
		goto b
	}
	E = D
	goto o
p:
	aq = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[73])))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+4))
	K = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if K == 0 {
		goto v
	}
	as = m.T0[K].(func(*base.Module, int32, int32) int32)(m, d, J)
	a = m.M
	s = as
w:
	if s != 0 {
		Q = s
		o = d
		goto q
	}
	L = 775
	goto h
v:
	at = m.Env.PyObject_GetAttr(m, d, J)
	a = m.M
	s = at
	goto w
}
func Fn5004(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, Q, b, R, l, n, r, S, T, e, f, U, V, W, g, s int32
	var c, t, u, X, Y, h, v, w, i, Z, aa, ab, x, y, z, A int32
	var ac, B, ad, C, ae, af, d, D, E, F, ag, ah, G, H, o, I int32
	var J, K, p, L, j, N, O, P, k int32
	var ai int64
	_, _ = W, ab
	q = 0
	Q = m.G0
	b = Q - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	R = m.G1
	ai = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	if l3 == q {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto a
	}
	if l == 0 {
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
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 35580
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 102944
	Z = m.G15
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, i+102398, b)
	a = m.M
a:
	P = m.G1
	Fn4841(m, P+35564, 784, P+890)
	a = m.M
	k = 0
c:
	m.G0 = b + 64
	return k
h:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		k = j
		goto c
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		k = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = j
	goto c
d:
	L = m.G1
	Fn4841(m, L+35564, p, L+890)
	a = m.M
	j = 0
	goto h
m:
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < z {
		goto i
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	if A != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	ac = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[75])))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = *(*int32)(unsafe.Add(a, uint32(ad)+72))
	if C == 0 {
		goto n
	}
	ae = m.T0[C].(func(*base.Module, int32, int32) int32)(m, c, B)
	a = m.M
	d = ae
o:
	D = 788
	if d == 0 {
		p = D
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = E + 1
p:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	ag = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	G = m.Env.PyObject_VectorcallMethod(m, ah, b+56, int32(-2147483647), F)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		goto e
	}
	o = H + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		J = o
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto e
	}
	J = I
q:
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	if G != 0 {
		j = G
		goto h
	}
	p = D
	goto d
r:
	if e == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
b:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = t + 1
s:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	X = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	h = m.Env.PyObject_VectorcallMethod(m, Y, b+56, int32(-2147483647), u)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto j
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if h != 0 {
		goto m
	}
	p = 787
	goto d
f:
	if l2 != 1 {
		goto l
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < s {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = s + 1
	c = g
	goto b
g:
	S = m.G1
	T = Fn4920(m, l3, l1+l2<<2, b+56, b+52, l2, l, S+35580)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if T < 0 {
		goto r
	}
	if l2 != 0 {
		c = e
		goto b
	}
	if e != 0 {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 35580
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 102944
	U = m.G15
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, f+102398, b+32)
	a = m.M
	goto a
k:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < r {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = r + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	goto g
n:
	af = m.Env.PyObject_GetAttr(m, c, B)
	a = m.M
	d = af
	goto o
}
func Fn5221(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, W, b, X, r, s, v, Y, Z, e, k, aa, ab, ac, l, w int32
	var f, x, n, y, ad, z, A, g, ae, o, af, ag, ah, B, C, ai int32
	var D, E, F, G, H, c, t, I, J, aj, h, ak, al, am, an, ao int32
	var p, K, L, i, N, O, P, Q, R, S, d, q, T, U, j int32
	var ap, V int64
	_, _, _ = ac, ae, ah
	u = 0
	W = m.G0
	b = W - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	X = m.G1
	ap = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ap
	if l3 == u {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto a
	}
	if r == 0 {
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
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 32831
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 102944
	af = m.G15
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, o+102398, b)
	a = m.M
a:
	H = m.G1
	Fn5097(m, H+32761, 34, H+1834)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		j = d
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < T {
		j = d
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = U
	if U != 0 {
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = d
	goto c
h:
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	d = R
	goto b
d:
	N = m.G1
	Fn5097(m, N+32761, 34, N+1834)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		d = 0
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	Q = 0
	if P != 0 {
		d = Q
		goto b
	}
	R = Q
	S = i
	goto h
i:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < I {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = I + 1
m:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = J + 1
n:
	aj = m.G2
	h = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[80])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[81])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[82])))
	an = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[83])))
	ao = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[84])))
	p = Fn5217(m, ak, aj+2710, al, c, am, an, ao)
	a = m.M
	if p == 0 {
		i = c
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		d = p
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L == 0 {
		R = p
		S = c
		goto h
	}
	d = p
	goto b
j:
	ai = *(*int32)(unsafe.Add(a, uint32(n)+152))
	D = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if D != 0 {
		c = D
		goto i
	}
	E = m.G5
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < F {
		i = E
		goto d
	}
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(G))) = F + 1
	i = G
	goto d
o:
	if e == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
e:
	x = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[78])))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[79])))
	if y < 1 {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ad != 16 {
		goto j
	}
	z = m.G1
	A = y + -1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[79]))) = A
	g = *(*int32)(unsafe.Add(a, uint32(z+908580+A<<2)+560))
	V = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(g))) = V
	ae = m.Env.PyObject_Init(m, g, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
	goto i
f:
	if l2 != 1 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	f = l
	goto e
g:
	Y = m.G1
	Z = Fn5204(m, l3, l1+l2<<2, b+64, b+76, l2, r, Y+32831)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z < 0 {
		goto o
	}
	if l2 != 0 {
		f = e
		goto e
	}
	if e != 0 {
		f = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 32831
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 102944
	aa = m.G15
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, k+102398, b+32)
	a = m.M
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < v {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = v + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto g
}
func Fn5320(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ab, b, B, ac, ad, ae, g, af, ag, ah, ai, aj, C, D, ak, al int32
	var am, an, ao, ap, aq, ar, as, at, E, F, au, av, aw, l, j, ax int32
	var ay, az, G, H, o, aA, aB, aC, aD, aE, aF, aG, aH, I, aI, k int32
	var aJ, aK, aL, J, K, L, h, aM, aN, aO, aP, aQ, aR, N, O, P int32
	var Q, aS, aT, aU, aV, q, aW, aX, c, i, aY, f, aZ, a0, a1, n int32
	var r, s, R, S, t, u, T, v, a2, w, U, a3, V, x, W, y int32
	var z, X, Y, A, Z, a4, e, p, a5, a6, aa, a7, a8, a9, d int32
	_ = am
	ab = m.G0
	b = ab - 32
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if B != 2 {
		goto j
	}
	ac = m.G1
	ad = m.G6
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.Env.PyErr_SetString(m, ae, ac+102553)
	a = m.M
	d = 0
a:
	m.G0 = b + 32
	return d
j:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	af = *(*int32)(unsafe.Add(a, uint32(g)+56))
	if af == -1 {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
		ag = m.G30
		ah = *(*int32)(unsafe.Add(a, uint32(ag)))
		m.Env.PyErr_SetNone(m, ah)
		a = m.M
		d = 0
		goto a
	}
	if B != 0 {
		goto k
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(g)+70)))
	if ai == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	C = m.G1
	if aj != 0 {
		goto m
	}
	D = 51970
n:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C + D
	ak = m.G6
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, C+46093, b+16)
	a = m.M
	d = 0
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	q = 0
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aW)+70)) = uint8(q)
	aX = m.G75
	c = m.Env.PyErr_Occurred(m)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = m.G40
	if c == i {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(aY)))
	if c == f {
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+84))
	if -1 < a0 {
		goto h
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if a1&64 == 0 {
		goto h
	}
	if i == 0 {
		goto o
	}
	n = 1
	if c == i {
		e = n
		goto b
	}
	if c == f {
		e = n
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if r != 0 {
		goto p
	}
	s = c
q:
	if s == 0 {
		goto r
	}
	R = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if R != i {
		s = R
		goto q
	}
	e = n
b:
	p = e
g:
	aa = p
s:
	if aa != 0 {
		goto d
	}
	d = 0
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	Q = 0
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aS)+70)) = uint8(Q)
	aT = m.G1
	aU = m.G6
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	m.Env.PyErr_SetString(m, aV, aT+8101)
	a = m.M
	d = Q
	goto a
i:
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	aI = Fn5265(m, g, l1, b+28)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+28))
	switch aI {
	case 0:
		goto t
	case 1:
		h = k
		goto u
	default:
	}
e:
	h = 0
u:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aM == 0 {
		goto v
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aO = Fn5291(m, aN, h, l2)
	a = m.M
	d = aO
	goto a
l:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(g)+69)))
	if an == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	ao = m.G75
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	m.Env.PyErr_SetNone(m, ap)
	a = m.M
	d = 0
	goto a
m:
	D = 3857
	goto n
w:
	aq = m.G5
	if l1 != aq {
		ar = m.G1
		as = m.G6
		at = *(*int32)(unsafe.Add(a, uint32(as)))
		m.Env.PyErr_SetString(m, at, ar+56199)
		a = m.M
		d = 0
		goto a
	}
	E = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+70)) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if F != 0 {
		goto x
	}
	au = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+69)) = uint8(au)
	av = m.G40
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	l = 0
	j = Fn5274(m, g, aw, l, l, l, l)
	a = m.M
	if j == l {
		goto f
	}
	ax = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(j)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[85])))
	if ay != az {
		d = j
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		goto c
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	if H == 0 {
		P = j
		goto i
	}
	goto c
x:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	aB = m.Env.PyArg_UnpackTuple(m, F, aA+3857, int32(1), int32(3), b)
	a = m.M
	if aB == o {
		d = o
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aG = Fn5274(m, g, aC, aD, aE, aF, 0)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	I = Fn5291(m, aH, aG, l2)
	a = m.M
	if I != 0 {
		d = I
		goto a
	}
	goto f
t:
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[86])))
	J = 0
	Fn5272(m, k, base.B2i32(aK == aL), J)
	a = m.M
	if k == J {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < K {
		goto e
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	if L != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto e
v:
	if h == 0 {
		goto f
	}
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[85])))
	if aQ != aR {
		d = h
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		goto c
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	if O != 0 {
		goto c
	}
	P = h
	goto i
d:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if a7 != 0 {
		d = q
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	a8 = m.G30
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	m.Env.PyErr_SetNone(m, a9)
	a = m.M
	d = q
	goto a
h:
	a5 = m.Env.PyErr_GivenExceptionMatches(m, c, i)
	a = m.M
	if a5 != 0 {
		goto d
	}
	a6 = m.Env.PyErr_GivenExceptionMatches(m, c, f)
	a = m.M
	aa = a6
	goto s
o:
	V = 1
	if c == f {
		e = V
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if x == 0 {
		goto y
	}
	W = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if 1 <= W {
		goto z
	}
	p = 0
	goto g
r:
	a2 = m.G20
	if i == a2 {
		e = n
		goto b
	}
	w = c
A:
	if w == 0 {
		goto B
	}
	U = *(*int32)(unsafe.Add(a, uint32(w)+128))
	if U != f {
		w = U
		goto A
	}
	e = n
	goto b
p:
	S = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if !(1 <= S) {
		p = 0
		goto g
	}
	t = r + 16
	u = S + -1
C:
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	v = base.B2i32(T == i) | base.B2i32(T == f)
	if v != 0 {
		e = v
		goto b
	}
	if u != 0 {
		t = t + 4
		u = u + -1
		goto C
	}
	e = v
	goto b
B:
	a3 = m.G20
	p = base.B2i32(f == a3)
	goto g
y:
	A = c
D:
	if A == 0 {
		goto E
	}
	Z = *(*int32)(unsafe.Add(a, uint32(A)+128))
	if Z != f {
		A = Z
		goto D
	}
	e = V
	goto b
z:
	y = x + 16
	z = W + -1
F:
	X = *(*int32)(unsafe.Add(a, uint32(y)))
	Y = base.B2i32(X == f)
	if X == f {
		e = Y
		goto b
	}
	if z != 0 {
		y = y + 4
		z = z + -1
		goto F
	}
	e = Y
	goto b
E:
	a4 = m.G20
	e = base.B2i32(f == a4)
	goto b
}
func Fn5742(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, b, v, S, g, w, o, x, p, y, T, U, q, z, r, A int32
	var h, V, W, X, Y, Z, B, s, t, C, aa, D, E, u, d, e int32
	var ab, ac, ad, ae, F, c, G, i, H, I, J, K, f, j, af, ag int32
	var ah, k, L, N, l, O, P, Q, n int32
	var ai int64
	_, _ = X, ah
	R = m.G0
	b = R - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	v = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	ai = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	if l3 == 0 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto c
	}
	if g == 0 {
		goto h
	}
	w = l1 + l2<<2
	switch l2 {
	case 0:
		goto k
	case 1:
		goto i
	case 2:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 6313
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 21592
	V = m.G15
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, h+102398, b)
	a = m.M
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l == 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < O {
		goto e
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	if P != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	Q = m.G1
	Fn5690(m, Q+6119, 23, Q+1117)
	a = m.M
	n = 0
f:
	m.G0 = b + 80
	return n
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if k == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 6313
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 21592
	af = m.G15
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, j+102398, b+32)
	a = m.M
	goto c
n:
	f = d + 2
	goto a
o:
	f = d + 3
	goto a
b:
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = G + 1
p:
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if i == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < H {
		goto g
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	if I != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		n = c
		goto f
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		n = c
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	n = c
	goto f
j:
	B = (2 - l2) & 3
	if B == 0 {
		u = l2
		goto q
	}
	s = l2
	t = b + 72 + l2<<2
	C = B
r:
	aa = *(*int32)(unsafe.Add(a, uint32(t)))
	if aa == 0 {
		f = s
		goto a
	}
	D = s + 1
	E = C + -1
	if E != 0 {
		s = D
		t = t + 4
		C = E
		goto r
	}
	u = D
q:
	if uint32(l2+1) < 3 {
		goto b
	}
	d = u
	e = b + 72 + u<<2
s:
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if ab == 0 {
		f = d
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ac != 0 {
		goto t
	}
	f = d + 1
	goto a
k:
	Y = m.G1
	Z = Fn5735(m, l3, w, b+56, b+72, l2, g, Y+6313)
	a = m.M
	if Z < 0 {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto b
i:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	T = m.G1
	U = Fn5735(m, l3, w, b+56, b+72, l2, g, T+6313)
	a = m.M
	if U < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	goto i
t:
	ad = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ad == 0 {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ae == 0 {
		goto o
	}
	F = d + 4
	if F != 2 {
		d = F
		e = e + 16
		goto s
	}
	goto b
	goto b
}
func Fn6012(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, V, b, W, r, s, x, t, X, Y, d, l, Z, aa, ab, n int32
	var y, g, ac, z, ad, A, ae, o, af, ag, ah, B, C, ai, e, D int32
	var E, F, aj, ak, al, am, G, an, ao, H, c, I, J, ap, aq, ar int32
	var as, K, L, u, p, v, N, O, at, au, h, P, i, j, Q, R int32
	var f, q, S, T, U, k int32
	var av int64
	_, _ = ab, ah
	w = 0
	V = m.G0
	b = V - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	W = m.G1
	av = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = av
	if l3 == w {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto a
	}
	if r == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 361
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 102944
	af = m.G15
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, o+102398, b)
	a = m.M
a:
	U = m.G1
	Fn5790(m, U+325, 460, U+1713)
	a = m.M
	k = 0
b:
	m.G0 = b + 80
	return k
g:
	D = 463
	E = 0
	if e != 0 {
		goto o
	}
	F = 0
	u = F
	p = F
	v = D
h:
	Fn5765(m, u)
	a = m.M
	N = m.G1
	Fn5790(m, N+325, v, N+1713)
	a = m.M
	if p == 0 {
		f = E
		goto c
	}
	i = E
	j = p
i:
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		f = i
		goto c
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		f = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = i
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		k = f
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < S {
		k = f
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = T
	if T != 0 {
		k = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	k = f
	goto b
p:
	ai = m.Env.PyObject_GetAttr(m, g, z)
	a = m.M
	e = ai
	goto g
q:
	if d == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
d:
	ac = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[90])))
	ad = *(*int32)(unsafe.Add(a, uint32(g)+4))
	A = *(*int32)(unsafe.Add(a, uint32(ad)+72))
	if A == 0 {
		goto p
	}
	ae = m.T0[A].(func(*base.Module, int32, int32) int32)(m, g, z)
	a = m.M
	e = ae
	goto g
e:
	if l2 != 1 {
		goto n
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < y {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = y + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	g = n
	goto d
f:
	t = 0
	X = m.G1
	Y = Fn5908(m, l3, l1+l2<<2, b+64, t, b+76, l2, r, X+361, t)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y < t {
		goto q
	}
	if l2 != 0 {
		g = d
		goto d
	}
	if d != 0 {
		g = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 361
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 102944
	Z = m.G15
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, l+102398, b+32)
	a = m.M
	goto a
m:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < x {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = x + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto f
j:
	at = m.G23
	au = m.G24
	if O != 0 {
		goto t
	}
	h = at
u:
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < P {
		i = h
		j = c
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = P + 1
	i = h
	j = c
	goto i
o:
	aj = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[91])))
	al = m.Env.PyObject_GetOptionalAttr(m, e, ak, b+64)
	a = m.M
	if al != 0 {
		goto v
	}
	am = m.G23
	G = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < G {
		goto w
	}
	an = m.G23
	*(*int32)(unsafe.Add(a, uint32(an))) = G + 1
w:
	ao = m.G23
	c = ao
x:
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < I {
		goto k
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	ap = m.G23
	if c == ap {
		goto l
	}
	aq = m.G24
	if c == aq {
		goto l
	}
	ar = m.G5
	if c != ar {
		goto y
	}
l:
	as = m.G23
	O = base.B2i32(c == as)
	goto j
v:
	H = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if H != 0 {
		c = H
		goto x
	}
	u = e
	p = 0
	v = D
	goto h
y:
	K = 0
	L = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if K <= L {
		O = L
		goto j
	}
	u = K
	p = c
	v = 464
	goto h
t:
	h = au
	goto u
}
func Fn6264(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var I, c, h, J, d, K, L, N, i, O, j, k, P, Q, R, S int32
	var l, n, T, o, p, U, q, V, r, W, s, X, Y, Z, aa, ab int32
	var ac, ad, ae, af, ag, e, ah, t, u, ai, v, w, aj, ak, al, x int32
	var am, y, z, an, ao, A, ap, aq, B, C, ar, D, as, E, at, F int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, b int32
	var aF, aG, G, f, aH, H, g, aI float64
	_, _ = af, aC
	I = m.G0
	c = I - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = m.G22
	if h != J {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = m.G22
	if d != K {
		goto j
	}
	aF = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aG = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	L = m.Env.PyFloat_FromDouble(m, base.F64_sub(aF, aG))
	a = m.M
	b = L
a:
	m.G0 = c + 32
	return b
i:
	ag = m.G25
	if h != ag {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = m.G25
	if e != ah {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto m
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(u) {
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	v = ai * (1 - u&3)
	if v != 0 {
		goto n
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if w <= 1073741823 {
		goto o
	}
	b = l0
	goto a
j:
	N = m.G25
	if d != N {
		goto p
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(i) {
		goto q
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = O * (1 - i&3)
	if j != 0 {
		goto r
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k <= 1073741823 {
		goto s
	}
	b = l0
	goto a
p:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if R&1 == 0 {
		goto d
	}
	S = m.G22
	l = *(*int32)(unsafe.Add(a, uint32(S)+48))
	if l == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if n == 0 {
		goto d
	}
	T = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = T
	goto a
e:
	aH = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	Q = m.Env.PyFloat_FromDouble(m, base.F64_sub(aH, f))
	a = m.M
	b = Q
	goto a
r:
	f = base.F64_convert_i32_s(j)
	goto e
q:
	G = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(G, float64(-1)) != 0 {
		f = G
		goto e
	}
	P = m.Env.PyErr_Occurred(m)
	a = m.M
	if P == 0 {
		f = float64(-1)
		goto e
	}
	b = 0
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
d:
	o = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if o == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if p == 0 {
		goto b
	}
	U = m.G42
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if U != q {
		b = q
		goto a
	}
	V = m.G42
	r = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < r {
		goto b
	}
	W = m.G42
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = s
	if s != 0 {
		goto b
	}
	X = m.G42
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 45
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Z
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	ad = m.G15
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, ac+102789, c)
	a = m.M
	b = 0
	goto a
f:
	aI = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aE = m.Env.PyFloat_FromDouble(m, base.F64_sub(g, aI))
	a = m.M
	b = aE
	goto a
k:
	aD = m.Env.PyNumber_Subtract(m, l0, l1)
	a = m.M
	b = aD
	goto a
g:
	B = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if B == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if C == 0 {
		goto c
	}
	ar = m.G42
	D = m.T0[C].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if ar != D {
		b = D
		goto a
	}
	as = m.G42
	E = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < E {
		goto c
	}
	at = m.G42
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = F
	if F != 0 {
		goto c
	}
	au = m.G42
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 45
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ay
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aw
	az = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	aA = m.G15
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, az+102789, c+16)
	a = m.M
	b = 0
	goto a
l:
	ao = m.G22
	if e != ao {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(A) {
		goto t
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = base.F64_convert_i32_s(ap * (1 - A&3))
	goto f
h:
	am = m.G25
	y = *(*int32)(unsafe.Add(a, uint32(am)+48))
	if y == 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if z == 0 {
		goto g
	}
	an = m.T0[z].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = an
	goto a
m:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if al&1 == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if x <= 1073741823 {
		goto u
	}
	b = l0
	goto a
n:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ak = m.Env.PyLong_FromSsize_t(m, aj*(1-t&3)-v)
	a = m.M
	b = ak
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = w + 1
	b = l0
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(l0))) = x + 1
	b = l0
	goto a
t:
	H = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	if base.F64_ne(H, float64(-1)) != 0 {
		g = H
		goto f
	}
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq == 0 {
		g = float64(-1)
		goto f
	}
	b = 0
	goto a
}
func Fn6372(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, Z, b, aa, s, t, D, u, ab, ac, d, j, ad, ae, af, k int32
	var E, c, ag, F, ah, G, ai, l, aj, ak, al, H, I, am, g, J int32
	var K, L, an, N, ao, O, ap, aq, h, ar, P, as, Q, at, au, n int32
	var v, w, R, e, S, x, y, o, z, A, B, T, p, q, U, V int32
	var f, r, W, X, Y, i int32
	var av int64
	_, _ = af, al
	C = 0
	Z = m.G0
	b = Z - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	aa = m.G1
	av = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = av
	if l3 == C {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto a
	}
	if s == 0 {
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 87853
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 102944
	aj = m.G15
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, l+102398, b)
	a = m.M
a:
	Y = m.G1
	Fn6320(m, Y+87709, 27, Y+2851)
	a = m.M
	i = 0
b:
	m.G0 = b + 80
	return i
g:
	J = 28
	K = 0
	if g != 0 {
		goto l
	}
	L = 0
	v = L
	w = L
h:
	R = 0
	y = v
	o = R
	z = w
	A = R
	B = J
i:
	Fn6304(m, y)
	a = m.M
	Fn6304(m, z)
	a = m.M
	Fn6304(m, A)
	a = m.M
	T = m.G1
	Fn6320(m, T+87709, B, T+2851)
	a = m.M
	if o == 0 {
		f = K
		goto c
	}
	p = K
	q = o
m:
	U = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < U {
		f = p
		goto c
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = V
	if V != 0 {
		f = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	f = p
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		i = f
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < W {
		i = f
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = X
	if X != 0 {
		i = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	i = f
	goto b
n:
	am = m.Env.PyObject_GetAttr(m, c, F)
	a = m.M
	g = am
	goto g
o:
	if d == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
d:
	ag = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[93])))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	G = *(*int32)(unsafe.Add(a, uint32(ah)+72))
	if G == 0 {
		goto n
	}
	ai = m.T0[G].(func(*base.Module, int32, int32) int32)(m, c, F)
	a = m.M
	g = ai
	goto g
e:
	if l2 != 1 {
		goto k
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < E {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = E + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	c = k
	goto d
f:
	u = 0
	ab = m.G1
	ac = Fn6367(m, l3, l1+l2<<2, b+64, u, b+76, l2, s, ab+87853, u)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ac < u {
		goto o
	}
	if l2 != 0 {
		c = d
		goto d
	}
	if d != 0 {
		c = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 87853
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 102944
	ad = m.G15
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, j+102398, b+32)
	a = m.M
	goto a
j:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto f
r:
	e = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if e != 0 {
		goto s
	}
	y = g
	o = 0
	z = h
	A = n
	B = J
	goto i
l:
	an = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[94])))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O = *(*int32)(unsafe.Add(a, uint32(ao)+72))
	if O == 0 {
		goto t
	}
	ap = m.T0[O].(func(*base.Module, int32, int32) int32)(m, c, N)
	a = m.M
	h = ap
u:
	if h != 0 {
		goto v
	}
	v = g
	w = 0
	goto h
t:
	aq = m.Env.PyObject_GetAttr(m, c, N)
	a = m.M
	h = aq
	goto u
v:
	ar = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[95])))
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(as)+72))
	if Q == 0 {
		goto w
	}
	at = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, c, P)
	a = m.M
	n = at
x:
	if n != 0 {
		goto r
	}
	v = g
	w = h
	goto h
w:
	au = m.Env.PyObject_GetAttr(m, c, P)
	a = m.M
	n = au
	goto x
s:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = g
	S = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if S != 0 {
		p = S
		q = e
		goto m
	}
	x = 0
	y = x
	o = e
	z = x
	A = x
	B = 29
	goto i
}
func Fn6832(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, W, b, X, r, s, v, Y, Z, e, k, aa, ab, ac, l, w int32
	var f, x, n, y, ad, z, A, g, ae, o, af, ag, ah, B, C, ai int32
	var D, E, F, G, H, c, t, I, J, aj, h, ak, al, am, an, ao int32
	var p, K, L, i, N, O, P, Q, R, S, d, q, T, U, j int32
	var ap, V int64
	_, _, _ = ac, ae, ah
	u = 0
	W = m.G0
	b = W - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	X = m.G1
	ap = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ap
	if l3 == u {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto a
	}
	if r == 0 {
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
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 63569
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 102944
	af = m.G15
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, o+102398, b)
	a = m.M
a:
	H = m.G1
	Fn6706(m, H+63510, 156, H+1201)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		j = d
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < T {
		j = d
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = U
	if U != 0 {
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = d
	goto c
h:
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	d = R
	goto b
d:
	N = m.G1
	Fn6706(m, N+63510, 156, N+1201)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		d = 0
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	Q = 0
	if P != 0 {
		d = Q
		goto b
	}
	R = Q
	S = i
	goto h
i:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < I {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = I + 1
m:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = J + 1
n:
	aj = m.G2
	h = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[99])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[100])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[101])))
	an = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[102])))
	ao = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[103])))
	p = Fn6822(m, ak, aj+3631, al, c, am, an, ao)
	a = m.M
	if p == 0 {
		i = c
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		d = p
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L == 0 {
		R = p
		S = c
		goto h
	}
	d = p
	goto b
j:
	ai = *(*int32)(unsafe.Add(a, uint32(n)+152))
	D = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if D != 0 {
		c = D
		goto i
	}
	E = m.G5
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < F {
		i = E
		goto d
	}
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(G))) = F + 1
	i = G
	goto d
o:
	if e == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
e:
	x = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[97])))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[98])))
	if y < 1 {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ad != 16 {
		goto j
	}
	z = m.G1
	A = y + -1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[98]))) = A
	g = *(*int32)(unsafe.Add(a, uint32(z+920100+A<<2)+936))
	V = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(g))) = V
	ae = m.Env.PyObject_Init(m, g, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
	goto i
f:
	if l2 != 1 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	f = l
	goto e
g:
	Y = m.G1
	Z = Fn6815(m, l3, l1+l2<<2, b+64, b+76, l2, r, Y+63569)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z < 0 {
		goto o
	}
	if l2 != 0 {
		f = e
		goto e
	}
	if e != 0 {
		f = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 63569
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 102944
	aa = m.G15
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, k+102398, b+32)
	a = m.M
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < v {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = v + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto g
}
func Fn7262(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aj, b, h, ak, D, al, E, F, d, am, s, an, G, c, ao, t int32
	var H, ap, f, I, J, o, K, p, q, L, aq, N, ar, as, at, u int32
	var O, P, v, w, Q, au, R, S, i, T, av, x, y, z, U, aw int32
	var V, A, W, ax, X, Y, ay, az, Z, aA, aa, ab, e, aB, B, aC int32
	var ac, j, ad, ae, k, C, af, r, ag, ah, ai, g int32
	var l, n int64
	_, _, _, _ = am, ao, ap, aB
	aj = m.G0
	b = aj - 32
	m.G0 = b
	if l2 == 0 {
		goto i
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h != 0 {
		goto j
	}
i:
	ak = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[104])))
	if D < 1 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if al != 40 {
		goto d
	}
	E = m.G1
	F = D + -1
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[104]))) = F
	d = *(*int32)(unsafe.Add(a, uint32(E+923268+F<<2)+424))
	l = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(d))) = l
	am = m.Env.PyObject_Init(m, d, l0)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	g = d
a:
	m.G0 = b + 32
	return g
j:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c <= 536870910-h {
		goto k
	}
	ao = m.Env.PyErr_NoMemory(m)
	a = m.M
	g = 0
	goto a
d:
	s = 0
	an = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	G = m.T0[an].(func(*base.Module, int32, int32) int32)(m, l0, s)
	a = m.M
	if G == s {
		g = s
		goto a
	}
	g = G
	goto a
k:
	t = c + h
	if t < 6 {
		f = b
		goto e
	}
	H = m.Env.PyMem_Malloc(m, t<<2)
	a = m.M
	if H != 0 {
		f = H
		goto e
	}
	ap = m.Env.PyErr_NoMemory(m)
	a = m.M
	g = 0
	goto a
e:
	if c < 1 {
		goto f
	}
	I = c & 3
	if uint32(c) < 4 {
		O = 0
		goto l
	}
	J = 0
	o = J
	K = J
m:
	p = f + o
	q = l1 + o
	L = 16
	aq = *(*int32)(unsafe.Add(a, uint32(q+L)))
	*(*int32)(unsafe.Add(a, uint32(p))) = aq
	N = 4
	ar = *(*int32)(unsafe.Add(a, uint32(q+20)))
	*(*int32)(unsafe.Add(a, uint32(p+N))) = ar
	as = *(*int32)(unsafe.Add(a, uint32(q+24)))
	*(*int32)(unsafe.Add(a, uint32(p+8))) = as
	at = *(*int32)(unsafe.Add(a, uint32(q+28)))
	*(*int32)(unsafe.Add(a, uint32(p+12))) = at
	u = K + N
	if c&2147483644 != u {
		o = o + L
		K = u
		goto m
	}
	if I == 0 {
		goto f
	}
	O = u
l:
	P = O << 2
	v = f + P
	w = P + l1 + 16
	Q = I
n:
	au = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = au
	R = 4
	S = Q + -1
	if S != 0 {
		v = v + R
		w = w + R
		Q = S
		goto n
	}
f:
	i = m.Env.PyTuple_New(m, h)
	a = m.M
	if i != 0 {
		goto o
	}
	k = 0
b:
	if h < 1 {
		goto p
	}
	C = f + c<<2
	af = c
q:
	r = *(*int32)(unsafe.Add(a, uint32(C)))
	if r == 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ah
	if ah != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
c:
	ai = af + 1
	if ai < t {
		C = C + 4
		af = ai
		goto q
	}
p:
	if f == b {
		g = k
		goto a
	}
	m.Env.PyMem_Free(m, f)
	a = m.M
	g = k
	goto a
o:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = T
	av = m.Env.PyDict_Next(m, l2, b+28, b+24, b+20)
	a = m.M
	if av == T {
		goto r
	}
	x = i + 16
	y = f + c<<2
s:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	U = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < U {
		V = z
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = U + 1
	aw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	V = aw
t:
	*(*int32)(unsafe.Add(a, uint32(y))) = V
	A = *(*int32)(unsafe.Add(a, uint32(b)+24))
	W = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < W {
		X = A
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = W + 1
	ax = *(*int32)(unsafe.Add(a, uint32(b)+24))
	X = ax
u:
	*(*int32)(unsafe.Add(a, uint32(x))) = X
	Y = 4
	ay = m.Env.PyDict_Next(m, l2, b+28, b+24, b+20)
	a = m.M
	if ay != 0 {
		x = x + Y
		y = y + Y
		goto s
	}
r:
	az = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[104])))
	if Z < 1 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aA != 40 {
		goto g
	}
	aa = m.G1
	ab = Z + -1
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[104]))) = ab
	e = *(*int32)(unsafe.Add(a, uint32(aa+923268+ab<<2)+424))
	n = 0
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(e))) = n
	aB = m.Env.PyObject_Init(m, e, l0)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	j = e
h:
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		k = j
		goto b
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	if ae != 0 {
		k = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	k = j
	goto b
g:
	B = 0
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	ac = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, l0, B)
	a = m.M
	if ac == B {
		j = B
		goto h
	}
	j = ac
	goto h
}
func Fn7378(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aj, b, j, ak, D, al, E, F, c, am, s, an, G, e, ao, t int32
	var H, ap, f, I, J, o, K, p, q, L, aq, N, ar, as, at, u int32
	var O, P, v, w, Q, au, R, S, k, T, av, x, y, z, U, aw int32
	var V, A, W, ax, X, Y, ay, az, Z, aA, aa, ab, d, aB, B, aC int32
	var ac, l, ad, ae, n, C, af, r, ag, ah, ai, g int32
	var h, i int64
	_, _, _, _ = am, ao, ap, aB
	aj = m.G0
	b = aj - 32
	m.G0 = b
	if l2 == 0 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j != 0 {
		goto j
	}
i:
	ak = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[105])))
	if D < 1 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if al != 60 {
		goto d
	}
	E = m.G1
	F = D + -1
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[105]))) = F
	c = *(*int32)(unsafe.Add(a, uint32(E+923780+F<<2)+508))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(c))) = h
	am = m.Env.PyObject_Init(m, c, l0)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	g = c
a:
	m.G0 = b + 32
	return g
j:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e <= 536870910-j {
		goto k
	}
	ao = m.Env.PyErr_NoMemory(m)
	a = m.M
	g = 0
	goto a
d:
	s = 0
	an = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	G = m.T0[an].(func(*base.Module, int32, int32) int32)(m, l0, s)
	a = m.M
	if G == s {
		g = s
		goto a
	}
	g = G
	goto a
k:
	t = e + j
	if t < 6 {
		f = b
		goto e
	}
	H = m.Env.PyMem_Malloc(m, t<<2)
	a = m.M
	if H != 0 {
		f = H
		goto e
	}
	ap = m.Env.PyErr_NoMemory(m)
	a = m.M
	g = 0
	goto a
e:
	if e < 1 {
		goto f
	}
	I = e & 3
	if uint32(e) < 4 {
		O = 0
		goto l
	}
	J = 0
	o = J
	K = J
m:
	p = f + o
	q = l1 + o
	L = 16
	aq = *(*int32)(unsafe.Add(a, uint32(q+L)))
	*(*int32)(unsafe.Add(a, uint32(p))) = aq
	N = 4
	ar = *(*int32)(unsafe.Add(a, uint32(q+20)))
	*(*int32)(unsafe.Add(a, uint32(p+N))) = ar
	as = *(*int32)(unsafe.Add(a, uint32(q+24)))
	*(*int32)(unsafe.Add(a, uint32(p+8))) = as
	at = *(*int32)(unsafe.Add(a, uint32(q+28)))
	*(*int32)(unsafe.Add(a, uint32(p+12))) = at
	u = K + N
	if e&2147483644 != u {
		o = o + L
		K = u
		goto m
	}
	if I == 0 {
		goto f
	}
	O = u
l:
	P = O << 2
	v = f + P
	w = P + l1 + 16
	Q = I
n:
	au = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = au
	R = 4
	S = Q + -1
	if S != 0 {
		v = v + R
		w = w + R
		Q = S
		goto n
	}
f:
	k = m.Env.PyTuple_New(m, j)
	a = m.M
	if k != 0 {
		goto o
	}
	n = 0
b:
	if j < 1 {
		goto p
	}
	C = f + e<<2
	af = e
q:
	r = *(*int32)(unsafe.Add(a, uint32(C)))
	if r == 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ah
	if ah != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
c:
	ai = af + 1
	if ai < t {
		C = C + 4
		af = ai
		goto q
	}
p:
	if f == b {
		g = n
		goto a
	}
	m.Env.PyMem_Free(m, f)
	a = m.M
	g = n
	goto a
o:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = T
	av = m.Env.PyDict_Next(m, l2, b+28, b+24, b+20)
	a = m.M
	if av == T {
		goto r
	}
	x = k + 16
	y = f + e<<2
s:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	U = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < U {
		V = z
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = U + 1
	aw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	V = aw
t:
	*(*int32)(unsafe.Add(a, uint32(y))) = V
	A = *(*int32)(unsafe.Add(a, uint32(b)+24))
	W = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < W {
		X = A
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = W + 1
	ax = *(*int32)(unsafe.Add(a, uint32(b)+24))
	X = ax
u:
	*(*int32)(unsafe.Add(a, uint32(x))) = X
	Y = 4
	ay = m.Env.PyDict_Next(m, l2, b+28, b+24, b+20)
	a = m.M
	if ay != 0 {
		x = x + Y
		y = y + Y
		goto s
	}
r:
	az = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[105])))
	if Z < 1 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aA != 60 {
		goto g
	}
	aa = m.G1
	ab = Z + -1
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[105]))) = ab
	d = *(*int32)(unsafe.Add(a, uint32(aa+923780+ab<<2)+508))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 0
	i = 0
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(d))) = i
	aB = m.Env.PyObject_Init(m, d, l0)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	l = d
h:
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ad {
		n = l
		goto b
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ae
	if ae != 0 {
		n = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	n = l
	goto b
g:
	B = 0
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	ac = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, l0, B)
	a = m.M
	if ac == B {
		l = B
		goto h
	}
	l = ac
	goto h
}
func Fn7541(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ab, b, B, ac, ad, ae, g, af, ag, ah, ai, aj, C, D, ak, al int32
	var am, an, ao, ap, aq, ar, as, at, E, F, au, av, aw, l, j, ax int32
	var ay, az, G, H, o, aA, aB, aC, aD, aE, aF, aG, aH, I, aI, k int32
	var aJ, aK, aL, J, K, L, h, aM, aN, aO, aP, aQ, aR, N, O, P int32
	var Q, aS, aT, aU, aV, q, aW, aX, c, i, aY, f, aZ, a0, a1, n int32
	var r, s, R, S, t, u, T, v, a2, w, U, a3, V, x, W, y int32
	var z, X, Y, A, Z, a4, e, p, a5, a6, aa, a7, a8, a9, d int32
	_ = am
	ab = m.G0
	b = ab - 32
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if B != 2 {
		goto j
	}
	ac = m.G1
	ad = m.G6
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.Env.PyErr_SetString(m, ae, ac+102553)
	a = m.M
	d = 0
a:
	m.G0 = b + 32
	return d
j:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	af = *(*int32)(unsafe.Add(a, uint32(g)+56))
	if af == -1 {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
		ag = m.G30
		ah = *(*int32)(unsafe.Add(a, uint32(ag)))
		m.Env.PyErr_SetNone(m, ah)
		a = m.M
		d = 0
		goto a
	}
	if B != 0 {
		goto k
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(g)+70)))
	if ai == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	C = m.G1
	if aj != 0 {
		goto m
	}
	D = 51970
n:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C + D
	ak = m.G6
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, C+46093, b+16)
	a = m.M
	d = 0
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	q = 0
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aW)+70)) = uint8(q)
	aX = m.G75
	c = m.Env.PyErr_Occurred(m)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = m.G40
	if c == i {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(aY)))
	if c == f {
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+84))
	if -1 < a0 {
		goto h
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if a1&64 == 0 {
		goto h
	}
	if i == 0 {
		goto o
	}
	n = 1
	if c == i {
		e = n
		goto b
	}
	if c == f {
		e = n
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if r != 0 {
		goto p
	}
	s = c
q:
	if s == 0 {
		goto r
	}
	R = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if R != i {
		s = R
		goto q
	}
	e = n
b:
	p = e
g:
	aa = p
s:
	if aa != 0 {
		goto d
	}
	d = 0
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	Q = 0
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aS)+70)) = uint8(Q)
	aT = m.G1
	aU = m.G6
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	m.Env.PyErr_SetString(m, aV, aT+8101)
	a = m.M
	d = Q
	goto a
i:
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	aI = Fn7486(m, g, l1, b+28)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+28))
	switch aI {
	case 0:
		goto t
	case 1:
		h = k
		goto u
	default:
	}
e:
	h = 0
u:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aM == 0 {
		goto v
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aO = Fn7512(m, aN, h, l2)
	a = m.M
	d = aO
	goto a
l:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(g)+69)))
	if an == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	ao = m.G75
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	m.Env.PyErr_SetNone(m, ap)
	a = m.M
	d = 0
	goto a
m:
	D = 3857
	goto n
w:
	aq = m.G5
	if l1 != aq {
		ar = m.G1
		as = m.G6
		at = *(*int32)(unsafe.Add(a, uint32(as)))
		m.Env.PyErr_SetString(m, at, ar+56199)
		a = m.M
		d = 0
		goto a
	}
	E = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+70)) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if F != 0 {
		goto x
	}
	au = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+69)) = uint8(au)
	av = m.G40
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	l = 0
	j = Fn7496(m, g, aw, l, l, l, l)
	a = m.M
	if j == l {
		goto f
	}
	ax = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(j)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[106])))
	if ay != az {
		d = j
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		goto c
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	if H == 0 {
		P = j
		goto i
	}
	goto c
x:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	aB = m.Env.PyArg_UnpackTuple(m, F, aA+3857, int32(1), int32(3), b)
	a = m.M
	if aB == o {
		d = o
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aG = Fn7496(m, g, aC, aD, aE, aF, 0)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	I = Fn7512(m, aH, aG, l2)
	a = m.M
	if I != 0 {
		d = I
		goto a
	}
	goto f
t:
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[107])))
	J = 0
	Fn7494(m, k, base.B2i32(aK == aL), J)
	a = m.M
	if k == J {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < K {
		goto e
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	if L != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto e
v:
	if h == 0 {
		goto f
	}
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[106])))
	if aQ != aR {
		d = h
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		goto c
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	if O != 0 {
		goto c
	}
	P = h
	goto i
d:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if a7 != 0 {
		d = q
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	a8 = m.G30
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	m.Env.PyErr_SetNone(m, a9)
	a = m.M
	d = q
	goto a
h:
	a5 = m.Env.PyErr_GivenExceptionMatches(m, c, i)
	a = m.M
	if a5 != 0 {
		goto d
	}
	a6 = m.Env.PyErr_GivenExceptionMatches(m, c, f)
	a = m.M
	aa = a6
	goto s
o:
	V = 1
	if c == f {
		e = V
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if x == 0 {
		goto y
	}
	W = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if 1 <= W {
		goto z
	}
	p = 0
	goto g
r:
	a2 = m.G20
	if i == a2 {
		e = n
		goto b
	}
	w = c
A:
	if w == 0 {
		goto B
	}
	U = *(*int32)(unsafe.Add(a, uint32(w)+128))
	if U != f {
		w = U
		goto A
	}
	e = n
	goto b
p:
	S = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if !(1 <= S) {
		p = 0
		goto g
	}
	t = r + 16
	u = S + -1
C:
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	v = base.B2i32(T == i) | base.B2i32(T == f)
	if v != 0 {
		e = v
		goto b
	}
	if u != 0 {
		t = t + 4
		u = u + -1
		goto C
	}
	e = v
	goto b
B:
	a3 = m.G20
	p = base.B2i32(f == a3)
	goto g
y:
	A = c
D:
	if A == 0 {
		goto E
	}
	Z = *(*int32)(unsafe.Add(a, uint32(A)+128))
	if Z != f {
		A = Z
		goto D
	}
	e = V
	goto b
z:
	y = x + 16
	z = W + -1
F:
	X = *(*int32)(unsafe.Add(a, uint32(y)))
	Y = base.B2i32(X == f)
	if X == f {
		e = Y
		goto b
	}
	if z != 0 {
		y = y + 4
		z = z + -1
		goto F
	}
	e = Y
	goto b
E:
	a4 = m.G20
	e = base.B2i32(f == a4)
	goto b
}
func Fn7684(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, V, b, W, s, t, w, u, X, Y, e, l, Z, aa, ab, n int32
	var x, h, y, o, z, ac, A, B, c, ad, p, ae, af, ag, C, D int32
	var ah, E, F, G, H, I, f, J, ai, i, aj, ak, al, am, an, q int32
	var K, L, j, N, O, P, Q, R, S, d, r, T, U, k int32
	var ao, g int64
	_, _, _ = ab, ad, ag
	v = 0
	V = m.G0
	b = V - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	W = m.G1
	ao = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ao
	if l3 == v {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto a
	}
	if s == 0 {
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 3340
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 102944
	ae = m.G15
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, p+102398, b)
	a = m.M
a:
	I = m.G1
	Fn7453(m, I+3313, 255, I+996)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = d
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < T {
		k = d
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = U
	if U != 0 {
		k = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
	goto c
h:
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	d = R
	goto b
d:
	N = m.G1
	Fn7453(m, N+3313, 255, N+996)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		d = 0
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	Q = 0
	if P != 0 {
		d = Q
		goto b
	}
	R = Q
	S = j
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = h
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = J + 1
m:
	ai = m.G2
	i = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[111])))
	ak = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[112])))
	al = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[113])))
	am = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[114])))
	an = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[115])))
	q = Fn7672(m, aj, ai+4070, ak, f, al, am, an)
	a = m.M
	if q == 0 {
		j = f
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		d = q
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L == 0 {
		R = q
		S = f
		goto h
	}
	d = q
	goto b
j:
	ah = *(*int32)(unsafe.Add(a, uint32(o)+152))
	E = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if E != 0 {
		f = E
		goto i
	}
	F = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		j = F
		goto d
	}
	H = m.G5
	*(*int32)(unsafe.Add(a, uint32(H))) = G + 1
	j = H
	goto d
n:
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
e:
	y = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[109])))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[110])))
	if z < 1 {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if ac != 56 {
		goto j
	}
	A = m.G1
	B = z + -1
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[110]))) = B
	c = *(*int32)(unsafe.Add(a, uint32(A+924372+B<<2)+1744))
	g = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(c))) = g
	ad = m.Env.PyObject_Init(m, c, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	f = c
	goto i
f:
	if l2 != 1 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < x {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = x + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	h = n
	goto e
g:
	u = 0
	X = m.G1
	Y = Fn7638(m, l3, l1+l2<<2, b+64, u, b+76, l2, s, X+3340, u)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y < u {
		goto n
	}
	if l2 != 0 {
		h = e
		goto e
	}
	if e != 0 {
		h = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 3340
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 102944
	Z = m.G15
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, l+102398, b+32)
	a = m.M
	goto a
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < w {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = w + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto g
}
func Fn7695(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, V, b, W, s, t, w, u, X, Y, e, k, Z, aa, ab, l int32
	var x, g, y, n, z, ac, A, B, c, ad, o, ae, af, ag, C, D int32
	var ah, E, F, G, H, I, f, J, ai, h, aj, ak, al, am, an, p int32
	var K, L, i, N, O, P, Q, R, S, d, q, T, U, j int32
	var ao, r int64
	_, _, _ = ab, ad, ag
	v = 0
	V = m.G0
	b = V - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	W = m.G1
	ao = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ao
	if l3 == v {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto a
	}
	if s == 0 {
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
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 65558
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 102944
	ae = m.G15
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, o+102398, b)
	a = m.M
a:
	I = m.G1
	Fn7453(m, I+65531, 334, I+996)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		j = d
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < T {
		j = d
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = U
	if U != 0 {
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = d
	goto c
h:
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	d = R
	goto b
d:
	N = m.G1
	Fn7453(m, N+65531, 334, N+996)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		d = 0
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	Q = 0
	if P != 0 {
		d = Q
		goto b
	}
	R = Q
	S = i
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = g
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = J + 1
m:
	ai = m.G2
	h = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[111])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[118])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[119])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[120])))
	an = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[115])))
	p = Fn7672(m, aj, ai+4074, ak, f, al, am, an)
	a = m.M
	if p == 0 {
		i = f
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		d = p
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L == 0 {
		R = p
		S = f
		goto h
	}
	d = p
	goto b
j:
	ah = *(*int32)(unsafe.Add(a, uint32(n)+152))
	E = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if E != 0 {
		f = E
		goto i
	}
	F = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		i = F
		goto d
	}
	H = m.G5
	*(*int32)(unsafe.Add(a, uint32(H))) = G + 1
	i = H
	goto d
n:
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
e:
	y = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[116])))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[117])))
	if z < 1 {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ac != 36 {
		goto j
	}
	A = m.G1
	B = z + -1
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[117]))) = B
	c = *(*int32)(unsafe.Add(a, uint32(A+924372+B<<2)+1888))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	r = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(c))) = r
	ad = m.Env.PyObject_Init(m, c, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	f = c
	goto i
f:
	if l2 != 1 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < x {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = x + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	g = l
	goto e
g:
	u = 0
	X = m.G1
	Y = Fn7638(m, l3, l1+l2<<2, b+64, u, b+76, l2, s, X+65558, u)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y < u {
		goto n
	}
	if l2 != 0 {
		g = e
		goto e
	}
	if e != 0 {
		g = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 65558
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 102944
	Z = m.G15
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, k+102398, b+32)
	a = m.M
	goto a
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < w {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = w + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto g
}
func Fn7816(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ab, b, B, ac, ad, ae, g, af, ag, ah, ai, aj, C, D, ak, al int32
	var am, an, ao, ap, aq, ar, as, at, E, F, au, av, aw, l, j, ax int32
	var ay, az, G, H, o, aA, aB, aC, aD, aE, aF, aG, aH, I, aI, k int32
	var aJ, aK, aL, J, K, L, h, aM, aN, aO, aP, aQ, aR, N, O, P int32
	var Q, aS, aT, aU, aV, q, aW, aX, c, i, aY, f, aZ, a0, a1, n int32
	var r, s, R, S, t, u, T, v, a2, w, U, a3, V, x, W, y int32
	var z, X, Y, A, Z, a4, e, p, a5, a6, aa, a7, a8, a9, d int32
	_ = am
	ab = m.G0
	b = ab - 32
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if B != 2 {
		goto j
	}
	ac = m.G1
	ad = m.G6
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.Env.PyErr_SetString(m, ae, ac+102553)
	a = m.M
	d = 0
a:
	m.G0 = b + 32
	return d
j:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	af = *(*int32)(unsafe.Add(a, uint32(g)+56))
	if af == -1 {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
		ag = m.G30
		ah = *(*int32)(unsafe.Add(a, uint32(ag)))
		m.Env.PyErr_SetNone(m, ah)
		a = m.M
		d = 0
		goto a
	}
	if B != 0 {
		goto k
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(g)+70)))
	if ai == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	C = m.G1
	if aj != 0 {
		goto m
	}
	D = 51970
n:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C + D
	ak = m.G6
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, C+46093, b+16)
	a = m.M
	d = 0
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	q = 0
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aW)+70)) = uint8(q)
	aX = m.G75
	c = m.Env.PyErr_Occurred(m)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = m.G40
	if c == i {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(aY)))
	if c == f {
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+84))
	if -1 < a0 {
		goto h
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if a1&64 == 0 {
		goto h
	}
	if i == 0 {
		goto o
	}
	n = 1
	if c == i {
		e = n
		goto b
	}
	if c == f {
		e = n
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if r != 0 {
		goto p
	}
	s = c
q:
	if s == 0 {
		goto r
	}
	R = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if R != i {
		s = R
		goto q
	}
	e = n
b:
	p = e
g:
	aa = p
s:
	if aa != 0 {
		goto d
	}
	d = 0
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	Q = 0
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aS)+70)) = uint8(Q)
	aT = m.G1
	aU = m.G6
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	m.Env.PyErr_SetString(m, aV, aT+8101)
	a = m.M
	d = Q
	goto a
i:
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	aI = Fn7759(m, g, l1, b+28)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+28))
	switch aI {
	case 0:
		goto t
	case 1:
		h = k
		goto u
	default:
	}
e:
	h = 0
u:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aM == 0 {
		goto v
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aO = Fn7786(m, aN, h, l2)
	a = m.M
	d = aO
	goto a
l:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(g)+69)))
	if an == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	ao = m.G75
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	m.Env.PyErr_SetNone(m, ap)
	a = m.M
	d = 0
	goto a
m:
	D = 3857
	goto n
w:
	aq = m.G5
	if l1 != aq {
		ar = m.G1
		as = m.G6
		at = *(*int32)(unsafe.Add(a, uint32(as)))
		m.Env.PyErr_SetString(m, at, ar+56199)
		a = m.M
		d = 0
		goto a
	}
	E = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+70)) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if F != 0 {
		goto x
	}
	au = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+69)) = uint8(au)
	av = m.G40
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	l = 0
	j = Fn7769(m, g, aw, l, l, l, l)
	a = m.M
	if j == l {
		goto f
	}
	ax = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(j)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[121])))
	if ay != az {
		d = j
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		goto c
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	if H == 0 {
		P = j
		goto i
	}
	goto c
x:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	aB = m.Env.PyArg_UnpackTuple(m, F, aA+3857, int32(1), int32(3), b)
	a = m.M
	if aB == o {
		d = o
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aG = Fn7769(m, g, aC, aD, aE, aF, 0)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	I = Fn7786(m, aH, aG, l2)
	a = m.M
	if I != 0 {
		d = I
		goto a
	}
	goto f
t:
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[122])))
	J = 0
	Fn7767(m, k, base.B2i32(aK == aL), J)
	a = m.M
	if k == J {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < K {
		goto e
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	if L != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto e
v:
	if h == 0 {
		goto f
	}
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[121])))
	if aQ != aR {
		d = h
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		goto c
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	if O != 0 {
		goto c
	}
	P = h
	goto i
d:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if a7 != 0 {
		d = q
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	a8 = m.G30
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	m.Env.PyErr_SetNone(m, a9)
	a = m.M
	d = q
	goto a
h:
	a5 = m.Env.PyErr_GivenExceptionMatches(m, c, i)
	a = m.M
	if a5 != 0 {
		goto d
	}
	a6 = m.Env.PyErr_GivenExceptionMatches(m, c, f)
	a = m.M
	aa = a6
	goto s
o:
	V = 1
	if c == f {
		e = V
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if x == 0 {
		goto y
	}
	W = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if 1 <= W {
		goto z
	}
	p = 0
	goto g
r:
	a2 = m.G20
	if i == a2 {
		e = n
		goto b
	}
	w = c
A:
	if w == 0 {
		goto B
	}
	U = *(*int32)(unsafe.Add(a, uint32(w)+128))
	if U != f {
		w = U
		goto A
	}
	e = n
	goto b
p:
	S = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if !(1 <= S) {
		p = 0
		goto g
	}
	t = r + 16
	u = S + -1
C:
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	v = base.B2i32(T == i) | base.B2i32(T == f)
	if v != 0 {
		e = v
		goto b
	}
	if u != 0 {
		t = t + 4
		u = u + -1
		goto C
	}
	e = v
	goto b
B:
	a3 = m.G20
	p = base.B2i32(f == a3)
	goto g
y:
	A = c
D:
	if A == 0 {
		goto E
	}
	Z = *(*int32)(unsafe.Add(a, uint32(A)+128))
	if Z != f {
		A = Z
		goto D
	}
	e = V
	goto b
z:
	y = x + 16
	z = W + -1
F:
	X = *(*int32)(unsafe.Add(a, uint32(y)))
	Y = base.B2i32(X == f)
	if X == f {
		e = Y
		goto b
	}
	if z != 0 {
		y = y + 4
		z = z + -1
		goto F
	}
	e = Y
	goto b
E:
	a4 = m.G20
	e = base.B2i32(f == a4)
	goto b
}
func Fn8030(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var I, c, h, J, d, K, L, N, i, O, j, k, P, Q, R, S int32
	var l, n, T, o, p, U, q, V, r, W, s, X, Y, Z, aa, ab int32
	var ac, ad, ae, af, ag, e, ah, t, u, ai, v, w, aj, ak, al, x int32
	var am, y, z, an, ao, A, ap, aq, B, C, ar, D, as, E, at, F int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, b int32
	var aF, aG, G, f, aH, H, g, aI float64
	_, _ = af, aC
	I = m.G0
	c = I - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = m.G22
	if h != J {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = m.G22
	if d != K {
		goto j
	}
	aF = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aG = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	L = m.Env.PyFloat_FromDouble(m, base.F64_sub(aF, aG))
	a = m.M
	b = L
a:
	m.G0 = c + 32
	return b
i:
	ag = m.G25
	if h != ag {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = m.G25
	if e != ah {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto m
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(u) {
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	v = ai * (1 - u&3)
	if v != 0 {
		goto n
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if w <= 1073741823 {
		goto o
	}
	b = l0
	goto a
j:
	N = m.G25
	if d != N {
		goto p
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(i) {
		goto q
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = O * (1 - i&3)
	if j != 0 {
		goto r
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k <= 1073741823 {
		goto s
	}
	b = l0
	goto a
p:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if R&1 == 0 {
		goto d
	}
	S = m.G22
	l = *(*int32)(unsafe.Add(a, uint32(S)+48))
	if l == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if n == 0 {
		goto d
	}
	T = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = T
	goto a
e:
	aH = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	Q = m.Env.PyFloat_FromDouble(m, base.F64_sub(aH, f))
	a = m.M
	b = Q
	goto a
r:
	f = base.F64_convert_i32_s(j)
	goto e
q:
	G = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(G, float64(-1)) != 0 {
		f = G
		goto e
	}
	P = m.Env.PyErr_Occurred(m)
	a = m.M
	if P == 0 {
		f = float64(-1)
		goto e
	}
	b = 0
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
d:
	o = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if o == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if p == 0 {
		goto b
	}
	U = m.G42
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if U != q {
		b = q
		goto a
	}
	V = m.G42
	r = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < r {
		goto b
	}
	W = m.G42
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = s
	if s != 0 {
		goto b
	}
	X = m.G42
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 45
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Z
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	ad = m.G15
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, ac+102789, c)
	a = m.M
	b = 0
	goto a
f:
	aI = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aE = m.Env.PyFloat_FromDouble(m, base.F64_sub(g, aI))
	a = m.M
	b = aE
	goto a
k:
	aD = m.Env.PyNumber_Subtract(m, l0, l1)
	a = m.M
	b = aD
	goto a
g:
	B = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if B == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if C == 0 {
		goto c
	}
	ar = m.G42
	D = m.T0[C].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if ar != D {
		b = D
		goto a
	}
	as = m.G42
	E = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < E {
		goto c
	}
	at = m.G42
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = F
	if F != 0 {
		goto c
	}
	au = m.G42
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 45
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ay
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aw
	az = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	aA = m.G15
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, az+102789, c+16)
	a = m.M
	b = 0
	goto a
l:
	ao = m.G22
	if e != ao {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(A) {
		goto t
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = base.F64_convert_i32_s(ap * (1 - A&3))
	goto f
h:
	am = m.G25
	y = *(*int32)(unsafe.Add(a, uint32(am)+48))
	if y == 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if z == 0 {
		goto g
	}
	an = m.T0[z].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = an
	goto a
m:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if al&1 == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if x <= 1073741823 {
		goto u
	}
	b = l0
	goto a
n:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ak = m.Env.PyLong_FromSsize_t(m, aj*(1-t&3)-v)
	a = m.M
	b = ak
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = w + 1
	b = l0
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(l0))) = x + 1
	b = l0
	goto a
t:
	H = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	if base.F64_ne(H, float64(-1)) != 0 {
		g = H
		goto f
	}
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq == 0 {
		g = float64(-1)
		goto f
	}
	b = 0
	goto a
}
func Fn8349(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, Y, b, d, j, v, k, w, Z, aa, x, l, n, y, z, o int32
	var p, A, ab, B, C, D, ac, ad, q, E, r, F, ae, G, s, H int32
	var t, I, e, af, ag, ah, ai, aj, f, J, K, g, L, N, O, ak int32
	var al, P, c, Q, R, S, T, h, U, V, i, W, X int32
	_ = ah
	u = 0
	Y = m.G0
	b = Y - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	if l3 == u {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d < 0 {
		goto a
	}
	if d == 0 {
		goto g
	}
	if l2 != 2 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = v + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < w {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = w + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+87)))
	if aa&4 == 0 {
		goto m
	}
	x = l1 + l2<<2
	l = 0
n:
	n = l << 2
	y = *(*int32)(unsafe.Add(a, uint32(l3+16+n)))
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if z == 0 {
		goto o
	}
	o = b + 32
	p = b + 32
	A = z
p:
	ab = *(*int32)(unsafe.Add(a, uint32(A)))
	if ab == y {
		goto q
	}
	B = 4
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	if C != 0 {
		o = o + B
		p = p + B
		A = C
		goto p
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	D = b + 28
	ac = m.G1
	ad = Fn8312(m, y, D, D, b+40, ac+30276)
	a = m.M
	switch ad + 1 {
	case 0:
		goto a
	default:
	case 2:
		goto r
	}
i:
	G = l + 1
	if G != d {
		l = G
		goto n
	}
j:
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	ak = m.G60
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	P = 0
	c = Fn8111(m, al, b+44, -2147483648, P)
	a = m.M
	if c == P {
		goto c
	}
	Q = 0
	Fn8148(m, c, Q, Q)
	a = m.M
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
	T = m.G1
	Fn8113(m, T+30165, 195, T+2298)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if h == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	i = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if i == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
b:
	m.G0 = b + 48
	return 0
a:
	f = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if f == 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		goto e
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
	g = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if g == 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < L {
		goto f
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	if N != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	O = m.G1
	Fn8113(m, O+30165, 194, O+2298)
	a = m.M
	goto b
m:
	ai = m.G1
	aj = Fn8314(m, l3, b+28, b+32, 0, d, ai+30276, 1)
	a = m.M
	if -1 < aj {
		goto j
	}
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 30276
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e + 21592
	af = m.G15
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, e+102398, b)
	a = m.M
	goto a
g:
	if l2 != 2 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < H {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = H + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < I {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = I + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t
	goto j
r:
	r = *(*int32)(unsafe.Add(a, uint32(x+n)))
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < F {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = F + 1
u:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b+32+ae<<2))) = r
	goto i
q:
	q = *(*int32)(unsafe.Add(a, uint32(x+n)))
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < E {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = E + 1
v:
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	goto i
}
func Fn8422(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, b, y, S, i, z, p, A, q, B, r, T, U, s, C, t int32
	var D, j, V, W, X, u, Y, Z, E, v, w, F, aa, G, H, x int32
	var d, e, ab, ac, ad, ae, I, c, f, k, J, K, g, l, af, ag int32
	var ah, n, L, N, o, O, P, Q, h int32
	var ai int64
	_, _ = X, ah
	R = m.G0
	b = R - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	ai = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	if l3 == 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto c
	}
	if i == 0 {
		goto h
	}
	z = l1 + l2<<2
	switch l2 {
	case 0:
		goto k
	case 1:
		goto i
	case 2:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 92072
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 21592
	V = m.G15
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, j+102398, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < O {
		goto f
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = P
	if P != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	Q = m.G1
	Fn8113(m, Q+91267, 596, Q+2298)
	a = m.M
	h = 0
e:
	m.G0 = b + 80
	return h
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 92072
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 21592
	af = m.G15
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, l+102398, b+32)
	a = m.M
	goto c
n:
	g = d + 2
	goto a
o:
	g = d + 3
	goto a
b:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f + 1
	if f == 1073741823 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if f != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if k == 0 {
		h = c
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < J {
		h = c
		goto e
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = K
	if K != 0 {
		h = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	h = c
	goto e
j:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto p
	}
	v = l2
	w = b + 72 + l2<<2
	F = E
q:
	aa = *(*int32)(unsafe.Add(a, uint32(w)))
	if aa == 0 {
		g = v
		goto a
	}
	G = v + 1
	H = F + -1
	if H != 0 {
		v = G
		w = w + 4
		F = H
		goto q
	}
	x = G
p:
	if uint32(l2+1) < 3 {
		goto b
	}
	d = x
	e = b + 72 + x<<2
r:
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if ab == 0 {
		g = d
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ac != 0 {
		goto s
	}
	g = d + 1
	goto a
k:
	u = 0
	Y = m.G1
	Z = Fn8310(m, l3, z, b+56, u, b+72, l2, i, Y+92072, u)
	a = m.M
	if Z < u {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto b
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < B {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	r = 0
	T = m.G1
	U = Fn8310(m, l3, z, b+56, r, b+72, l2, i, T+92072, r)
	a = m.M
	if U < r {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto i
s:
	ad = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ad == 0 {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ae == 0 {
		goto o
	}
	I = d + 4
	if I != 2 {
		d = I
		e = e + 16
		goto r
	}
	goto b
	goto b
}
func Fn8792(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ab, b, B, ac, ad, ae, g, af, ag, ah, ai, aj, C, D, ak, al int32
	var am, an, ao, ap, aq, ar, as, at, E, F, au, av, aw, l, j, ax int32
	var ay, az, G, H, o, aA, aB, aC, aD, aE, aF, aG, aH, I, aI, k int32
	var aJ, aK, aL, J, K, L, h, aM, aN, aO, aP, aQ, aR, N, O, P int32
	var Q, aS, aT, aU, aV, q, aW, aX, c, i, aY, f, aZ, a0, a1, n int32
	var r, s, R, S, t, u, T, v, a2, w, U, a3, V, x, W, y int32
	var z, X, Y, A, Z, a4, e, p, a5, a6, aa, a7, a8, a9, d int32
	_ = am
	ab = m.G0
	b = ab - 32
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if B != 2 {
		goto j
	}
	ac = m.G1
	ad = m.G6
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.Env.PyErr_SetString(m, ae, ac+102553)
	a = m.M
	d = 0
a:
	m.G0 = b + 32
	return d
j:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	af = *(*int32)(unsafe.Add(a, uint32(g)+56))
	if af == -1 {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
		ag = m.G30
		ah = *(*int32)(unsafe.Add(a, uint32(ag)))
		m.Env.PyErr_SetNone(m, ah)
		a = m.M
		d = 0
		goto a
	}
	if B != 0 {
		goto k
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(g)+70)))
	if ai == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	C = m.G1
	if aj != 0 {
		goto m
	}
	D = 51970
n:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C + D
	ak = m.G6
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, C+46093, b+16)
	a = m.M
	d = 0
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	q = 0
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aW)+70)) = uint8(q)
	aX = m.G75
	c = m.Env.PyErr_Occurred(m)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = m.G40
	if c == i {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(aY)))
	if c == f {
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+84))
	if -1 < a0 {
		goto h
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if a1&64 == 0 {
		goto h
	}
	if i == 0 {
		goto o
	}
	n = 1
	if c == i {
		e = n
		goto b
	}
	if c == f {
		e = n
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if r != 0 {
		goto p
	}
	s = c
q:
	if s == 0 {
		goto r
	}
	R = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if R != i {
		s = R
		goto q
	}
	e = n
b:
	p = e
g:
	aa = p
s:
	if aa != 0 {
		goto d
	}
	d = 0
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	Q = 0
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aS)+70)) = uint8(Q)
	aT = m.G1
	aU = m.G6
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	m.Env.PyErr_SetString(m, aV, aT+8101)
	a = m.M
	d = Q
	goto a
i:
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	aI = Fn8737(m, g, l1, b+28)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+28))
	switch aI {
	case 0:
		goto t
	case 1:
		h = k
		goto u
	default:
	}
e:
	h = 0
u:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aM == 0 {
		goto v
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aO = Fn8763(m, aN, h, l2)
	a = m.M
	d = aO
	goto a
l:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(g)+69)))
	if an == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	ao = m.G75
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	m.Env.PyErr_SetNone(m, ap)
	a = m.M
	d = 0
	goto a
m:
	D = 3857
	goto n
w:
	aq = m.G5
	if l1 != aq {
		ar = m.G1
		as = m.G6
		at = *(*int32)(unsafe.Add(a, uint32(as)))
		m.Env.PyErr_SetString(m, at, ar+56199)
		a = m.M
		d = 0
		goto a
	}
	E = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+70)) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if F != 0 {
		goto x
	}
	au = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+69)) = uint8(au)
	av = m.G40
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	l = 0
	j = Fn8747(m, g, aw, l, l, l, l)
	a = m.M
	if j == l {
		goto f
	}
	ax = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(j)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[125])))
	if ay != az {
		d = j
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		goto c
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	if H == 0 {
		P = j
		goto i
	}
	goto c
x:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	aB = m.Env.PyArg_UnpackTuple(m, F, aA+3857, int32(1), int32(3), b)
	a = m.M
	if aB == o {
		d = o
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aG = Fn8747(m, g, aC, aD, aE, aF, 0)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	I = Fn8763(m, aH, aG, l2)
	a = m.M
	if I != 0 {
		d = I
		goto a
	}
	goto f
t:
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[126])))
	J = 0
	Fn8745(m, k, base.B2i32(aK == aL), J)
	a = m.M
	if k == J {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < K {
		goto e
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	if L != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto e
v:
	if h == 0 {
		goto f
	}
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[125])))
	if aQ != aR {
		d = h
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		goto c
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	if O != 0 {
		goto c
	}
	P = h
	goto i
d:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if a7 != 0 {
		d = q
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	a8 = m.G30
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	m.Env.PyErr_SetNone(m, a9)
	a = m.M
	d = q
	goto a
h:
	a5 = m.Env.PyErr_GivenExceptionMatches(m, c, i)
	a = m.M
	if a5 != 0 {
		goto d
	}
	a6 = m.Env.PyErr_GivenExceptionMatches(m, c, f)
	a = m.M
	aa = a6
	goto s
o:
	V = 1
	if c == f {
		e = V
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if x == 0 {
		goto y
	}
	W = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if 1 <= W {
		goto z
	}
	p = 0
	goto g
r:
	a2 = m.G20
	if i == a2 {
		e = n
		goto b
	}
	w = c
A:
	if w == 0 {
		goto B
	}
	U = *(*int32)(unsafe.Add(a, uint32(w)+128))
	if U != f {
		w = U
		goto A
	}
	e = n
	goto b
p:
	S = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if !(1 <= S) {
		p = 0
		goto g
	}
	t = r + 16
	u = S + -1
C:
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	v = base.B2i32(T == i) | base.B2i32(T == f)
	if v != 0 {
		e = v
		goto b
	}
	if u != 0 {
		t = t + 4
		u = u + -1
		goto C
	}
	e = v
	goto b
B:
	a3 = m.G20
	p = base.B2i32(f == a3)
	goto g
y:
	A = c
D:
	if A == 0 {
		goto E
	}
	Z = *(*int32)(unsafe.Add(a, uint32(A)+128))
	if Z != f {
		A = Z
		goto D
	}
	e = V
	goto b
z:
	y = x + 16
	z = W + -1
F:
	X = *(*int32)(unsafe.Add(a, uint32(y)))
	Y = base.B2i32(X == f)
	if X == f {
		e = Y
		goto b
	}
	if z != 0 {
		y = y + 4
		z = z + -1
		goto F
	}
	e = Y
	goto b
E:
	a4 = m.G20
	e = base.B2i32(f == a4)
	goto b
}
func Fn9091(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, Z, b, c, s, t, e, u, v, w, p, q, x, r, y, z int32
	var aa, ab, ac, ad, i, A, j, B, f, d, C, ae, af, k, D, E int32
	var F, G, H, I, J, K, L, N, O, P, l, ag, ah, ai, n, Q int32
	var R, o, S, T, U, V, W, X, Y, g int32
	_ = ai
	h = 0
	Z = m.G0
	b = Z - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == h {
		g = h
		goto a
	}
	s = 2
	if s < l2 {
		goto n
	}
	t = s
o:
	e = m.Env.PyTuple_FromArray(m, l1+8, t+-2)
	a = m.M
	if e != 0 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		g = h
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v == 0 {
		P = h
		goto e
	}
	g = h
a:
	m.G0 = b + 48
	return g
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+28))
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
c:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= U {
		goto f
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto g
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	Y = m.G1
	Fn8996(m, Y+11298, 209, Y+2734)
	a = m.M
	g = 0
	goto a
q:
	n = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if n == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	if R != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 11315
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 21592
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, l+102398, b)
	a = m.M
	goto b
e:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = P
	goto a
p:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	if l3 == w {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p <= -1 {
		goto b
	}
	if p == 0 {
		goto i
	}
	if uint32(l2) < 2 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < x {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = x + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < y {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = y + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	z = 0
	aa = m.G1
	ab = Fn9058(m, l3, l1+l2<<2, b+32, c, b+24, z, p, aa+11315, 1)
	a = m.M
	if ab < z {
		goto q
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+24))
	f = ac
	d = ad
j:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= C {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = C + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	ae = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	k = m.Env.PyObject_VectorcallMethod(m, af, b+32, int32(-2147483644), int32(0))
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		goto k
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if k != 0 {
		goto u
	}
	F = m.G1
	Fn8996(m, F+11298, 210, F+2734)
	a = m.M
u:
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < G {
		goto l
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	if f == 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < I {
		goto d
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = J
	if J != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
d:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= K {
		goto m
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		g = k
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		g = k
		goto a
	}
	P = k
	goto e
n:
	t = l2
	goto o
i:
	if l2 < 2 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < A {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = A + 1
v:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < B {
		f = j
		d = i
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = B + 1
	f = j
	d = i
	goto j
}
func Fn9116(m *base.Module) int32 {
	a := m.M
	var S, b, T, l, U, n, d, V, W, o, e, X, Y, p, q, r int32
	var f, Z, aa, s, g, ab, t, h, ac, ad, u, i, ae, af, v, j int32
	var ag, ah, w, x, ai, y, z, A, aj, B, C, D, ak, E, F, G int32
	var al, H, I, k, am, an, J, K, ao, L, c, ap, aq, ar, as, at int32
	var au, av, N, O, P, aw, ax, Q, R int32
	var ay, az, aA int64
	S = m.G0
	b = S - 32
	m.G0 = b
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	l = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	n = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[129]))) = n
	if n == 0 {
		goto a
	}
	d = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	W = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W
	o = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[132]))) = o
	if o == 0 {
		goto a
	}
	e = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	Y = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	p = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[135]))) = p
	if p == 0 {
		goto a
	}
	q = m.G1
	ay = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b))) = ay
	r = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[137]))) = r
	if r == 0 {
		goto a
	}
	f = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa
	s = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[140]))) = s
	if s == 0 {
		goto a
	}
	g = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ab
	az = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b))) = az
	t = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[143]))) = t
	if t == 0 {
		goto a
	}
	h = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad
	u = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[145]))) = u
	if u == 0 {
		goto a
	}
	i = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	af = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af
	v = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[148]))) = v
	if v == 0 {
		goto a
	}
	j = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	w = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[150]))) = w
	if w == 0 {
		goto a
	}
	x = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[151])))
	y = m.G5
	z = m.Env.PySlice_New(m, y, ai, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[152]))) = z
	if z == 0 {
		goto a
	}
	A = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[153])))
	B = m.G5
	C = m.Env.PySlice_New(m, aj, B, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[154]))) = C
	if C == 0 {
		goto a
	}
	D = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[155])))
	E = m.G5
	F = m.Env.PySlice_New(m, E, ak, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[156]))) = F
	if F == 0 {
		goto a
	}
	G = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[157])))
	H = m.G5
	I = m.Env.PySlice_New(m, H, al, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[158]))) = I
	if I == 0 {
		goto a
	}
	k = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	an = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = an
	J = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[161]))) = J
	if J == 0 {
		goto a
	}
	K = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	L = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[163]))) = L
	if L == 0 {
		goto a
	}
	c = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = as
	at = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = at
	au = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = au
	av = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = av
	N = m.Env.PyTuple_FromArray(m, b, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[171]))) = N
	if N == 0 {
		goto a
	}
	O = m.G1
	aA = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_rotl(aA, int64(32))
	P = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[173]))) = P
	if P == 0 {
		goto a
	}
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	ax = m.G1
	Q = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[174]))) = Q
	if Q != 0 {
		R = 0
		goto b
	}
a:
	R = -1
b:
	m.G0 = b + 32
	return R
}
func Fn9468(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, am, an, E, ao, ap, aq, ar, F, u, as, G, at, au, b, v int32
	var H, av, aw, I, J, K, n, ax, L, ay, o, p, w, q, N, O int32
	var x, az, aA, l, d, f, g, e, aB, aC, P, aD, y, Q, z, R int32
	var S, A, B, T, U, aE, aF, aG, h, i, j, C, aH, V, k, W int32
	var X, Y, Z, aa, r, ab, ac, ad, ae, af, s, ag, ah, D, ai, aI int32
	var aj, t, ak, al int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch am {
	case 0:
		goto l
	case 1:
		goto m
	default:
		ab = 0
	}
n:
	return ab
h:
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ae
	if s == 0 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ag {
		goto e
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ah
	if ah != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ai {
		aj = D
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ai + 1
	aI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aj = aI
o:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ac
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ak {
		goto f
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = al
	if al != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	return aj
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn9307(m, l0)
	a = m.M
	ab = r
	goto n
c:
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < W {
		goto i
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = X
	if X != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	Y = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		r = Y
		goto b
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	r = aa
	goto b
p:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = d
	goto c
a:
	Fn9259(m, j)
	a = m.M
	Fn9259(m, h)
	a = m.M
	C = 0
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aH == C {
		r = C
		goto b
	}
	V = m.G1
	Fn9469(m)
	a = m.M
	Fn9284(m, V+87853, i, V+2460)
	a = m.M
	r = C
	goto b
q:
	T = m.T0[f].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if T == 0 {
		goto r
	}
	ac = l
	ad = d
	ae = T
	af = f
	goto h
j:
	aB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aC = m.G12
	P = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aB != aC {
		goto s
	}
	if g < P {
		goto t
	}
	k = e
	goto c
d:
	if f != 0 {
		goto q
	}
	g = l
	e = d
	goto j
m:
	O = *(*int32)(unsafe.Add(a, uint32(c)+16))
	x = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = x
	if l2 == x {
		goto u
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	l = aA
	d = O
	f = az
	goto d
l:
	an = m.G5
	if l2 == an {
		goto v
	}
	E = 0
	if l2 == E {
		goto w
	}
	ao = m.G1
	ap = m.G15
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	m.Env.PyErr_SetString(m, aq, ao+26685)
	a = m.M
w:
	h = E
	i = 603
	j = 0
	goto a
v:
	ar = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[175])))
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	as = *(*int32)(unsafe.Add(a, uint32(u)+4))
	G = *(*int32)(unsafe.Add(a, uint32(as)+72))
	if G == 0 {
		goto x
	}
	at = m.T0[G].(func(*base.Module, int32, int32) int32)(m, u, F)
	a = m.M
	b = at
y:
	v = 609
	if b != 0 {
		goto z
	}
	h = 0
	i = v
	j = 0
	goto a
x:
	au = m.Env.PyObject_GetAttr(m, u, F)
	a = m.M
	b = au
	goto y
z:
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	av = m.G12
	if H == av {
		goto A
	}
	aw = m.G29
	if H != aw {
		goto B
	}
A:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < I {
		g = 0
		e = b
		goto j
	}
	J = I + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	K = 0
	o = K
	p = b
	w = J
	q = K
C:
	if 1073741823 < w {
		l = o
		d = p
		f = q
		goto d
	}
	N = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	if N != 0 {
		l = o
		d = p
		f = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	l = o
	d = p
	f = q
	goto d
B:
	n = m.Env.PyObject_GetIter(m, b)
	a = m.M
	if n == 0 {
		h = 0
		i = v
		j = b
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(n)+4))
	L = *(*int32)(unsafe.Add(a, uint32(ax)+112))
	if L == 0 {
		h = n
		i = v
		j = b
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)))
	o = -1
	p = n
	w = ay
	q = L
	goto C
u:
	h = O
	i = 610
	j = x
	goto a
g:
	ac = g + 1
	ad = e
	ae = B
	af = 0
	goto h
k:
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
	B = A
	goto g
s:
	if g < P {
		goto D
	}
	k = e
	goto c
t:
	aD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	y = *(*int32)(unsafe.Add(a, uint32(aD+g<<2)))
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	if Q < 1073741824 {
		S = Q
		A = y
		goto k
	}
	B = y
	goto g
D:
	z = *(*int32)(unsafe.Add(a, uint32(e+g<<2+16)))
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		B = z
		goto g
	}
	S = R
	A = z
	goto k
r:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		k = d
		goto c
	}
	aE = m.G30
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = Fn9318(m, U, aF)
	a = m.M
	if aG != 0 {
		goto p
	}
	h = d
	i = 609
	j = 0
	goto a
}
func Fn9492(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, Q, b, R, l, n, r, S, T, e, f, U, V, W, g, s int32
	var c, t, u, X, Y, h, v, w, i, Z, aa, ab, x, y, z, A int32
	var ac, B, ad, C, ae, af, d, D, E, F, ag, ah, G, H, o, I int32
	var J, K, p, L, j, N, O, P, k int32
	var ai int64
	_, _ = W, ab
	q = 0
	Q = m.G0
	b = Q - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	R = m.G1
	ai = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	if l3 == q {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto a
	}
	if l == 0 {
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
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 35580
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 102944
	Z = m.G15
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, i+102398, b)
	a = m.M
a:
	P = m.G1
	Fn9284(m, P+35527, 850, P+2460)
	a = m.M
	k = 0
c:
	m.G0 = b + 64
	return k
h:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		k = j
		goto c
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		k = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = j
	goto c
d:
	L = m.G1
	Fn9284(m, L+35527, p, L+2460)
	a = m.M
	j = 0
	goto h
m:
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < z {
		goto i
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	if A != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	ac = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[178])))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = *(*int32)(unsafe.Add(a, uint32(ad)+72))
	if C == 0 {
		goto n
	}
	ae = m.T0[C].(func(*base.Module, int32, int32) int32)(m, c, B)
	a = m.M
	d = ae
o:
	D = 852
	if d == 0 {
		p = D
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = E + 1
p:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	ag = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	G = m.Env.PyObject_VectorcallMethod(m, ah, b+56, int32(-2147483647), F)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		goto e
	}
	o = H + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		J = o
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto e
	}
	J = I
q:
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	if G != 0 {
		j = G
		goto h
	}
	p = D
	goto d
r:
	if e == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
b:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = t + 1
s:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	X = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	h = m.Env.PyObject_VectorcallMethod(m, Y, b+56, int32(-2147483647), u)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto j
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if h != 0 {
		goto m
	}
	p = 851
	goto d
f:
	if l2 != 1 {
		goto l
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < s {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = s + 1
	c = g
	goto b
g:
	S = m.G1
	T = Fn9409(m, l3, l1+l2<<2, b+56, b+52, l2, l, S+35580)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if T < 0 {
		goto r
	}
	if l2 != 0 {
		c = e
		goto b
	}
	if e != 0 {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 35580
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 102944
	U = m.G15
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, f+102398, b+32)
	a = m.M
	goto a
k:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < r {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = r + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	goto g
n:
	af = m.Env.PyObject_GetAttr(m, c, B)
	a = m.M
	d = af
	goto o
}
func Fn9659(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, b, y, U, i, z, p, A, q, B, r, V, W, s, C, t int32
	var D, j, X, Y, Z, u, aa, ab, E, v, w, F, ac, G, H, x int32
	var c, d, ad, ae, af, ag, I, e, f, k, J, K, L, N, g, l int32
	var ah, ai, aj, n, O, P, o, Q, R, S, h int32
	var ak int64
	_, _ = Z, aj
	T = m.G0
	b = T - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	ak = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	if l3 == 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto c
	}
	if i == 0 {
		goto h
	}
	z = l1 + l2<<2
	switch l2 {
	case 0:
		goto k
	case 1:
		goto i
	case 2:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 17001
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 21592
	X = m.G15
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, j+102398, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Q {
		goto f
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = R
	if R != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	S = m.G1
	Fn9551(m, S+16980, 238, S+1909)
	a = m.M
	h = 0
e:
	m.G0 = b + 80
	return h
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < O {
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = P
	if P != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 17001
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 21592
	ah = m.G15
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, l+102398, b+32)
	a = m.M
	goto c
n:
	g = c + 2
	goto a
o:
	g = c + 3
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	k = Fn9660(m, e, f)
	a = m.M
	if e == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto g
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if f == 0 {
		h = k
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		h = k
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N != 0 {
		h = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = k
	goto e
j:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto p
	}
	v = l2
	w = b + 72 + l2<<2
	F = E
q:
	ac = *(*int32)(unsafe.Add(a, uint32(w)))
	if ac == 0 {
		g = v
		goto a
	}
	G = v + 1
	H = F + -1
	if H != 0 {
		v = G
		w = w + 4
		F = H
		goto q
	}
	x = G
p:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = x
	d = b + 72 + x<<2
r:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if ad == 0 {
		g = c
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ae != 0 {
		goto s
	}
	g = c + 1
	goto a
k:
	u = 0
	aa = m.G1
	ab = Fn9625(m, l3, z, b+56, u, b+72, l2, i, aa+17001, u)
	a = m.M
	if ab < u {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto b
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < B {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	r = 0
	V = m.G1
	W = Fn9625(m, l3, z, b+56, r, b+72, l2, i, V+17001, r)
	a = m.M
	if W < r {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto i
s:
	af = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if af == 0 {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ag == 0 {
		goto o
	}
	I = c + 4
	if I != 2 {
		c = I
		d = d + 16
		goto r
	}
	goto b
	goto b
}
func Fn9698(m *base.Module) int32 {
	a := m.M
	var P, b, k, Q, l, e, R, n, f, S, T, o, g, U, V, p int32
	var q, W, r, h, X, Y, s, t, Z, u, aa, v, ab, w, ac, ad int32
	var x, y, ae, z, A, B, C, D, i, af, ag, E, F, ah, G, c int32
	var ai, aj, ak, H, d, I, al, J, j, am, an, K, L, ao, N, O int32
	var ap, aq, ar int64
	P = m.G0
	b = P - 32
	m.G0 = b
	k = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	l = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[183]))) = l
	if l == 0 {
		goto a
	}
	e = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = R
	ap = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(a, uint32(b))) = ap
	n = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[186]))) = n
	if n == 0 {
		goto a
	}
	f = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	T = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	o = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[189]))) = o
	if o == 0 {
		goto a
	}
	g = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	V = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	p = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[192]))) = p
	if p == 0 {
		goto a
	}
	q = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	r = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[193]))) = r
	if r == 0 {
		goto a
	}
	h = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	Y = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	s = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[195]))) = s
	if s == 0 {
		goto a
	}
	t = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	u = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[197]))) = u
	if u == 0 {
		goto a
	}
	aa = m.G23
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	v = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab
	w = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[199]))) = w
	if w == 0 {
		goto a
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	ad = m.G1
	x = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[200]))) = x
	if x == 0 {
		goto a
	}
	y = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	z = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[202]))) = z
	if z == 0 {
		goto a
	}
	A = m.G1
	aq = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b))) = aq
	B = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[204]))) = B
	if B == 0 {
		goto a
	}
	C = m.G1
	ar = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[205])))
	*(*int64)(unsafe.Add(a, uint32(b))) = ar
	D = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[206]))) = D
	if D == 0 {
		goto a
	}
	i = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	ag = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	E = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[209]))) = E
	if E == 0 {
		goto a
	}
	F = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	G = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[211]))) = G
	if G == 0 {
		goto a
	}
	c = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ak
	H = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[215]))) = H
	if H == 0 {
		goto a
	}
	d = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	I = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al
	J = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[217]))) = J
	if J == 0 {
		goto a
	}
	j = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	an = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = an
	K = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[220]))) = K
	if K == 0 {
		goto a
	}
	L = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	N = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[222]))) = N
	if N != 0 {
		O = 0
		goto b
	}
a:
	O = -1
b:
	m.G0 = b + 32
	return O
}
func Fn9866(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var I, c, h, J, d, K, L, N, i, O, j, k, P, Q, R, S int32
	var l, n, T, o, p, U, q, V, r, W, s, X, Y, Z, aa, ab int32
	var ac, ad, ae, af, ag, e, ah, t, u, ai, v, w, aj, ak, al, x int32
	var am, y, z, an, ao, A, ap, aq, B, C, ar, D, as, E, at, F int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, b int32
	var aF, aG, G, f, aH, H, g, aI float64
	_, _ = af, aC
	I = m.G0
	c = I - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = m.G22
	if h != J {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = m.G22
	if d != K {
		goto j
	}
	aF = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aG = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	L = m.Env.PyFloat_FromDouble(m, base.F64_sub(aF, aG))
	a = m.M
	b = L
a:
	m.G0 = c + 32
	return b
i:
	ag = m.G25
	if h != ag {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = m.G25
	if e != ah {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto m
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(u) {
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	v = ai * (1 - u&3)
	if v != 0 {
		goto n
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if w <= 1073741823 {
		goto o
	}
	b = l0
	goto a
j:
	N = m.G25
	if d != N {
		goto p
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(i) {
		goto q
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = O * (1 - i&3)
	if j != 0 {
		goto r
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k <= 1073741823 {
		goto s
	}
	b = l0
	goto a
p:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if R&1 == 0 {
		goto d
	}
	S = m.G22
	l = *(*int32)(unsafe.Add(a, uint32(S)+48))
	if l == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if n == 0 {
		goto d
	}
	T = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = T
	goto a
e:
	aH = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	Q = m.Env.PyFloat_FromDouble(m, base.F64_sub(aH, f))
	a = m.M
	b = Q
	goto a
r:
	f = base.F64_convert_i32_s(j)
	goto e
q:
	G = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(G, float64(-1)) != 0 {
		f = G
		goto e
	}
	P = m.Env.PyErr_Occurred(m)
	a = m.M
	if P == 0 {
		f = float64(-1)
		goto e
	}
	b = 0
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
d:
	o = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if o == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if p == 0 {
		goto b
	}
	U = m.G42
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if U != q {
		b = q
		goto a
	}
	V = m.G42
	r = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < r {
		goto b
	}
	W = m.G42
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = s
	if s != 0 {
		goto b
	}
	X = m.G42
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 45
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Z
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	ad = m.G15
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, ac+102789, c)
	a = m.M
	b = 0
	goto a
f:
	aI = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aE = m.Env.PyFloat_FromDouble(m, base.F64_sub(g, aI))
	a = m.M
	b = aE
	goto a
k:
	aD = m.Env.PyNumber_Subtract(m, l0, l1)
	a = m.M
	b = aD
	goto a
g:
	B = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if B == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if C == 0 {
		goto c
	}
	ar = m.G42
	D = m.T0[C].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if ar != D {
		b = D
		goto a
	}
	as = m.G42
	E = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < E {
		goto c
	}
	at = m.G42
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = F
	if F != 0 {
		goto c
	}
	au = m.G42
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 45
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ay
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aw
	az = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	aA = m.G15
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, az+102789, c+16)
	a = m.M
	b = 0
	goto a
l:
	ao = m.G22
	if e != ao {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(A) {
		goto t
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = base.F64_convert_i32_s(ap * (1 - A&3))
	goto f
h:
	am = m.G25
	y = *(*int32)(unsafe.Add(a, uint32(am)+48))
	if y == 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if z == 0 {
		goto g
	}
	an = m.T0[z].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = an
	goto a
m:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if al&1 == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if x <= 1073741823 {
		goto u
	}
	b = l0
	goto a
n:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ak = m.Env.PyLong_FromSsize_t(m, aj*(1-t&3)-v)
	a = m.M
	b = ak
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = w + 1
	b = l0
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(l0))) = x + 1
	b = l0
	goto a
t:
	H = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	if base.F64_ne(H, float64(-1)) != 0 {
		g = H
		goto f
	}
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq == 0 {
		g = float64(-1)
		goto f
	}
	b = 0
	goto a
}
func Fn9906(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, V, b, W, l, n, s, o, X, Y, e, g, Z, aa, ab, h int32
	var t, c, u, v, w, ac, x, ad, i, ae, af, ag, y, z, ah, A int32
	var B, ai, C, aj, D, ak, al, d, E, F, G, am, an, j, H, p int32
	var I, J, K, L, N, O, P, Q, q, R, f, S, T, U, k int32
	var ao int64
	_, _ = ab, ag
	r = 0
	V = m.G0
	b = V - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	W = m.G1
	ao = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	if l3 == r {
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
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 44438
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 102944
	ae = m.G15
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, i+102398, b)
	a = m.M
a:
	U = m.G1
	Fn9710(m, U+44420, 817, U+2355)
	a = m.M
	k = 0
c:
	m.G0 = b + 64
	return k
g:
	B = 0
	if B <= A {
		goto m
	}
	q = 820
h:
	R = m.G1
	Fn9710(m, R+44420, q, R+2355)
	a = m.M
	f = B
i:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		k = f
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		k = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = f
	goto c
n:
	ah = m.Env.PyObject_SetAttr(m, c, w, v)
	a = m.M
	A = ah
	goto g
o:
	if e == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
b:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[224])))
	w = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[225])))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = *(*int32)(unsafe.Add(a, uint32(ac)+76))
	if x == 0 {
		goto n
	}
	ad = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, c, w, v)
	a = m.M
	A = ad
	goto g
e:
	if l2 != 1 {
		goto l
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < t {
		c = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = t + 1
	c = h
	goto b
f:
	o = 0
	X = m.G1
	Y = Fn9802(m, l3, l1+l2<<2, b+56, o, b+52, l2, l, X+44438, o)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if Y < o {
		goto o
	}
	if l2 != 0 {
		c = e
		goto b
	}
	if e != 0 {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 44438
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 102944
	Z = m.G15
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, g+102398, b+32)
	a = m.M
	goto a
k:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < s {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = s + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	goto f
m:
	ai = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[226])))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = *(*int32)(unsafe.Add(a, uint32(aj)+72))
	if D == 0 {
		goto q
	}
	ak = m.T0[D].(func(*base.Module, int32, int32) int32)(m, c, C)
	a = m.M
	d = ak
r:
	E = 821
	if d == 0 {
		q = E
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < F {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = F + 1
s:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	j = m.Env.PyObject_VectorcallMethod(m, an, b+56, int32(-2147483647), G)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		goto d
	}
	p = H + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		J = p
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto d
	}
	J = I
t:
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	if j == 0 {
		q = E
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < L {
		goto j
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = N
	if N != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	O = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < P {
		f = O
		goto i
	}
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(Q))) = P + 1
	f = Q
	goto i
q:
	al = m.Env.PyObject_GetAttr(m, c, C)
	a = m.M
	d = al
	goto r
}
func Fn9908(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, S, b, T, l, n, t, o, U, V, e, g, W, X, Y, h int32
	var u, c, Z, v, aa, w, ab, i, ac, ad, ae, x, y, af, d, z int32
	var A, ag, B, C, ah, ai, aj, ak, D, j, E, F, al, G, am, H int32
	var an, ao, p, I, J, K, L, N, ap, q, O, aq, ar, k, f, P int32
	var Q, R, r int32
	var as int64
	var at float64
	_, _ = Y, ae
	s = 0
	S = m.G0
	b = S - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	T = m.G1
	as = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = as
	if l3 == s {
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
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 45578
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 102944
	ac = m.G15
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, i+102398, b)
	a = m.M
a:
	R = m.G1
	Fn9710(m, R+45560, 828, R+2355)
	a = m.M
	r = 0
g:
	m.G0 = b + 80
	return r
h:
	z = 0
	A = 833
	if d == z {
		I = A
		goto m
	}
	ag = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[228])))
	if d != B {
		goto n
	}
	j = 1
c:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		goto i
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if j == 0 {
		goto o
	}
	al = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[229])))
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = *(*int32)(unsafe.Add(a, uint32(am)+72))
	if H == 0 {
		goto p
	}
	an = m.T0[H].(func(*base.Module, int32, int32) int32)(m, c, G)
	a = m.M
	p = an
q:
	if p != 0 {
		k = p
		f = c
		goto b
	}
	I = 834
m:
	J = 0
	K = I
r:
	Fn9694(m, J)
	a = m.M
	L = m.G1
	Fn9710(m, L+45560, K, L+2355)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if N != 0 {
		k = 0
		f = N
		goto b
	}
	r = z
	goto g
s:
	af = m.Env.PyObject_GetAttr(m, c, v)
	a = m.M
	d = af
	goto h
t:
	if e == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
d:
	Z = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[225])))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	w = *(*int32)(unsafe.Add(a, uint32(aa)+72))
	if w == 0 {
		goto s
	}
	ab = m.T0[w].(func(*base.Module, int32, int32) int32)(m, c, v)
	a = m.M
	d = ab
	goto h
e:
	if l2 != 1 {
		goto l
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < u {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = u + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	c = h
	goto d
f:
	o = 0
	U = m.G1
	V = Fn9802(m, l3, l1+l2<<2, b+64, o, b+76, l2, l, U+45578, o)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if V < o {
		goto t
	}
	if l2 != 0 {
		c = e
		goto d
	}
	if e != 0 {
		c = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 45578
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 102944
	W = m.G15
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = m.Env.PyErr_Format(m, X, g+102398, b+32)
	a = m.M
	goto a
k:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < t {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = t + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto f
b:
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto j
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	r = k
	goto g
o:
	ap = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[228])))
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < O {
		k = q
		f = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = O + 1
	aq = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[228])))
	k = ar
	f = c
	goto b
n:
	C = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ah = m.G25
	if C == ah {
		ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
		j = ai & 1
		goto c
	}
	aj = m.G22
	if C == aj {
		at = *(*float64)(unsafe.Add(a, uint32(d)+8))
		j = base.F64_eq(at, float64(0))
		goto c
	}
	ak = m.Env.PyObject_RichCompare(m, d, B, int32(2))
	a = m.M
	D = Fn9833(m, ak)
	a = m.M
	if D < 0 {
		J = d
		K = A
		goto r
	}
	j = D
	goto c
p:
	ao = m.Env.PyObject_GetAttr(m, c, G)
	a = m.M
	p = ao
	goto q
}
func Fn9951(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, U, b, V, r, s, w, t, W, X, f, l, Y, Z, aa, n int32
	var x, e, y, ab, u, ac, h, z, o, ad, ae, af, A, B, C, ag int32
	var ah, ai, D, c, aj, ak, E, F, d, al, G, am, an, H, ao, ap int32
	var aq, ar, I, J, p, K, L, N, O, P, i, j, Q, g, q, R int32
	var S, T, k int32
	var as int64
	_, _ = aa, af
	v = 0
	U = m.G0
	b = U - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	V = m.G1
	as = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[230])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = as
	if l3 == v {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto a
	}
	if r == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 17412
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 102944
	ad = m.G15
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, o+102398, b)
	a = m.M
a:
	T = m.G1
	Fn9710(m, T+17402, 1407, T+2355)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		k = g
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < R {
		k = g
		goto c
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = S
	if S != 0 {
		k = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	k = g
	goto c
b:
	Fn9694(m, i)
	a = m.M
	Fn9694(m, j)
	a = m.M
	Q = m.G1
	Fn9710(m, Q+17402, 1408, Q+2355)
	a = m.M
	g = 0
	goto d
i:
	i = P
	j = 0
	goto b
j:
	P = 0
	goto i
e:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ak = m.G29
	if aj != ak {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		d = e
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = E + 1
	d = e
k:
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	G = *(*int32)(unsafe.Add(a, uint32(al)+64))
	if G == 0 {
		goto q
	}
	am = m.G1
	an = m.Env.Py_EnterRecursiveCall(m, am+10679)
	a = m.M
	if an != 0 {
		i = c
		j = d
		goto b
	}
	H = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, c, d, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if H != 0 {
		p = H
		goto l
	}
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao != 0 {
		i = c
		j = d
		goto b
	}
	ap = m.G1
	aq = m.G16
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	m.Env.PyErr_SetString(m, ar, ap+42561)
	a = m.M
	i = c
	j = d
	goto b
r:
	C = m.Env.PyErr_Occurred(m)
	a = m.M
	if C == 0 {
		goto s
	}
	ag = m.G17
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_GivenExceptionMatches(m, C, ah)
	a = m.M
	if ai == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
s:
	D = Fn9729(m, u)
	a = m.M
	if D == 0 {
		goto j
	}
	c = D
	goto e
t:
	if f == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < A {
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	if B != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
f:
	y = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[231])))
	u = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[232])))
	ac = *(*int32)(unsafe.Add(a, uint32(u)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, ab, u, ac)
	a = m.M
	if h == 0 {
		goto r
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < z {
		c = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = z + 1
	c = h
	goto e
g:
	if l2 != 1 {
		goto o
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < x {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = x + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	e = n
	goto f
h:
	t = 0
	W = m.G1
	X = Fn9802(m, l3, l1+l2<<2, b+64, t, b+76, l2, r, W+17412, t)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X < t {
		goto t
	}
	if l2 != 0 {
		e = f
		goto f
	}
	if f != 0 {
		e = f
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 17412
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 102944
	Y = m.G15
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, l+102398, b+32)
	a = m.M
	goto a
n:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < w {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = w + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto h
p:
	F = m.Env.PySequence_Tuple(m, e)
	a = m.M
	if F == 0 {
		P = c
		goto i
	}
	d = F
	goto k
l:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto m
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		g = p
		goto d
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if O != 0 {
		g = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = p
	goto d
q:
	I = 0
	J = m.Env.PyObject_Call(m, c, d, I)
	a = m.M
	if J == I {
		i = c
		j = d
		goto b
	}
	p = J
	goto l
}
func Fn10513(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, b, y, S, i, z, p, A, q, B, r, T, U, s, C, t int32
	var D, j, V, W, X, u, Y, Z, E, v, w, F, aa, G, H, x int32
	var d, e, ab, ac, ad, ae, I, c, f, k, J, K, g, l, af, ag int32
	var ah, n, L, N, o, O, P, Q, h int32
	var ai int64
	_, _ = X, ah
	R = m.G0
	b = R - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	ai = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	if l3 == 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto c
	}
	if i == 0 {
		goto h
	}
	z = l1 + l2<<2
	switch l2 {
	case 0:
		goto k
	case 1:
		goto i
	case 2:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 71987
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 21592
	V = m.G15
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, j+102398, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < O {
		goto f
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = P
	if P != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	Q = m.G1
	Fn10340(m, Q+71962, 305, Q+2409)
	a = m.M
	h = 0
e:
	m.G0 = b + 80
	return h
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 71987
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 21592
	af = m.G15
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, l+102398, b+32)
	a = m.M
	goto c
n:
	g = d + 2
	goto a
o:
	g = d + 3
	goto a
b:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f + 1
	if f == 1073741823 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if f != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if k == 0 {
		h = c
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < J {
		h = c
		goto e
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = K
	if K != 0 {
		h = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	h = c
	goto e
j:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto p
	}
	v = l2
	w = b + 72 + l2<<2
	F = E
q:
	aa = *(*int32)(unsafe.Add(a, uint32(w)))
	if aa == 0 {
		g = v
		goto a
	}
	G = v + 1
	H = F + -1
	if H != 0 {
		v = G
		w = w + 4
		F = H
		goto q
	}
	x = G
p:
	if uint32(l2+1) < 3 {
		goto b
	}
	d = x
	e = b + 72 + x<<2
r:
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if ab == 0 {
		g = d
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ac != 0 {
		goto s
	}
	g = d + 1
	goto a
k:
	u = 0
	Y = m.G1
	Z = Fn10470(m, l3, z, b+56, u, b+72, l2, i, Y+71987, u)
	a = m.M
	if Z < u {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto b
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < B {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	r = 0
	T = m.G1
	U = Fn10470(m, l3, z, b+56, r, b+72, l2, i, T+71987, r)
	a = m.M
	if U < r {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto i
s:
	ad = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ad == 0 {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ae == 0 {
		goto o
	}
	I = d + 4
	if I != 2 {
		d = I
		e = e + 16
		goto r
	}
	goto b
	goto b
}
func Fn10522(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, U, b, V, o, p, w, q, W, X, d, j, Y, Z, aa, k int32
	var x, r, y, ab, s, ac, f, z, l, ad, ae, af, A, B, C, ag int32
	var ah, ai, D, c, aj, ak, t, u, E, F, G, H, e, g, I, J int32
	var K, L, N, O, P, Q, h, n, R, S, T, i int32
	var al int64
	_, _ = aa, af
	v = 0
	U = m.G0
	b = U - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	V = m.G1
	al = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[235])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = al
	if l3 == v {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto a
	}
	if o == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 41626
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 102944
	ad = m.G15
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, l+102398, b)
	a = m.M
a:
	T = m.G1
	Fn10340(m, T+41521, 334, T+2409)
	a = m.M
	i = 0
b:
	m.G0 = b + 64
	return i
i:
	n = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if n == 0 {
		i = h
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < R {
		i = h
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = S
	if S != 0 {
		i = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	i = h
	goto b
c:
	Q = m.G1
	Fn10340(m, Q+41521, 335, Q+2409)
	a = m.M
	h = 0
	goto i
d:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = m.G28
	if aj == ak {
		goto n
	}
	e = 0
	g = c
	I = b + 60
	J = -2147483647
o:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	K = Fn10330(m, g, I, J)
	a = m.M
	if e == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < L {
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	if N != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		goto j
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	if K != 0 {
		h = K
		goto i
	}
	goto c
p:
	C = m.Env.PyErr_Occurred(m)
	a = m.M
	if C == 0 {
		goto q
	}
	ag = m.G17
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_GivenExceptionMatches(m, C, ah)
	a = m.M
	if ai == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
q:
	D = Fn10347(m, s)
	a = m.M
	if D == 0 {
		goto c
	}
	c = D
	goto d
r:
	if d == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
f:
	y = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[236])))
	s = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[237])))
	ac = *(*int32)(unsafe.Add(a, uint32(s)+12))
	f = m.Env.X_PyDict_GetItem_KnownHash(m, ab, s, ac)
	a = m.M
	if f == 0 {
		goto p
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		c = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = z + 1
	c = f
	goto d
g:
	if l2 != 1 {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < x {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = x + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	r = k
	goto f
h:
	q = 0
	W = m.G1
	X = Fn10470(m, l3, l1+l2<<2, b+56, q, b+52, l2, o, W+41626, q)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if X < q {
		goto r
	}
	if l2 != 0 {
		r = d
		goto f
	}
	if d != 0 {
		r = d
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 41626
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 102944
	Y = m.G15
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, j+102398, b+32)
	a = m.M
	goto a
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < w {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = w + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	goto h
n:
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
u:
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < F {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = F + 1
v:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto k
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	e = u
	g = t
	I = b + 56
	J = 2
	goto o
}
func Fn10523(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, U, b, V, o, p, w, q, W, X, d, j, Y, Z, aa, k int32
	var x, r, y, ab, s, ac, f, z, l, ad, ae, af, A, B, C, ag int32
	var ah, ai, D, c, aj, ak, t, u, E, F, G, H, e, g, I, J int32
	var K, L, N, O, P, Q, h, n, R, S, T, i int32
	var al int64
	_, _ = aa, af
	v = 0
	U = m.G0
	b = U - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	V = m.G1
	al = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[235])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = al
	if l3 == v {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto a
	}
	if o == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 41626
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 102944
	ad = m.G15
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, l+102398, b)
	a = m.M
a:
	T = m.G1
	Fn10340(m, T+41596, 341, T+2409)
	a = m.M
	i = 0
b:
	m.G0 = b + 64
	return i
i:
	n = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if n == 0 {
		i = h
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < R {
		i = h
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = S
	if S != 0 {
		i = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	i = h
	goto b
c:
	Q = m.G1
	Fn10340(m, Q+41596, 342, Q+2409)
	a = m.M
	h = 0
	goto i
d:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = m.G28
	if aj == ak {
		goto n
	}
	e = 0
	g = c
	I = b + 60
	J = -2147483647
o:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	K = Fn10330(m, g, I, J)
	a = m.M
	if e == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < L {
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	if N != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		goto j
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	if K != 0 {
		h = K
		goto i
	}
	goto c
p:
	C = m.Env.PyErr_Occurred(m)
	a = m.M
	if C == 0 {
		goto q
	}
	ag = m.G17
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_GivenExceptionMatches(m, C, ah)
	a = m.M
	if ai == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
q:
	D = Fn10347(m, s)
	a = m.M
	if D == 0 {
		goto c
	}
	c = D
	goto d
r:
	if d == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
f:
	y = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[236])))
	s = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[238])))
	ac = *(*int32)(unsafe.Add(a, uint32(s)+12))
	f = m.Env.X_PyDict_GetItem_KnownHash(m, ab, s, ac)
	a = m.M
	if f == 0 {
		goto p
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		c = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = z + 1
	c = f
	goto d
g:
	if l2 != 1 {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < x {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = x + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	r = k
	goto f
h:
	q = 0
	W = m.G1
	X = Fn10470(m, l3, l1+l2<<2, b+56, q, b+52, l2, o, W+41626, q)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if X < q {
		goto r
	}
	if l2 != 0 {
		r = d
		goto f
	}
	if d != 0 {
		r = d
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 41626
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 102944
	Y = m.G15
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, j+102398, b+32)
	a = m.M
	goto a
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < w {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = w + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	goto h
n:
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
u:
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < F {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = F + 1
v:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto k
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	e = u
	g = t
	I = b + 56
	J = 2
	goto o
}
func Fn10824(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, Q, b, R, o, p, v, S, T, d, k, U, V, W, l, w int32
	var e, X, x, Y, y, Z, n, aa, ab, ac, z, A, ad, f, g, ae int32
	var af, c, B, C, ag, ah, D, E, F, G, H, ai, aj, ak, al, q int32
	var r, s, I, J, am, K, t, L, h, i, N, O, P, j int32
	var an int64
	_, _ = W, ac
	u = 0
	Q = m.G0
	b = Q - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	R = m.G1
	an = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[239])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
	if l3 == u {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto a
	}
	if o == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 65093
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 102944
	aa = m.G15
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, n+102398, b)
	a = m.M
a:
	P = m.G1
	Fn10645(m, P+65083, 354, P+2510)
	a = m.M
	j = 0
b:
	m.G0 = b + 80
	return j
g:
	g = 0
	if f == g {
		r = g
		s = g
		goto h
	}
	ae = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[241])))
	c = m.Env.PyNumber_Rshift(m, f, af)
	a = m.M
	if c != 0 {
		goto o
	}
	r = 0
	s = f
h:
	Fn10620(m, s)
	a = m.M
	Fn10620(m, r)
	a = m.M
	I = m.G1
	Fn10645(m, I+65083, 356, I+2510)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if J != 0 {
		h = J
		i = g
		goto c
	}
	j = g
	goto b
p:
	ad = m.Env.PyObject_GetAttr(m, e, x)
	a = m.M
	f = ad
	goto g
q:
	if d == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
d:
	X = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[240])))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	y = *(*int32)(unsafe.Add(a, uint32(Y)+72))
	if y == 0 {
		goto p
	}
	Z = m.T0[y].(func(*base.Module, int32, int32) int32)(m, e, x)
	a = m.M
	f = Z
	goto g
e:
	if l2 != 1 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	e = l
	goto d
f:
	S = m.G1
	T = Fn10745(m, l3, l1+l2<<2, b+64, b+76, l2, o, S+65093)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if T < 0 {
		goto q
	}
	if l2 != 0 {
		e = d
		goto d
	}
	if d != 0 {
		e = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 65093
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 102944
	U = m.G15
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, k+102398, b+32)
	a = m.M
	goto a
m:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < v {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = v + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto f
c:
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		j = i
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	if O != 0 {
		j = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = i
	goto b
i:
	if 1073741823 < t {
		goto j
	}
	L = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	h = e
	i = K
	goto c
t:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	K = q
	t = am
	goto i
o:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < B {
		goto k
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	if C != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = m.G25
	if ag != ah {
		goto u
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if D&1 == 0 {
		goto v
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if E <= 1073741823 {
		goto w
	}
	h = e
	i = c
	goto c
l:
	if q != 0 {
		goto t
	}
	r = c
	s = 0
	goto h
u:
	aj = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[242])))
	al = m.Env.PyNumber_And(m, c, ak)
	a = m.M
	q = al
	goto l
v:
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if D&2 == 0 {
		H = G
		goto x
	}
	H = 1073741824 - G
x:
	ai = m.Env.PyLong_FromLong(m, H&65535)
	a = m.M
	q = ai
	goto l
w:
	F = E + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	K = c
	t = F
	goto i
}
func Fn10825(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, Q, b, R, o, p, v, S, T, d, k, U, V, W, l, w int32
	var e, X, x, Y, y, Z, n, aa, ab, ac, z, A, ad, f, g, ae int32
	var af, c, B, C, ag, ah, D, E, F, G, H, ai, aj, ak, al, q int32
	var r, s, I, J, am, K, t, L, h, i, N, O, P, j int32
	var an int64
	_, _ = W, ac
	u = 0
	Q = m.G0
	b = Q - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	R = m.G1
	an = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[239])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
	if l3 == u {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto a
	}
	if o == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 39661
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 102944
	aa = m.G15
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, n+102398, b)
	a = m.M
a:
	P = m.G1
	Fn10645(m, P+39651, 358, P+2510)
	a = m.M
	j = 0
b:
	m.G0 = b + 80
	return j
g:
	g = 0
	if f == g {
		r = g
		s = g
		goto h
	}
	ae = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[243])))
	c = m.Env.PyNumber_Rshift(m, f, af)
	a = m.M
	if c != 0 {
		goto o
	}
	r = 0
	s = f
h:
	Fn10620(m, s)
	a = m.M
	Fn10620(m, r)
	a = m.M
	I = m.G1
	Fn10645(m, I+39651, 360, I+2510)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if J != 0 {
		h = J
		i = g
		goto c
	}
	j = g
	goto b
p:
	ad = m.Env.PyObject_GetAttr(m, e, x)
	a = m.M
	f = ad
	goto g
q:
	if d == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
d:
	X = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[240])))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	y = *(*int32)(unsafe.Add(a, uint32(Y)+72))
	if y == 0 {
		goto p
	}
	Z = m.T0[y].(func(*base.Module, int32, int32) int32)(m, e, x)
	a = m.M
	f = Z
	goto g
e:
	if l2 != 1 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	e = l
	goto d
f:
	S = m.G1
	T = Fn10745(m, l3, l1+l2<<2, b+64, b+76, l2, o, S+39661)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if T < 0 {
		goto q
	}
	if l2 != 0 {
		e = d
		goto d
	}
	if d != 0 {
		e = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 39661
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 102944
	U = m.G15
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, k+102398, b+32)
	a = m.M
	goto a
m:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < v {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = v + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto f
c:
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		j = i
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	if O != 0 {
		j = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = i
	goto b
i:
	if 1073741823 < t {
		goto j
	}
	L = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	h = e
	i = K
	goto c
t:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	K = q
	t = am
	goto i
o:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < B {
		goto k
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	if C != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = m.G25
	if ag != ah {
		goto u
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if D&1 == 0 {
		goto v
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if E <= 1073741823 {
		goto w
	}
	h = e
	i = c
	goto c
l:
	if q != 0 {
		goto t
	}
	r = c
	s = 0
	goto h
u:
	aj = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[242])))
	al = m.Env.PyNumber_And(m, c, ak)
	a = m.M
	q = al
	goto l
v:
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if D&2 == 0 {
		H = G
		goto x
	}
	H = 1073741824 - G
x:
	ai = m.Env.PyLong_FromLong(m, H&65535)
	a = m.M
	q = ai
	goto l
w:
	F = E + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	K = c
	t = F
	goto i
}
func Fn10862(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Z, b, aa, r, ab, s, ac, o, ad, g, t, u, ae, af, ag, v int32
	var c, ah, w, ai, x, aj, ak, d, y, z, al, am, p, q, A, B int32
	var C, D, f, h, E, F, an, ao, i, G, H, I, J, ap, aq, K int32
	var e, L, ar, N, as, O, P, at, au, Q, k, l, R, S, j, av int32
	var T, aw, U, ax, V, W, X, Y, n int32
	Z = m.G0
	b = Z - 16
	m.G0 = b
	aa = m.G25
	r = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < r {
		goto n
	}
	ab = m.G25
	*(*int32)(unsafe.Add(a, uint32(ab))) = r + 1
n:
	s = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[244])))
	o = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[245])))
	ad = *(*int32)(unsafe.Add(a, uint32(o)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, ac, o, ad)
	a = m.M
	if g == 0 {
		goto o
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		c = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = t + 1
	c = g
e:
	ah = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[246])))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = *(*int32)(unsafe.Add(a, uint32(ai)+72))
	if x == 0 {
		goto p
	}
	aj = m.T0[x].(func(*base.Module, int32, int32) int32)(m, c, w)
	a = m.M
	d = aj
q:
	if d == 0 {
		j = c
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		goto g
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	al = *(*int32)(unsafe.Add(a, uint32(d)+4))
	am = m.G28
	if al == am {
		goto r
	}
	f = 0
	h = d
	E = b + 12
	F = -2147483647
s:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	an = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao
	i = Fn10635(m, h, E, F)
	a = m.M
	if f == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < G {
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	if H != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
b:
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < I {
		goto h
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	if J != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	if i == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	ap = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[248])))
	K = m.G25
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	e = m.Env.PyObject_VectorcallMethod(m, aq, b+8, int32(-2147483646), int32(0))
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < L {
		goto i
	}
	ar = m.G25
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = N
	if N != 0 {
		goto i
	}
	as = m.G25
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
i:
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		goto j
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	if e == 0 {
		goto a
	}
	at = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[249])))
	Q = 0
	k = Fn10759(m, e, au, Q)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if k == Q {
		goto t
	}
	if 1073741823 < l {
		n = k
		goto d
	}
	R = l + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		n = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	n = k
d:
	m.G0 = b + 16
	return n
a:
	Y = m.G1
	Fn10645(m, Y+61220, 672, Y+2510)
	a = m.M
	n = 0
	goto d
k:
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	goto a
f:
	av = m.G25
	T = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < T {
		goto l
	}
	aw = m.G25
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = U
	if U != 0 {
		goto l
	}
	ax = m.G25
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
l:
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
	X = j
	goto k
c:
	j = 0
	goto f
o:
	u = m.Env.PyErr_Occurred(m)
	a = m.M
	if u == 0 {
		goto u
	}
	ae = m.G17
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_GivenExceptionMatches(m, u, af)
	a = m.M
	if ag == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
u:
	v = Fn10651(m, o)
	a = m.M
	if v == 0 {
		goto c
	}
	c = v
	goto e
p:
	ak = m.Env.PyObject_GetAttr(m, c, w)
	a = m.M
	d = ak
	goto q
r:
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < A {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = A + 1
v:
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < B {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = B + 1
w:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		goto m
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	f = q
	h = p
	E = b + 8
	F = 2
	goto s
t:
	if 1073741823 < l {
		goto a
	}
	S = l + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		goto a
	}
	X = e
	goto k
}
func Fn11021(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, at, au, av, aw, ax, c, E, ay, d, az, aA, aB, aC, F int32
	var aD, G, r, H, s, t, I, J, u, K, aE, g, L, v, w, N int32
	var aF, O, x, f, aG, aH, aI, l, y, P, z, Q, aJ, R, A, S int32
	var aK, T, h, B, aL, C, aM, U, V, W, n, X, Y, aN, aO, aP int32
	var Z, aQ, aR, aS, i, aa, ab, aT, ac, ad, ae, o, af, ag, j, ah int32
	var ai, aU, D, p, aj, ak, aV, aW, k, al, am, an, ao, ap, q, aq int32
	var ar, e int32
	_, _ = aS, aW
	as = m.G0
	b = as - 32
	m.G0 = b
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	au = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(au)
	if at == 0 {
		goto q
	}
	av = m.G1
	aw = m.G35
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	m.Env.PyErr_SetString(m, ax, av+45484)
	a = m.M
	e = 0
a:
	m.G0 = b + 32
	return e
q:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = E + 1
r:
	ay = m.G40
	d = *(*int32)(unsafe.Add(a, uint32(ay)))
	if l1 == d {
		goto s
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+84))
	if -1 < aA {
		goto f
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if aB&64 == 0 {
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	F = *(*int32)(unsafe.Add(a, uint32(aC)+84))
	if -1 < F {
		goto k
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aD&64 == 0 {
		goto k
	}
	G = 1
	if l1 == d {
		g = G
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if r == 0 {
		goto t
	}
	H = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if 1 <= H {
		goto u
	}
	L = 0
v:
	C = L
l:
	if C == 0 {
		goto w
	}
s:
	aM = Fn11024(m, c)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto m
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = W
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n == W {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < X {
		goto g
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Y
	if Y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	if 0 <= aM {
		goto e
	}
x:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	aq = Fn11007(m, l0, q, b)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(q)
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	if aq != 1 {
		goto y
	}
	e = ar
	goto a
e:
	Fn11025(m, l1, l2, l3, 0)
	a = m.M
	goto x
w:
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[250])))
	if aO != aP {
		goto z
	}
	Z = Fn11021(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Z
	j = Z
h:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto n
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if j == 0 {
		goto A
	}
	aU = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aU)
	e = j
	goto a
f:
	aL = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	C = aL
	goto l
k:
	if F&67108864 == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= v {
		goto B
	}
	B = 0
o:
	C = B
	goto l
b:
	L = g
	goto v
t:
	u = l1
C:
	if u == 0 {
		goto D
	}
	K = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if K != d {
		u = K
		goto C
	}
	g = G
	goto b
u:
	s = r + 16
	t = H + -1
E:
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	J = base.B2i32(I == d)
	if I == d {
		g = J
		goto b
	}
	if t != 0 {
		s = s + 4
		t = t + -1
		goto E
	}
	g = J
	goto b
D:
	aE = m.G20
	g = base.B2i32(d == aE)
	goto b
B:
	w = d + 16
	N = v
F:
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	if l1 == aF {
		goto G
	}
	O = N + -1
	if O != 0 {
		w = w + 4
		N = O
		goto F
	}
	x = 0
H:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+x<<2)))
	aG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+84))
	if -1 < aH {
		goto c
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aI&64 == 0 {
		goto c
	}
	l = 1
	if l1 == f {
		h = l
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if y == 0 {
		goto I
	}
	P = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if P < 1 {
		goto c
	}
	z = y + 16
	Q = P
J:
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if aJ == f {
		h = l
		goto d
	}
	R = Q + -1
	if R == 0 {
		goto c
	}
	z = z + 4
	Q = R
	goto J
G:
	B = 1
	goto o
d:
	B = h
	goto o
K:
	h = 0
	goto d
c:
	T = x + 1
	if T != v {
		x = T
		goto H
	}
	goto K
I:
	A = l1
L:
	if A == 0 {
		goto M
	}
	S = *(*int32)(unsafe.Add(a, uint32(A)+128))
	if S != f {
		A = S
		goto L
	}
	h = l
	goto d
M:
	aK = m.G20
	if f == aK {
		h = l
		goto d
	}
	goto c
N:
	Fn11012(m, l0)
	a = m.M
	goto e
z:
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[251])))
	aS = m.Env.PyObject_GetOptionalAttr(m, c, aR, b)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i != 0 {
		goto O
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto p
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	aT = m.Env.PyErr_Occurred(m)
	a = m.M
	if aT == 0 {
		goto N
	}
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ac)
	e = ac
	goto a
O:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto P
	}
	ad = 1
Q:
	ae = 0
	o = Fn10989(m, i, b|4, ad+base.B2i32(l3 != ae)|-2147483648, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < af {
		j = o
		goto h
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ag
	if ag != 0 {
		j = o
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = o
	goto h
P:
	ad = 2
	goto Q
A:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p == D {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	aV = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aW = Fn11013(m, aV, b)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	al = Fn11007(m, l0, k, b+28)
	a = m.M
	if k == 0 {
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < am {
		goto j
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = an
	if an != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ao)
	ap = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if al == 1 {
		e = ap
		goto a
	}
	Fn11008(m, al, ap, 0)
	a = m.M
	e = ao
	goto a
y:
	Fn11008(m, aq, ar, 0)
	a = m.M
	e = q
	goto a
}
func Fn11164(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, V, b, W, s, t, w, u, X, Y, e, l, Z, aa, ab, n int32
	var x, g, y, o, z, ac, A, B, c, ad, p, ae, af, ag, C, D int32
	var ah, E, F, G, H, I, f, J, ai, h, aj, ak, al, am, an, q int32
	var K, L, i, N, O, P, Q, R, S, d, r, T, U, j int32
	var ao, k int64
	_, _, _ = ab, ad, ag
	v = 0
	V = m.G0
	b = V - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	W = m.G1
	ao = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[252])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ao
	if l3 == v {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto a
	}
	if s == 0 {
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 16104
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 102944
	ae = m.G15
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, p+102398, b)
	a = m.M
a:
	I = m.G1
	Fn10991(m, I+15952, 173, I+2375)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		j = d
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < T {
		j = d
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = U
	if U != 0 {
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	j = d
	goto c
h:
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	d = R
	goto b
d:
	N = m.G1
	Fn10991(m, N+15952, 173, N+2375)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		d = 0
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	Q = 0
	if P != 0 {
		d = Q
		goto b
	}
	R = Q
	S = i
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = J + 1
m:
	ai = m.G2
	h = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[250])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[255])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[256])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[257])))
	an = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[258])))
	q = Fn11166(m, aj, ai+6101, ak, f, al, am, an)
	a = m.M
	if q == 0 {
		i = f
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		d = q
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L == 0 {
		R = q
		S = f
		goto h
	}
	d = q
	goto b
j:
	ah = *(*int32)(unsafe.Add(a, uint32(o)+152))
	E = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if E != 0 {
		f = E
		goto i
	}
	F = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		i = F
		goto d
	}
	H = m.G5
	*(*int32)(unsafe.Add(a, uint32(H))) = G + 1
	i = H
	goto d
n:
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
e:
	y = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[253])))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[254])))
	if z < 1 {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if ac != 40 {
		goto j
	}
	A = m.G1
	B = z + -1
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[254]))) = B
	c = *(*int32)(unsafe.Add(a, uint32(A+958852+B<<2)+1644))
	k = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(c))) = k
	ad = m.Env.PyObject_Init(m, c, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	f = c
	goto i
f:
	if l2 != 1 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < x {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = x + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	g = n
	goto e
g:
	u = 0
	X = m.G1
	Y = Fn11118(m, l3, l1+l2<<2, b+64, u, b+76, l2, s, X+16104, u)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y < u {
		goto n
	}
	if l2 != 0 {
		g = e
		goto e
	}
	if e != 0 {
		g = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 16104
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 102944
	Z = m.G15
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, l+102398, b+32)
	a = m.M
	goto a
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < w {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = w + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto g
}
func Fn11168(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, V, b, W, s, t, w, u, X, Y, e, k, Z, aa, ab, l int32
	var x, g, y, n, z, ac, A, B, c, ad, o, ae, af, ag, C, D int32
	var ah, E, F, G, H, I, f, J, ai, h, aj, ak, al, am, an, p int32
	var K, L, i, N, O, P, Q, R, S, d, q, T, U, j int32
	var ao, r int64
	_, _, _ = ab, ad, ag
	v = 0
	V = m.G0
	b = V - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	W = m.G1
	ao = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[252])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ao
	if l3 == v {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto a
	}
	if s == 0 {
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
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 11753
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 102944
	ae = m.G15
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, o+102398, b)
	a = m.M
a:
	I = m.G1
	Fn10991(m, I+11604, 179, I+2375)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		j = d
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < T {
		j = d
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = U
	if U != 0 {
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = d
	goto c
h:
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	d = R
	goto b
d:
	N = m.G1
	Fn10991(m, N+11604, 179, N+2375)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		d = 0
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	Q = 0
	if P != 0 {
		d = Q
		goto b
	}
	R = Q
	S = i
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = J + 1
m:
	ai = m.G2
	h = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[250])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[261])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[262])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[263])))
	an = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[258])))
	p = Fn11166(m, aj, ai+6102, ak, f, al, am, an)
	a = m.M
	if p == 0 {
		i = f
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		d = p
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L == 0 {
		R = p
		S = f
		goto h
	}
	d = p
	goto b
j:
	ah = *(*int32)(unsafe.Add(a, uint32(n)+152))
	E = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if E != 0 {
		f = E
		goto i
	}
	F = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		i = F
		goto d
	}
	H = m.G5
	*(*int32)(unsafe.Add(a, uint32(H))) = G + 1
	i = H
	goto d
n:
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
e:
	y = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[259])))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[260])))
	if z < 1 {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ac != 36 {
		goto j
	}
	A = m.G1
	B = z + -1
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[260]))) = B
	c = *(*int32)(unsafe.Add(a, uint32(A+958852+B<<2)+1680))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	r = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(c))) = r
	ad = m.Env.PyObject_Init(m, c, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	f = c
	goto i
f:
	if l2 != 1 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < x {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = x + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	g = l
	goto e
g:
	u = 0
	X = m.G1
	Y = Fn11118(m, l3, l1+l2<<2, b+64, u, b+76, l2, s, X+11753, u)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y < u {
		goto n
	}
	if l2 != 0 {
		g = e
		goto e
	}
	if e != 0 {
		g = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 11753
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 102944
	Z = m.G15
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, k+102398, b+32)
	a = m.M
	goto a
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < w {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = w + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto g
}
func Fn11173(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, V, b, W, s, t, w, u, X, Y, e, k, Z, aa, ab, l int32
	var x, g, y, n, z, ac, A, B, c, ad, o, ae, af, ag, C, D int32
	var ah, E, F, G, H, I, f, J, ai, h, aj, ak, al, am, an, p int32
	var K, L, i, N, O, P, Q, R, S, d, q, T, U, j int32
	var ao, r int64
	_, _, _ = ab, ad, ag
	v = 0
	V = m.G0
	b = V - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	W = m.G1
	ao = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[252])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ao
	if l3 == v {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto a
	}
	if s == 0 {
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
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 18574
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 102944
	ae = m.G15
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, o+102398, b)
	a = m.M
a:
	I = m.G1
	Fn10991(m, I+18419, 198, I+2375)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		j = d
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < T {
		j = d
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = U
	if U != 0 {
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = d
	goto c
h:
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	d = R
	goto b
d:
	N = m.G1
	Fn10991(m, N+18419, 198, N+2375)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		d = 0
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	Q = 0
	if P != 0 {
		d = Q
		goto b
	}
	R = Q
	S = i
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = J + 1
m:
	ai = m.G2
	h = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[250])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[266])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[267])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[268])))
	an = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[258])))
	p = Fn11166(m, aj, ai+6104, ak, f, al, am, an)
	a = m.M
	if p == 0 {
		i = f
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		d = p
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L == 0 {
		R = p
		S = f
		goto h
	}
	d = p
	goto b
j:
	ah = *(*int32)(unsafe.Add(a, uint32(n)+152))
	E = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if E != 0 {
		f = E
		goto i
	}
	F = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		i = F
		goto d
	}
	H = m.G5
	*(*int32)(unsafe.Add(a, uint32(H))) = G + 1
	i = H
	goto d
n:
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
e:
	y = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[264])))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[265])))
	if z < 1 {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ac != 36 {
		goto j
	}
	A = m.G1
	B = z + -1
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[265]))) = B
	c = *(*int32)(unsafe.Add(a, uint32(A+958852+B<<2)+1752))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	r = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(c))) = r
	ad = m.Env.PyObject_Init(m, c, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	f = c
	goto i
f:
	if l2 != 1 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < x {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = x + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	g = l
	goto e
g:
	u = 0
	X = m.G1
	Y = Fn11118(m, l3, l1+l2<<2, b+64, u, b+76, l2, s, X+18574, u)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y < u {
		goto n
	}
	if l2 != 0 {
		g = e
		goto e
	}
	if e != 0 {
		g = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 18574
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 102944
	Z = m.G15
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, k+102398, b+32)
	a = m.M
	goto a
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < w {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = w + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto g
}
func Fn11197(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, V, b, W, s, t, w, u, X, Y, e, l, Z, aa, ab, n int32
	var x, g, y, o, z, ac, A, B, c, ad, p, ae, af, ag, C, D int32
	var ah, E, F, G, H, I, f, J, ai, h, aj, ak, al, am, an, q int32
	var K, L, i, N, O, P, Q, R, S, d, r, T, U, j int32
	var ao, k int64
	_, _, _ = ab, ad, ag
	v = 0
	V = m.G0
	b = V - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	W = m.G1
	ao = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[252])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ao
	if l3 == v {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto a
	}
	if s == 0 {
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 16104
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 102944
	ae = m.G15
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, p+102398, b)
	a = m.M
a:
	I = m.G1
	Fn10991(m, I+15920, 366, I+2375)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		j = d
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < T {
		j = d
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = U
	if U != 0 {
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	j = d
	goto c
h:
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	d = R
	goto b
d:
	N = m.G1
	Fn10991(m, N+15920, 366, N+2375)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		d = 0
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	Q = 0
	if P != 0 {
		d = Q
		goto b
	}
	R = Q
	S = i
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = J + 1
m:
	ai = m.G2
	h = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[250])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[271])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[256])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[272])))
	an = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[258])))
	q = Fn11166(m, aj, ai+6106, ak, f, al, am, an)
	a = m.M
	if q == 0 {
		i = f
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		d = q
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L == 0 {
		R = q
		S = f
		goto h
	}
	d = q
	goto b
j:
	ah = *(*int32)(unsafe.Add(a, uint32(o)+152))
	E = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if E != 0 {
		f = E
		goto i
	}
	F = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		i = F
		goto d
	}
	H = m.G5
	*(*int32)(unsafe.Add(a, uint32(H))) = G + 1
	i = H
	goto d
n:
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
e:
	y = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[269])))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[270])))
	if z < 1 {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if ac != 40 {
		goto j
	}
	A = m.G1
	B = z + -1
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[270]))) = B
	c = *(*int32)(unsafe.Add(a, uint32(A+958852+B<<2)+1788))
	k = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(c))) = k
	ad = m.Env.PyObject_Init(m, c, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	f = c
	goto i
f:
	if l2 != 1 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < x {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = x + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	g = n
	goto e
g:
	u = 0
	X = m.G1
	Y = Fn11118(m, l3, l1+l2<<2, b+64, u, b+76, l2, s, X+16104, u)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y < u {
		goto n
	}
	if l2 != 0 {
		g = e
		goto e
	}
	if e != 0 {
		g = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 16104
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 102944
	Z = m.G15
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, l+102398, b+32)
	a = m.M
	goto a
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < w {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = w + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto g
}
func Fn11201(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, V, b, W, s, t, w, u, X, Y, e, k, Z, aa, ab, l int32
	var x, g, y, n, z, ac, A, B, c, ad, o, ae, af, ag, C, D int32
	var ah, E, F, G, H, I, f, J, ai, h, aj, ak, al, am, an, p int32
	var K, L, i, N, O, P, Q, R, S, d, q, T, U, j int32
	var ao, r int64
	_, _, _ = ab, ad, ag
	v = 0
	V = m.G0
	b = V - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	W = m.G1
	ao = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[252])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ao
	if l3 == v {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto a
	}
	if s == 0 {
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
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 18574
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 102944
	ae = m.G15
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, o+102398, b)
	a = m.M
a:
	I = m.G1
	Fn10991(m, I+18386, 380, I+2375)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		j = d
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < T {
		j = d
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = U
	if U != 0 {
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = d
	goto c
h:
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	d = R
	goto b
d:
	N = m.G1
	Fn10991(m, N+18386, 380, N+2375)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		d = 0
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	Q = 0
	if P != 0 {
		d = Q
		goto b
	}
	R = Q
	S = i
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = J + 1
m:
	ai = m.G2
	h = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[250])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[275])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[267])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[276])))
	an = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[258])))
	p = Fn11166(m, aj, ai+6108, ak, f, al, am, an)
	a = m.M
	if p == 0 {
		i = f
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		d = p
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L == 0 {
		R = p
		S = f
		goto h
	}
	d = p
	goto b
j:
	ah = *(*int32)(unsafe.Add(a, uint32(n)+152))
	E = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if E != 0 {
		f = E
		goto i
	}
	F = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		i = F
		goto d
	}
	H = m.G5
	*(*int32)(unsafe.Add(a, uint32(H))) = G + 1
	i = H
	goto d
n:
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
e:
	y = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[273])))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[274])))
	if z < 1 {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ac != 36 {
		goto j
	}
	A = m.G1
	B = z + -1
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[274]))) = B
	c = *(*int32)(unsafe.Add(a, uint32(A+958852+B<<2)+1860))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	r = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(c))) = r
	ad = m.Env.PyObject_Init(m, c, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	f = c
	goto i
f:
	if l2 != 1 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < x {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = x + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	g = l
	goto e
g:
	u = 0
	X = m.G1
	Y = Fn11118(m, l3, l1+l2<<2, b+64, u, b+76, l2, s, X+18574, u)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y < u {
		goto n
	}
	if l2 != 0 {
		g = e
		goto e
	}
	if e != 0 {
		g = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 18574
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 102944
	Z = m.G15
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, k+102398, b+32)
	a = m.M
	goto a
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < w {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = w + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto g
}
func Fn11496(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, K, s, L, N, O, j, P, Q, R, t, S, T, U, V, u int32
	var W, g, k, v, l, w, X, x, y, z, h, A, n, o, p, Y int32
	var Z, q, B, aa, r, ab, ac, ad, C, ae, af, ag, ah, ai, aj, D int32
	var ak, al, am, E, an, F, ao, ap, aq, ar, as, G, at, au, av, aw int32
	var ax, ay, az, aA, i, H, I, aB, aC, c, J, b int32
	var aD, aE, d, e float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = m.G22
	if f != K {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = m.G22
	if s != L {
		goto j
	}
	aD = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aE = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	N = m.G23
	if base.F64_gt(aE, aD) == 0 {
		goto a
	}
	b = N
b:
	return b
e:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		b = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = J + 1
	return c
d:
	aC = m.G24
	c = aC
	goto e
g:
	aB = m.G23
	if 0 < I {
		c = aB
		goto e
	}
	goto d
f:
	if i == 0 {
		goto d
	}
	if g&2 != 0 {
		goto k
	}
	H = i
l:
	I = H
	goto g
a:
	aA = m.G24
	return aA
m:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	az = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = ay - az
	goto f
c:
	ax = m.Env.PyObject_RichCompare(m, l0, l1, int32(4))
	a = m.M
	b = ax
	goto b
i:
	V = m.G25
	if f != V {
		goto n
	}
	if l0 == l1 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = m.G25
	if u != W {
		goto o
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g != k {
		goto p
	}
	h = int32(uint32(g) >> 3)
q:
	if h == 0 {
		goto d
	}
	if h == 1 {
		goto m
	}
	A = h<<2 + 8
	n = l0 + A
	o = l1 + A
	p = h
r:
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	q = Y - Z
	if uint32(p) < 2 {
		i = q
		goto f
	}
	B = -4
	if q == 0 {
		n = n + B
		o = o + B
		p = p + -1
		goto r
	}
	i = q
	goto f
j:
	O = m.G25
	if s != O {
		goto c
	}
	d = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(j) {
		goto s
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = m.G23
	if base.F64_gt(d, base.F64_convert_i32_s(P*(1-j&3))) == 0 {
		goto a
	}
	b = Q
	goto b
s:
	if uint64(base.I64_reinterpret_f64(d)<<1) < 18437736874454810624 {
		goto t
	}
	R = m.G23
	if base.F64_gt(d, float64(0)) == 0 {
		goto a
	}
	b = R
	goto b
t:
	t = j & 3
	if base.F64_ge(d, float64(0)) == 0 {
		goto u
	}
	S = m.G23
	if 1 < uint32(t) {
		b = S
		goto b
	}
	if base.F64_lt(d, float64(1.073741824e+09)) != 0 {
		goto a
	}
v:
	U = m.Env.PyObject_RichCompare(m, l0, l1, int32(4))
	a = m.M
	return U
u:
	if t == 0 {
		goto a
	}
	T = m.G23
	if base.F64_gt(d, float64(-1.073741824e+09)) != 0 {
		b = T
		goto b
	}
	goto v
n:
	ah = m.G11
	if f != ah {
		goto w
	}
	if l0 == l1 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = m.G11
	if ai != aj {
		goto c
	}
	D = m.Env.PyUnicode_Compare(m, l0, l1)
	a = m.M
	if D != -1 {
		goto h
	}
	ak = m.Env.PyErr_Occurred(m)
	a = m.M
	if ak == 0 {
		goto h
	}
	return 0
o:
	aa = m.G22
	if u != aa {
		goto c
	}
	e = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(r) {
		goto x
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ac = m.G23
	if base.F64_lt(e, base.F64_convert_i32_s(ab*(1-r&3))) != 0 {
		b = ac
		goto b
	}
	goto a
p:
	v = 3
	l = g & v
	w = k & v
	if uint32(w) < uint32(l) {
		goto d
	}
	X = m.G23
	if uint32(l) < uint32(w) {
		c = X
		goto e
	}
	x = 3
	y = int32(uint32(g) >> (uint(x) % 32))
	z = (y - int32(uint32(k)>>(uint(x)%32))) * (1 - l)
	if z != 0 {
		I = z
		goto g
	}
	h = y
	goto q
x:
	if uint64(base.I64_reinterpret_f64(e)<<1) < 18437736874454810624 {
		goto y
	}
	ad = m.G23
	if base.F64_lt(e, float64(0)) == 0 {
		goto a
	}
	b = ad
	goto b
y:
	C = r & 3
	if base.F64_ge(e, float64(0)) == 0 {
		goto z
	}
	if 1 < uint32(C) {
		goto a
	}
	ae = m.G23
	if base.F64_lt(e, float64(1.073741824e+09)) != 0 {
		b = ae
		goto b
	}
A:
	ag = m.Env.PyObject_RichCompare(m, l0, l1, int32(4))
	a = m.M
	return ag
z:
	af = m.G23
	if C == 0 {
		b = af
		goto b
	}
	if base.F64_gt(e, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto A
w:
	an = m.G10
	if f != an {
		goto B
	}
	if l0 == l1 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = m.G10
	if F != ao {
		goto C
	}
	ap = Fn11497(m, l0, l1)
	a = m.M
	return ap
h:
	al = m.G24
	am = m.G23
	if 0 < D {
		goto D
	}
	E = al
E:
	return E
D:
	E = am
	goto E
B:
	as = m.G26
	if f != as {
		goto c
	}
	if l0 == l1 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = m.G26
	if G != at {
		goto F
	}
	au = Fn11499(m, l0, l1)
	a = m.M
	return au
C:
	aq = m.G26
	if F != aq {
		goto c
	}
	ar = Fn11498(m, l0, l1)
	a = m.M
	return ar
F:
	av = m.G10
	if G != av {
		goto c
	}
	aw = Fn11500(m, l0, l1)
	a = m.M
	return aw
k:
	H = 0 - i
	goto l
}
func Fn11502(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, b, w, S, i, x, p, y, q, z, T, U, r, A, s, B int32
	var j, V, W, X, Y, Z, C, t, u, D, aa, E, F, v, c, d int32
	var ab, ac, ad, ae, G, e, f, k, H, I, J, K, g, l, af, ag int32
	var ah, n, L, N, o, O, P, Q, h int32
	var ai int64
	_, _ = X, ah
	R = m.G0
	b = R - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	ai = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[278])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	if l3 == 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto c
	}
	if i == 0 {
		goto h
	}
	x = l1 + l2<<2
	switch l2 {
	case 0:
		goto k
	case 1:
		goto i
	case 2:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 68203
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 21592
	V = m.G15
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, j+102398, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < O {
		goto f
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = P
	if P != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	Q = m.G1
	Fn11252(m, Q+68187, 578, Q+2891)
	a = m.M
	h = 0
e:
	m.G0 = b + 80
	return h
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 68203
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 21592
	af = m.G15
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, l+102398, b+32)
	a = m.M
	goto c
n:
	g = c + 2
	goto a
o:
	g = c + 3
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	k = Fn11503(m, e, f)
	a = m.M
	if e == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < H {
		goto g
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	if I != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if f == 0 {
		h = k
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		h = k
		goto e
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K != 0 {
		h = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = k
	goto e
j:
	C = (2 - l2) & 3
	if C == 0 {
		v = l2
		goto p
	}
	t = l2
	u = b + 72 + l2<<2
	D = C
q:
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	if aa == 0 {
		g = t
		goto a
	}
	E = t + 1
	F = D + -1
	if F != 0 {
		t = E
		u = u + 4
		D = F
		goto q
	}
	v = E
p:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = v
	d = b + 72 + v<<2
r:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if ab == 0 {
		g = c
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ac != 0 {
		goto s
	}
	g = c + 1
	goto a
k:
	Y = m.G1
	Z = Fn11405(m, l3, x, b+56, b+72, l2, i, Y+68203)
	a = m.M
	if Z < 0 {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto b
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	T = m.G1
	U = Fn11405(m, l3, x, b+56, b+72, l2, i, T+68203)
	a = m.M
	if U < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto i
s:
	ad = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ad == 0 {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ae == 0 {
		goto o
	}
	G = c + 4
	if G != 2 {
		c = G
		d = d + 16
		goto r
	}
	goto b
	goto b
}
func Fn11515(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, b, w, S, i, x, p, y, q, z, T, U, r, A, s, B int32
	var j, V, W, X, Y, Z, C, t, u, D, aa, E, F, v, c, d int32
	var ab, ac, ad, ae, G, e, f, k, H, I, J, K, g, l, af, ag int32
	var ah, n, L, N, o, O, P, Q, h int32
	var ai int64
	_, _ = X, ah
	R = m.G0
	b = R - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	ai = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	if l3 == 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto c
	}
	if i == 0 {
		goto h
	}
	x = l1 + l2<<2
	switch l2 {
	case 0:
		goto k
	case 1:
		goto i
	case 2:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 95144
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 21592
	V = m.G15
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, j+102398, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < O {
		goto f
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = P
	if P != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	Q = m.G1
	Fn11252(m, Q+95122, 731, Q+2891)
	a = m.M
	h = 0
e:
	m.G0 = b + 80
	return h
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 95144
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 21592
	af = m.G15
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, l+102398, b+32)
	a = m.M
	goto c
n:
	g = c + 2
	goto a
o:
	g = c + 3
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	k = Fn11513(m, l0, e, f)
	a = m.M
	if e == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < H {
		goto g
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	if I != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if f == 0 {
		h = k
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		h = k
		goto e
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K != 0 {
		h = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = k
	goto e
j:
	C = (2 - l2) & 3
	if C == 0 {
		v = l2
		goto p
	}
	t = l2
	u = b + 72 + l2<<2
	D = C
q:
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	if aa == 0 {
		g = t
		goto a
	}
	E = t + 1
	F = D + -1
	if F != 0 {
		t = E
		u = u + 4
		D = F
		goto q
	}
	v = E
p:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = v
	d = b + 72 + v<<2
r:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if ab == 0 {
		g = c
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ac != 0 {
		goto s
	}
	g = c + 1
	goto a
k:
	Y = m.G1
	Z = Fn11405(m, l3, x, b+56, b+72, l2, i, Y+95144)
	a = m.M
	if Z < 0 {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto b
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	T = m.G1
	U = Fn11405(m, l3, x, b+56, b+72, l2, i, T+95144)
	a = m.M
	if U < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto i
s:
	ad = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ad == 0 {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ae == 0 {
		goto o
	}
	G = c + 4
	if G != 2 {
		c = G
		d = d + 16
		goto r
	}
	goto b
	goto b
}
func Fn11525(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, T, b, U, n, o, r, V, W, e, j, X, Y, Z, k, s int32
	var c, aa, t, ab, u, ac, l, ad, ae, af, v, w, ag, f, x, y int32
	var z, ah, A, B, C, ai, D, aj, E, ak, al, d, F, am, G, an int32
	var H, ao, ap, p, I, J, K, L, N, O, P, g, h, Q, R, S int32
	var i int32
	var aq int64
	_, _ = Z, af
	q = 0
	T = m.G0
	b = T - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	U = m.G1
	aq = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aq
	if l3 == q {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto a
	}
	if n == 0 {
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 4772
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 102944
	ad = m.G15
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, l+102398, b)
	a = m.M
a:
	S = m.G1
	Fn11252(m, S+4747, 789, S+2891)
	a = m.M
	i = 0
b:
	m.G0 = b + 80
	return i
g:
	x = 0
	if f != 0 {
		goto l
	}
	K = 794
m:
	L = 0
	N = K
n:
	Fn11230(m, L)
	a = m.M
	O = m.G1
	Fn11252(m, O+4747, N, O+2891)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if P == 0 {
		i = x
		goto b
	}
	g = x
	h = P
c:
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Q {
		i = g
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	if R != 0 {
		i = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	i = g
	goto b
o:
	ag = m.Env.PyObject_GetAttr(m, c, t)
	a = m.M
	f = ag
	goto g
p:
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
d:
	aa = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[282])))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	u = *(*int32)(unsafe.Add(a, uint32(ab)+72))
	if u == 0 {
		goto o
	}
	ac = m.T0[u].(func(*base.Module, int32, int32) int32)(m, c, t)
	a = m.M
	f = ac
	goto g
e:
	if l2 != 1 {
		goto k
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < s {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = s + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	c = k
	goto d
f:
	V = m.G1
	W = Fn11405(m, l3, l1+l2<<2, b+64, b+76, l2, n, V+4772)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if W < 0 {
		goto p
	}
	if l2 != 0 {
		c = e
		goto d
	}
	if e != 0 {
		c = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 4772
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 102944
	X = m.G15
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, j+102398, b+32)
	a = m.M
	goto a
j:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < r {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = r + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	goto f
l:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		goto h
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	ah = m.G5
	if f != ah {
		goto s
	}
	A = m.G23
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < B {
		g = A
		h = c
		goto c
	}
	C = m.G23
	*(*int32)(unsafe.Add(a, uint32(C))) = B + 1
	g = C
	h = c
	goto c
s:
	ai = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[282])))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E = *(*int32)(unsafe.Add(a, uint32(aj)+72))
	if E == 0 {
		goto t
	}
	ak = m.T0[E].(func(*base.Module, int32, int32) int32)(m, c, D)
	a = m.M
	d = ak
u:
	F = 796
	if d == 0 {
		K = F
		goto m
	}
	am = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[283])))
	an = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = *(*int32)(unsafe.Add(a, uint32(an)+72))
	if H == 0 {
		goto v
	}
	ao = m.T0[H].(func(*base.Module, int32, int32) int32)(m, d, G)
	a = m.M
	p = ao
w:
	if p == 0 {
		L = d
		N = F
		goto n
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto i
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	g = p
	h = c
	goto c
t:
	al = m.Env.PyObject_GetAttr(m, c, D)
	a = m.M
	d = al
	goto u
v:
	ap = m.Env.PyObject_GetAttr(m, d, G)
	a = m.M
	p = ap
	goto w
}
func Fn11609(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var af, h, c, ag, ah, q, z, ai, aj, ak, d, A, al, am, an, B int32
	var ao, ap, C, D, E, j, aq, F, G, H, ar, as, k, b, i, e int32
	var at, au, I, av, r, J, s, K, L, t, u, N, O, aw, ax, ay int32
	var P, Q, R, S, T, v, U, l, V, W, az, X, Y, aA, aB, aC int32
	var aD, Z, w, aa, aE, ab, n, ac, ad, x, f, g, o, aF, ae, p int32
	var y int32
	_, _ = an, aC
	af = m.G0
	h = af - 32
	m.G0 = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ag {
	case 0:
		goto m
	case 1:
		goto n
	default:
		y = 0
	}
h:
	m.G0 = h + 32
	return y
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn11281(m, l0)
	a = m.M
	y = p
	goto h
a:
	Fn11230(m, f)
	a = m.M
	o = 0
	Fn11230(m, o)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aF == o {
		p = o
		goto b
	}
	ae = m.G1
	Fn11419(m)
	a = m.M
	Fn11252(m, ae+26275, g, ae+2891)
	a = m.M
	p = o
	goto b
e:
	f = x
	g = 1940
	goto a
c:
	e = k
o:
	if i != 0 {
		goto p
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	au = m.G12
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if at != au {
		goto q
	}
	if I <= e {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+12))
	r = *(*int32)(unsafe.Add(a, uint32(av+e<<2)))
	J = *(*int32)(unsafe.Add(a, uint32(r)))
	if J < 1073741824 {
		L = J
		t = r
		goto i
	}
	u = r
j:
	v = e + 1
	U = u
r:
	l = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = U
	if l == 0 {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < V {
		goto f
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = W
	if W != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
f:
	az = *(*int32)(unsafe.Add(a, uint32(c)+8))
	X = *(*int32)(unsafe.Add(a, uint32(az)+8))
	if X != 0 {
		goto s
	}
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = Y + 12182
	aA = m.G18
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, Y+55644, h+16)
	a = m.M
	f = b
	g = 1941
	goto a
n:
	G = *(*int32)(unsafe.Add(a, uint32(c)+20))
	H = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = H
	if l2 == H {
		x = G
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+28))
	as = *(*int32)(unsafe.Add(a, uint32(c)+24))
	k = as
	b = G
	i = ar
	goto c
m:
	ah = m.G5
	if l2 == ah {
		goto t
	}
	q = 0
	z = 1940
	if l2 == q {
		f = q
		g = z
		goto a
	}
	ai = m.G1
	aj = m.G15
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	m.Env.PyErr_SetString(m, ak, ai+26685)
	a = m.M
	f = q
	g = z
	goto a
t:
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d == 0 {
		A = m.G1
		*(*int32)(unsafe.Add(a, uint32(h))) = A + 95682
		al = m.G43
		am = *(*int32)(unsafe.Add(a, uint32(al)))
		an = m.Env.PyErr_Format(m, am, A+7274, h)
		a = m.M
		x = 0
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ao = m.G12
	if B == ao {
		goto u
	}
	ap = m.G29
	if B != ap {
		goto v
	}
u:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if C <= 1073741823 {
		goto w
	}
	k = 0
	b = d
	i = 0
	goto c
v:
	E = 1940
	j = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if j != 0 {
		goto x
	}
	f = 0
	g = E
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(d))) = C + 1
	D = 0
	k = D
	b = d
	i = D
	goto c
x:
	aq = *(*int32)(unsafe.Add(a, uint32(j)+4))
	F = *(*int32)(unsafe.Add(a, uint32(aq)+112))
	if F == 0 {
		f = j
		g = E
		goto a
	}
	k = -1
	b = j
	i = F
	goto c
k:
	w = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aa {
		ab = w
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aa + 1
	aE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ab = aE
y:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = v
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ac {
		goto g
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ad
	if ad != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	y = ab
	goto h
d:
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < P {
		goto l
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	if Q != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
l:
	R = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < S {
		p = R
		goto b
	}
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(T))) = S + 1
	p = T
	goto b
p:
	N = m.T0[i].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if N != 0 {
		v = e
		U = N
		goto r
	}
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto d
	}
	aw = m.G30
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = Fn11292(m, O, ax)
	a = m.M
	if ay == 0 {
		x = b
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(t))) = L + 1
	u = t
	goto j
q:
	if I <= e {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(b+16+e<<2)))
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < K {
		u = s
		goto j
	}
	L = K
	t = s
	goto i
s:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Z = m.Env.PySequence_Contains(m, X, aD)
	a = m.M
	if !(0 <= Z) {
		f = b
		g = 1941
		goto a
	}
	if Z != 0 {
		e = v
		goto o
	}
	goto k
	goto k
}
func Fn11804(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, Q, b, R, l, n, t, o, S, T, e, g, U, V, W, h int32
	var u, d, X, v, Y, w, Z, i, aa, ab, ac, x, y, ad, c, p int32
	var z, q, ae, f, A, af, ag, B, C, D, E, F, G, H, r, I int32
	var J, K, L, j, N, O, P, k int32
	var ah int64
	_, _ = W, ac
	s = 0
	Q = m.G0
	b = Q - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	R = m.G1
	ah = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[284])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ah
	if l3 == s {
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
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 86199
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 102944
	aa = m.G15
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, i+102398, b)
	a = m.M
a:
	P = m.G1
	Fn11657(m, P+85709, 440, P+2701)
	a = m.M
	k = 0
d:
	m.G0 = b + 64
	return k
g:
	if c == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < p {
		q = p
		goto m
	}
	z = p + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	q = z
m:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	ae = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[286])))
	if f == 0 {
		goto n
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < A {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = A + 1
o:
	af = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[287])))
	B = m.Env.PyObject_VectorcallMethod(m, ag, b+56, int32(-2147483647), f)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		goto h
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < E {
		goto i
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	if F != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto j
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if B == 0 {
		goto b
	}
	j = B
p:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		k = j
		goto d
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if O != 0 {
		k = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = j
	goto d
q:
	ad = m.Env.PyObject_GetAttr(m, d, v)
	a = m.M
	c = ad
	goto g
r:
	if e == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
c:
	X = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[285])))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = *(*int32)(unsafe.Add(a, uint32(Y)+72))
	if w == 0 {
		goto q
	}
	Z = m.T0[w].(func(*base.Module, int32, int32) int32)(m, d, v)
	a = m.M
	c = Z
	goto g
e:
	if l2 != 1 {
		goto l
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < u {
		d = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = u + 1
	d = h
	goto c
f:
	o = 0
	S = m.G1
	T = Fn11740(m, l3, l1+l2<<2, b+56, o, b+52, l2, l, S+86199, o)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if T < o {
		goto r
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 86199
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 102944
	U = m.G15
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, g+102398, b+32)
	a = m.M
	goto a
k:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < t {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = t + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	goto f
b:
	L = m.G1
	Fn11657(m, L+85709, 441, L+2701)
	a = m.M
	j = 0
	goto p
n:
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		J = r
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto b
	}
	J = I
t:
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
}
func Fn11872(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, b, A, ab, q, r, B, s, C, t, ac, ad, D, ae, E, af int32
	var F, u, ag, g, ah, ai, aj, h, G, H, i, I, v, j, J, ak int32
	var K, al, L, w, am, d, k, an, N, ao, e, ap, O, P, Q, aq int32
	var ar, as, l, R, S, T, U, V, x, at, y, z, n, o, W, X int32
	var c, p, Y, Z, f int32
	var au int64
	_, _, _ = aj, ap, as
	aa = m.G0
	b = aa - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	A = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	au = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[289])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = au
	if l3 == 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto d
	}
	if q == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 21196
	ap = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto q
	}
	O = e + 4913
r:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
	if l2 < 1 {
		goto s
	}
	P = 2
t:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = P
	if l2 < 1 {
		goto u
	}
	Q = e + 21592
v:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q
	aq = m.G15
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, e+102398, b)
	a = m.M
a:
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l == 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < R {
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = S
	if S != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	T = m.G1
	Fn11818(m, T+21171, 24, T+1487)
	a = m.M
	f = 0
b:
	m.G0 = b + 80
	return f
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		f = c
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		f = c
		goto b
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		f = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	f = c
	goto b
j:
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < W {
		c = o
		goto c
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	if X != 0 {
		c = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	c = o
	goto c
k:
	if y == 0 {
		c = z
		goto c
	}
	n = y
	o = z
	goto j
l:
	*(*int32)(unsafe.Add(a, uint32(x))) = V + 1
	at = *(*int32)(unsafe.Add(a, uint32(b)+72))
	y = at
	z = x
	goto k
w:
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < U {
		y = d
		z = d
		goto k
	}
	V = U
	x = d
	goto l
m:
	an = m.G5
	if d != an {
		goto w
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	ao = m.G5
	if N < 1073741824 {
		V = N
		x = k
		goto l
	}
	n = ao
	o = k
	goto j
f:
	am = *(*int32)(unsafe.Add(a, uint32(b)+72))
	d = am
	k = w
	goto m
g:
	switch l2 + -1 {
	case 0:
		v = 0
		goto n
	case 1:
		goto x
	default:
		goto p
	}
d:
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if h == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
h:
	t = 0
	ac = m.G1
	ad = Fn11864(m, l3, l1+l2<<2, b+56, t, b+72, l2, q, ac+21196, t)
	a = m.M
	if ad < t {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D != 0 {
		u = D
		goto y
	}
	ae = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < E {
		goto z
	}
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(af))) = E + 1
z:
	F = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	u = F
y:
	if l2 != 0 {
		w = u
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ag != 0 {
		w = u
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 21196
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 102944
	ah = m.G15
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, g+102398, b+32)
	a = m.M
	goto d
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	goto h
o:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto i
n:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < J {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = J + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	if v != 0 {
		d = j
		k = v
		goto m
	}
	ak = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < K {
		goto D
	}
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(al))) = K + 1
D:
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	w = L
	goto f
x:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < I {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = I + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	v = i
	goto n
q:
	O = e + 5666
	goto r
s:
	P = 1
	goto t
u:
	Q = e + 102944
	goto v
}
