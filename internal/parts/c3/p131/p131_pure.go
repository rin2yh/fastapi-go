//go:build !arm64 && !amd64

package p131

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p130"
	"unsafe"
)

func Fn725(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, aq, b, ar, r, s, z, t, as, at, i, l, au, av, aw, n int32
	var A, g, h, B, ax, ay, C, az, aA, o, aB, aC, aD, D, E, aE int32
	var c, F, aF, aG, aH, aI, G, H, I, J, K, aJ, aK, L, aL, aM int32
	var aN, d, N, aO, aP, aQ, aR, O, P, Q, R, S, T, u, U, V int32
	var v, W, X, Y, Z, aS, j, aa, aT, aU, aV, ab, ac, w, ad, aW int32
	var aX, aY, ae, aZ, a0, a1, e, f, af, ag, ah, ai, aj, ak, al, x int32
	var am, p, q, an, ao, ap, k int32
	var a2 int64
	_, _ = aw, aD
	y = 0
	aq = m.G0
	b = aq - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	ar = m.G1
	a2 = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a2
	if l3 == y {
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
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 12486
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 104833
	aB = m.G12
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, o+104287, b)
	a = m.M
a:
	ap = m.G1
	Fn543(m, ap+12267, 523, ap+1637)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
i:
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < an {
		k = q
		goto d
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ao
	if ao != 0 {
		k = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	k = q
	goto d
c:
	al = m.G1
	Fn543(m, al+12267, 526, al+1637)
	a = m.M
	x = 0
	am = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if am == x {
		k = x
		goto d
	}
	p = am
	q = x
	goto i
j:
	F = 0
	if c != 0 {
		goto u
	}
	e = F
	f = 0
b:
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < af {
		goto k
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ag
	if ag != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	if e == 0 {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		goto e
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	if f == 0 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		goto c
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto c
v:
	aE = m.Env.PyObject_GetItem(m, g, C)
	a = m.M
	c = aE
	goto j
w:
	if i == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < D {
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = E
	if E != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
f:
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ax = m.G11
	ay = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[1])))
	if B == ax {
		goto x
	}
	az = m.G33
	if B != az {
		goto v
	}
x:
	aA = Fn710(m, g, C)
	a = m.M
	c = aA
	goto j
g:
	if l2 != 1 {
		goto t
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < A {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = A + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	g = n
	goto f
h:
	t = 0
	as = m.G1
	at = Fn672(m, l3, l1+l2<<2, b+64, t, b+76, l2, r, as+12486, t)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if at < t {
		goto w
	}
	if l2 != 0 {
		g = i
		goto f
	}
	if i != 0 {
		g = i
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 12486
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 104833
	au = m.G12
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, l+104287, b+32)
	a = m.M
	goto a
s:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < z {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = z + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto h
u:
	aF = m.G9
	if c == aF {
		goto l
	}
	aG = m.G10
	if c == aG {
		goto l
	}
	aH = m.G5
	if c != aH {
		goto A
	}
l:
	aI = m.G9
	H = base.B2i32(c == aI)
B:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto m
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if H != 0 {
		goto n
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aJ = m.G11
	aK = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[2])))
	if K == aJ {
		goto C
	}
	aL = m.G33
	if K != aL {
		goto D
	}
C:
	aM = Fn710(m, g, L)
	a = m.M
	d = aM
E:
	N = 0
	if d == N {
		e = F
		f = N
		goto b
	}
	aO = m.G9
	if d == aO {
		goto o
	}
	aP = m.G10
	if d == aP {
		goto o
	}
	aQ = m.G5
	if d != aQ {
		goto F
	}
o:
	aR = m.G9
	Q = base.B2i32(d == aR)
G:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto p
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	if Q != 0 {
		goto n
	}
	T = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[3])))
	U = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741824 <= U {
		j = u
		goto q
	}
	X = u
	Y = U
	Z = T + 877120
H:
	*(*int32)(unsafe.Add(a, uint32(X))) = Y + 1
	aS = *(*int32)(unsafe.Add(a, uint32(Z)))
	j = aS
q:
	aa = 0
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[4])))
	aV = m.Env.PyDict_SetItem(m, h, aU, j)
	a = m.M
	if aV < aa {
		e = j
		f = aa
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ab {
		goto r
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ac
	if ac != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	w = 0
	ad = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[5])))
	aX = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[6])))
	aY = m.Env.PyDict_SetItem(m, h, aW, aX)
	a = m.M
	if w <= aY {
		goto I
	}
	e = w
	f = 0
	goto b
A:
	G = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= G {
		H = G
		goto B
	}
	e = 0
	f = c
	goto b
n:
	V = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[7])))
	W = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < W {
		j = v
		goto q
	}
	X = v
	Y = W
	Z = V + 875932
	goto H
D:
	aN = m.Env.PyObject_GetItem(m, g, L)
	a = m.M
	d = aN
	goto E
F:
	O = 0
	P = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if O <= P {
		Q = P
		goto G
	}
	e = O
	f = d
	goto b
I:
	ae = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[8])))
	a0 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[9])))
	a1 = m.Env.PyDict_SetItem(m, h, aZ, a0)
	a = m.M
	if -1 < a1 {
		p = g
		q = h
		goto i
	}
	e = w
	f = 0
	goto b
}
func Fn735(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, ap, b, E, k, F, r, G, s, H, t, I, u, aq, ar, v int32
	var J, w, K, x, L, l, as, at, au, y, av, aw, N, O, z, A int32
	var ax, B, C, d, e, ay, az, aA, aB, P, aC, Q, f, g, c, aD int32
	var R, aE, aF, S, T, aG, U, aH, V, aI, aJ, W, X, Y, Z, aa int32
	var ab, h, ac, ad, ae, af, ag, ah, i, n, aK, aL, aM, o, ai, aj int32
	var p, ak, al, q, am, an, ao, j int32
	var aN, aO int64
	_, _ = au, aM
	D = 0
	ap = m.G0
	b = ap - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	E = m.G1
	aN = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aO
	if l3 == D {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto i
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 21920
	as = m.G12
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, l+104287, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if p == 0 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ak {
		goto f
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = al
	if al != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if q == 0 {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < am {
		goto g
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	if an != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	ao = m.G1
	Fn543(m, ao+77460, 604, ao+1637)
	a = m.M
	j = 0
d:
	m.G0 = b + 96
	return j
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if o == 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ai {
		goto c
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aj
	if aj != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 21920
	aK = m.G12
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, n+104287, b+32)
	a = m.M
	goto b
r:
	i = e + 2
	goto a
s:
	i = e + 3
	goto a
t:
	i = l2 + A
	goto a
e:
	aC = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[12])))
	f = *(*int32)(unsafe.Add(a, uint32(b)+88))
	g = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aD)+76))
	if R == 0 {
		goto u
	}
	aE = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, c, Q, g)
	a = m.M
	S = aE
v:
	T = 0
	if T <= S {
		goto w
	}
	aa = 605
x:
	ab = m.G1
	Fn543(m, ab+77460, aa, ab+1637)
	a = m.M
	h = T
l:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto m
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if g == 0 {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		goto h
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	if f == 0 {
		j = h
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ag {
		j = h
		goto d
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	if ah != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = h
	goto d
n:
	N = 3
	O = l2 & N
	if O == N {
		C = l2
		goto y
	}
	z = b + 80 + l2<<2
	A = 0
z:
	ax = *(*int32)(unsafe.Add(a, uint32(z)))
	if ax == 0 {
		goto t
	}
	B = A + 1
	if O^B != 3 {
		z = z + 4
		A = B
		goto z
	}
	C = l2 + B
y:
	if uint32(l2) < 3 {
		goto e
	}
	d = b + 80 + C<<2
	e = C
A:
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if ay == 0 {
		i = e
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if az != 0 {
		goto B
	}
	i = e + 1
	goto a
o:
	y = 0
	av = m.G1
	aw = Fn672(m, l3, F, b+64, y, b+80, l2, k, av+80351, y)
	a = m.M
	if aw < y {
		goto b
	}
	goto n
i:
	if l2 != 3 {
		goto q
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	goto e
j:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < I {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = I + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	u = 0
	aq = m.G1
	ar = Fn672(m, l3, F, b+64, u, b+80, l2, k, aq+80351, u)
	a = m.M
	if ar < u {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto n
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < H {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = H + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	goto j
p:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	goto k
B:
	aA = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if aA == 0 {
		goto r
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if aB == 0 {
		goto s
	}
	P = e + 4
	if P != 3 {
		d = d + 16
		e = P
		goto A
	}
	goto e
u:
	aF = m.Env.PyObject_SetAttr(m, c, Q, g)
	a = m.M
	S = aF
	goto v
w:
	aG = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[13])))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aH)+76))
	if V == 0 {
		goto I
	}
	aI = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, c, U, f)
	a = m.M
	W = aI
J:
	if 0 <= W {
		goto K
	}
	aa = 606
	goto x
I:
	aJ = m.Env.PyObject_SetAttr(m, c, U, f)
	a = m.M
	W = aJ
	goto J
K:
	X = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		h = X
		goto l
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
	h = Z
	goto l
}
func Fn741(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, am, b, an, x, y, F, z, ao, ap, h, l, aq, ar, as, n int32
	var G, g, at, H, au, I, av, o, aw, ax, ay, J, K, az, c, i int32
	var A, aA, L, N, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, p int32
	var O, aM, q, B, P, e, aN, Q, aO, R, aP, aQ, d, C, aR, S int32
	var T, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, r, a3, D, s int32
	var U, f, V, a4, a5, W, a6, a7, X, Y, Z, aa, ab, ac, ad, t int32
	var u, v, ae, af, ag, ah, ai, j, w, aj, ak, al, k int32
	var a8 int64
	_, _ = as, ay
	E = 0
	am = m.G0
	b = am - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	an = m.G1
	a8 = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a8
	if l3 == E {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto a
	}
	if x == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 85771
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 104833
	aw = m.G12
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, o+104287, b)
	a = m.M
a:
	al = m.G1
	Fn543(m, al+85524, 628, al+1637)
	a = m.M
	k = 0
b:
	m.G0 = b + 80
	return k
i:
	i = 0
	if c == i {
		t = i
		u = i
		v = i
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aA = m.G27
	if A != aA {
		goto r
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if L <= 1073741823 {
		goto s
	}
	e = c
d:
	aN = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[13])))
	aO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aO)+72))
	if R == 0 {
		goto t
	}
	aP = m.T0[R].(func(*base.Module, int32, int32) int32)(m, g, Q)
	a = m.M
	d = aP
u:
	if d != 0 {
		goto v
	}
	ad = 0
w:
	t = e
	u = 0
	v = ad
c:
	Fn513(m, u)
	a = m.M
	Fn513(m, t)
	a = m.M
	Fn513(m, v)
	a = m.M
	ae = m.G1
	Fn543(m, ae+85524, 629, ae+1637)
	a = m.M
	j = i
x:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		k = j
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aj {
		k = j
		goto b
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ak
	if ak != 0 {
		k = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	k = j
	goto b
y:
	az = m.Env.PyObject_GetAttr(m, g, H)
	a = m.M
	c = az
	goto i
z:
	if h == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
e:
	at = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[12])))
	au = *(*int32)(unsafe.Add(a, uint32(g)+4))
	I = *(*int32)(unsafe.Add(a, uint32(au)+72))
	if I == 0 {
		goto y
	}
	av = m.T0[I].(func(*base.Module, int32, int32) int32)(m, g, H)
	a = m.M
	c = av
	goto i
g:
	if l2 != 1 {
		goto q
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < G {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = G + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	g = n
	goto e
h:
	z = 0
	ao = m.G1
	ap = Fn672(m, l3, l1+l2<<2, b+64, z, b+60, l2, x, ao+85771, z)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ap < z {
		goto z
	}
	if l2 != 0 {
		g = h
		goto e
	}
	if h != 0 {
		g = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 85771
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 104833
	aq = m.G12
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, l+104287, b+32)
	a = m.M
	goto a
p:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto h
C:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		goto j
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto k
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	if ai != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	j = ac
	goto x
l:
	if 1073741823 < B {
		e = q
		goto d
	}
	P = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		e = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = q
	goto d
r:
	aB = m.G28
	if A != aB {
		goto D
	}
	aC = m.G28
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+44))
	aE = m.T0[aD].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	p = aE
m:
	if p != 0 {
		goto E
	}
	O = 0
	t = O
	u = c
	v = O
	goto c
s:
	N = L + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	q = c
	B = N
	goto l
D:
	aF = m.G29
	if A == aF {
		aG = m.G29
		aH = *(*int32)(unsafe.Add(a, uint32(aG)+44))
		aI = m.T0[aH].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		p = aI
		goto m
	}
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[15])))
	aL = m.Env.PyObject_Format(m, c, aK)
	a = m.M
	p = aL
	goto m
E:
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	q = p
	B = aM
	goto l
t:
	aQ = m.Env.PyObject_GetAttr(m, g, Q)
	a = m.M
	d = aQ
	goto u
v:
	C = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aR = m.G27
	if C != aR {
		goto F
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if S <= 1073741823 {
		goto G
	}
	f = d
f:
	V = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	W = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	X = *(*int32)(unsafe.Add(a, uint32(f)+16))
	Y = 25
	Z = 31
	aa = 2
	ab = 7
	ac = Fn666(m, b+64, 4, a6+a7+3, X<<(uint(Y)%32)>>(uint(Z)%32)+int32(uint32(X)>>(uint(aa)%32))&ab|(W<<(uint(Y)%32)>>(uint(Z)%32)+int32(uint32(W)>>(uint(aa)%32))&ab))
	a = m.M
	if ac != 0 {
		goto C
	}
	ad = f
	goto w
n:
	if 1073741823 < D {
		f = s
		goto f
	}
	U = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		f = s
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = s
	goto f
F:
	aS = m.G28
	if C != aS {
		goto H
	}
	aT = m.G28
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+44))
	aV = m.T0[aU].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	r = aV
o:
	if r != 0 {
		goto I
	}
	t = e
	u = d
	v = 0
	goto c
G:
	T = S + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	D = T
	s = d
	goto n
H:
	aW = m.G29
	if C == aW {
		aX = m.G29
		aY = *(*int32)(unsafe.Add(a, uint32(aX)+44))
		aZ = m.T0[aY].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		r = aZ
		goto o
	}
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[15])))
	a2 = m.Env.PyObject_Format(m, d, a1)
	a = m.M
	r = a2
	goto o
I:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	D = a3
	s = r
	goto n
}
func Fn1563(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, as, at, D, au, av, aw, E, ax, q, ay, d, F, G, az, aA int32
	var aB, H, I, aC, r, aD, e, J, K, aE, aF, aG, L, N, aH, s int32
	var aI, f, O, P, aJ, aK, aL, Q, aM, R, t, aN, S, aO, aP, u int32
	var g, T, U, aQ, V, v, aR, W, aS, aT, w, h, X, Y, x, Z int32
	var aU, aa, i, ab, ac, aV, ad, y, aW, ae, aX, aY, z, j, af, ag int32
	var ah, ai, aj, A, k, ak, al, B, l, am, an, C, n, ao, ap, b int32
	var o, aZ, aq, p, ar int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch as {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto t
	case 5:
		goto u
	case 6:
		goto v
	case 7:
		goto w
	default:
		ar = 0
	}
x:
	return ar
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1241(m, l0)
	a = m.M
	ar = p
	goto x
a:
	o = 0
	Fn1174(m, o)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aZ == o {
		p = o
		goto b
	}
	aq = m.G1
	Fn1446(m)
	a = m.M
	Fn1222(m, aq+84134, b, aq+1806)
	a = m.M
	p = o
	goto b
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ao {
		goto d
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ap
	if ap != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	return C
e:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < am {
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = an
	if an != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	return B
g:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ak {
		goto h
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = al
	if al != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	return A
w:
	if l2 != 0 {
		goto y
	}
	b = 1011
	goto a
v:
	if l2 != 0 {
		goto z
	}
	b = 1010
	goto a
u:
	if l2 != 0 {
		goto A
	}
	b = 1009
	goto a
t:
	if l2 != 0 {
		goto B
	}
	b = 1008
	goto a
s:
	if l2 != 0 {
		goto C
	}
	b = 1007
	goto a
r:
	if l2 != 0 {
		goto D
	}
	b = 1006
	goto a
q:
	if l2 != 0 {
		goto E
	}
	b = 1005
	goto a
p:
	at = m.G5
	if l2 == at {
		goto F
	}
	D = 1003
	if l2 == 0 {
		b = D
		goto a
	}
	au = m.G1
	av = m.G12
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	m.Env.PyErr_SetString(m, aw, au+27013)
	a = m.M
	b = D
	goto a
F:
	E = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[18])))
	q = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[19])))
	ay = *(*int32)(unsafe.Add(a, uint32(q)+12))
	d = m.Env.X_PyDict_GetItem_KnownHash(m, ax, q, ay)
	a = m.M
	if d == 0 {
		goto G
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < F {
		C = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = F + 1
	C = d
	goto c
G:
	G = m.Env.PyErr_Occurred(m)
	a = m.M
	if G == 0 {
		goto m
	}
	az = m.G16
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_GivenExceptionMatches(m, G, aA)
	a = m.M
	if aB != 0 {
		goto H
	}
	b = 1005
	goto a
m:
	H = Fn1225(m, q)
	a = m.M
	if H != 0 {
		C = H
		goto c
	}
	b = 1005
	goto a
H:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
E:
	I = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[18])))
	r = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[20])))
	aD = *(*int32)(unsafe.Add(a, uint32(r)+12))
	e = m.Env.X_PyDict_GetItem_KnownHash(m, aC, r, aD)
	a = m.M
	if e == 0 {
		goto I
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		B = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = J + 1
	B = e
	goto e
I:
	K = m.Env.PyErr_Occurred(m)
	a = m.M
	if K == 0 {
		goto n
	}
	aE = m.G16
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_GivenExceptionMatches(m, K, aF)
	a = m.M
	if aG != 0 {
		goto J
	}
	b = 1006
	goto a
n:
	L = Fn1225(m, r)
	a = m.M
	if L != 0 {
		B = L
		goto e
	}
	b = 1006
	goto a
J:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
D:
	N = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[18])))
	s = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[21])))
	aI = *(*int32)(unsafe.Add(a, uint32(s)+12))
	f = m.Env.X_PyDict_GetItem_KnownHash(m, aH, s, aI)
	a = m.M
	if f == 0 {
		goto K
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		A = f
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = O + 1
	A = f
	goto g
K:
	P = m.Env.PyErr_Occurred(m)
	a = m.M
	if P == 0 {
		goto o
	}
	aJ = m.G16
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_GivenExceptionMatches(m, P, aK)
	a = m.M
	if aL != 0 {
		goto L
	}
	b = 1007
	goto a
o:
	Q = Fn1225(m, s)
	a = m.M
	if Q != 0 {
		A = Q
		goto g
	}
	b = 1007
	goto a
L:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
C:
	aM = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[22])))
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(t)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aN)+72))
	if S == 0 {
		goto M
	}
	aO = m.T0[S].(func(*base.Module, int32, int32) int32)(m, t, R)
	a = m.M
	u = aO
N:
	if u != 0 {
		goto O
	}
	b = 1008
	goto a
M:
	aP = m.Env.PyObject_GetAttr(m, t, R)
	a = m.M
	u = aP
	goto N
O:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < T {
		goto i
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	if U != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	return u
B:
	aQ = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[23])))
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(v)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aR)+72))
	if W == 0 {
		goto P
	}
	aS = m.T0[W].(func(*base.Module, int32, int32) int32)(m, v, V)
	a = m.M
	w = aS
Q:
	if w != 0 {
		goto R
	}
	b = 1009
	goto a
P:
	aT = m.Env.PyObject_GetAttr(m, v, V)
	a = m.M
	w = aT
	goto Q
R:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < X {
		goto j
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Y
	if Y != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	return w
A:
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Z {
		aa = x
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = Z + 1
	aU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aa = aU
S:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if i == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		goto k
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 6
	return aa
z:
	aV = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[24])))
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(aW)+72))
	if ae == 0 {
		goto T
	}
	aX = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, y, ad)
	a = m.M
	z = aX
U:
	if z != 0 {
		goto V
	}
	b = 1011
	goto a
T:
	aY = m.Env.PyObject_GetAttr(m, y, ad)
	a = m.M
	z = aY
	goto U
V:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < af {
		goto l
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ag
	if ag != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 7
	return z
y:
	ah = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ai {
		p = ah
		goto b
	}
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai + 1
	p = aj
	goto b
}
func Fn1661(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aG, b, aH, aI, aJ, aK, aL, c, L, aM, d, aN, aO, aP, aQ, N int32
	var aR, O, x, P, y, z, Q, R, A, S, aS, h, T, B, C, U int32
	var aT, V, D, f, aU, aV, aW, p, E, W, F, X, aX, Y, G, Z int32
	var aY, aa, i, H, aZ, I, a0, ab, ac, ad, q, ae, af, a1, a2, a3 int32
	var ag, a4, a5, a6, j, ah, ai, a7, aj, ak, r, al, am, k, an, ao int32
	var a8, ap, aq, ar, a9, as, ba, bb, bc, bd, be, s, bf, J, at, au int32
	var bg, bh, bi, bj, t, av, aw, bk, bl, bm, bn, ax, ay, bo, K, g int32
	var l, az, aA, aB, bp, bq, br, bs, bt, bu, bv, bw, n, o, u, bx int32
	var v, aC, aD, w, aE, aF, e int32
	_, _, _ = a6, bt, bx
	aG = m.G0
	b = aG - 64
	m.G0 = b
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	aI = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aI)
	if aH == 0 {
		goto w
	}
	aJ = m.G1
	aK = m.G22
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	m.Env.PyErr_SetString(m, aL, aJ+46668)
	a = m.M
	e = 0
b:
	m.G0 = b + 64
	return e
w:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
x:
	aM = m.G24
	d = *(*int32)(unsafe.Add(a, uint32(aM)))
	if l1 == d {
		goto y
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+84))
	if -1 < aO {
		goto g
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if aP&64 == 0 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aQ)+84))
	if -1 < N {
		goto m
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aR&64 == 0 {
		goto m
	}
	O = 1
	if l1 == d {
		h = O
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if x == 0 {
		goto z
	}
	P = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if 1 <= P {
		goto A
	}
	T = 0
B:
	I = T
n:
	if I == 0 {
		goto C
	}
y:
	a0 = Fn1664(m, c)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto o
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ad
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q == ad {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto h
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	if 0 <= a0 {
		goto f
	}
a:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	aE = Fn1649(m, l0, w, b+32)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(w)
	aF = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aE != 1 {
		goto D
	}
	e = aF
	goto b
f:
	a9 = m.G5
	if l3 == a9 {
		s = 0
		goto i
	}
	as = 0
	if l3 == as {
		s = as
		goto i
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bb = m.G25
	if ba == bb {
		s = l3
		goto i
	}
	bc = m.G1
	bd = m.G12
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	m.Env.PyErr_SetString(m, be, bc+57406)
	a = m.M
	goto a
C:
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[25])))
	if a2 != a3 {
		goto E
	}
	ag = Fn1661(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	k = ag
j:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if k == 0 {
		goto F
	}
	a8 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(a8)
	e = k
	goto b
g:
	aZ = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	I = aZ
	goto n
m:
	if N&67108864 == 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= B {
		goto G
	}
	H = 0
q:
	I = H
	goto n
c:
	T = h
	goto B
z:
	A = l1
H:
	if A == 0 {
		goto I
	}
	S = *(*int32)(unsafe.Add(a, uint32(A)+128))
	if S != d {
		A = S
		goto H
	}
	h = O
	goto c
A:
	y = x + 16
	z = P + -1
J:
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	R = base.B2i32(Q == d)
	if Q == d {
		h = R
		goto c
	}
	if z != 0 {
		y = y + 4
		z = z + -1
		goto J
	}
	h = R
	goto c
I:
	aS = m.G18
	h = base.B2i32(d == aS)
	goto c
G:
	C = d + 16
	U = B
K:
	aT = *(*int32)(unsafe.Add(a, uint32(C)))
	if l1 == aT {
		goto L
	}
	V = U + -1
	if V != 0 {
		C = C + 4
		U = V
		goto K
	}
	D = 0
M:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+D<<2)))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+84))
	if -1 < aV {
		goto d
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aW&64 == 0 {
		goto d
	}
	p = 1
	if l1 == f {
		i = p
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if E == 0 {
		goto N
	}
	W = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if W < 1 {
		goto d
	}
	F = E + 16
	X = W
O:
	aX = *(*int32)(unsafe.Add(a, uint32(F)))
	if aX == f {
		i = p
		goto e
	}
	Y = X + -1
	if Y == 0 {
		goto d
	}
	F = F + 4
	X = Y
	goto O
L:
	H = 1
	goto q
e:
	H = i
	goto q
P:
	i = 0
	goto e
d:
	aa = D + 1
	if aa != B {
		D = aa
		goto M
	}
	goto P
N:
	G = l1
Q:
	if G == 0 {
		goto R
	}
	Z = *(*int32)(unsafe.Add(a, uint32(G)+128))
	if Z != f {
		G = Z
		goto Q
	}
	i = p
	goto e
R:
	aY = m.G18
	if f == aY {
		i = p
		goto e
	}
	goto d
S:
	Fn1654(m, l0)
	a = m.M
	goto f
E:
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[26])))
	a6 = m.Env.PyObject_GetOptionalAttr(m, c, a5, b+32)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if j != 0 {
		goto T
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto r
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto S
	}
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aj)
	e = aj
	goto b
T:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	if l2 != 0 {
		goto U
	}
	ak = 1
V:
	r = Fn1628(m, j, b+32|4, ak+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < al {
		k = r
		goto j
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = am
	if am != 0 {
		k = r
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	k = r
	goto j
U:
	ak = 2
	goto V
F:
	ap = 0
	aq = Fn1648(m, l0, b+60)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ap)
	ar = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aq == 1 {
		e = ar
		goto b
	}
	Fn1650(m, aq, ar, 0)
	a = m.M
	e = ap
	goto b
i:
	bf = m.G5
	if l2 == bf {
		goto W
	}
	J = l2
X:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(at)+84))
	if au&1073741824 == 0 {
		goto Y
	}
	if J != 0 {
		goto Z
	}
	n = l1
	o = 0
	u = at
k:
	m.Env.PyErr_SetObject(m, u, n)
	a = m.M
	if s == 0 {
		goto aa
	}
	bx = m.Env.PyException_SetTraceback(m, n, s)
	a = m.M
aa:
	if o == 0 {
		goto a
	}
	v = o
ab:
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aC {
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aD
	if aD != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto a
W:
	J = 0
	goto X
Y:
	if -1 < au {
		goto s
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if bj&64 == 0 {
		goto s
	}
	if J == 0 {
		goto ac
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	av = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if av&1073741824 == 0 {
		ax = av
		goto t
	}
	aw = 0
	if t != l1 {
		goto ad
	}
	n = l2
	o = aw
	u = l1
	goto k
Z:
	bg = m.G1
	bh = m.G12
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	m.Env.PyErr_SetString(m, bi, bg+50114)
	a = m.M
	goto a
s:
	bu = m.G1
	bv = m.G12
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	m.Env.PyErr_SetString(m, bw, bu+37950)
	a = m.M
	goto a
l:
	l = m.Env.PyObject_Call(m, l1, g, int32(0))
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto u
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if l == 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+87)))
	if bp&64 == 0 {
		goto ae
	}
	n = l
	o = l
	u = l1
	goto k
v:
	if K == 0 {
		goto a
	}
	g = K
	goto l
t:
	if ax&67108864 == 0 {
		goto af
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ay {
		g = l2
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ay + 1
	g = l2
	goto l
ag:
	bm = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+84))
	ax = bn
	goto t
ac:
	bl = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	K = bl
	goto v
ad:
	bk = m.Env.PyObject_IsSubclass(m, t, l1)
	a = m.M
	switch bk + 1 {
	case 0:
		goto a
	case 1:
		goto ag
	default:
		n = l2
		o = aw
		u = t
		goto k
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	bo = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	K = bo
	goto v
ae:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aB
	bq = m.G1
	br = m.G12
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, bq+96148, b)
	a = m.M
	v = l
	goto ab
D:
	Fn1650(m, aE, aF, 0)
	a = m.M
	e = w
	goto b
}
func Fn1999(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, aq, b, ar, v, w, A, x, as, at, f, p, au, av, aw, q int32
	var B, c, C, D, ax, ay, e, E, F, G, r, H, az, I, J, k int32
	var aA, s, aB, aC, aD, K, L, aE, N, O, P, Q, R, g, S, aF int32
	var l, aG, aH, aI, aJ, aK, d, T, U, V, W, aL, aM, X, aN, aO int32
	var aP, n, Y, Z, aa, aQ, aR, ab, h, ac, ad, aS, aT, t, u, ae int32
	var af, ag, ah, ai, aj, ak, al, y, am, i, j, an, ao, o int32
	var aU, ap int64
	_, _, _, _ = aw, aA, aD, aR
	z = 0
	aq = m.G0
	b = aq - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	ar = m.G1
	aU = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aU
	if l3 == z {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto a
	}
	if v == 0 {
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
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 43865
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 104833
	aB = m.G12
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, s+104287, b)
	a = m.M
a:
	R = m.G1
	Fn1817(m, R+43847, 314, R+1609)
	a = m.M
	o = 0
c:
	m.G0 = b + 64
	return o
d:
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < an {
		o = i
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ao
	if ao != 0 {
		o = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	o = i
	goto c
b:
	al = m.G1
	Fn1817(m, al+43847, 315, al+1609)
	a = m.M
	y = 0
	am = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if am == y {
		o = y
		goto c
	}
	i = y
	j = am
	goto d
i:
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	goto b
j:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		goto b
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		goto b
	}
	ak = d
	goto i
u:
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ag {
		i = t
		j = c
		goto d
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ah
	if ah != 0 {
		i = t
		j = c
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	i = t
	j = c
	goto d
k:
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ae {
		goto b
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = af
	if af == 0 {
		ak = u
		goto i
	}
	goto b
v:
	aQ = m.G5
	aR = Fn1835(m, d, aQ, b+56)
	a = m.M
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(ab)
	h = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if h == ab {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto l
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	aS = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[37])))
	t = m.Env.PyUnicode_Join(m, aT, h)
	a = m.M
	if t != 0 {
		goto u
	}
	u = h
	goto k
e:
	Y = m.G1
	Fn1817(m, Y+25476, 315, Y+1609)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Z {
		goto m
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aa
	if aa != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	u = e
	goto k
n:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = e
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < S {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = S + 1
w:
	aF = m.G2
	l = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[32])))
	aH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[33])))
	aI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[34])))
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[35])))
	aK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[36])))
	d = Fn2001(m, aG, aF+955, aH, g, aI, aJ, aK)
	a = m.M
	if d == 0 {
		n = g
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < T {
		goto o
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	if U != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < V {
		goto p
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	if W != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+60)))
	aM = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(aM)
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	if aL == X {
		goto v
	}
	aN = m.G1
	aO = m.G22
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	m.Env.PyErr_SetString(m, aP, aN+46668)
	a = m.M
	goto j
q:
	aE = *(*int32)(unsafe.Add(a, uint32(r)+152))
	N = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, r, 0)
	a = m.M
	if N != 0 {
		g = N
		goto n
	}
	O = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < P {
		n = O
		goto e
	}
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(Q))) = P + 1
	n = Q
	goto e
x:
	if f == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		goto a
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
f:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = C + 1
y:
	D = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	e = m.Env.PyObject_VectorcallMethod(m, ay, b+56, int32(-2147483646), int32(0))
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		goto r
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if e == 0 {
		goto b
	}
	G = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[30])))
	H = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[31])))
	if H < 1 {
		goto q
	}
	az = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if az != 16 {
		goto q
	}
	I = m.G1
	J = H + -1
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[31]))) = J
	k = *(*int32)(unsafe.Add(a, uint32(I+887492+J<<2)+2652))
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = ap
	*(*int64)(unsafe.Add(a, uint32(k))) = ap
	aA = m.Env.PyObject_Init(m, k, r)
	a = m.M
	m.Env.PyObject_GC_Track(m, k)
	a = m.M
	g = k
	goto n
g:
	if l2 != 1 {
		goto t
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < B {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	c = q
	goto f
h:
	x = 0
	as = m.G1
	at = Fn1956(m, l3, l1+l2<<2, b+56, x, b+52, l2, v, as+43865, x)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if at < x {
		goto x
	}
	if l2 != 0 {
		c = f
		goto f
	}
	if f != 0 {
		c = f
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 43865
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 104833
	au = m.G12
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, p+104287, b+32)
	a = m.M
	goto a
s:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < A {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = A + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	goto h
}
func Fn2037(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var am, b, B, an, l, C, r, D, s, E, t, ao, ap, u, F, v int32
	var G, n, aq, ar, as, w, at, au, H, x, y, I, av, J, K, z int32
	var e, f, aw, ax, ay, az, L, c, N, g, aA, O, aB, P, aC, aD int32
	var d, Q, aE, aF, h, R, A, S, T, U, aG, aH, V, W, X, Y int32
	var Z, aa, ab, ac, i, ad, ae, af, ag, j, o, aI, aJ, aK, p, ah int32
	var ai, q, aj, ak, al, k int32
	var aL int64
	_, _ = as, aK
	am = m.G0
	b = am - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	B = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = an
	aL = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aL
	if l3 == 0 {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto i
	}
	C = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto j
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 67918
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21920
	aq = m.G12
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, n+104287, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto g
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ak
	if ak != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	al = m.G1
	Fn1817(m, al+67889, 498, al+1609)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ah {
		goto c
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ai
	if ai != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 67918
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 21920
	aI = m.G12
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, o+104287, b+32)
	a = m.M
	goto b
s:
	j = e + 2
	goto a
t:
	j = e + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = N + 1
u:
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aA = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[40])))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aB)+72))
	if P == 0 {
		goto v
	}
	aC = m.T0[P].(func(*base.Module, int32, int32) int32)(m, c, O)
	a = m.M
	d = aC
w:
	if d == 0 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Q + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	aE = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	h = m.Env.PyObject_VectorcallMethod(m, aF, b+56, int32(-2147483646), int32(0))
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto h
	}
	A = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		T = A
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		goto h
	}
	T = S
y:
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	if h == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	V = m.Env.PyObject_VectorcallMethod(m, aH, b+56, int32(-2147483646), int32(0))
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto l
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Y {
		goto m
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if V == 0 {
		goto f
	}
	i = V
z:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto n
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if g == 0 {
		k = i
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < af {
		k = i
		goto d
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ag
	if ag != 0 {
		k = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	k = i
	goto d
o:
	H = (2 - l2) & 3
	if H == 0 {
		z = l2
		goto A
	}
	x = l2
	y = b + 72 + l2<<2
	I = H
B:
	av = *(*int32)(unsafe.Add(a, uint32(y)))
	if av == 0 {
		j = x
		goto a
	}
	J = x + 1
	K = I + -1
	if K != 0 {
		x = J
		y = y + 4
		I = K
		goto B
	}
	z = J
A:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = z
	f = b + 72 + z<<2
C:
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if aw == 0 {
		j = e
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if ax != 0 {
		goto D
	}
	j = e + 1
	goto a
p:
	w = 0
	at = m.G1
	au = Fn1956(m, l3, C, b+56, w, b+72, l2, l, at+67918, w)
	a = m.M
	if au < w {
		goto b
	}
	goto o
i:
	if l2 != 2 {
		goto r
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < F {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = F + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto e
j:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < E {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = E + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = 0
	ao = m.G1
	ap = Fn1956(m, l3, C, b+56, t, b+72, l2, l, ao+67918, t)
	a = m.M
	if ap < t {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto o
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < D {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = D + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto j
D:
	ay = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if ay == 0 {
		goto s
	}
	az = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if az == 0 {
		goto t
	}
	L = e + 4
	if L != 2 {
		e = L
		f = f + 16
		goto C
	}
	goto e
v:
	aD = m.Env.PyObject_GetAttr(m, c, O)
	a = m.M
	d = aD
	goto w
f:
	ac = m.G1
	Fn1817(m, ac+67889, 504, ac+1609)
	a = m.M
	i = 0
	goto z
k:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
}
func Fn2046(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, ap, b, E, k, F, r, G, s, H, t, I, u, aq, ar, v int32
	var J, w, K, x, L, l, as, at, au, y, av, aw, N, O, z, A int32
	var ax, B, C, d, e, ay, az, aA, aB, P, aC, Q, f, g, c, aD int32
	var R, aE, aF, S, T, aG, U, aH, V, aI, aJ, W, X, Y, Z, aa int32
	var ab, h, ac, ad, ae, af, ag, ah, i, n, aK, aL, aM, o, ai, aj int32
	var p, ak, al, q, am, an, ao, j int32
	var aN, aO int64
	_, _ = au, aM
	D = 0
	ap = m.G0
	b = ap - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	E = m.G1
	aN = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aO
	if l3 == D {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto i
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 21920
	as = m.G12
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, l+104287, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if p == 0 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ak {
		goto f
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = al
	if al != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if q == 0 {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < am {
		goto g
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	if an != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	ao = m.G1
	Fn1817(m, ao+78029, 639, ao+1609)
	a = m.M
	j = 0
d:
	m.G0 = b + 96
	return j
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if o == 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ai {
		goto c
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aj
	if aj != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 21920
	aK = m.G12
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, n+104287, b+32)
	a = m.M
	goto b
r:
	i = e + 2
	goto a
s:
	i = e + 3
	goto a
t:
	i = l2 + A
	goto a
e:
	aC = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[45])))
	f = *(*int32)(unsafe.Add(a, uint32(b)+88))
	g = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aD)+76))
	if R == 0 {
		goto u
	}
	aE = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, c, Q, g)
	a = m.M
	S = aE
v:
	T = 0
	if T <= S {
		goto w
	}
	aa = 640
x:
	ab = m.G1
	Fn1817(m, ab+78029, aa, ab+1609)
	a = m.M
	h = T
l:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto m
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if g == 0 {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		goto h
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	if f == 0 {
		j = h
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ag {
		j = h
		goto d
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	if ah != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = h
	goto d
n:
	N = 3
	O = l2 & N
	if O == N {
		C = l2
		goto y
	}
	z = b + 80 + l2<<2
	A = 0
z:
	ax = *(*int32)(unsafe.Add(a, uint32(z)))
	if ax == 0 {
		goto t
	}
	B = A + 1
	if O^B != 3 {
		z = z + 4
		A = B
		goto z
	}
	C = l2 + B
y:
	if uint32(l2) < 3 {
		goto e
	}
	d = b + 80 + C<<2
	e = C
A:
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if ay == 0 {
		i = e
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if az != 0 {
		goto B
	}
	i = e + 1
	goto a
o:
	y = 0
	av = m.G1
	aw = Fn1956(m, l3, F, b+64, y, b+80, l2, k, av+80351, y)
	a = m.M
	if aw < y {
		goto b
	}
	goto n
i:
	if l2 != 3 {
		goto q
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	goto e
j:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < I {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = I + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	u = 0
	aq = m.G1
	ar = Fn1956(m, l3, F, b+64, u, b+80, l2, k, aq+80351, u)
	a = m.M
	if ar < u {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto n
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < H {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = H + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	goto j
p:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	goto k
B:
	aA = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if aA == 0 {
		goto r
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if aB == 0 {
		goto s
	}
	P = e + 4
	if P != 3 {
		d = d + 16
		e = P
		goto A
	}
	goto e
u:
	aF = m.Env.PyObject_SetAttr(m, c, Q, g)
	a = m.M
	S = aF
	goto v
w:
	aG = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[46])))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aH)+76))
	if V == 0 {
		goto I
	}
	aI = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, c, U, f)
	a = m.M
	W = aI
J:
	if 0 <= W {
		goto K
	}
	aa = 641
	goto x
I:
	aJ = m.Env.PyObject_SetAttr(m, c, U, f)
	a = m.M
	W = aJ
	goto J
K:
	X = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		h = X
		goto l
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
	h = Z
	goto l
}
func Fn2377(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aG, b, aH, aI, aJ, aK, aL, c, L, aM, d, aN, aO, aP, aQ, N int32
	var aR, O, x, P, y, z, Q, R, A, S, aS, h, T, B, C, U int32
	var aT, V, D, f, aU, aV, aW, p, E, W, F, X, aX, Y, G, Z int32
	var aY, aa, i, H, aZ, I, a0, ab, ac, ad, q, ae, af, a1, a2, a3 int32
	var ag, a4, a5, a6, j, ah, ai, a7, aj, ak, r, al, am, k, an, ao int32
	var a8, ap, aq, ar, a9, as, ba, bb, bc, bd, be, s, bf, J, at, au int32
	var bg, bh, bi, bj, t, av, aw, bk, bl, bm, bn, ax, ay, bo, K, g int32
	var l, az, aA, aB, bp, bq, br, bs, bt, bu, bv, bw, n, o, u, bx int32
	var v, aC, aD, w, aE, aF, e int32
	_, _, _ = a6, bt, bx
	aG = m.G0
	b = aG - 64
	m.G0 = b
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	aI = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aI)
	if aH == 0 {
		goto w
	}
	aJ = m.G1
	aK = m.G22
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	m.Env.PyErr_SetString(m, aL, aJ+46668)
	a = m.M
	e = 0
b:
	m.G0 = b + 64
	return e
w:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
x:
	aM = m.G24
	d = *(*int32)(unsafe.Add(a, uint32(aM)))
	if l1 == d {
		goto y
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+84))
	if -1 < aO {
		goto g
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if aP&64 == 0 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aQ)+84))
	if -1 < N {
		goto m
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aR&64 == 0 {
		goto m
	}
	O = 1
	if l1 == d {
		h = O
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if x == 0 {
		goto z
	}
	P = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if 1 <= P {
		goto A
	}
	T = 0
B:
	I = T
n:
	if I == 0 {
		goto C
	}
y:
	a0 = Fn2380(m, c)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto o
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ad
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q == ad {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto h
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	if 0 <= a0 {
		goto f
	}
a:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	aE = Fn2363(m, l0, w, b+32)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(w)
	aF = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aE != 1 {
		goto D
	}
	e = aF
	goto b
f:
	a9 = m.G5
	if l3 == a9 {
		s = 0
		goto i
	}
	as = 0
	if l3 == as {
		s = as
		goto i
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bb = m.G25
	if ba == bb {
		s = l3
		goto i
	}
	bc = m.G1
	bd = m.G12
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	m.Env.PyErr_SetString(m, be, bc+57406)
	a = m.M
	goto a
C:
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[47])))
	if a2 != a3 {
		goto E
	}
	ag = Fn2377(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	k = ag
j:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if k == 0 {
		goto F
	}
	a8 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(a8)
	e = k
	goto b
g:
	aZ = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	I = aZ
	goto n
m:
	if N&67108864 == 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= B {
		goto G
	}
	H = 0
q:
	I = H
	goto n
c:
	T = h
	goto B
z:
	A = l1
H:
	if A == 0 {
		goto I
	}
	S = *(*int32)(unsafe.Add(a, uint32(A)+128))
	if S != d {
		A = S
		goto H
	}
	h = O
	goto c
A:
	y = x + 16
	z = P + -1
J:
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	R = base.B2i32(Q == d)
	if Q == d {
		h = R
		goto c
	}
	if z != 0 {
		y = y + 4
		z = z + -1
		goto J
	}
	h = R
	goto c
I:
	aS = m.G18
	h = base.B2i32(d == aS)
	goto c
G:
	C = d + 16
	U = B
K:
	aT = *(*int32)(unsafe.Add(a, uint32(C)))
	if l1 == aT {
		goto L
	}
	V = U + -1
	if V != 0 {
		C = C + 4
		U = V
		goto K
	}
	D = 0
M:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+D<<2)))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+84))
	if -1 < aV {
		goto d
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aW&64 == 0 {
		goto d
	}
	p = 1
	if l1 == f {
		i = p
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if E == 0 {
		goto N
	}
	W = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if W < 1 {
		goto d
	}
	F = E + 16
	X = W
O:
	aX = *(*int32)(unsafe.Add(a, uint32(F)))
	if aX == f {
		i = p
		goto e
	}
	Y = X + -1
	if Y == 0 {
		goto d
	}
	F = F + 4
	X = Y
	goto O
L:
	H = 1
	goto q
e:
	H = i
	goto q
P:
	i = 0
	goto e
d:
	aa = D + 1
	if aa != B {
		D = aa
		goto M
	}
	goto P
N:
	G = l1
Q:
	if G == 0 {
		goto R
	}
	Z = *(*int32)(unsafe.Add(a, uint32(G)+128))
	if Z != f {
		G = Z
		goto Q
	}
	i = p
	goto e
R:
	aY = m.G18
	if f == aY {
		i = p
		goto e
	}
	goto d
S:
	Fn2368(m, l0)
	a = m.M
	goto f
E:
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[48])))
	a6 = m.Env.PyObject_GetOptionalAttr(m, c, a5, b+32)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if j != 0 {
		goto T
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto r
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto S
	}
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aj)
	e = aj
	goto b
T:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	if l2 != 0 {
		goto U
	}
	ak = 1
V:
	r = Fn2372(m, j, b+32|4, ak+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < al {
		k = r
		goto j
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = am
	if am != 0 {
		k = r
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	k = r
	goto j
U:
	ak = 2
	goto V
F:
	ap = 0
	aq = Fn2362(m, l0, b+60)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ap)
	ar = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aq == 1 {
		e = ar
		goto b
	}
	Fn2364(m, aq, ar, 0)
	a = m.M
	e = ap
	goto b
i:
	bf = m.G5
	if l2 == bf {
		goto W
	}
	J = l2
X:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(at)+84))
	if au&1073741824 == 0 {
		goto Y
	}
	if J != 0 {
		goto Z
	}
	n = l1
	o = 0
	u = at
k:
	m.Env.PyErr_SetObject(m, u, n)
	a = m.M
	if s == 0 {
		goto aa
	}
	bx = m.Env.PyException_SetTraceback(m, n, s)
	a = m.M
aa:
	if o == 0 {
		goto a
	}
	v = o
ab:
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aC {
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aD
	if aD != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto a
W:
	J = 0
	goto X
Y:
	if -1 < au {
		goto s
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if bj&64 == 0 {
		goto s
	}
	if J == 0 {
		goto ac
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	av = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if av&1073741824 == 0 {
		ax = av
		goto t
	}
	aw = 0
	if t != l1 {
		goto ad
	}
	n = l2
	o = aw
	u = l1
	goto k
Z:
	bg = m.G1
	bh = m.G12
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	m.Env.PyErr_SetString(m, bi, bg+50114)
	a = m.M
	goto a
s:
	bu = m.G1
	bv = m.G12
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	m.Env.PyErr_SetString(m, bw, bu+37950)
	a = m.M
	goto a
l:
	l = m.Env.PyObject_Call(m, l1, g, int32(0))
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto u
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if l == 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+87)))
	if bp&64 == 0 {
		goto ae
	}
	n = l
	o = l
	u = l1
	goto k
v:
	if K == 0 {
		goto a
	}
	g = K
	goto l
t:
	if ax&67108864 == 0 {
		goto af
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ay {
		g = l2
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ay + 1
	g = l2
	goto l
ag:
	bm = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+84))
	ax = bn
	goto t
ac:
	bl = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	K = bl
	goto v
ad:
	bk = m.Env.PyObject_IsSubclass(m, t, l1)
	a = m.M
	switch bk + 1 {
	case 0:
		goto a
	case 1:
		goto ag
	default:
		n = l2
		o = aw
		u = t
		goto k
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	bo = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	K = bo
	goto v
ae:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aB
	bq = m.G1
	br = m.G12
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, bq+96148, b)
	a = m.M
	v = l
	goto ab
D:
	Fn2364(m, aE, aF, 0)
	a = m.M
	e = w
	goto b
}
func Fn2980(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, ao, b, ap, x, y, C, aq, ar, i, q, as, at, au, r, D int32
	var f, av, E, aw, F, ax, s, ay, az, aA, G, H, aB, e, n, aC int32
	var I, aD, J, aE, aF, c, K, L, N, z, aG, O, P, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, t, Q, aS, A, u, R, d, aT int32
	var S, aU, T, aV, aW, g, aX, v, aY, aZ, a0, U, h, V, W, X int32
	var a1, a2, Y, a3, a4, Z, aa, ab, ac, ad, ae, af, j, k, l, ag int32
	var ah, ai, aj, ak, o, w, al, am, an, p int32
	var a5 int64
	_, _ = au, aA
	B = 0
	ao = m.G0
	b = ao - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	ap = m.G1
	a5 = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a5
	if l3 == B {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto a
	}
	if x == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 87816
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 104833
	ay = m.G12
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, s+104287, b)
	a = m.M
a:
	an = m.G1
	Fn2920(m, an+86914, 114, an+1339)
	a = m.M
	p = 0
c:
	m.G0 = b + 80
	return p
h:
	n = 0
	if e == n {
		j = n
		k = n
		l = n
		goto b
	}
	aC = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[51])))
	aD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	J = *(*int32)(unsafe.Add(a, uint32(aD)+72))
	if J == 0 {
		goto r
	}
	aE = m.T0[J].(func(*base.Module, int32, int32) int32)(m, e, I)
	a = m.M
	c = aE
s:
	if c != 0 {
		goto t
	}
	K = 0
	j = K
	k = K
	l = e
b:
	Fn2905(m, l)
	a = m.M
	Fn2905(m, k)
	a = m.M
	Fn2905(m, j)
	a = m.M
	ag = m.G1
	Fn2920(m, ag+86914, 115, ag+1339)
	a = m.M
	o = n
u:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		p = o
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < al {
		p = o
		goto c
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = am
	if am != 0 {
		p = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	p = o
	goto c
v:
	aB = m.Env.PyObject_GetAttr(m, f, E)
	a = m.M
	e = aB
	goto h
w:
	if i == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < G {
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	if H != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
d:
	av = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[50])))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	F = *(*int32)(unsafe.Add(a, uint32(aw)+72))
	if F == 0 {
		goto v
	}
	ax = m.T0[F].(func(*base.Module, int32, int32) int32)(m, f, E)
	a = m.M
	e = ax
	goto h
f:
	if l2 != 1 {
		goto q
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < D {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = D + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	f = r
	goto d
g:
	aq = m.G1
	ar = Fn2966(m, l3, l1+l2<<2, b+64, b+60, l2, x, aq+87816)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ar < 0 {
		goto w
	}
	if l2 != 0 {
		f = i
		goto d
	}
	if i != 0 {
		f = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 87816
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 104833
	as = m.G12
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, q+104287, b+32)
	a = m.M
	goto a
p:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < C {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = C + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto g
z:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		goto i
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aj {
		goto j
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	if ak != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	o = ae
	goto u
r:
	aF = m.Env.PyObject_GetAttr(m, e, I)
	a = m.M
	c = aF
	goto s
t:
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < L {
		goto k
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	if N != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aG = m.G27
	if z != aG {
		goto A
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if O <= 1073741823 {
		goto B
	}
	d = c
e:
	aT = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[53])))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aU)+72))
	if T == 0 {
		goto C
	}
	aV = m.T0[T].(func(*base.Module, int32, int32) int32)(m, f, S)
	a = m.M
	g = aV
D:
	if g != 0 {
		goto E
	}
	af = 0
F:
	j = af
	k = 0
	l = d
	goto b
l:
	if 1073741823 < A {
		d = u
		goto e
	}
	R = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		d = u
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = u
	goto e
A:
	aH = m.G28
	if z != aH {
		goto G
	}
	aI = m.G28
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+44))
	aK = m.T0[aJ].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	t = aK
m:
	if t != 0 {
		goto H
	}
	Q = 0
	j = Q
	k = c
	l = Q
	goto b
B:
	P = O + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	A = P
	u = c
	goto l
G:
	aL = m.G29
	if z == aL {
		aM = m.G29
		aN = *(*int32)(unsafe.Add(a, uint32(aM)+44))
		aO = m.T0[aN].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		t = aO
		goto m
	}
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[52])))
	aR = m.Env.PyObject_Format(m, c, aQ)
	a = m.M
	t = aR
	goto m
H:
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	A = aS
	u = t
	goto l
C:
	aW = m.Env.PyObject_GetAttr(m, f, S)
	a = m.M
	g = aW
	goto D
E:
	aX = m.G1
	v = m.Env.PyObject_Repr(m, g)
	a = m.M
	if v == 0 {
		j = 0
		k = g
		l = d
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[52])))
	aZ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	a0 = m.G27
	if aZ == a0 {
		h = v
		goto n
	}
	U = Fn2981(m, v, aY)
	a = m.M
	if U != 0 {
		h = U
		goto n
	}
	j = 0
	k = g
	l = d
	goto b
n:
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		goto o
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	X = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	Y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aa = 25
	ab = 31
	ac = 2
	ad = 7
	ae = Fn2982(m, b+64, a3+a4+13, Z<<(uint(aa)%32)>>(uint(ab)%32)+int32(uint32(Z)>>(uint(ac)%32))&ad|(Y<<(uint(aa)%32)>>(uint(ab)%32)+int32(uint32(Y)>>(uint(ac)%32))&ad))
	a = m.M
	if ae != 0 {
		goto z
	}
	af = h
	goto F
}
func Fn2987(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, ao, b, ap, x, y, C, aq, ar, i, q, as, at, au, r, D int32
	var f, av, E, aw, F, ax, s, ay, az, aA, G, H, aB, e, n, aC int32
	var I, aD, J, aE, aF, c, K, L, N, z, aG, O, P, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, t, Q, aS, A, u, R, d, aT int32
	var S, aU, T, aV, aW, g, aX, v, aY, aZ, a0, U, h, V, W, X int32
	var a1, a2, Y, a3, a4, Z, aa, ab, ac, ad, ae, af, j, k, l, ag int32
	var ah, ai, aj, ak, o, w, al, am, an, p int32
	var a5 int64
	_, _ = au, aA
	B = 0
	ao = m.G0
	b = ao - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	ap = m.G1
	a5 = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a5
	if l3 == B {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto a
	}
	if x == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 87816
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 104833
	ay = m.G12
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, s+104287, b)
	a = m.M
a:
	an = m.G1
	Fn2920(m, an+86856, 184, an+1339)
	a = m.M
	p = 0
c:
	m.G0 = b + 80
	return p
h:
	n = 0
	if e == n {
		j = n
		k = n
		l = n
		goto b
	}
	aC = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[51])))
	aD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	J = *(*int32)(unsafe.Add(a, uint32(aD)+72))
	if J == 0 {
		goto r
	}
	aE = m.T0[J].(func(*base.Module, int32, int32) int32)(m, e, I)
	a = m.M
	c = aE
s:
	if c != 0 {
		goto t
	}
	K = 0
	j = K
	k = K
	l = e
b:
	Fn2905(m, l)
	a = m.M
	Fn2905(m, k)
	a = m.M
	Fn2905(m, j)
	a = m.M
	ag = m.G1
	Fn2920(m, ag+86856, 185, ag+1339)
	a = m.M
	o = n
u:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		p = o
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < al {
		p = o
		goto c
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = am
	if am != 0 {
		p = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	p = o
	goto c
v:
	aB = m.Env.PyObject_GetAttr(m, f, E)
	a = m.M
	e = aB
	goto h
w:
	if i == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < G {
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	if H != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
d:
	av = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[50])))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	F = *(*int32)(unsafe.Add(a, uint32(aw)+72))
	if F == 0 {
		goto v
	}
	ax = m.T0[F].(func(*base.Module, int32, int32) int32)(m, f, E)
	a = m.M
	e = ax
	goto h
f:
	if l2 != 1 {
		goto q
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < D {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = D + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	f = r
	goto d
g:
	aq = m.G1
	ar = Fn2966(m, l3, l1+l2<<2, b+64, b+60, l2, x, aq+87816)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ar < 0 {
		goto w
	}
	if l2 != 0 {
		f = i
		goto d
	}
	if i != 0 {
		f = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 87816
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 104833
	as = m.G12
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, q+104287, b+32)
	a = m.M
	goto a
p:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < C {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = C + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto g
z:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		goto i
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aj {
		goto j
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	if ak != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	o = ae
	goto u
r:
	aF = m.Env.PyObject_GetAttr(m, e, I)
	a = m.M
	c = aF
	goto s
t:
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < L {
		goto k
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	if N != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aG = m.G27
	if z != aG {
		goto A
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if O <= 1073741823 {
		goto B
	}
	d = c
e:
	aT = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[53])))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aU)+72))
	if T == 0 {
		goto C
	}
	aV = m.T0[T].(func(*base.Module, int32, int32) int32)(m, f, S)
	a = m.M
	g = aV
D:
	if g != 0 {
		goto E
	}
	af = 0
F:
	j = af
	k = 0
	l = d
	goto b
l:
	if 1073741823 < A {
		d = u
		goto e
	}
	R = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		d = u
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = u
	goto e
A:
	aH = m.G28
	if z != aH {
		goto G
	}
	aI = m.G28
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+44))
	aK = m.T0[aJ].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	t = aK
m:
	if t != 0 {
		goto H
	}
	Q = 0
	j = Q
	k = c
	l = Q
	goto b
B:
	P = O + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	A = P
	u = c
	goto l
G:
	aL = m.G29
	if z == aL {
		aM = m.G29
		aN = *(*int32)(unsafe.Add(a, uint32(aM)+44))
		aO = m.T0[aN].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		t = aO
		goto m
	}
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[52])))
	aR = m.Env.PyObject_Format(m, c, aQ)
	a = m.M
	t = aR
	goto m
H:
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	A = aS
	u = t
	goto l
C:
	aW = m.Env.PyObject_GetAttr(m, f, S)
	a = m.M
	g = aW
	goto D
E:
	aX = m.G1
	v = m.Env.PyObject_Repr(m, g)
	a = m.M
	if v == 0 {
		j = 0
		k = g
		l = d
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[52])))
	aZ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	a0 = m.G27
	if aZ == a0 {
		h = v
		goto n
	}
	U = Fn2981(m, v, aY)
	a = m.M
	if U != 0 {
		h = U
		goto n
	}
	j = 0
	k = g
	l = d
	goto b
n:
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		goto o
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	X = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	Y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aa = 25
	ab = 31
	ac = 2
	ad = 7
	ae = Fn2982(m, b+64, a3+a4+13, Z<<(uint(aa)%32)>>(uint(ab)%32)+int32(uint32(Z)>>(uint(ac)%32))&ad|(Y<<(uint(aa)%32)>>(uint(ab)%32)+int32(uint32(Y)>>(uint(ac)%32))&ad))
	a = m.M
	if ae != 0 {
		goto z
	}
	af = h
	goto F
}
func Fn3331(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, ao, b, ap, x, y, C, aq, ar, i, q, as, at, au, r, D int32
	var f, av, E, aw, F, ax, s, ay, az, aA, G, H, aB, e, n, aC int32
	var I, aD, J, aE, aF, c, K, L, N, z, aG, O, P, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, t, Q, aS, A, u, R, d, aT int32
	var S, aU, T, aV, aW, g, aX, v, aY, aZ, a0, U, h, V, W, X int32
	var a1, a2, Y, a3, a4, Z, aa, ab, ac, ad, ae, af, j, k, l, ag int32
	var ah, ai, aj, ak, o, w, al, am, an, p int32
	var a5 int64
	_, _ = au, aA
	B = 0
	ao = m.G0
	b = ao - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	ap = m.G1
	a5 = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a5
	if l3 == B {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto a
	}
	if x == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 87816
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 104833
	ay = m.G12
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, s+104287, b)
	a = m.M
a:
	an = m.G1
	Fn3081(m, an+86535, 1808, an+843)
	a = m.M
	p = 0
c:
	m.G0 = b + 80
	return p
h:
	n = 0
	if e == n {
		j = n
		k = n
		l = n
		goto b
	}
	aC = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[58])))
	aD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	J = *(*int32)(unsafe.Add(a, uint32(aD)+72))
	if J == 0 {
		goto r
	}
	aE = m.T0[J].(func(*base.Module, int32, int32) int32)(m, e, I)
	a = m.M
	c = aE
s:
	if c != 0 {
		goto t
	}
	K = 0
	j = K
	k = K
	l = e
b:
	Fn3049(m, l)
	a = m.M
	Fn3049(m, k)
	a = m.M
	Fn3049(m, j)
	a = m.M
	ag = m.G1
	Fn3081(m, ag+86535, 1809, ag+843)
	a = m.M
	o = n
u:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		p = o
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < al {
		p = o
		goto c
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = am
	if am != 0 {
		p = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	p = o
	goto c
v:
	aB = m.Env.PyObject_GetAttr(m, f, E)
	a = m.M
	e = aB
	goto h
w:
	if i == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < G {
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	if H != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
d:
	av = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[57])))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	F = *(*int32)(unsafe.Add(a, uint32(aw)+72))
	if F == 0 {
		goto v
	}
	ax = m.T0[F].(func(*base.Module, int32, int32) int32)(m, f, E)
	a = m.M
	e = ax
	goto h
f:
	if l2 != 1 {
		goto q
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < D {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = D + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	f = r
	goto d
g:
	aq = m.G1
	ar = Fn3189(m, l3, l1+l2<<2, b+64, b+60, l2, x, aq+87816)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ar < 0 {
		goto w
	}
	if l2 != 0 {
		f = i
		goto d
	}
	if i != 0 {
		f = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 87816
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 104833
	as = m.G12
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, q+104287, b+32)
	a = m.M
	goto a
p:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < C {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = C + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto g
z:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		goto i
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aj {
		goto j
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	if ak != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	o = ae
	goto u
r:
	aF = m.Env.PyObject_GetAttr(m, e, I)
	a = m.M
	c = aF
	goto s
t:
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < L {
		goto k
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	if N != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aG = m.G27
	if z != aG {
		goto A
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if O <= 1073741823 {
		goto B
	}
	d = c
e:
	aT = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[60])))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aU)+72))
	if T == 0 {
		goto C
	}
	aV = m.T0[T].(func(*base.Module, int32, int32) int32)(m, f, S)
	a = m.M
	g = aV
D:
	if g != 0 {
		goto E
	}
	af = 0
F:
	j = af
	k = 0
	l = d
	goto b
l:
	if 1073741823 < A {
		d = u
		goto e
	}
	R = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		d = u
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = u
	goto e
A:
	aH = m.G28
	if z != aH {
		goto G
	}
	aI = m.G28
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+44))
	aK = m.T0[aJ].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	t = aK
m:
	if t != 0 {
		goto H
	}
	Q = 0
	j = Q
	k = c
	l = Q
	goto b
B:
	P = O + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	A = P
	u = c
	goto l
G:
	aL = m.G29
	if z == aL {
		aM = m.G29
		aN = *(*int32)(unsafe.Add(a, uint32(aM)+44))
		aO = m.T0[aN].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		t = aO
		goto m
	}
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[59])))
	aR = m.Env.PyObject_Format(m, c, aQ)
	a = m.M
	t = aR
	goto m
H:
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	A = aS
	u = t
	goto l
C:
	aW = m.Env.PyObject_GetAttr(m, f, S)
	a = m.M
	g = aW
	goto D
E:
	aX = m.G1
	v = m.Env.PyObject_Repr(m, g)
	a = m.M
	if v == 0 {
		j = 0
		k = g
		l = d
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[59])))
	aZ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	a0 = m.G27
	if aZ == a0 {
		h = v
		goto n
	}
	U = Fn3229(m, v, aY)
	a = m.M
	if U != 0 {
		h = U
		goto n
	}
	j = 0
	k = g
	l = d
	goto b
n:
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		goto o
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	X = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	Y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aa = 25
	ab = 31
	ac = 2
	ad = 7
	ae = Fn3230(m, b+64, 4, a3+a4+11, Z<<(uint(aa)%32)>>(uint(ab)%32)+int32(uint32(Z)>>(uint(ac)%32))&ad|(Y<<(uint(aa)%32)>>(uint(ab)%32)+int32(uint32(Y)>>(uint(ac)%32))&ad))
	a = m.M
	if ae != 0 {
		goto z
	}
	af = h
	goto F
}
func Fn3825(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aq, b, D, ar, l, E, t, F, u, G, as, H, at, v, I, w int32
	var J, n, au, av, aw, ax, K, ay, L, x, y, N, az, O, P, z int32
	var d, e, aA, aB, aC, aD, Q, R, aE, aF, A, aG, g, S, T, aH int32
	var aI, aJ, U, c, aK, aL, B, C, V, W, X, Y, f, Z, h, aa int32
	var ab, ac, ad, ae, af, ag, i, o, ah, ai, p, aj, ak, j, q, aM int32
	var aN, aO, r, al, am, s, an, ao, ap, k int32
	var aP int64
	_, _ = aw, aO
	aq = m.G0
	b = aq - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	D = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar
	aP = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aP
	if l3 == 0 {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto i
	}
	E = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto j
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 18974
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21920
	au = m.G12
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, n+104287, b)
	a = m.M
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < an {
		goto f
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ao
	if ao != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	ap = m.G1
	Fn3622(m, ap+18930, 918, ap+2194)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		goto c
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = am
	if am != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 18974
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 21920
	aM = m.G12
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, q+104287, b+32)
	a = m.M
	goto b
s:
	j = d + 2
	goto a
t:
	j = d + 3
	goto a
e:
	R = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aF = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[65])))
	A = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[66])))
	aG = *(*int32)(unsafe.Add(a, uint32(A)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, aF, A, aG)
	a = m.M
	if g == 0 {
		goto u
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		c = g
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = S + 1
	c = g
k:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = m.G21
	if aK == aL {
		goto v
	}
	f = 0
	Z = b + 60
	h = c
	aa = -2147483647
w:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	ab = Fn3608(m, h, Z, aa)
	a = m.M
	if f == 0 {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ac {
		goto g
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	if ad != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ae {
		goto l
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = af
	if af != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	if ab != 0 {
		i = ab
		goto x
	}
m:
	ag = m.G1
	Fn3622(m, ag+18930, 922, ag+2194)
	a = m.M
	i = 0
x:
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == 0 {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ah {
		goto h
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ai
	if ai != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		k = i
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aj {
		k = i
		goto d
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ak
	if ak != 0 {
		k = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	k = i
	goto d
n:
	L = (2 - l2) & 3
	if L == 0 {
		z = l2
		goto y
	}
	x = l2
	y = b + 72 + l2<<2
	N = L
z:
	az = *(*int32)(unsafe.Add(a, uint32(y)))
	if az == 0 {
		j = x
		goto a
	}
	O = x + 1
	P = N + -1
	if P != 0 {
		x = O
		y = y + 4
		N = P
		goto z
	}
	z = O
y:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = z
	e = b + 72 + z<<2
A:
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	if aA == 0 {
		j = d
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aB != 0 {
		goto B
	}
	j = d + 1
	goto a
p:
	ax = m.G1
	K = 0
	ay = Fn3708(m, l3, E, b+56, b+72, l2, l, ax+18974, K)
	a = m.M
	if ay < K {
		goto b
	}
	goto n
i:
	if l2 != 2 {
		goto r
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto e
j:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < G {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = G + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	as = m.G1
	H = 0
	at = Fn3708(m, l3, E, b+56, b+72, l2, l, as+18974, H)
	a = m.M
	if at < H {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
q:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < F {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = F + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto j
B:
	aC = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if aC == 0 {
		goto s
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aD == 0 {
		goto t
	}
	Q = d + 4
	if Q != 2 {
		d = Q
		e = e + 16
		goto A
	}
	goto e
u:
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		goto G
	}
	aH = m.G16
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_GivenExceptionMatches(m, T, aI)
	a = m.M
	if aJ == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
G:
	U = Fn3625(m, A)
	a = m.M
	if U == 0 {
		goto m
	}
	c = U
	goto k
v:
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
H:
	W = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < W {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = W + 1
I:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	f = C
	Z = b + 56
	h = B
	aa = 2
	goto w
}
func Fn4029(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, az, b, aA, w, x, K, aB, aC, e, y, L, z, N, f, aD int32
	var O, P, aE, aF, aG, Q, R, A, S, r, B, i, j, T, aH, U int32
	var aI, C, aJ, k, V, W, aK, aL, aM, aN, aO, X, l, aP, Y, aQ int32
	var Z, aR, g, aa, aS, D, aT, n, ab, ac, aU, aV, aW, ad, c, aX int32
	var ae, aY, af, aZ, a0, d, s, ag, a1, a2, E, F, ah, ai, aj, ak int32
	var o, al, h, am, an, ao, ap, aq, ar, G, as, t, H, I, at, u int32
	var p, au, av, v, aw, ax, ay, q int32
	var a3 int64
	_ = aG
	J = 0
	az = m.G0
	b = az - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J
	aA = m.G1
	a3 = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a3
	if l3 == J {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w <= -1 {
		goto a
	}
	if w == 0 {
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
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 19195
	aD = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aD
	if -1 < l2 {
		goto v
	}
	O = f + 5883
w:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
	if -1 < l2 {
		goto x
	}
	P = f + 21920
y:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P
	aE = m.G12
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, f+104287, b)
	a = m.M
a:
	ay = m.G1
	Fn3983(m, ay+19187, 33, ay+1057)
	a = m.M
	q = 0
b:
	m.G0 = b + 32
	return q
l:
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = T + 1
z:
	aH = m.G5
	if j != aH {
		g = j
		goto e
	}
	U = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[68])))
	C = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[71])))
	aJ = *(*int32)(unsafe.Add(a, uint32(C)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aI, C, aJ)
	a = m.M
	if k == 0 {
		goto A
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < V {
		l = k
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = V + 1
	l = k
m:
	aP = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < Y {
		g = l
		goto e
	}
	aQ = m.G5
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = Z
	if Z != 0 {
		g = l
		goto e
	}
	aR = m.G5
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	g = l
e:
	aa = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[68])))
	D = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[69])))
	aT = *(*int32)(unsafe.Add(a, uint32(D)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aS, D, aT)
	a = m.M
	if n == 0 {
		goto B
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ab {
		c = n
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ab + 1
	c = n
n:
	aX = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[70])))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(aY)+72))
	if af == 0 {
		goto C
	}
	aZ = m.T0[af].(func(*base.Module, int32, int32) int32)(m, c, ae)
	a = m.M
	d = aZ
D:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto E
	}
	if 1073741823 < s {
		goto o
	}
	ag = s + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a2 = m.G21
	if a1 == a2 {
		goto F
	}
	o = d
	al = b + 28
	h = 0
	am = -2147483647
G:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	an = Fn3981(m, o, al, am)
	a = m.M
	if h == 0 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ao {
		goto f
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	if ap != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
f:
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
	if an == 0 {
		goto g
	}
	u = g
	p = an
H:
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < au {
		goto q
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = av
	if av != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
q:
	v = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if v == 0 {
		q = p
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aw {
		q = p
		goto b
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ax
	if ax != 0 {
		q = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	q = p
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	j = i
	goto l
h:
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
	i = r
	goto c
I:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741824 <= S {
		i = A
		goto c
	}
	r = A
	B = S
	goto h
J:
	if e == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
j:
	switch l2 {
	case 0:
		goto K
	case 1:
		goto I
	default:
		goto u
	}
k:
	aB = m.G1
	aC = Fn4023(m, l3, l1+l2<<2, b+24, b+20, l2, w, aB+19195)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aC < 0 {
		goto J
	}
	if e != 0 {
		j = e
		goto l
	}
	y = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if L < 1073741824 {
		r = y
		B = L
		goto h
	}
	i = y
	goto c
t:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	goto k
K:
	z = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if N < 1073741824 {
		r = z
		B = N
		goto h
	}
	i = z
	goto c
v:
	O = f + 5130
	goto w
x:
	P = f + 104833
	goto y
i:
	at = m.G1
	Fn3983(m, at+19187, I, at+1057)
	a = m.M
	u = H
	p = 0
	goto H
A:
	W = m.Env.PyErr_Occurred(m)
	a = m.M
	if W == 0 {
		goto r
	}
	aK = m.G16
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.G5
	aN = m.Env.PyErr_GivenExceptionMatches(m, W, aL)
	a = m.M
	if aN != 0 {
		goto M
	}
	H = aM
	I = 44
	goto i
r:
	aO = m.G5
	X = Fn3985(m, C)
	a = m.M
	if X != 0 {
		l = X
		goto m
	}
	H = aO
	I = 44
	goto i
M:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
d:
	H = g
	I = t
	goto i
g:
	t = 45
	goto d
B:
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto N
	}
	aU = m.G16
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_GivenExceptionMatches(m, ac, aV)
	a = m.M
	if aW == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	ad = Fn3985(m, D)
	a = m.M
	if ad == 0 {
		goto g
	}
	c = ad
	goto n
C:
	a0 = m.Env.PyObject_GetAttr(m, c, ae)
	a = m.M
	d = a0
	goto D
E:
	G = 45
	if 1073741823 < s {
		t = G
		goto d
	}
	as = s + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		t = G
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	t = G
	goto d
F:
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ah {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ah + 1
O:
	ai = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ai {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ai + 1
P:
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto s
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	o = E
	al = b + 24
	h = F
	am = 2
	goto G
}
func Fn4151(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, ah, b, ai, q, r, w, aj, ak, f, j, al, am, an, k, x int32
	var c, g, ao, ap, aq, l, ar, as, at, y, z, A, B, C, n, s int32
	var au, av, aw, D, E, ax, ay, d, F, G, H, I, az, aA, o, J int32
	var t, K, L, N, O, P, Q, R, aB, aC, e, S, T, aD, U, aE int32
	var V, aF, aG, W, p, X, Y, Z, aa, ab, ac, ad, ae, u, h, af int32
	var ag, i int32
	var aH int64
	_, _ = an, at
	v = 0
	ah = m.G0
	b = ah - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	ai = m.G1
	aH = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aH
	if l3 == v {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto a
	}
	if q == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 104833
	ar = m.G12
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, l+104287, b)
	a = m.M
a:
	ad = m.G1
	Fn4053(m, ad+75660, 336, ad+1180)
	a = m.M
	i = 0
b:
	m.G0 = b + 80
	return i
c:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		i = h
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		i = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = h
	goto b
f:
	ae = m.G1
	Fn4053(m, ae+75660, 337, ae+1180)
	a = m.M
	u = 0
	if c == u {
		i = u
		goto b
	}
	h = u
	goto c
q:
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < A {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = A + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	B = b + 68
	C = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[73])))
	s = *(*int32)(unsafe.Add(a, uint32(n)+4))
	au = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[74])))
	if s != au {
		goto s
	}
	D = 24
t:
	E = *(*int32)(unsafe.Add(a, uint32(n+D)))
	if E == 0 {
		goto j
	}
	ax = m.T0[E].(func(*base.Module, int32, int32, int32, int32) int32)(m, n, B, -2147483646, 0)
	a = m.M
	d = ax
u:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < F {
		goto k
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	if d == 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = H + 1
v:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	o = m.Env.PyObject_VectorcallMethod(m, aA, b+64, int32(-2147483647), I)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		goto g
	}
	t = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		L = t
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		goto g
	}
	L = K
w:
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	if o == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < O {
		goto l
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = P
	if P != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
l:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Q + 1
x:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	e = m.Env.PyObject_VectorcallMethod(m, aC, b+64, int32(-2147483647), R)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto m
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if e == 0 {
		goto d
	}
	aD = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[77])))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aE)+76))
	if V == 0 {
		goto y
	}
	aF = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, c, U, e)
	a = m.M
	W = aF
z:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if W < 0 {
		goto A
	}
	if 1073741823 < p {
		goto n
	}
	X = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	Y = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		h = Y
		goto c
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	h = aa
	goto c
B:
	if f == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto q
	}
	ao = m.G1
	ap = m.G6
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	m.Env.PyErr_SetString(m, aq, ao+43478)
	a = m.M
	goto f
h:
	if l2 != 1 {
		goto p
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < x {
		c = k
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = x + 1
	c = k
	goto e
i:
	aj = m.G1
	ak = Fn4093(m, l3, l1+l2<<2, b+64, b+60, l2, q, aj+80351)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ak < 0 {
		goto B
	}
	if l2 != 0 {
		c = f
		goto e
	}
	if f != 0 {
		c = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 104833
	al = m.G12
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, j+104287, b+32)
	a = m.M
	goto a
o:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < w {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = w + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	goto i
j:
	ay = m.Env.PyObject_VectorcallDict(m, n, B, int32(-2147483646), int32(0))
	a = m.M
	d = ay
	goto u
s:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(s)+85)))
	if av&8 == 0 {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(s)+28))
	D = aw
	goto t
d:
	ac = m.G1
	Fn4053(m, ac+75660, 338, ac+1180)
	a = m.M
	h = 0
	goto c
y:
	aG = m.Env.PyObject_SetAttr(m, c, U, e)
	a = m.M
	W = aG
	goto z
A:
	if 1073741823 < p {
		goto d
	}
	ab = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	if ab != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto d
}
func Fn4325(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, ai, b, aj, u, v, A, ak, al, g, o, am, an, ao, p, B int32
	var e, f, C, D, ap, aq, c, E, F, G, H, I, ar, as, at, au int32
	var av, J, w, x, K, L, d, aw, ax, y, ay, az, aA, i, q, N int32
	var aB, aC, r, O, P, Q, R, S, T, U, V, l, W, X, Y, Z int32
	var aa, j, k, ab, ac, h, s, ad, ae, af, ag, t, aD, aE, aF, ah int32
	var n int32
	var aG int64
	_, _ = ao, aF
	z = 0
	ai = m.G0
	b = ai - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	aj = m.G1
	aG = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aG
	if l3 == z {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto a
	}
	if u == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 15993
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 104833
	aD = m.G12
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, t+104287, b)
	a = m.M
a:
	ah = m.G1
	Fn4200(m, ah+15987, 341, ah+784)
	a = m.M
	n = 0
b:
	m.G0 = b + 64
	return n
u:
	if g == 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < af {
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ag
	if ag != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
d:
	f = 0
e:
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < C {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = C + 1
v:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	ap = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	c = m.Env.PyObject_VectorcallMethod(m, aq, b+56, int32(-2147483647), D)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto k
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	if c != 0 {
		goto w
	}
	l = f
f:
	W = m.G1
	Fn4200(m, W+15987, 342, W+784)
	a = m.M
	X = 0
	if l != 0 {
		j = X
		k = l
		goto c
	}
	h = X
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if s == 0 {
		n = h
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ad {
		n = h
		goto b
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ae
	if ae != 0 {
		n = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	n = h
	goto b
i:
	if l2 != 1 {
		goto t
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < B {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = B + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	e = p
	goto d
j:
	ak = m.G1
	al = Fn4280(m, l3, l1+l2<<2, b+56, b+52, l2, u, ak+15993)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if al < 0 {
		goto u
	}
	if l2 != 0 {
		e = g
		goto d
	}
	if g != 0 {
		e = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 15993
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 104833
	am = m.G12
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, o+104287, b+32)
	a = m.M
	goto a
s:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < A {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = A + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	goto j
c:
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ab {
		h = j
		goto g
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ac
	if ac != 0 {
		h = j
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	h = j
	goto g
l:
	j = 0
	k = c
	goto c
m:
	aa = m.G1
	Fn4200(m, aa+15987, 343, aa+784)
	a = m.M
	goto l
z:
	if 1073741823 < q {
		goto n
	}
	Y = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	Z = m.G1
	Fn4200(m, Z+15987, 343, Z+784)
	a = m.M
	goto l
A:
	if 1073741823 < w {
		l = c
		goto f
	}
	V = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		l = c
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = c
	goto f
B:
	S = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < T {
		j = S
		k = c
		goto c
	}
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(U))) = T + 1
	j = U
	k = c
	goto c
w:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = G + 1
C:
	if f == 0 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		goto h
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	ar = m.G9
	if c == ar {
		goto o
	}
	as = m.G10
	if c == as {
		goto o
	}
	at = m.G5
	if c != at {
		goto D
	}
o:
	au = m.G9
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	x = av
	K = base.B2i32(c == au)
E:
	if 1073741823 < x {
		goto p
	}
	L = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if K == 0 {
		goto B
	}
	d = m.Env.PyObject_Repr(m, c)
	a = m.M
	if d == 0 {
		goto m
	}
	aw = m.G5
	ax = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[80])))
	if d == aw {
		goto F
	}
	ay = m.G5
	if y != ay {
		goto G
	}
F:
	az = m.Env.PyNumber_Add(m, y, d)
	a = m.M
	i = az
H:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if i == 0 {
		goto z
	}
	if 1073741823 < q {
		goto q
	}
	N = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	r = Fn4192(m, aC, b+60, -2147483647)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		goto r
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	if r == 0 {
		goto m
	}
	Q = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Q {
		f = c
		goto e
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = R
	if R != 0 {
		f = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	f = c
	goto e
D:
	J = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if J < 0 {
		goto A
	}
	x = w
	K = J
	goto E
G:
	aA = m.Env.PyUnicode_Concat(m, y, d)
	a = m.M
	i = aA
	goto H
}
func Fn4540(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	an = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[82])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n + 34252
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n + 104833
	ac = m.G12
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, n+104287, b+16)
	a = m.M
a:
	R = m.G1
	Fn4346(m, R+34236, 430, R+2225)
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
	Fn4328(m, N)
	a = m.M
	Fn4328(m, L)
	a = m.M
	O = m.G1
	Fn4346(m, O+34236, 431, O+2225)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 35037
	ai = m.G13
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, C+57119, b)
	a = m.M
	K = d
	goto i
o:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A == 0 {
		goto p
	}
	af = m.G16
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_GivenExceptionMatches(m, A, ag)
	a = m.M
	if ah == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
p:
	B = Fn4370(m, r)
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
	aa = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[83])))
	r = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[84])))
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
	V = Fn4490(m, l3, l1+l2<<2, b+80, b+92, l2, p, U+34252, u)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k + 34252
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k + 104833
	W = m.G12
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = m.Env.PyErr_Format(m, X, k+104287, b+48)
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
func Fn4635(m *base.Module) int32 {
	a := m.M
	var S, b, v, c, j, T, U, V, W, X, w, k, Y, Z, aa, ab int32
	var ac, x, l, ad, ae, af, ag, ah, y, n, ai, aj, ak, al, am, z int32
	var o, an, ao, ap, aq, ar, A, e, as, at, au, av, aw, ax, B, p int32
	var ay, az, aA, aB, aC, C, f, aD, D, aE, aF, aG, aH, E, g, aI int32
	var aJ, aK, aL, aM, aN, F, h, aO, aP, aQ, aR, aS, aT, G, d, aU int32
	var aV, aW, H, aX, aY, aZ, a0, I, q, a1, a2, a3, a4, a5, J, i int32
	var a6, a7, a8, a9, ba, bb, K, r, bc, bd, be, bf, bg, L, N, O int32
	var t, P, u, Q, R, s int32
	S = m.G0
	b = S - 96
	m.G0 = b
	v = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		s = v
		goto b
	}
	j = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	U = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	V = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[87])))
	W = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[88])))
	X = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[89])))
	w = Fn4646(m, b+60, b+64, V, W, X, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[90]))) = w
	if w == 0 {
		goto a
	}
	k = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[87])))
	ab = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[93])))
	ac = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[94])))
	x = Fn4646(m, b+56, b+64, aa, ab, ac, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[95]))) = x
	if x == 0 {
		goto a
	}
	l = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[87])))
	ag = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[98])))
	ah = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[99])))
	y = Fn4646(m, b+52, b+64, af, ag, ah, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[100]))) = y
	if y == 0 {
		goto a
	}
	n = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[87])))
	al = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[98])))
	am = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[102])))
	z = Fn4646(m, b+48, b+64, ak, al, am, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[103]))) = z
	if z == 0 {
		goto a
	}
	o = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[87])))
	aq = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[98])))
	ar = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[105])))
	A = Fn4646(m, b+44, b+64, ap, aq, ar, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[106]))) = A
	if A == 0 {
		goto a
	}
	e = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	at = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = at
	au = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = au
	av = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[87])))
	aw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[110])))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[111])))
	B = Fn4646(m, b+40, b+64, av, aw, ax, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[112]))) = B
	if B == 0 {
		goto a
	}
	p = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[87])))
	aB = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[114])))
	aC = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[115])))
	C = Fn4646(m, b+36, b+64, aA, aB, aC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[116]))) = C
	if C == 0 {
		goto a
	}
	f = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aD
	D = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	aE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[87])))
	aG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[119])))
	aH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[120])))
	E = Fn4646(m, b+32, b+64, aF, aG, aH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[121]))) = E
	if E == 0 {
		goto a
	}
	g = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[87])))
	aM = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[125])))
	aN = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[126])))
	F = Fn4646(m, b+28, b+64, aL, aM, aN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[127]))) = F
	if F == 0 {
		goto a
	}
	h = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[87])))
	aS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[129])))
	aT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[130])))
	G = Fn4646(m, b+24, b+64, aR, aS, aT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[131]))) = G
	if G == 0 {
		goto a
	}
	d = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aW
	H = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	aX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[87])))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[136])))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[137])))
	I = Fn4646(m, b+20, b+64, aY, aZ, a0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[138]))) = I
	if I == 0 {
		goto a
	}
	q = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[87])))
	a4 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[140])))
	a5 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[141])))
	J = Fn4646(m, b+16, b+64, a3, a4, a5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[142]))) = J
	if J == 0 {
		goto a
	}
	i = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[87])))
	ba = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[146])))
	bb = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[147])))
	K = Fn4646(m, b+12, b+64, a9, ba, bb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[148]))) = K
	if K == 0 {
		goto a
	}
	r = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[87])))
	bf = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[150])))
	bg = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[151])))
	L = Fn4646(m, b+8, b+64, be, bf, bg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[152]))) = L
	if L == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		s = 0
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	t = 0
	if O == t {
		R = t
		goto c
	}
	s = t
b:
	m.G0 = b + 96
	return s
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	s = R
	goto b
a:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		s = v
		goto b
	}
	u = -1
	Q = P + u
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		s = u
		goto b
	}
	R = u
	goto c
}
func Fn4674(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aG, b, aH, aI, aJ, aK, aL, c, L, aM, d, aN, aO, aP, aQ, N int32
	var aR, O, x, P, y, z, Q, R, A, S, aS, h, T, B, C, U int32
	var aT, V, D, f, aU, aV, aW, p, E, W, F, X, aX, Y, G, Z int32
	var aY, aa, i, H, aZ, I, a0, ab, ac, ad, q, ae, af, a1, a2, a3 int32
	var ag, a4, a5, a6, j, ah, ai, a7, aj, ak, r, al, am, k, an, ao int32
	var a8, ap, aq, ar, a9, as, ba, bb, bc, bd, be, s, bf, J, at, au int32
	var bg, bh, bi, bj, t, av, aw, bk, bl, bm, bn, ax, ay, bo, K, g int32
	var l, az, aA, aB, bp, bq, br, bs, bt, bu, bv, bw, n, o, u, bx int32
	var v, aC, aD, w, aE, aF, e int32
	_, _, _ = a6, bt, bx
	aG = m.G0
	b = aG - 64
	m.G0 = b
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	aI = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aI)
	if aH == 0 {
		goto w
	}
	aJ = m.G1
	aK = m.G22
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	m.Env.PyErr_SetString(m, aL, aJ+46668)
	a = m.M
	e = 0
b:
	m.G0 = b + 64
	return e
w:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
x:
	aM = m.G24
	d = *(*int32)(unsafe.Add(a, uint32(aM)))
	if l1 == d {
		goto y
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+84))
	if -1 < aO {
		goto g
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if aP&64 == 0 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aQ)+84))
	if -1 < N {
		goto m
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aR&64 == 0 {
		goto m
	}
	O = 1
	if l1 == d {
		h = O
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if x == 0 {
		goto z
	}
	P = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if 1 <= P {
		goto A
	}
	T = 0
B:
	I = T
n:
	if I == 0 {
		goto C
	}
y:
	a0 = Fn4677(m, c)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto o
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ad
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q == ad {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto h
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	if 0 <= a0 {
		goto f
	}
a:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	aE = Fn4661(m, l0, w, b+32)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(w)
	aF = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aE != 1 {
		goto D
	}
	e = aF
	goto b
f:
	a9 = m.G5
	if l3 == a9 {
		s = 0
		goto i
	}
	as = 0
	if l3 == as {
		s = as
		goto i
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bb = m.G25
	if ba == bb {
		s = l3
		goto i
	}
	bc = m.G1
	bd = m.G12
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	m.Env.PyErr_SetString(m, be, bc+57406)
	a = m.M
	goto a
C:
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[153])))
	if a2 != a3 {
		goto E
	}
	ag = Fn4674(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	k = ag
j:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if k == 0 {
		goto F
	}
	a8 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(a8)
	e = k
	goto b
g:
	aZ = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	I = aZ
	goto n
m:
	if N&67108864 == 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= B {
		goto G
	}
	H = 0
q:
	I = H
	goto n
c:
	T = h
	goto B
z:
	A = l1
H:
	if A == 0 {
		goto I
	}
	S = *(*int32)(unsafe.Add(a, uint32(A)+128))
	if S != d {
		A = S
		goto H
	}
	h = O
	goto c
A:
	y = x + 16
	z = P + -1
J:
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	R = base.B2i32(Q == d)
	if Q == d {
		h = R
		goto c
	}
	if z != 0 {
		y = y + 4
		z = z + -1
		goto J
	}
	h = R
	goto c
I:
	aS = m.G18
	h = base.B2i32(d == aS)
	goto c
G:
	C = d + 16
	U = B
K:
	aT = *(*int32)(unsafe.Add(a, uint32(C)))
	if l1 == aT {
		goto L
	}
	V = U + -1
	if V != 0 {
		C = C + 4
		U = V
		goto K
	}
	D = 0
M:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+D<<2)))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+84))
	if -1 < aV {
		goto d
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aW&64 == 0 {
		goto d
	}
	p = 1
	if l1 == f {
		i = p
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if E == 0 {
		goto N
	}
	W = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if W < 1 {
		goto d
	}
	F = E + 16
	X = W
O:
	aX = *(*int32)(unsafe.Add(a, uint32(F)))
	if aX == f {
		i = p
		goto e
	}
	Y = X + -1
	if Y == 0 {
		goto d
	}
	F = F + 4
	X = Y
	goto O
L:
	H = 1
	goto q
e:
	H = i
	goto q
P:
	i = 0
	goto e
d:
	aa = D + 1
	if aa != B {
		D = aa
		goto M
	}
	goto P
N:
	G = l1
Q:
	if G == 0 {
		goto R
	}
	Z = *(*int32)(unsafe.Add(a, uint32(G)+128))
	if Z != f {
		G = Z
		goto Q
	}
	i = p
	goto e
R:
	aY = m.G18
	if f == aY {
		i = p
		goto e
	}
	goto d
S:
	Fn4666(m, l0)
	a = m.M
	goto f
E:
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[154])))
	a6 = m.Env.PyObject_GetOptionalAttr(m, c, a5, b+32)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if j != 0 {
		goto T
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto r
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto S
	}
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aj)
	e = aj
	goto b
T:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	if l2 != 0 {
		goto U
	}
	ak = 1
V:
	r = Fn4644(m, j, b+32|4, ak+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < al {
		k = r
		goto j
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = am
	if am != 0 {
		k = r
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	k = r
	goto j
U:
	ak = 2
	goto V
F:
	ap = 0
	aq = Fn4660(m, l0, b+60)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ap)
	ar = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aq == 1 {
		e = ar
		goto b
	}
	Fn4662(m, aq, ar, 0)
	a = m.M
	e = ap
	goto b
i:
	bf = m.G5
	if l2 == bf {
		goto W
	}
	J = l2
X:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(at)+84))
	if au&1073741824 == 0 {
		goto Y
	}
	if J != 0 {
		goto Z
	}
	n = l1
	o = 0
	u = at
k:
	m.Env.PyErr_SetObject(m, u, n)
	a = m.M
	if s == 0 {
		goto aa
	}
	bx = m.Env.PyException_SetTraceback(m, n, s)
	a = m.M
aa:
	if o == 0 {
		goto a
	}
	v = o
ab:
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aC {
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aD
	if aD != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto a
W:
	J = 0
	goto X
Y:
	if -1 < au {
		goto s
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if bj&64 == 0 {
		goto s
	}
	if J == 0 {
		goto ac
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	av = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if av&1073741824 == 0 {
		ax = av
		goto t
	}
	aw = 0
	if t != l1 {
		goto ad
	}
	n = l2
	o = aw
	u = l1
	goto k
Z:
	bg = m.G1
	bh = m.G12
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	m.Env.PyErr_SetString(m, bi, bg+50114)
	a = m.M
	goto a
s:
	bu = m.G1
	bv = m.G12
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	m.Env.PyErr_SetString(m, bw, bu+37950)
	a = m.M
	goto a
l:
	l = m.Env.PyObject_Call(m, l1, g, int32(0))
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto u
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if l == 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+87)))
	if bp&64 == 0 {
		goto ae
	}
	n = l
	o = l
	u = l1
	goto k
v:
	if K == 0 {
		goto a
	}
	g = K
	goto l
t:
	if ax&67108864 == 0 {
		goto af
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ay {
		g = l2
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ay + 1
	g = l2
	goto l
ag:
	bm = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+84))
	ax = bn
	goto t
ac:
	bl = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	K = bl
	goto v
ad:
	bk = m.Env.PyObject_IsSubclass(m, t, l1)
	a = m.M
	switch bk + 1 {
	case 0:
		goto a
	case 1:
		goto ag
	default:
		n = l2
		o = aw
		u = t
		goto k
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	bo = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	K = bo
	goto v
ae:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aB
	bq = m.G1
	br = m.G12
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, bq+96148, b)
	a = m.M
	v = l
	goto ab
D:
	Fn4662(m, aE, aF, 0)
	a = m.M
	e = w
	goto b
}
func Fn4934(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aB, b, t, aC, I, u, v, J, w, K, x, L, aD, aE, N, e int32
	var O, y, P, aF, Q, aG, R, z, S, aH, T, aI, U, A, aJ, f int32
	var aK, aL, aM, g, V, W, B, h, X, Y, i, Z, C, D, E, aa int32
	var j, ab, ac, aN, ad, aO, ae, af, aP, ag, aQ, ah, F, G, H, aR int32
	var k, l, ai, aj, n, ak, al, o, am, an, p, ao, ap, c, aS, aq int32
	var ar, as, aT, aU, aV, q, at, au, r, av, aw, s, ax, ay, az, d int32
	var aA, aW, aX int64
	_, _, _ = aM, aS, aV
	aB = m.G0
	b = aB - 112
	m.G0 = b
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aA
	t = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aC
	aW = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aX
	I = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto c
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
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	c = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 39409
	aS = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto s
	}
	aq = c + 5130
t:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aq
	if l2 < 1 {
		goto u
	}
	ar = 3
v:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ar
	if l2 < 1 {
		goto w
	}
	as = c + 21920
x:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = as
	aT = m.G12
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, c+104287, b)
	a = m.M
a:
	q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if q == 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < at {
		goto d
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = au
	if au != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if r == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < av {
		goto e
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aw
	if aw != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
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
	az = m.G1
	Fn4766(m, az+39402, 841, az+922)
	a = m.M
	d = 0
b:
	m.G0 = b + 112
	return d
g:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+96))
	k = Fn4935(m, aR, H, G, F)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if l == 0 {
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ai {
		goto h
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aj
	if aj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	n = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if n == 0 {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ak {
		goto i
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = al
	if al != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
i:
	o = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if o == 0 {
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < am {
		goto j
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = an
	if an != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	p = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if p == 0 {
		d = k
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ao {
		d = k
		goto b
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ap
	if ap != 0 {
		d = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	d = k
	goto b
k:
	B = 0
	switch l2 + -1 {
	case 0:
		C = B
		D = B
		goto o
	case 1:
		Y = B
		goto p
	case 2:
		goto y
	default:
		goto r
	}
c:
	g = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if g == 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
l:
	aD = m.G1
	aE = Fn4845(m, l3, l1+l2<<2, b+64, b+96, l2, u, aD+39409)
	a = m.M
	if aE < 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if N != 0 {
		y = N
		goto z
	}
	e = *(*int32)(unsafe.Add(a, uint32(I)+8))
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	y = e
z:
	P = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if P != 0 {
		z = P
		goto B
	}
	aF = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < Q {
		goto C
	}
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(aG))) = Q + 1
C:
	R = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = R
	z = R
B:
	S = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if S != 0 {
		A = S
		goto D
	}
	aH = m.G10
	T = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < T {
		goto E
	}
	aI = m.G10
	*(*int32)(unsafe.Add(a, uint32(aI))) = T + 1
E:
	U = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = U
	A = U
D:
	if l2 != 0 {
		F = A
		G = z
		H = y
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aJ != 0 {
		F = A
		G = z
		H = y
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 39409
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 104833
	aK = m.G12
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, f+104287, b+32)
	a = m.M
	goto c
m:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = x
	goto l
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = w
	goto m
q:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
	goto n
o:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aa {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aa + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	if D != 0 {
		ac = D
		goto J
	}
	j = *(*int32)(unsafe.Add(a, uint32(I)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ab {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ab + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = j
	ac = j
J:
	if C != 0 {
		af = C
		goto L
	}
	aN = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ad {
		goto M
	}
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(aO))) = ad + 1
M:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ae
	af = ae
L:
	aP = m.G10
	ag = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ag {
		goto N
	}
	aQ = m.G10
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ag + 1
N:
	ah = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ah
	F = ah
	G = af
	H = ac
	goto g
p:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Z {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Z + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = i
	C = Y
	D = i
	goto o
y:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < X {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = X + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h
	Y = h
	goto p
s:
	aq = c + 5883
	goto t
u:
	ar = 1
	goto v
w:
	as = c + 104833
	goto x
}
func Fn4941(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, aw, b, u, I, v, w, J, ax, ay, K, d, L, x, N, az int32
	var O, aA, P, y, Q, aB, R, aC, S, z, T, aD, U, aE, V, A int32
	var aF, e, aG, aH, aI, f, W, X, B, Y, g, Z, aJ, aa, aK, aL int32
	var aM, h, aN, ab, aO, C, aP, D, E, F, G, aQ, i, j, ac, ad int32
	var k, ae, af, l, ag, ah, n, ai, aj, o, ak, al, p, aR, aS, aT int32
	var q, am, an, r, ao, ap, s, aq, ar, t, as, at, au, c int32
	var av, aU, aV, aW int64
	_, _ = aI, aT
	H = 0
	aw = m.G0
	b = aw - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = H
	av = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = av
	u = m.G1
	aU = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aW
	I = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == H {
		goto m
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto c
	}
	if v == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 31149
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 104833
	aR = m.G12
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, p+104287, b)
	a = m.M
a:
	q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if q == 0 {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < am {
		goto d
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	if an != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if r == 0 {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ao {
		goto e
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ap
	if ap != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if s == 0 {
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aq {
		goto f
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ar
	if ar != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if t == 0 {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < as {
		goto g
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = at
	if at != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	au = m.G1
	Fn4766(m, au+31142, 910, au+922)
	a = m.M
	c = 0
b:
	m.G0 = b + 128
	return c
h:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	i = Fn4942(m, aQ, G, E, D, F)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if j == 0 {
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ac {
		goto i
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ad
	if ad != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	k = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if k == 0 {
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ae {
		goto j
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = af
	if af != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	l = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if l == 0 {
		goto k
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ag {
		goto k
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ah
	if ah != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	n = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if n == 0 {
		goto l
	}
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ai {
		goto l
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aj
	if aj != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	o = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if o == 0 {
		c = i
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		c = i
		goto b
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = al
	if al != 0 {
		c = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	c = i
	goto b
m:
	if l2 != 1 {
		goto q
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Y {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Y + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = B
	g = *(*int32)(unsafe.Add(a, uint32(I)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Z {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = Z + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g
	aJ = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < aa {
		goto t
	}
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(aK))) = aa + 1
t:
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aL
	aM = m.G10
	h = *(*int32)(unsafe.Add(a, uint32(aM)))
	if h < 1073741824 {
		goto u
	}
	aN = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aN
o:
	C = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = C
	aP = m.G5
	D = C
	E = aP
	F = C
	G = g
	goto h
c:
	f = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if f == 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		goto a
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
n:
	ax = m.G1
	ay = Fn4845(m, l3, l1+l2<<2, b+64, b+96, l2, v, ax+31149)
	a = m.M
	if ay < 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if K != 0 {
		x = K
		goto v
	}
	d = *(*int32)(unsafe.Add(a, uint32(I)+8))
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = L + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	x = d
v:
	N = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if N != 0 {
		y = N
		goto x
	}
	az = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < O {
		goto y
	}
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(aA))) = O + 1
y:
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = P
	y = P
x:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Q != 0 {
		z = Q
		goto z
	}
	aB = m.G10
	R = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < R {
		goto A
	}
	aC = m.G10
	*(*int32)(unsafe.Add(a, uint32(aC))) = R + 1
A:
	S = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S
	z = S
z:
	T = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if T != 0 {
		A = T
		goto B
	}
	aD = m.G10
	U = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < U {
		goto C
	}
	aE = m.G10
	*(*int32)(unsafe.Add(a, uint32(aE))) = U + 1
C:
	V = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = V
	A = V
B:
	if l2 != 0 {
		D = z
		E = y
		F = A
		G = x
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aF != 0 {
		D = z
		E = y
		F = A
		G = x
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 31149
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 104833
	aG = m.G12
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, e+104287, b+32)
	a = m.M
	goto c
p:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = w
	goto n
u:
	ab = m.G10
	*(*int32)(unsafe.Add(a, uint32(ab))) = h + 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ab
	if h == 1073741823 {
		goto o
	}
	aO = m.G10
	*(*int32)(unsafe.Add(a, uint32(aO))) = h + 2
	goto o
}
func Fn5602(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var I, aI, d, e, aJ, aK, J, aL, aM, aN, aO, K, w, aP, L, aQ int32
	var aR, c, N, aS, aT, O, P, Q, l, aU, R, aV, r, s, t, x int32
	var S, T, U, aW, aX, y, V, W, o, b, i, j, aY, aZ, X, a0 int32
	var z, Y, A, Z, aa, B, C, ab, ac, a1, a2, a3, ad, ae, af, ag int32
	var a4, D, ah, u, ai, aj, E, ak, a5, h, a6, a7, F, G, al, am int32
	var an, ao, ap, p, aq, n, ar, q, as, at, au, av, aw, ax, ay, az int32
	var H, aA, aB, v, aC, aD, f, g, aE, aF, k, a8, aG, a9, aH int32
	I = 0
	aI = m.G0
	d = aI - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = I
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aJ {
	case 0:
		goto t
	case 1:
		goto u
	default:
		aH = I
	}
v:
	m.G0 = d + 16
	return aH
i:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aH = a9
	goto v
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn5502(m, l0)
	a = m.M
	goto i
a:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a8 == 0 {
		goto d
	}
	aG = m.G1
	Fn5596(m)
	a = m.M
	Fn5491(m, aG+93909, k, aG+2520)
	a = m.M
	goto d
b:
	if f == 0 {
		k = g
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aE {
		k = g
		goto a
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aF
	if aF != 0 {
		k = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	k = g
	goto a
c:
	j = o
w:
	if i != 0 {
		goto x
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aZ = m.G32
	X = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aY != aZ {
		goto y
	}
	if X <= j {
		goto e
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	z = *(*int32)(unsafe.Add(a, uint32(a0+j<<2)))
	Y = *(*int32)(unsafe.Add(a, uint32(z)))
	if Y < 1073741824 {
		aa = Y
		B = z
		goto j
	}
	C = z
k:
	D = j + 1
	ah = C
z:
	u = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ah
	if u == 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ai {
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aj
	if aj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ak {
		h = E
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ak + 1
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	h = a5
A:
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a7 = m.G21
	if a6 == a7 {
		goto B
	}
	ap = d + 8
	p = h
	aq = -2147483648
	n = 0
C:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = n
	q = Fn5485(m, p, ap, aq)
	a = m.M
	if n == ar {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		goto g
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = at
	if at != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	au = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < au {
		goto l
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = av
	if av != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	aw = 36
	if q == 0 {
		f = b
		g = aw
		goto b
	}
	ax = Fn5595(m, l0, q, d+12)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ay {
		goto m
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = az
	if az != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	if ax == 1 {
		goto n
	}
	if ax != 0 {
		f = b
		g = aw
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aA {
		goto o
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aB
	if aB != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	j = D
	goto w
p:
	y = 35
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		f = l
		g = y
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		f = l
		g = y
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = l
	g = y
	goto b
u:
	T = *(*int32)(unsafe.Add(a, uint32(e)+16))
	U = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = U
	if l2 == U {
		goto D
	}
	aW = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+20))
	o = aX
	b = T
	i = aW
	goto c
t:
	aK = m.G5
	if l2 == aK {
		goto E
	}
	J = 34
	if l2 == 0 {
		k = J
		goto a
	}
	aL = m.G1
	aM = m.G12
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	m.Env.PyErr_SetString(m, aN, aL+57674)
	a = m.M
	k = J
	goto a
E:
	aO = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[161])))
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(w)+4))
	L = *(*int32)(unsafe.Add(a, uint32(aP)+72))
	if L == 0 {
		goto F
	}
	aQ = m.T0[L].(func(*base.Module, int32, int32) int32)(m, w, K)
	a = m.M
	c = aQ
G:
	if c != 0 {
		goto H
	}
	k = 35
	goto a
F:
	aR = m.Env.PyObject_GetAttr(m, w, K)
	a = m.M
	c = aR
	goto G
H:
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aS = m.G32
	if N == aS {
		goto I
	}
	aT = m.G31
	if N != aT {
		goto J
	}
I:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if O <= 1073741823 {
		goto K
	}
	o = 0
	b = c
	i = 0
	goto c
q:
	if 1073741823 < x {
		o = r
		b = s
		i = t
		goto c
	}
	S = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		o = r
		b = s
		i = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = r
	b = s
	i = t
	goto c
J:
	l = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if l == 0 {
		goto p
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aU)+112))
	if R == 0 {
		goto p
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	r = -1
	s = l
	t = R
	x = aV
	goto q
K:
	P = O + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	Q = 0
	r = Q
	s = c
	t = Q
	x = P
	goto q
D:
	f = T
	g = 36
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = D
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if v == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aC {
		goto h
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aD
	if aD != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto i
e:
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ad {
		goto r
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	if ae != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
r:
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ag {
		goto d
	}
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a4))) = ag + 1
	goto d
x:
	ab = m.T0[i].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if ab != 0 {
		D = j
		ah = ab
		goto z
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto e
	}
	a1 = m.G23
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = Fn5523(m, ac, a2)
	a = m.M
	if a3 != 0 {
		goto L
	}
	f = b
	g = 35
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(B))) = aa + 1
	C = B
	goto k
y:
	if X <= j {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(b+16+j<<2)))
	Z = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Z {
		C = A
		goto k
	}
	aa = Z
	B = A
	goto j
L:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
B:
	F = *(*int32)(unsafe.Add(a, uint32(h)+8))
	G = *(*int32)(unsafe.Add(a, uint32(h)+12))
	al = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < al {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = al + 1
M:
	am = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < am {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = am + 1
N:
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
	ap = d + 4
	p = F
	aq = 1
	n = G
	goto C
	goto n
}
func Fn6034(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, ar, b, as, x, y, G, z, at, au, h, q, av, aw, ax, r int32
	var H, c, ay, az, aA, s, aB, aC, aD, I, J, K, aE, A, aF, k int32
	var L, N, aG, aH, aI, O, d, aJ, P, aK, Q, aL, aM, j, aN, aO int32
	var l, n, R, S, B, C, T, U, e, i, t, u, V, f, W, X int32
	var Y, Z, aa, ab, D, aP, ac, aQ, ad, aR, aS, ae, v, af, aT, ag int32
	var aU, ah, aV, aW, E, ai, aj, ak, al, am, g, an, o, w, ao, ap int32
	var aq, p int32
	var aX int64
	_, _ = ax, aD
	F = 0
	ar = m.G0
	b = ar - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	as = m.G1
	aX = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aX
	if l3 == F {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto b
	}
	if x == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 13081
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 104833
	aB = m.G12
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, s+104287, b)
	a = m.M
b:
	aq = m.G1
	Fn5898(m, aq+13052, 74, aq+1745)
	a = m.M
	p = 0
c:
	m.G0 = b + 64
	return p
k:
	w = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if w == 0 {
		p = o
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ao {
		p = o
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ap
	if ap != 0 {
		p = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	p = o
	goto c
a:
	an = m.G1
	Fn5898(m, an+13052, g, an+1745)
	a = m.M
	o = 0
	goto k
e:
	g = 77
	goto a
l:
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	goto e
r:
	aj = 77
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		g = aj
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		g = aj
		goto a
	}
	am = d
	goto l
s:
	if 1073741823 < v {
		g = D
		goto a
	}
	ai = v + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	if ai == 0 {
		am = f
		goto l
	}
	g = D
	goto a
d:
	aT = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[163])))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(aU)+72))
	if ah == 0 {
		goto t
	}
	aV = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, c, ag)
	a = m.M
	E = aV
u:
	if E != 0 {
		o = E
		goto k
	}
	g = 78
	goto a
v:
	K = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[164])))
	A = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[165])))
	aF = *(*int32)(unsafe.Add(a, uint32(A)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aE, A, aF)
	a = m.M
	if k == 0 {
		goto w
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < L {
		d = k
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = L + 1
	d = k
m:
	aJ = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[166])))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aK)+72))
	if Q == 0 {
		goto x
	}
	aL = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, c, P)
	a = m.M
	j = aL
y:
	if j == 0 {
		goto r
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aO = m.G21
	if aN == aO {
		goto z
	}
	e = 0
	i = d
	t = b + 60
	u = -2147483647
f:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	V = 0
	f = Fn5893(m, i, t, u, V)
	a = m.M
	if e == V {
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto g
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Y {
		goto n
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Z
	if Z != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aa {
		goto o
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ab
	if ab != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	D = 77
	if f == 0 {
		g = D
		goto a
	}
	aP = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[163])))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(aQ)+76))
	if ad == 0 {
		goto A
	}
	aR = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, c, ac, f)
	a = m.M
	ae = aR
B:
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if ae < 0 {
		goto s
	}
	if 1073741823 < v {
		goto d
	}
	af = v + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if af != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto d
C:
	if h == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < I {
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	if J != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
h:
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[163])))
	aA = m.Env.PyObject_HasAttrWithError(m, c, az)
	a = m.M
	switch aA + 1 {
	case 0:
		g = 76
		goto a
	case 1:
		goto v
	default:
		goto d
	}
i:
	if l2 != 1 {
		goto q
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < H {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = H + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	c = r
	goto h
j:
	z = 0
	at = m.G1
	au = Fn6017(m, l3, l1+l2<<2, b+56, z, b+52, l2, x, at+13081, z)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if au < z {
		goto C
	}
	if l2 != 0 {
		c = h
		goto h
	}
	if h != 0 {
		c = h
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 13081
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 104833
	av = m.G12
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, q+104287, b+32)
	a = m.M
	goto b
p:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < G {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = G + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	goto j
w:
	N = m.Env.PyErr_Occurred(m)
	a = m.M
	if N == 0 {
		goto F
	}
	aG = m.G16
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_GivenExceptionMatches(m, N, aH)
	a = m.M
	if aI == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
F:
	O = Fn5901(m, A)
	a = m.M
	if O == 0 {
		goto e
	}
	d = O
	goto m
x:
	aM = m.Env.PyObject_GetAttr(m, c, P)
	a = m.M
	j = aM
	goto y
z:
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < R {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = R + 1
G:
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < S {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = S + 1
H:
	B = 2
	C = b + 56
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		e = n
		i = l
		t = C
		u = B
		goto f
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		e = n
		i = l
		t = C
		u = B
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = n
	i = l
	t = C
	u = B
	goto f
A:
	aS = m.Env.PyObject_SetAttr(m, c, ac, f)
	a = m.M
	ae = aS
	goto B
t:
	aW = m.Env.PyObject_GetAttr(m, c, ag)
	a = m.M
	E = aW
	goto u
}
func Fn6118(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, ay, b, az, B, C, L, D, aA, aB, h, p, aC, aD, aE, q int32
	var N, d, aF, O, aG, P, aH, r, aI, aJ, aK, Q, R, aL, f, S int32
	var T, aM, U, aN, V, aO, aP, c, W, X, Y, Z, aa, aQ, aR, ab int32
	var ac, E, k, F, aS, ad, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 int32
	var a3, s, e, a4, G, t, a5, a6, a7, ae, g, af, a8, a9, ag, ba int32
	var bb, H, ah, ai, aj, ak, al, am, an, ao, ap, I, J, l, n, u int32
	var v, w, aq, x, y, z, ar, as, i, j, at, au, A, av, aw, ax int32
	var o int32
	var bc int64
	_, _ = aE, aK
	K = 0
	ay = m.G0
	b = ay - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	az = m.G1
	bc = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bc
	if l3 == K {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto a
	}
	if B == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 87816
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 104833
	aI = m.G12
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, r+104287, b)
	a = m.M
a:
	ax = m.G1
	Fn5898(m, ax+86288, 428, ax+1745)
	a = m.M
	o = 0
b:
	m.G0 = b + 80
	return o
j:
	S = 0
	if f != 0 {
		goto s
	}
	T = 0
	W = T
	X = T
t:
	Y = 0
	l = Y
	n = Y
	u = W
	v = X
	w = 429
c:
	Fn5873(m, u)
	a = m.M
	Fn5873(m, v)
	a = m.M
	aq = m.G1
	Fn5898(m, aq+86288, w, aq+1745)
	a = m.M
	if n == 0 {
		i = l
		j = S
		goto d
	}
	x = l
	y = n
	z = S
u:
	ar = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ar {
		i = x
		j = z
		goto d
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = as
	if as != 0 {
		i = x
		j = z
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	i = x
	j = z
d:
	if i == 0 {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < at {
		goto e
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = au
	if au != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A == 0 {
		o = j
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < av {
		o = j
		goto b
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aw
	if aw != 0 {
		o = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	o = j
	goto b
v:
	aL = m.Env.PyObject_GetAttr(m, d, O)
	a = m.M
	f = aL
	goto j
w:
	if h == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Q {
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	if R != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
f:
	aF = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[167])))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aG)+72))
	if P == 0 {
		goto v
	}
	aH = m.T0[P].(func(*base.Module, int32, int32) int32)(m, d, O)
	a = m.M
	f = aH
	goto j
h:
	if l2 != 1 {
		goto r
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < N {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = N + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	d = q
	goto f
i:
	D = 0
	aA = m.G1
	aB = Fn6017(m, l3, l1+l2<<2, b+64, D, b+60, l2, B, aA+87816, D)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aB < D {
		goto w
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 87816
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 104833
	aC = m.G12
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, p+104287, b+32)
	a = m.M
	goto a
q:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < L {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = L + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto i
z:
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		goto k
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aR = m.G27
	if aQ != aR {
		goto A
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		k = d
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ab + 1
	k = d
l:
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aS = m.G27
	if F != aS {
		goto B
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		e = c
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
	e = c
m:
	a4 = m.G1
	G = 431
	t = m.Env.PyObject_Repr(m, k)
	a = m.M
	if t == 0 {
		I = e
		J = G
		goto g
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[169])))
	a6 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	a7 = m.G27
	if a6 == a7 {
		g = t
		goto C
	}
	ae = Fn6077(m, t, a5)
	a = m.M
	if ae == 0 {
		I = e
		J = G
		goto g
	}
	g = ae
C:
	af = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	ag = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	ba = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(g)+8))
	H = 2
	ah = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ai = 25
	aj = 31
	ak = 7
	al = Fn6024(m, b+64, 4, ba+bb+H, ah<<(uint(ai)%32)>>(uint(aj)%32)+int32(uint32(ah)>>(uint(H)%32))&ak|(ag<<(uint(ai)%32)>>(uint(aj)%32)+int32(uint32(ag)>>(uint(H)%32))&ak))
	a = m.M
	if al == 0 {
		l = k
		n = c
		u = g
		v = e
		w = G
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto n
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto o
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ap
	if ap != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	x = k
	y = c
	z = al
	goto u
s:
	aM = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[168])))
	aN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aN)+72))
	if V == 0 {
		goto D
	}
	aO = m.T0[V].(func(*base.Module, int32, int32) int32)(m, f, U)
	a = m.M
	c = aO
E:
	if c != 0 {
		goto z
	}
	W = f
	X = 0
	goto t
D:
	aP = m.Env.PyObject_GetAttr(m, f, U)
	a = m.M
	c = aP
	goto E
A:
	ac = m.Env.PyObject_Str(m, d)
	a = m.M
	if ac != 0 {
		k = ac
		goto l
	}
	E = 0
	l = E
	n = c
	u = E
	v = E
	w = 430
	goto c
g:
	l = k
	n = c
	u = 0
	v = I
	w = J
	goto c
B:
	aT = m.G28
	if F != aT {
		goto F
	}
	aU = m.G28
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+44))
	aW = m.T0[aV].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	s = aW
p:
	if s != 0 {
		e = s
		goto m
	}
	I = 0
	J = 431
	goto g
F:
	aX = m.G29
	if F == aX {
		aY = m.G29
		aZ = *(*int32)(unsafe.Add(a, uint32(aY)+44))
		a0 = m.T0[aZ].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		s = a0
		goto p
	}
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[169])))
	a3 = m.Env.PyObject_Format(m, c, a2)
	a = m.M
	s = a3
	goto p
}
func Fn6127(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var au, b, G, av, l, H, v, I, w, J, x, aw, ax, y, K, z int32
	var L, n, ay, az, aA, A, aB, aC, N, B, C, O, aD, P, Q, D int32
	var e, f, aE, aF, aG, aH, R, S, o, E, F, T, aI, U, V, g int32
	var aJ, aK, W, X, Y, Z, c, aa, ab, aL, h, aM, aN, aO, aP, aQ int32
	var p, ac, ad, i, ae, af, ag, ah, ai, aj, d, q, ak, al, r, am int32
	var an, j, s, aR, aS, aT, t, ao, ap, u, aq, ar, as, k int32
	var aU, at int64
	_, _, _ = aA, aJ, aT
	au = m.G0
	b = au - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	G = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	aU = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aU
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	H = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 51423
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21920
	ay = m.G12
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, n+104287, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aq {
		goto g
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ar
	if ar != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	as = m.G1
	Fn5898(m, as+51244, 475, as+1745)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ap
	if ap != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 51423
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 21920
	aR = m.G12
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, s+104287, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	S = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[174])))
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[175])))
	if T < 1 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aI != 20 {
		goto l
	}
	U = m.G1
	V = T + -1
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[175]))) = V
	g = *(*int32)(unsafe.Add(a, uint32(U+925908+V<<2)+2760))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	at = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = at
	*(*int64)(unsafe.Add(a, uint32(g))) = at
	aJ = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
t:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = F
	aa = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aa {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aa + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = E
	ab = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ab {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ab + 1
v:
	aL = m.G2
	h = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[176])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[177])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[178])))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[179])))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[180])))
	p = Fn6080(m, aM, aL+3191, aN, c, aO, aP, aQ)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		d = p
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad == 0 {
		ai = p
		aj = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		goto i
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = al
	if al != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = d
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		k = d
		goto d
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	if an != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
	goto d
n:
	N = (2 - l2) & 3
	if N == 0 {
		D = l2
		goto w
	}
	B = l2
	C = b + 72 + l2<<2
	O = N
x:
	aD = *(*int32)(unsafe.Add(a, uint32(C)))
	if aD == 0 {
		j = B
		goto a
	}
	P = B + 1
	Q = O + -1
	if Q != 0 {
		B = P
		C = C + 4
		O = Q
		goto x
	}
	D = P
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = D
	f = b + 72 + D<<2
y:
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if aE == 0 {
		j = e
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aF != 0 {
		goto z
	}
	j = e + 1
	goto a
o:
	A = 0
	aB = m.G1
	aC = Fn6017(m, l3, H, b+56, A, b+72, l2, l, aB+51423, A)
	a = m.M
	if aC < A {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	x = 0
	aw = m.G1
	ax = Fn6017(m, l3, H, b+56, x, b+72, l2, l, aw+51423, x)
	a = m.M
	if ax < x {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aG = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aG == 0 {
		goto r
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aH == 0 {
		goto s
	}
	R = e + 4
	if R != 2 {
		e = R
		f = f + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	d = ai
	goto f
h:
	ae = m.G1
	Fn5898(m, ae+51244, 475, ae+1745)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < af {
		d = 0
		goto f
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ag
	ah = 0
	if ag != 0 {
		d = ah
		goto f
	}
	ai = ah
	aj = i
	goto m
l:
	aK = *(*int32)(unsafe.Add(a, uint32(o)+152))
	W = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if W != 0 {
		c = W
		goto t
	}
	X = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		i = X
		goto h
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
	i = Z
	goto h
}
func Fn6134(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var au, b, G, av, l, H, v, I, w, J, x, aw, ax, y, K, z int32
	var L, n, ay, az, aA, A, aB, aC, N, B, C, O, aD, P, Q, D int32
	var e, f, aE, aF, aG, aH, R, S, o, E, F, T, aI, U, V, g int32
	var aJ, aK, W, X, Y, Z, c, aa, ab, aL, h, aM, aN, aO, aP, aQ int32
	var p, ac, ad, i, ae, af, ag, ah, ai, aj, d, q, ak, al, r, am int32
	var an, j, s, aR, aS, aT, t, ao, ap, u, aq, ar, as, k int32
	var aU, at int64
	_, _, _ = aA, aJ, aT
	au = m.G0
	b = au - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	G = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	aU = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aU
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	H = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 44935
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21920
	ay = m.G12
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, n+104287, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aq {
		goto g
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ar
	if ar != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	as = m.G1
	Fn5898(m, as+44899, 490, as+1745)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ap
	if ap != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 44935
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 21920
	aR = m.G12
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, s+104287, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	S = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[183])))
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[184])))
	if T < 1 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aI != 16 {
		goto l
	}
	U = m.G1
	V = T + -1
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[184]))) = V
	g = *(*int32)(unsafe.Add(a, uint32(U+925908+V<<2)+2832))
	at = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = at
	*(*int64)(unsafe.Add(a, uint32(g))) = at
	aJ = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
t:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = F
	aa = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aa {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aa + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = E
	ab = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ab {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ab + 1
v:
	aL = m.G2
	h = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[176])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[185])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[186])))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[187])))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[180])))
	p = Fn6080(m, aM, aL+3193, aN, c, aO, aP, aQ)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		d = p
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad == 0 {
		ai = p
		aj = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		goto i
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = al
	if al != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = d
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		k = d
		goto d
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	if an != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
	goto d
n:
	N = (2 - l2) & 3
	if N == 0 {
		D = l2
		goto w
	}
	B = l2
	C = b + 72 + l2<<2
	O = N
x:
	aD = *(*int32)(unsafe.Add(a, uint32(C)))
	if aD == 0 {
		j = B
		goto a
	}
	P = B + 1
	Q = O + -1
	if Q != 0 {
		B = P
		C = C + 4
		O = Q
		goto x
	}
	D = P
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = D
	f = b + 72 + D<<2
y:
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if aE == 0 {
		j = e
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aF != 0 {
		goto z
	}
	j = e + 1
	goto a
o:
	A = 0
	aB = m.G1
	aC = Fn6017(m, l3, H, b+56, A, b+72, l2, l, aB+44935, A)
	a = m.M
	if aC < A {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	x = 0
	aw = m.G1
	ax = Fn6017(m, l3, H, b+56, x, b+72, l2, l, aw+44935, x)
	a = m.M
	if ax < x {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aG = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aG == 0 {
		goto r
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aH == 0 {
		goto s
	}
	R = e + 4
	if R != 2 {
		e = R
		f = f + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	d = ai
	goto f
h:
	ae = m.G1
	Fn5898(m, ae+44899, 490, ae+1745)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < af {
		d = 0
		goto f
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ag
	ah = 0
	if ag != 0 {
		d = ah
		goto f
	}
	ai = ah
	aj = i
	goto m
l:
	aK = *(*int32)(unsafe.Add(a, uint32(o)+152))
	W = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if W != 0 {
		c = W
		goto t
	}
	X = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		i = X
		goto h
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
	i = Z
	goto h
}
func Fn6237(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, ak, b, al, x, y, F, am, an, h, l, ao, ap, aq, n, G int32
	var g, ar, H, as, I, at, o, au, av, aw, J, K, ax, c, i, z int32
	var ay, L, N, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, p, O int32
	var aK, q, A, P, e, aL, Q, aM, R, aN, aO, d, B, aP, S, T int32
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, r, a1, C, s, U int32
	var f, a2, a3, V, a4, a5, D, W, X, Y, Z, aa, ab, t, u, v int32
	var ac, ad, ae, af, ag, j, w, ah, ai, aj, k int32
	var a6 int64
	_, _ = aq, aw
	E = 0
	ak = m.G0
	b = ak - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	al = m.G1
	a6 = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[188])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a6
	if l3 == E {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto a
	}
	if x == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 85771
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 104833
	au = m.G12
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, o+104287, b)
	a = m.M
a:
	aj = m.G1
	Fn6191(m, aj+85383, 15, aj+1413)
	a = m.M
	k = 0
b:
	m.G0 = b + 80
	return k
i:
	i = 0
	if c == i {
		t = i
		u = i
		v = i
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = m.G27
	if z != ay {
		goto r
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if L <= 1073741823 {
		goto s
	}
	e = c
d:
	aL = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[191])))
	aM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aM)+72))
	if R == 0 {
		goto t
	}
	aN = m.T0[R].(func(*base.Module, int32, int32) int32)(m, g, Q)
	a = m.M
	d = aN
u:
	if d != 0 {
		goto v
	}
	ab = 0
w:
	t = e
	u = 0
	v = ab
c:
	Fn6178(m, u)
	a = m.M
	Fn6178(m, t)
	a = m.M
	Fn6178(m, v)
	a = m.M
	ac = m.G1
	Fn6191(m, ac+85383, 16, ac+1413)
	a = m.M
	j = i
x:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		k = j
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ah {
		k = j
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ai
	if ai != 0 {
		k = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	k = j
	goto b
y:
	ax = m.Env.PyObject_GetAttr(m, g, H)
	a = m.M
	c = ax
	goto i
z:
	if h == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
e:
	ar = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[189])))
	as = *(*int32)(unsafe.Add(a, uint32(g)+4))
	I = *(*int32)(unsafe.Add(a, uint32(as)+72))
	if I == 0 {
		goto y
	}
	at = m.T0[I].(func(*base.Module, int32, int32) int32)(m, g, H)
	a = m.M
	c = at
	goto i
g:
	if l2 != 1 {
		goto q
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < G {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = G + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	g = n
	goto e
h:
	am = m.G1
	an = Fn6231(m, l3, l1+l2<<2, b+64, b+60, l2, x, am+85771)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if an < 0 {
		goto z
	}
	if l2 != 0 {
		g = h
		goto e
	}
	if h != 0 {
		g = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 85771
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 104833
	ao = m.G12
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, l+104287, b+32)
	a = m.M
	goto a
p:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto h
C:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto j
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		goto k
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	if ag != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	j = aa
	goto x
l:
	if 1073741823 < A {
		e = q
		goto d
	}
	P = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		e = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = q
	goto d
r:
	az = m.G28
	if z != az {
		goto D
	}
	aA = m.G28
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+44))
	aC = m.T0[aB].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	p = aC
m:
	if p != 0 {
		goto E
	}
	O = 0
	t = O
	u = c
	v = O
	goto c
s:
	N = L + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	q = c
	A = N
	goto l
D:
	aD = m.G29
	if z == aD {
		aE = m.G29
		aF = *(*int32)(unsafe.Add(a, uint32(aE)+44))
		aG = m.T0[aF].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		p = aG
		goto m
	}
	aH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[190])))
	aJ = m.Env.PyObject_Format(m, c, aI)
	a = m.M
	p = aJ
	goto m
E:
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	q = p
	A = aK
	goto l
t:
	aO = m.Env.PyObject_GetAttr(m, g, Q)
	a = m.M
	d = aO
	goto u
v:
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aP = m.G27
	if B != aP {
		goto F
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if S <= 1073741823 {
		goto G
	}
	f = d
f:
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	V = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	D = 2
	W = *(*int32)(unsafe.Add(a, uint32(f)+16))
	X = 25
	Y = 31
	Z = 7
	aa = Fn6238(m, b+64, 3, a4+a5+D, W<<(uint(X)%32)>>(uint(Y)%32)+int32(uint32(W)>>(uint(D)%32))&Z|(V<<(uint(X)%32)>>(uint(Y)%32)+int32(uint32(V)>>(uint(D)%32))&Z))
	a = m.M
	if aa != 0 {
		goto C
	}
	ab = f
	goto w
n:
	if 1073741823 < C {
		f = s
		goto f
	}
	U = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		f = s
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = s
	goto f
F:
	aQ = m.G28
	if B != aQ {
		goto H
	}
	aR = m.G28
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+44))
	aT = m.T0[aS].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	r = aT
o:
	if r != 0 {
		goto I
	}
	t = e
	u = d
	v = 0
	goto c
G:
	T = S + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	C = T
	s = d
	goto n
H:
	aU = m.G29
	if B == aU {
		aV = m.G29
		aW = *(*int32)(unsafe.Add(a, uint32(aV)+44))
		aX = m.T0[aW].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		r = aX
		goto o
	}
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[190])))
	a0 = m.Env.PyObject_Format(m, d, aZ)
	a = m.M
	r = a0
	goto o
I:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	C = a1
	s = r
	goto n
}
func Fn6242(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, ak, b, al, x, y, F, am, an, h, l, ao, ap, aq, n, G int32
	var g, ar, H, as, I, at, o, au, av, aw, J, K, ax, c, i, z int32
	var ay, L, N, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, p, O int32
	var aK, q, A, P, e, aL, Q, aM, R, aN, aO, d, B, aP, S, T int32
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, r, a1, C, s, U int32
	var f, a2, a3, V, a4, a5, D, W, X, Y, Z, aa, ab, t, u, v int32
	var ac, ad, ae, af, ag, j, w, ah, ai, aj, k int32
	var a6 int64
	_, _ = aq, aw
	E = 0
	ak = m.G0
	b = ak - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	al = m.G1
	a6 = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[188])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a6
	if l3 == E {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto a
	}
	if x == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 85771
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 104833
	au = m.G12
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, o+104287, b)
	a = m.M
a:
	aj = m.G1
	Fn6191(m, aj+85335, 28, aj+1413)
	a = m.M
	k = 0
b:
	m.G0 = b + 80
	return k
i:
	i = 0
	if c == i {
		t = i
		u = i
		v = i
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = m.G27
	if z != ay {
		goto r
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if L <= 1073741823 {
		goto s
	}
	e = c
d:
	aL = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[194])))
	aM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aM)+72))
	if R == 0 {
		goto t
	}
	aN = m.T0[R].(func(*base.Module, int32, int32) int32)(m, g, Q)
	a = m.M
	d = aN
u:
	if d != 0 {
		goto v
	}
	ab = 0
w:
	t = e
	u = 0
	v = ab
c:
	Fn6178(m, u)
	a = m.M
	Fn6178(m, t)
	a = m.M
	Fn6178(m, v)
	a = m.M
	ac = m.G1
	Fn6191(m, ac+85335, 29, ac+1413)
	a = m.M
	j = i
x:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		k = j
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ah {
		k = j
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ai
	if ai != 0 {
		k = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	k = j
	goto b
y:
	ax = m.Env.PyObject_GetAttr(m, g, H)
	a = m.M
	c = ax
	goto i
z:
	if h == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
e:
	ar = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[193])))
	as = *(*int32)(unsafe.Add(a, uint32(g)+4))
	I = *(*int32)(unsafe.Add(a, uint32(as)+72))
	if I == 0 {
		goto y
	}
	at = m.T0[I].(func(*base.Module, int32, int32) int32)(m, g, H)
	a = m.M
	c = at
	goto i
g:
	if l2 != 1 {
		goto q
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < G {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = G + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	g = n
	goto e
h:
	am = m.G1
	an = Fn6231(m, l3, l1+l2<<2, b+64, b+60, l2, x, am+85771)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if an < 0 {
		goto z
	}
	if l2 != 0 {
		g = h
		goto e
	}
	if h != 0 {
		g = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 85771
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 104833
	ao = m.G12
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, l+104287, b+32)
	a = m.M
	goto a
p:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto h
C:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto j
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		goto k
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	if ag != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	j = aa
	goto x
l:
	if 1073741823 < A {
		e = q
		goto d
	}
	P = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		e = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = q
	goto d
r:
	az = m.G28
	if z != az {
		goto D
	}
	aA = m.G28
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+44))
	aC = m.T0[aB].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	p = aC
m:
	if p != 0 {
		goto E
	}
	O = 0
	t = O
	u = c
	v = O
	goto c
s:
	N = L + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	q = c
	A = N
	goto l
D:
	aD = m.G29
	if z == aD {
		aE = m.G29
		aF = *(*int32)(unsafe.Add(a, uint32(aE)+44))
		aG = m.T0[aF].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		p = aG
		goto m
	}
	aH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[190])))
	aJ = m.Env.PyObject_Format(m, c, aI)
	a = m.M
	p = aJ
	goto m
E:
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	q = p
	A = aK
	goto l
t:
	aO = m.Env.PyObject_GetAttr(m, g, Q)
	a = m.M
	d = aO
	goto u
v:
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aP = m.G27
	if B != aP {
		goto F
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if S <= 1073741823 {
		goto G
	}
	f = d
f:
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	V = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	D = 2
	W = *(*int32)(unsafe.Add(a, uint32(f)+16))
	X = 25
	Y = 31
	Z = 7
	aa = Fn6238(m, b+64, 3, a4+a5+D, W<<(uint(X)%32)>>(uint(Y)%32)+int32(uint32(W)>>(uint(D)%32))&Z|(V<<(uint(X)%32)>>(uint(Y)%32)+int32(uint32(V)>>(uint(D)%32))&Z))
	a = m.M
	if aa != 0 {
		goto C
	}
	ab = f
	goto w
n:
	if 1073741823 < C {
		f = s
		goto f
	}
	U = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		f = s
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = s
	goto f
F:
	aQ = m.G28
	if B != aQ {
		goto H
	}
	aR = m.G28
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+44))
	aT = m.T0[aS].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	r = aT
o:
	if r != 0 {
		goto I
	}
	t = e
	u = d
	v = 0
	goto c
G:
	T = S + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	C = T
	s = d
	goto n
H:
	aU = m.G29
	if B == aU {
		aV = m.G29
		aW = *(*int32)(unsafe.Add(a, uint32(aV)+44))
		aX = m.T0[aW].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		r = aX
		goto o
	}
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[190])))
	a0 = m.Env.PyObject_Format(m, d, aZ)
	a = m.M
	r = a0
	goto o
I:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	C = a1
	s = r
	goto n
}
func Fn6871(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, an, b, C, k, D, r, E, s, F, t, G, ao, ap, u, H int32
	var v, I, w, J, l, aq, ar, as, at, au, K, L, x, y, av, z int32
	var A, d, e, aw, ax, ay, az, N, aA, O, f, g, c, aB, P, aC int32
	var aD, Q, R, aE, S, aF, T, aG, aH, U, V, W, X, Y, Z, h int32
	var aa, ab, ac, ad, ae, af, i, n, aI, aJ, aK, o, ag, ah, p, ai int32
	var aj, q, ak, al, am, j int32
	var aL, aM int64
	_, _ = as, aK
	B = 0
	an = m.G0
	b = an - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	C = m.G1
	aL = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[195])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aM
	if l3 == B {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto i
	}
	D = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 21920
	aq = m.G12
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, l+104287, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if p == 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ai {
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aj
	if aj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if q == 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		goto g
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = al
	if al != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	am = m.G1
	Fn6759(m, am+78712, 33, am+880)
	a = m.M
	j = 0
d:
	m.G0 = b + 96
	return j
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if o == 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ag {
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ah
	if ah != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 21920
	aI = m.G12
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, n+104287, b+32)
	a = m.M
	goto b
r:
	i = e + 2
	goto a
s:
	i = e + 3
	goto a
t:
	i = l2 + y
	goto a
e:
	aA = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[197])))
	f = *(*int32)(unsafe.Add(a, uint32(b)+88))
	g = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aB)+76))
	if P == 0 {
		goto u
	}
	aC = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, c, O, g)
	a = m.M
	Q = aC
v:
	R = 0
	if R <= Q {
		goto w
	}
	Y = 34
x:
	Z = m.G1
	Fn6759(m, Z+78712, Y, Z+880)
	a = m.M
	h = R
l:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto m
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if g == 0 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		goto h
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	if ad != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	if f == 0 {
		j = h
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		j = h
		goto d
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if af != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = h
	goto d
n:
	K = 3
	L = l2 & K
	if L == K {
		A = l2
		goto y
	}
	x = b + 80 + l2<<2
	y = 0
z:
	av = *(*int32)(unsafe.Add(a, uint32(x)))
	if av == 0 {
		goto t
	}
	z = y + 1
	if L^z != 3 {
		x = x + 4
		y = z
		goto z
	}
	A = l2 + z
y:
	if uint32(l2) < 3 {
		goto e
	}
	d = b + 80 + A<<2
	e = A
A:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if aw == 0 {
		i = e
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ax != 0 {
		goto B
	}
	i = e + 1
	goto a
o:
	at = m.G1
	au = Fn6866(m, l3, D, b+64, b+80, l2, k, at+80351)
	a = m.M
	if au < 0 {
		goto b
	}
	goto n
i:
	if l2 != 3 {
		goto q
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	goto e
j:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	ao = m.G1
	ap = Fn6866(m, l3, D, b+64, b+80, l2, k, ao+80351)
	a = m.M
	if ap < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto n
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	goto j
p:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < E {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	goto k
B:
	ay = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ay == 0 {
		goto r
	}
	az = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if az == 0 {
		goto s
	}
	N = e + 4
	if N != 3 {
		d = d + 16
		e = N
		goto A
	}
	goto e
u:
	aD = m.Env.PyObject_SetAttr(m, c, O, g)
	a = m.M
	Q = aD
	goto v
w:
	aE = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[198])))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aF)+76))
	if T == 0 {
		goto I
	}
	aG = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, c, S, f)
	a = m.M
	U = aG
J:
	if 0 <= U {
		goto K
	}
	Y = 35
	goto x
I:
	aH = m.Env.PyObject_SetAttr(m, c, S, f)
	a = m.M
	U = aH
	goto J
K:
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		h = V
		goto l
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	h = X
	goto l
}
func Fn6897(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, E, at, l, F, v, G, w, H, au, av, x, I, y, J int32
	var n, aw, ax, ay, az, aA, K, z, A, L, aB, N, O, B, e, f int32
	var aC, aD, aE, aF, P, Q, o, C, D, R, aG, S, T, g, aH, aI int32
	var U, V, W, X, c, Y, Z, aJ, h, aK, aL, aM, aN, aO, p, aa int32
	var ab, i, ac, ad, ae, af, ag, ah, d, q, ai, aj, r, ak, al, j int32
	var s, aP, aQ, aR, t, am, an, u, ao, ap, aq, k int32
	var aS, ar int64
	_, _, _ = ay, aH, aR
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[200])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 8911
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21920
	aw = m.G12
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+104287, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	aq = m.G1
	Fn6759(m, aq+8853, 115, aq+880)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 8911
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 21920
	aP = m.G12
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+104287, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	Q = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[201])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[202])))
	if R < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 20 {
		goto l
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[202]))) = T
	g = *(*int32)(unsafe.Add(a, uint32(S+933124+T<<2)+772))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(g))) = ar
	aH = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
t:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = D
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
v:
	aJ = m.G2
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[203])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[204])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[205])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[206])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[207])))
	p = Fn6874(m, aK, aJ+3700, aL, c, aM, aN, aO)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		d = p
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab == 0 {
		ag = p
		ah = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = d
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		k = d
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
	goto d
n:
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	L = K
x:
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if aB == 0 {
		j = z
		goto a
	}
	N = z + 1
	O = L + -1
	if O != 0 {
		z = N
		A = A + 4
		L = O
		goto x
	}
	B = N
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = B
	f = b + 72 + B<<2
y:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if aC == 0 {
		j = e
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aD != 0 {
		goto z
	}
	j = e + 1
	goto a
o:
	az = m.G1
	aA = Fn6866(m, l3, F, b+56, b+72, l2, l, az+8911)
	a = m.M
	if aA < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	au = m.G1
	av = Fn6866(m, l3, F, b+56, b+72, l2, l, au+8911)
	a = m.M
	if av < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aE = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aE == 0 {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aF == 0 {
		goto s
	}
	P = e + 4
	if P != 2 {
		e = P
		f = f + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	d = ag
	goto f
h:
	ac = m.G1
	Fn6759(m, ac+8853, 115, ac+880)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		d = 0
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	af = 0
	if ae != 0 {
		d = af
		goto f
	}
	ag = af
	ah = i
	goto m
l:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+152))
	U = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if U != 0 {
		c = U
		goto t
	}
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		i = V
		goto h
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	i = X
	goto h
}
func Fn7525(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, F, at, n, G, w, H, x, I, au, av, y, J, z, K int32
	var o, aw, ax, ay, az, aA, L, A, B, N, aB, O, P, C, f, g int32
	var aC, aD, aE, aF, Q, R, p, D, E, S, aG, T, U, c, aH, aI int32
	var V, W, X, Y, d, Z, aa, aJ, h, aK, aL, aM, aN, aO, q, ab int32
	var ac, i, ad, ae, af, ag, ah, ai, e, r, aj, ak, s, al, am, j int32
	var t, aP, aQ, aR, u, an, ao, v, ap, aq, ar, k int32
	var aS, l int64
	_, _, _ = ay, aH, aR
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	F = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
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
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 40263
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 21920
	aw = m.G12
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, o+104287, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ap {
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aq
	if aq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	ar = m.G1
	Fn7376(m, ar+40219, 106, ar+1905)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 40263
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 21920
	aP = m.G12
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, t+104287, b+32)
	a = m.M
	goto b
r:
	j = f + 2
	goto a
s:
	j = f + 3
	goto a
e:
	R = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[210])))
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[211])))
	if S < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aG != 40 {
		goto l
	}
	T = m.G1
	U = S + -1
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[211]))) = U
	c = *(*int32)(unsafe.Add(a, uint32(T+936804+U<<2)+1108))
	l = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(c))) = l
	aH = m.Env.PyObject_Init(m, c, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	d = c
t:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = E
	Z = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Z + 1
u:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = D
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
v:
	aJ = m.G2
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[212])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[213])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[214])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[215])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[216])))
	q = Fn7516(m, aK, aJ+4060, aL, d, aM, aN, aO)
	a = m.M
	if q == 0 {
		i = d
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		e = q
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac == 0 {
		ah = q
		ai = d
		goto m
	}
	e = q
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
i:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		k = e
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < al {
		k = e
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = am
	if am != 0 {
		k = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	k = e
	goto d
n:
	L = (2 - l2) & 3
	if L == 0 {
		C = l2
		goto w
	}
	A = l2
	B = b + 72 + l2<<2
	N = L
x:
	aB = *(*int32)(unsafe.Add(a, uint32(B)))
	if aB == 0 {
		j = A
		goto a
	}
	O = A + 1
	P = N + -1
	if P != 0 {
		A = O
		B = B + 4
		N = P
		goto x
	}
	C = O
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = C
	g = b + 72 + C<<2
y:
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if aC == 0 {
		j = f
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aD != 0 {
		goto z
	}
	j = f + 1
	goto a
o:
	az = m.G1
	aA = Fn7509(m, l3, G, b+56, b+72, l2, n, az+40263)
	a = m.M
	if aA < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto e
k:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	au = m.G1
	av = Fn7509(m, l3, G, b+56, b+72, l2, n, au+40263)
	a = m.M
	if av < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto k
z:
	aE = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aE == 0 {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aF == 0 {
		goto s
	}
	Q = f + 4
	if Q != 2 {
		f = Q
		g = g + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	e = ah
	goto f
h:
	ad = m.G1
	Fn7376(m, ad+40219, 106, ad+1905)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		e = 0
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	ag = 0
	if af != 0 {
		e = ag
		goto f
	}
	ah = ag
	ai = i
	goto m
l:
	aI = *(*int32)(unsafe.Add(a, uint32(p)+152))
	V = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if V != 0 {
		d = V
		goto t
	}
	W = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
		i = W
		goto h
	}
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(Y))) = X + 1
	i = Y
	goto h
}
func Fn8029(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, ai, b, aj, r, s, x, t, ak, al, h, k, am, an, ao, l int32
	var y, d, ap, aq, ar, z, as, A, at, n, au, av, aw, B, C, ax int32
	var i, ay, az, D, E, F, aA, aB, aC, aD, aE, G, aF, H, aG, aH int32
	var e, I, aI, aJ, J, aK, aL, aM, c, K, L, aN, aO, aP, N, O int32
	var aQ, aR, o, P, Q, R, S, aS, T, U, V, W, p, u, X, Y int32
	var Z, q, aa, ab, ac, ad, v, ae, f, g, af, ag, ah, j int32
	var aT int64
	_, _ = ao, aw
	w = 0
	ai = m.G0
	b = ai - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	aj = m.G1
	aT = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aT
	if l3 == w {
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
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 39815
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 104833
	au = m.G12
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, n+104287, b)
	a = m.M
a:
	ah = m.G1
	Fn7816(m, ah+39781, 170, ah+1028)
	a = m.M
	j = 0
c:
	m.G0 = b + 64
	return j
b:
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		j = g
		goto c
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	if ag != 0 {
		j = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = g
	goto c
h:
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ab {
		goto i
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ac
	if ac != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	ad = m.G1
	Fn7816(m, ad+39781, aa, ad+1028)
	a = m.M
	v = 0
	ae = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ae == v {
		j = v
		goto c
	}
	f = ae
	g = v
	goto b
j:
	Z = m.G1
	Fn7816(m, Z+39781, Y, Z+1028)
	a = m.M
	f = d
	g = 0
	goto b
k:
	aE = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[219])))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aF)+72))
	if H == 0 {
		goto s
	}
	aG = m.T0[H].(func(*base.Module, int32, int32) int32)(m, d, G)
	a = m.M
	e = aG
t:
	if e != 0 {
		goto u
	}
	Y = 173
	goto j
l:
	if i == 0 {
		goto m
	}
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[220])))
	D = m.Env.PySequence_Contains(m, i, az)
	a = m.M
	if 0 <= D {
		goto v
	}
	q = i
	aa = 172
	goto h
w:
	ax = m.Env.PyObject_GetAttr(m, d, z)
	a = m.M
	i = ax
	goto l
x:
	if h == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
e:
	ap = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[218])))
	if aq == 0 {
		goto k
	}
	ar = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[219])))
	as = *(*int32)(unsafe.Add(a, uint32(d)+4))
	A = *(*int32)(unsafe.Add(a, uint32(as)+72))
	if A == 0 {
		goto w
	}
	at = m.T0[A].(func(*base.Module, int32, int32) int32)(m, d, z)
	a = m.M
	i = at
	goto l
f:
	if l2 != 1 {
		goto r
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < y {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = y + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	d = l
	goto e
g:
	t = 0
	ak = m.G1
	al = Fn8002(m, l3, l1+l2<<2, b+56, t, b+52, l2, r, ak+39815, t)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if al < t {
		goto x
	}
	if l2 != 0 {
		d = h
		goto e
	}
	if h != 0 {
		d = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 39815
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 104833
	am = m.G12
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, k+104287, b+32)
	a = m.M
	goto a
q:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < x {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = x + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	goto g
m:
	Y = 172
	goto j
v:
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < E {
		goto n
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	if F != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	if D == 1 {
		goto k
	}
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[221])))
	aC = m.G40
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	Fn7866(m, aD, aB, 0)
	a = m.M
	goto m
s:
	aH = m.Env.PyObject_GetAttr(m, d, G)
	a = m.M
	e = aH
	goto t
u:
	I = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aI = m.G11
	aJ = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[220])))
	if I == aI {
		goto A
	}
	aK = m.G33
	if I != aK {
		goto B
	}
A:
	aL = Fn8014(m, e, J)
	a = m.M
	c = aL
C:
	if c != 0 {
		goto D
	}
	q = e
	aa = 173
	goto h
B:
	aM = m.Env.PyObject_GetItem(m, e, J)
	a = m.M
	c = aM
	goto C
D:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto o
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[222])))
	aP = m.Env.PyObject_HasAttrWithError(m, c, aO)
	a = m.M
	switch aP + 1 {
	case 0:
		R = 175
		goto E
	case 1:
		goto d
	default:
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = N + 1
F:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	o = m.Env.PyObject_VectorcallMethod(m, aR, b+56, int32(-2147483647), O)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto p
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if o != 0 {
		goto G
	}
	R = 176
E:
	S = m.G1
	Fn7816(m, S+39781, R, S+1028)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	p = 0
	u = aS
H:
	if 1073741823 < u {
		f = d
		g = p
		goto b
	}
	X = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		f = d
		g = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = d
	g = p
	goto b
d:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if V <= 1073741823 {
		goto I
	}
	f = d
	g = c
	goto b
G:
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < T {
		goto d
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = U
	if U != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto d
I:
	W = V + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	p = c
	u = W
	goto H
}
func Fn8052(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, as, b, g, at, au, B, av, aw, ax, ay, az, aA, aB, h, C int32
	var D, aC, aD, j, E, F, G, H, I, J, aE, n, K, L, N, s int32
	var O, aF, t, aG, k, P, Q, aH, aI, aJ, R, d, aK, S, aL, T int32
	var aM, aN, e, o, U, aO, aP, u, v, V, W, X, Y, l, i, Z int32
	var aa, aQ, ab, f, ac, ad, ae, af, p, aR, ag, w, aS, ah, aT, aU int32
	var ai, q, aj, aV, ak, x, aW, al, aX, aY, y, r, am, an, ao, z int32
	var ap, c, aZ, aq, a0, ar int32
	A = 0
	as = m.G0
	b = as - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
	at = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch at {
	case 0:
		goto o
	case 1:
		goto p
	default:
		ar = A
	}
q:
	m.G0 = b + 16
	return ar
g:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = a0
	goto q
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7844(m, l0)
	a = m.M
	goto g
a:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aZ == 0 {
		goto b
	}
	Fn8037(m, 0)
	a = m.M
	aq = m.G1
	Fn7816(m, aq+37518, c, aq+1028)
	a = m.M
	goto b
r:
	z = 269
	if 1073741823 < o {
		c = z
		goto a
	}
	ap = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		c = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = z
	goto a
s:
	if 1073741823 < q {
		c = p
		goto a
	}
	ao = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	if ao != 0 {
		c = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = p
	goto a
c:
	aV = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[223])))
	x = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(x)+4))
	al = *(*int32)(unsafe.Add(a, uint32(aW)+72))
	if al == 0 {
		goto t
	}
	aX = m.T0[al].(func(*base.Module, int32, int32) int32)(m, x, ak)
	a = m.M
	y = aX
u:
	if y != 0 {
		goto v
	}
	c = 270
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = s
	O = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[225])))
	t = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[226])))
	aG = *(*int32)(unsafe.Add(a, uint32(t)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aF, t, aG)
	a = m.M
	if k == 0 {
		goto w
	}
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < P {
		d = k
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = P + 1
	d = k
h:
	aK = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[227])))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aL)+72))
	if T == 0 {
		goto x
	}
	aM = m.T0[T].(func(*base.Module, int32, int32) int32)(m, d, S)
	a = m.M
	e = aM
y:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto r
	}
	if 1073741823 < o {
		goto i
	}
	U = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	aO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aP = m.G21
	if aO == aP {
		goto z
	}
	l = e
	i = 0
	Z = -2147483647
	aa = b + 8
A:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aQ
	ab = 0
	f = Fn7827(m, l, aa, Z, ab)
	a = m.M
	if i == ab {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		goto e
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ae {
		goto j
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = af
	if af != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	p = 269
	if f == 0 {
		c = p
		goto a
	}
	aR = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[223])))
	w = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(aS)+76))
	if ah == 0 {
		goto B
	}
	aT = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, w, ag, f)
	a = m.M
	ai = aT
C:
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if ai < 0 {
		goto s
	}
	if 1073741823 < q {
		goto c
	}
	aj = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto c
p:
	if l2 != 0 {
		goto D
	}
	c = 268
	goto a
o:
	au = m.G5
	if l2 == au {
		goto E
	}
	B = 266
	if l2 == 0 {
		c = B
		goto a
	}
	av = m.G1
	aw = m.G12
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	m.Env.PyErr_SetString(m, ax, av+57674)
	a = m.M
	c = B
	goto a
E:
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[223])))
	aB = m.Env.PyObject_HasAttrWithError(m, az, aA)
	a = m.M
	switch aB + 1 {
	case 0:
		c = 267
		goto a
	case 1:
	default:
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < C {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = C + 1
F:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D
	aC = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	j = m.Env.PyObject_VectorcallMethod(m, aD, b+4, int32(-2147483647), D)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < E {
		goto k
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = F
	if F != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	G = 268
	if j == 0 {
		c = G
		goto a
	}
	H = Fn8045(m, l0, j, b+12)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < I {
		goto l
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = J
	if J != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	if H == 1 {
		goto G
	}
	if H != 0 {
		c = G
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	s = aE
	goto d
G:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < K {
		goto f
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = L
	if L != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto g
D:
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < N {
		s = l2
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = N + 1
	s = l2
	goto d
w:
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q == 0 {
		goto m
	}
	aH = m.G16
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_GivenExceptionMatches(m, Q, aI)
	a = m.M
	if aJ != 0 {
		goto H
	}
	c = 269
	goto a
m:
	R = Fn7832(m, t)
	a = m.M
	if R != 0 {
		d = R
		goto h
	}
	c = 269
	goto a
H:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
x:
	aN = m.Env.PyObject_GetAttr(m, d, S)
	a = m.M
	e = aN
	goto y
z:
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	v = *(*int32)(unsafe.Add(a, uint32(e)+12))
	V = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < V {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = V + 1
I:
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = W + 1
J:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto n
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	l = u
	i = v
	Z = 2
	aa = b + 4
	goto A
B:
	aU = m.Env.PyObject_SetAttr(m, w, ag, f)
	a = m.M
	ai = aU
	goto C
t:
	aY = m.Env.PyObject_GetAttr(m, x, ak)
	a = m.M
	y = aY
	goto u
v:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	if r == 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		goto b
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	if an != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto b
}
func Fn8356(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, E, at, l, F, v, G, w, H, au, av, x, I, y, J int32
	var n, aw, ax, ay, az, aA, K, z, A, L, aB, N, O, B, e, f int32
	var aC, aD, aE, aF, P, Q, o, C, D, R, aG, S, T, g, aH, aI int32
	var U, V, W, X, c, Y, Z, aJ, h, aK, aL, aM, aN, aO, p, aa int32
	var ab, i, ac, ad, ae, af, ag, ah, d, q, ai, aj, r, ak, al, j int32
	var s, aP, aQ, aR, t, am, an, u, ao, ap, aq, k int32
	var aS, ar int64
	_, _, _ = ay, aH, aR
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[229])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 10476
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21920
	aw = m.G12
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+104287, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	aq = m.G1
	Fn8105(m, aq+10438, 247, aq+1715)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 10476
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 21920
	aP = m.G12
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+104287, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	Q = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[230])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[231])))
	if R < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 20 {
		goto l
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[231]))) = T
	g = *(*int32)(unsafe.Add(a, uint32(S+941972+T<<2)+2404))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(g))) = ar
	aH = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
t:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = D
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
v:
	aJ = m.G2
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[232])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[233])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[234])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[235])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[236])))
	p = Fn8343(m, aK, aJ+4510, aL, c, aM, aN, aO)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		d = p
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab == 0 {
		ag = p
		ah = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = d
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		k = d
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
	goto d
n:
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	L = K
x:
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if aB == 0 {
		j = z
		goto a
	}
	N = z + 1
	O = L + -1
	if O != 0 {
		z = N
		A = A + 4
		L = O
		goto x
	}
	B = N
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = B
	f = b + 72 + B<<2
y:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if aC == 0 {
		j = e
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aD != 0 {
		goto z
	}
	j = e + 1
	goto a
o:
	az = m.G1
	aA = Fn8316(m, l3, F, b+56, b+72, l2, l, az+10476)
	a = m.M
	if aA < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	au = m.G1
	av = Fn8316(m, l3, F, b+56, b+72, l2, l, au+10476)
	a = m.M
	if av < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aE = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aE == 0 {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aF == 0 {
		goto s
	}
	P = e + 4
	if P != 2 {
		e = P
		f = f + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	d = ag
	goto f
h:
	ac = m.G1
	Fn8105(m, ac+10438, 247, ac+1715)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		d = 0
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	af = 0
	if ae != 0 {
		d = af
		goto f
	}
	ag = af
	ah = i
	goto m
l:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+152))
	U = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if U != 0 {
		c = U
		goto t
	}
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		i = V
		goto h
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	i = X
	goto h
}
func Fn8358(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, F, at, l, G, v, H, w, I, au, av, x, J, y, K int32
	var n, aw, ax, ay, az, aA, L, z, A, N, aB, O, P, B, e, f int32
	var aC, aD, aE, aF, Q, R, o, C, D, S, aG, T, U, g, aH, aI int32
	var V, W, X, Y, c, Z, aa, aJ, h, aK, aL, aM, aN, aO, p, ab int32
	var ac, i, ad, ae, af, ag, ah, ai, d, q, aj, ak, r, al, am, j int32
	var s, aP, aQ, aR, t, an, ao, u, ap, aq, ar, k int32
	var aS, E int64
	_, _, _ = ay, aH, aR
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	F = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[238])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	G = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 55029
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21920
	aw = m.G12
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+104287, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	if aq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	ar = m.G1
	Fn8105(m, ar+54991, 253, ar+1715)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < an {
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ao
	if ao != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 55029
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 21920
	aP = m.G12
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+104287, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	R = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[239])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[240])))
	if S < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 24 {
		goto l
	}
	T = m.G1
	U = S + -1
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[240]))) = U
	g = *(*int32)(unsafe.Add(a, uint32(T+941972+U<<2)+2440))
	E = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(g))) = E
	aH = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
t:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Z + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = C
	aa = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aa {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aa + 1
v:
	aJ = m.G2
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[232])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[241])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[242])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[243])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[236])))
	p = Fn8343(m, aK, aJ+4511, aL, c, aM, aN, aO)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		d = p
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac == 0 {
		ah = p
		ai = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = d
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		k = d
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = am
	if am != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
	goto d
n:
	L = (2 - l2) & 3
	if L == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	N = L
x:
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if aB == 0 {
		j = z
		goto a
	}
	O = z + 1
	P = N + -1
	if P != 0 {
		z = O
		A = A + 4
		N = P
		goto x
	}
	B = O
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = B
	f = b + 72 + B<<2
y:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if aC == 0 {
		j = e
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aD != 0 {
		goto z
	}
	j = e + 1
	goto a
o:
	az = m.G1
	aA = Fn8316(m, l3, G, b+56, b+72, l2, l, az+55029)
	a = m.M
	if aA < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	au = m.G1
	av = Fn8316(m, l3, G, b+56, b+72, l2, l, au+55029)
	a = m.M
	if av < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aE = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aE == 0 {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aF == 0 {
		goto s
	}
	Q = e + 4
	if Q != 2 {
		e = Q
		f = f + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	d = ah
	goto f
h:
	ad = m.G1
	Fn8105(m, ad+54991, 253, ad+1715)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		d = 0
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	ag = 0
	if af != 0 {
		d = ag
		goto f
	}
	ah = ag
	ai = i
	goto m
l:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+152))
	V = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if V != 0 {
		c = V
		goto t
	}
	W = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
		i = W
		goto h
	}
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(Y))) = X + 1
	i = Y
	goto h
}
func Fn8692(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, ay, b, e, az, aA, y, aB, aC, aD, z, aE, o, A, aF, aG int32
	var aH, B, C, aI, aJ, d, D, aK, aL, aM, s, t, E, F, G, H int32
	var j, g, I, J, aN, aO, K, k, L, N, O, P, Q, R, S, T int32
	var aP, p, U, V, W, h, X, aQ, f, aR, aS, u, v, Y, Z, aa int32
	var ab, l, i, ac, ad, aT, aU, aV, ae, n, af, ag, ah, ai, aj, ak int32
	var al, am, w, an, ao, q, ap, aq, ar, aW, aX, aY, r, as, at, c int32
	var aZ, au, av, aw, a0, a1, ax int32
	_, _ = aH, aY
	x = 0
	ay = m.G0
	b = ay - 64
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	az = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch az {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	default:
		ax = x
	}
s:
	m.G0 = b + 64
	return ax
d:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ax = a1
	goto s
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8491(m, l0)
	a = m.M
	goto d
c:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aw {
		goto b
	}
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a0))) = aw + 1
	goto b
a:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aZ == 0 {
		goto b
	}
	au = m.G1
	Fn8688(m)
	a = m.M
	Fn8478(m, au+34857, c, au+2303)
	a = m.M
	goto b
t:
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ar + 5862
	aW = m.G13
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, ar+57119, b+16)
	a = m.M
	r = 62
	if d == 0 {
		c = r
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		c = r
		goto a
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		c = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = r
	goto a
r:
	if l2 != 0 {
		goto c
	}
	c = 63
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = h
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < X {
		f = h
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = X + 1
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	f = aQ
u:
	aR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aS = m.G21
	if aR == aS {
		goto v
	}
	l = f
	i = 0
	ac = b + 32 | 4
	ad = -2147483645
w:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	aT = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aU
	ae = 0
	n = Fn8476(m, l, ac, ad, ae)
	a = m.M
	if i == ae {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < af {
		goto f
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ag
	if ag != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
f:
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ah {
		goto j
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ai
	if ai != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	aj = 63
	if n == 0 {
		c = aj
		goto a
	}
	ak = Fn8687(m, l0, n, b+60)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		goto k
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = am
	if am != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	if ak == 1 {
		goto x
	}
	if ak != 0 {
		c = aj
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	an = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < an {
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ao
	if ao != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
q:
	if l2 != 0 {
		goto y
	}
	c = 62
	goto a
p:
	aA = m.G5
	if l2 == aA {
		goto z
	}
	y = 61
	if l2 == 0 {
		c = y
		goto a
	}
	aB = m.G1
	aC = m.G12
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	m.Env.PyErr_SetString(m, aD, aB+57674)
	a = m.M
	c = y
	goto a
z:
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(z)+8))
	o = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	if o == 0 {
		A = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = A + 47947
		aF = m.G13
		aG = *(*int32)(unsafe.Add(a, uint32(aF)))
		aH = m.Env.PyErr_Format(m, aG, A+57119, b)
		a = m.M
		c = 62
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < B {
		d = o
		D = z
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = B + 1
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(C)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	d = aJ
	D = C
A:
	aK = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if aK == 0 {
		goto t
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aM = m.G21
	if aL == aM {
		goto B
	}
	j = d
	g = 0
	I = b + 36
	J = -2147483647
C:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	aN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aO
	K = 0
	k = Fn8476(m, j, I, J, K)
	a = m.M
	if g == K {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < L {
		goto g
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	if N != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		goto l
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	if P != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	Q = 62
	if k == 0 {
		c = Q
		goto a
	}
	R = Fn8687(m, l0, k, b+60)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < S {
		goto m
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	if T != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	if R == 1 {
		goto D
	}
	if R != 0 {
		c = Q
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	h = aP
	goto e
B:
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	t = *(*int32)(unsafe.Add(a, uint32(d)+12))
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < E {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = E + 1
E:
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
F:
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < G {
		goto n
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	j = s
	g = t
	I = b + 32
	J = 2
	goto C
D:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < U {
		goto h
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = V
	if V != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto d
y:
	W = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < W {
		h = l2
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = W + 1
	h = l2
	goto e
v:
	u = *(*int32)(unsafe.Add(a, uint32(f)+8))
	v = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Y {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = Y + 1
G:
	Z = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < Z {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = Z + 1
H:
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aa {
		goto o
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	l = u
	i = v
	ac = b + 32
	ad = 4
	goto w
x:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if q == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		goto i
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aq
	if aq != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto d
}
func Fn9301(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, F, at, l, G, w, H, x, I, au, av, y, J, z, K int32
	var n, aw, ax, ay, az, aA, L, A, B, N, aB, O, P, C, f, g int32
	var aC, aD, aE, aF, Q, R, o, D, E, S, aG, T, U, e, aH, aI int32
	var V, W, X, Y, c, Z, aa, aJ, h, aK, aL, aM, aN, aO, p, ab int32
	var ac, i, ad, ae, af, ag, ah, ai, d, q, aj, ak, r, al, am, j int32
	var s, aP, aQ, aR, t, an, ao, u, ap, aq, ar, k int32
	var aS, v int64
	_, _, _ = ay, aH, aR
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	F = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[245])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	G = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 65224
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21920
	aw = m.G12
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+104287, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	if aq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	ar = m.G1
	Fn9085(m, ar+65050, 65, ar+1075)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < an {
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ao
	if ao != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 65224
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 21920
	aP = m.G12
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+104287, b+32)
	a = m.M
	goto b
r:
	j = f + 2
	goto a
s:
	j = f + 3
	goto a
e:
	R = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[246])))
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[247])))
	if S < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 32 {
		goto l
	}
	T = m.G1
	U = S + -1
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[247]))) = U
	e = *(*int32)(unsafe.Add(a, uint32(T+951316+U<<2)+1084))
	v = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(e))) = v
	aH = m.Env.PyObject_Init(m, e, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
t:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = E
	Z = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Z + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
v:
	aJ = m.G2
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[248])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[249])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[250])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[251])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[252])))
	p = Fn9290(m, aK, aJ+5092, aL, c, aM, aN, aO)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		d = p
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac == 0 {
		ah = p
		ai = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = d
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		k = d
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = am
	if am != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
	goto d
n:
	L = (2 - l2) & 3
	if L == 0 {
		C = l2
		goto w
	}
	A = l2
	B = b + 72 + l2<<2
	N = L
x:
	aB = *(*int32)(unsafe.Add(a, uint32(B)))
	if aB == 0 {
		j = A
		goto a
	}
	O = A + 1
	P = N + -1
	if P != 0 {
		A = O
		B = B + 4
		N = P
		goto x
	}
	C = O
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = C
	g = b + 72 + C<<2
y:
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if aC == 0 {
		j = f
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aD != 0 {
		goto z
	}
	j = f + 1
	goto a
o:
	az = m.G1
	aA = Fn9277(m, l3, G, b+56, b+72, l2, l, az+65224)
	a = m.M
	if aA < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto e
k:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	au = m.G1
	av = Fn9277(m, l3, G, b+56, b+72, l2, l, au+65224)
	a = m.M
	if av < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto k
z:
	aE = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aE == 0 {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aF == 0 {
		goto s
	}
	Q = f + 4
	if Q != 2 {
		f = Q
		g = g + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	d = ah
	goto f
h:
	ad = m.G1
	Fn9085(m, ad+65050, 65, ad+1075)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		d = 0
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	ag = 0
	if af != 0 {
		d = ag
		goto f
	}
	ah = ag
	ai = i
	goto m
l:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+152))
	V = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if V != 0 {
		c = V
		goto t
	}
	W = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
		i = W
		goto h
	}
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(Y))) = X + 1
	i = Y
	goto h
}
func Fn9329(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, E, at, l, F, v, G, w, H, au, av, x, I, y, J int32
	var n, aw, ax, ay, az, aA, K, z, A, L, aB, N, O, B, e, f int32
	var aC, aD, aE, aF, P, Q, o, C, D, R, aG, S, T, g, aH, aI int32
	var U, V, W, X, c, Y, Z, aJ, h, aK, aL, aM, aN, aO, p, aa int32
	var ab, i, ac, ad, ae, af, ag, ah, d, q, ai, aj, r, ak, al, j int32
	var s, aP, aQ, aR, t, am, an, u, ao, ap, aq, k int32
	var aS, ar int64
	_, _, _ = ay, aH, aR
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[254])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 19423
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21920
	aw = m.G12
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+104287, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	aq = m.G1
	Fn9085(m, aq+19392, 174, aq+1075)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 19423
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 21920
	aP = m.G12
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+104287, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	Q = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[255])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[256])))
	if R < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 16 {
		goto l
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[256]))) = T
	g = *(*int32)(unsafe.Add(a, uint32(S+951316+T<<2)+1408))
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(g))) = ar
	aH = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
t:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
v:
	aJ = m.G2
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[248])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[257])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[258])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[259])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[252])))
	p = Fn9290(m, aK, aJ+5101, aL, c, aM, aN, aO)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		d = p
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab == 0 {
		ag = p
		ah = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = d
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		k = d
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
	goto d
n:
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	L = K
x:
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if aB == 0 {
		j = z
		goto a
	}
	N = z + 1
	O = L + -1
	if O != 0 {
		z = N
		A = A + 4
		L = O
		goto x
	}
	B = N
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = B
	f = b + 72 + B<<2
y:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if aC == 0 {
		j = e
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aD != 0 {
		goto z
	}
	j = e + 1
	goto a
o:
	az = m.G1
	aA = Fn9277(m, l3, F, b+56, b+72, l2, l, az+19423)
	a = m.M
	if aA < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	au = m.G1
	av = Fn9277(m, l3, F, b+56, b+72, l2, l, au+19423)
	a = m.M
	if av < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aE = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aE == 0 {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aF == 0 {
		goto s
	}
	P = e + 4
	if P != 2 {
		e = P
		f = f + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	d = ag
	goto f
h:
	ac = m.G1
	Fn9085(m, ac+19392, 174, ac+1075)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		d = 0
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	af = 0
	if ae != 0 {
		d = af
		goto f
	}
	ag = af
	ah = i
	goto m
l:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+152))
	U = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if U != 0 {
		c = U
		goto t
	}
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		i = V
		goto h
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	i = X
	goto h
}
func Fn9335(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, E, at, l, F, v, G, w, H, au, av, x, I, y, J int32
	var n, aw, ax, ay, az, aA, K, z, A, L, aB, N, O, B, e, f int32
	var aC, aD, aE, aF, P, Q, o, C, D, R, aG, S, T, g, aH, aI int32
	var U, V, W, X, c, Y, Z, aJ, h, aK, aL, aM, aN, aO, p, aa int32
	var ab, i, ac, ad, ae, af, ag, ah, d, q, ai, aj, r, ak, al, j int32
	var s, aP, aQ, aR, t, am, an, u, ao, ap, aq, k int32
	var aS, ar int64
	_, _, _ = ay, aH, aR
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 55140
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21920
	aw = m.G12
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+104287, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	aq = m.G1
	Fn9085(m, aq+55109, 189, aq+1075)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 55140
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 21920
	aP = m.G12
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+104287, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	Q = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[262])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[263])))
	if R < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 16 {
		goto l
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[263]))) = T
	g = *(*int32)(unsafe.Add(a, uint32(S+951316+T<<2)+1516))
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(g))) = ar
	aH = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
t:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
v:
	aJ = m.G2
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[248])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[264])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[265])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[266])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[252])))
	p = Fn9290(m, aK, aJ+5104, aL, c, aM, aN, aO)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		d = p
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab == 0 {
		ag = p
		ah = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = d
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		k = d
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
	goto d
n:
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	L = K
x:
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if aB == 0 {
		j = z
		goto a
	}
	N = z + 1
	O = L + -1
	if O != 0 {
		z = N
		A = A + 4
		L = O
		goto x
	}
	B = N
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = B
	f = b + 72 + B<<2
y:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if aC == 0 {
		j = e
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aD != 0 {
		goto z
	}
	j = e + 1
	goto a
o:
	az = m.G1
	aA = Fn9277(m, l3, F, b+56, b+72, l2, l, az+55140)
	a = m.M
	if aA < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	au = m.G1
	av = Fn9277(m, l3, F, b+56, b+72, l2, l, au+55140)
	a = m.M
	if av < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aE = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aE == 0 {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aF == 0 {
		goto s
	}
	P = e + 4
	if P != 2 {
		e = P
		f = f + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	d = ag
	goto f
h:
	ac = m.G1
	Fn9085(m, ac+55109, 189, ac+1075)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		d = 0
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	af = 0
	if ae != 0 {
		d = af
		goto f
	}
	ag = af
	ah = i
	goto m
l:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+152))
	U = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if U != 0 {
		c = U
		goto t
	}
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		i = V
		goto h
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	i = X
	goto h
}
func Fn9466(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aq, b, s, ar, g, G, t, H, u, I, v, J, w, K, x, as int32
	var at, y, L, z, N, A, O, B, P, h, au, av, aw, C, ax, ay int32
	var Q, R, D, S, E, az, T, U, F, c, d, aA, aB, aC, aD, V int32
	var W, aE, X, aF, i, Y, Z, j, aa, ab, k, ac, ad, aG, l, ae int32
	var aH, af, aI, aJ, e, n, aK, aL, aM, o, ag, ah, p, ai, aj, q int32
	var ak, al, r, am, an, ao, f int32
	var ap, aN, aO int64
	_, _ = aw, aM
	aq = m.G0
	b = aq - 112
	m.G0 = b
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ap
	s = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ar
	aN = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aO
	if l3 == 0 {
		goto l
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto c
	}
	if g == 0 {
		goto l
	}
	G = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	case 4:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 17706
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 21920
	au = m.G12
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, h+104287, b)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if p == 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ai {
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aj
	if aj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if q == 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		goto g
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = al
	if al != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	r = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if r == 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		goto h
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	if an != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	ao = m.G1
	Fn9364(m, ao+17689, 278, ao+2775)
	a = m.M
	f = 0
e:
	m.G0 = b + 112
	return f
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if o == 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ag {
		goto d
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ah
	if ah != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 17706
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 21920
	aK = m.G12
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, n+104287, b+32)
	a = m.M
	goto c
t:
	e = d + 2
	goto a
u:
	e = d + 3
	goto a
b:
	aE = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < X {
		goto v
	}
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = X + 1
v:
	i = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if i == 0 {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		goto i
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Z
	if Z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	j = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if j == 0 {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		goto j
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	if ab != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	k = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if k == 0 {
		goto k
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ac {
		goto k
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ad
	if ad != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	aG = m.G5
	l = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if l == 0 {
		f = aG
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	aH = m.G5
	if 1073741823 < ae {
		f = aH
		goto e
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = af
	aI = m.G5
	if af != 0 {
		f = aI
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	aJ = m.G5
	f = aJ
	goto e
p:
	Q = 0
	R = (Q - l2) & 3
	if R == Q {
		F = l2
		goto w
	}
	D = b + 96 + l2<<2
	S = R
	E = l2
x:
	az = *(*int32)(unsafe.Add(a, uint32(D)))
	if az == 0 {
		e = E
		goto a
	}
	T = E + 1
	U = S + -1
	if U != 0 {
		D = D + 4
		S = U
		E = T
		goto x
	}
	F = T
w:
	if uint32(l2+-1) < 3 {
		goto b
	}
	c = b + 96 + F<<2
	d = F
y:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if aA == 0 {
		e = d
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if aB != 0 {
		goto z
	}
	e = d + 1
	goto a
q:
	C = 0
	ax = m.G1
	ay = Fn9426(m, l3, G, b+64, C, b+96, l2, g, ax+17706, C)
	a = m.M
	if ay < C {
		goto c
	}
	goto p
l:
	if l2 != 4 {
		goto s
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	goto b
m:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = w
	x = 0
	as = m.G1
	at = Fn9426(m, l3, G, b+64, x, b+96, l2, g, as+17706, x)
	a = m.M
	if at < x {
		goto c
	}
	if 3 < uint32(l2) {
		goto b
	}
	goto p
n:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = v
	goto m
o:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < I {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = I + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = u
	goto n
r:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < H {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = H + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = t
	goto o
z:
	aC = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if aC == 0 {
		goto t
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if aD == 0 {
		goto u
	}
	V = 4
	W = d + V
	if W != V {
		c = c + 16
		d = W
		goto y
	}
	goto b
	goto b
}
func Fn10047(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var am, b, C, an, j, D, t, E, u, F, v, ao, ap, w, G, x int32
	var H, k, aq, ar, as, y, at, au, I, z, A, J, av, K, L, B int32
	var e, f, aw, ax, ay, az, N, c, d, O, P, aA, aB, l, Q, R int32
	var S, T, U, aC, aD, V, W, X, Y, Z, aa, n, g, ab, ac, o int32
	var ad, ae, p, af, ag, h, q, aE, aF, aG, r, ah, ai, s, aj, ak int32
	var al, i int32
	var aH int64
	_, _ = as, aG
	am = m.G0
	b = am - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	C = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = an
	aH = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[271])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aH
	if l3 == 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto b
	}
	if j == 0 {
		goto h
	}
	D = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto i
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 17288
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 21920
	aq = m.G12
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, k+104287, b)
	a = m.M
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aj {
		goto f
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ak
	if ak != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	al = m.G1
	Fn9920(m, al+17267, 341, al+1941)
	a = m.M
	i = 0
d:
	m.G0 = b + 80
	return i
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ah {
		goto c
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ai
	if ai != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 17288
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 21920
	aE = m.G12
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, q+104287, b+32)
	a = m.M
	goto b
r:
	h = e + 2
	goto a
s:
	h = e + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = O + 1
t:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = P + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	l = m.Env.PyObject_VectorcallMethod(m, aB, b+56, int32(-2147483646), int32(0))
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto j
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if l != 0 {
		goto v
	}
	Y = d
	Z = 342
w:
	aa = m.G1
	Fn9920(m, aa+17267, Z, aa+1941)
	a = m.M
	n = Y
	g = 0
x:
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
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == 0 {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ad {
		goto g
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ae
	if ae != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
g:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		i = g
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < af {
		i = g
		goto d
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ag
	if ag != 0 {
		i = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	i = g
	goto d
l:
	I = (2 - l2) & 3
	if I == 0 {
		B = l2
		goto y
	}
	z = l2
	A = b + 72 + l2<<2
	J = I
z:
	av = *(*int32)(unsafe.Add(a, uint32(A)))
	if av == 0 {
		h = z
		goto a
	}
	K = z + 1
	L = J + -1
	if L != 0 {
		z = K
		A = A + 4
		J = L
		goto z
	}
	B = K
y:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = B
	f = b + 72 + B<<2
A:
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if aw == 0 {
		h = e
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if ax != 0 {
		goto B
	}
	h = e + 1
	goto a
o:
	y = 0
	at = m.G1
	au = Fn9995(m, l3, D, b+56, y, b+72, l2, j, at+17288, y)
	a = m.M
	if au < y {
		goto b
	}
	goto l
h:
	if l2 != 2 {
		goto q
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < H {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = H + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto e
i:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < F {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = F + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	v = 0
	ao = m.G1
	ap = Fn9995(m, l3, D, b+56, v, b+72, l2, j, ao+17288, v)
	a = m.M
	if ap < v {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto l
p:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < E {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = E + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto i
B:
	ay = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if ay == 0 {
		goto r
	}
	az = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if az == 0 {
		goto s
	}
	N = e + 4
	if N != 2 {
		e = N
		f = f + 16
		goto A
	}
	goto e
v:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		goto m
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = U + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	aC = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	V = m.Env.PyObject_VectorcallMethod(m, aD, b+56, int32(-2147483646), int32(0))
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if V != 0 {
		n = l
		g = V
		goto x
	}
	Y = l
	Z = 343
	goto w
}
func Fn11791(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, F, at, l, G, v, H, w, I, au, av, x, J, y, K int32
	var n, aw, ax, ay, az, aA, L, z, A, N, aB, O, P, B, e, f int32
	var aC, aD, aE, aF, Q, R, o, C, D, S, aG, T, U, g, aH, aI int32
	var V, W, X, Y, c, Z, aa, aJ, h, aK, aL, aM, aN, aO, p, ab int32
	var ac, i, ad, ae, af, ag, ah, ai, d, q, aj, ak, r, al, am, j int32
	var s, aP, aQ, aR, t, an, ao, u, ap, aq, ar, k int32
	var aS, E int64
	_, _, _ = ay, aH, aR
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	F = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[275])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	G = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 9110
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21920
	aw = m.G12
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+104287, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	if aq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	ar = m.G1
	Fn11626(m, ar+9095, 217, ar+2932)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < an {
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ao
	if ao != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 9110
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 21920
	aP = m.G12
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+104287, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	R = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[276])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[277])))
	if S < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 24 {
		goto l
	}
	T = m.G1
	U = S + -1
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[277]))) = U
	g = *(*int32)(unsafe.Add(a, uint32(T+975684+U<<2)+uint32(_consts[278])))
	E = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(g))) = E
	aH = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
t:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Z + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	aa = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aa {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aa + 1
v:
	aJ = m.G2
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[279])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[280])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[281])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[282])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[283])))
	p = Fn11793(m, aK, aJ+6538, aL, c, aM, aN, aO)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		d = p
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac == 0 {
		ah = p
		ai = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = d
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		k = d
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = am
	if am != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
	goto d
n:
	L = (2 - l2) & 3
	if L == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	N = L
x:
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if aB == 0 {
		j = z
		goto a
	}
	O = z + 1
	P = N + -1
	if P != 0 {
		z = O
		A = A + 4
		N = P
		goto x
	}
	B = O
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = B
	f = b + 72 + B<<2
y:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if aC == 0 {
		j = e
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aD != 0 {
		goto z
	}
	j = e + 1
	goto a
o:
	az = m.G1
	aA = Fn11780(m, l3, G, b+56, b+72, l2, l, az+9110)
	a = m.M
	if aA < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	au = m.G1
	av = Fn11780(m, l3, G, b+56, b+72, l2, l, au+9110)
	a = m.M
	if av < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aE = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aE == 0 {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aF == 0 {
		goto s
	}
	Q = e + 4
	if Q != 2 {
		e = Q
		f = f + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	d = ah
	goto f
h:
	ad = m.G1
	Fn11626(m, ad+9095, 217, ad+2932)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		d = 0
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	ag = 0
	if af != 0 {
		d = ag
		goto f
	}
	ah = ag
	ai = i
	goto m
l:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+152))
	V = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if V != 0 {
		c = V
		goto t
	}
	W = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
		i = W
		goto h
	}
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(Y))) = X + 1
	i = Y
	goto h
}
func Fn11996(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ax, b, x, ay, y, z, K, A, L, B, N, C, O, az, aA, P int32
	var aB, g, Q, h, R, aC, S, aD, T, i, aE, D, aF, E, j, U int32
	var V, k, W, F, G, H, X, I, Y, aG, l, Z, J, aH, aa, aI int32
	var ab, c, aJ, ac, ad, aK, aL, aM, d, e, aN, aO, n, o, ae, af int32
	var p, ag, ah, q, ai, aj, r, ak, al, am, s, aP, aQ, aR, t, an int32
	var ao, u, ap, aq, v, ar, as, w, at, au, av, f int32
	var aw, aS, aT int64
	_, _, _ = aJ, aM, aR
	ax = m.G0
	b = ax - 112
	m.G0 = b
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aw
	x = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ay
	aS = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[285])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	if l3 == 0 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto d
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
		goto o
	case 4:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	c = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 744
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + 21920
	aJ = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto u
	}
	ac = c + 5130
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac
	if l2 < 2 {
		goto w
	}
	ad = 4
x:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ad
	aK = m.G12
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, c+104287, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if u == 0 {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		goto e
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	if aq != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if v == 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ar {
		goto f
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = as
	if as != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if w == 0 {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < at {
		goto g
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = au
	if au != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	av = m.G1
	Fn11626(m, av+726, 2248, av+2932)
	a = m.M
	f = 0
c:
	m.G0 = b + 112
	return f
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if t == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < an {
		goto b
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ao
	if ao != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 744
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 21920
	aP = m.G12
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+104287, b+32)
	a = m.M
	goto d
a:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+100))
	n = Fn11997(m, aN, aO, e, d)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if o == 0 {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ae {
		goto h
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = af
	if af != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	p = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if p == 0 {
		goto i
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ag {
		goto i
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ah
	if ah != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	q = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if q == 0 {
		goto j
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto j
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	r = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if r == 0 {
		f = n
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		f = n
		goto c
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		f = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	f = n
	goto c
k:
	E = 0
	switch l2 + -2 {
	case 0:
		F = E
		G = E
		goto q
	case 1:
		V = E
		goto r
	case 2:
		goto y
	default:
		goto t
	}
l:
	az = m.G1
	aA = Fn11780(m, l3, l1+l2<<2, b+64, b+96, l2, y, az+744)
	a = m.M
	if aA < 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if P != 0 {
		h = P
		goto z
	}
	aB = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[287])))
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Q {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	h = g
z:
	R = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if R != 0 {
		i = R
		goto B
	}
	aC = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < S {
		goto C
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = S + 1
C:
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = T
	i = T
B:
	if 1 < uint32(l2) {
		d = i
		e = h
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aE == 0 {
		am = l2
		goto p
	}
	D = l2 + 1
	if D == 2 {
		d = i
		e = h
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b+96+D<<2)))
	if aF == 0 {
		am = D
		goto p
	}
	d = i
	e = h
	goto a
m:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < O {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = O + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = C
	goto l
n:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = B
	goto m
o:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A
	goto n
s:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = z
	goto o
q:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = I
	if G != 0 {
		J = G
		goto J
	}
	aG = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[287])))
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Z {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = Z + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l
	J = l
J:
	if F != 0 {
		d = F
		e = J
		goto a
	}
	aH = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < aa {
		goto L
	}
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(aI))) = aa + 1
L:
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ab
	d = ab
	e = J
	goto a
r:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < W {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = W + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = k
	F = V
	G = k
	goto q
y:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = U + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = j
	V = j
	goto r
u:
	ac = c + 5883
	goto v
w:
	ad = 2
	goto x
}
