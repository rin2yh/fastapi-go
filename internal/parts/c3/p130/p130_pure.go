//go:build !arm64 && !amd64

package p130

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p129"
	"unsafe"
)

func Fn813(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 12164
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 102944
	aB = m.G15
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, o+102398, b)
	a = m.M
a:
	ap = m.G1
	Fn632(m, ap+11945, 523, ap+1605)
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
	Fn632(m, al+11945, 526, al+1605)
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
	ax = m.G9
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
	aA = Fn798(m, g, C)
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
	at = Fn760(m, l3, l1+l2<<2, b+64, t, b+76, l2, r, as+12164, t)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 12164
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 102944
	au = m.G15
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, l+102398, b+32)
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
	aF = m.G23
	if c == aF {
		goto l
	}
	aG = m.G24
	if c == aG {
		goto l
	}
	aH = m.G5
	if c != aH {
		goto A
	}
l:
	aI = m.G23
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
	aJ = m.G9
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
	aM = Fn798(m, g, L)
	a = m.M
	d = aM
E:
	N = 0
	if d == N {
		e = F
		f = N
		goto b
	}
	aO = m.G23
	if d == aO {
		goto o
	}
	aP = m.G24
	if d == aP {
		goto o
	}
	aQ = m.G5
	if d != aQ {
		goto F
	}
o:
	aR = m.G23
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
	Z = T + 865664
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
	Z = V + 864476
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
func Fn823(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 21592
	as = m.G15
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, l+102398, b)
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
	Fn632(m, ao+75951, 604, ao+1605)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 21592
	aK = m.G15
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, n+102398, b+32)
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
	Fn632(m, ab+75951, aa, ab+1605)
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
	aw = Fn760(m, l3, F, b+64, y, b+80, l2, k, av+78734, y)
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
	ar = Fn760(m, l3, F, b+64, u, b+80, l2, k, aq+78734, u)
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
func Fn1152(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var H, az, b, c, aA, aB, I, aC, aD, aE, J, e, K, aF, aG, aH int32
	var aI, L, aJ, aK, aL, N, aM, aN, O, aO, P, Q, R, S, j, w int32
	var T, aP, aQ, x, y, U, V, aR, o, p, l, z, A, W, X, B int32
	var aS, aT, aU, Y, Z, aa, d, C, D, q, aV, r, aW, ab, ac, ad int32
	var aX, E, aY, n, ae, af, aZ, a0, a1, ag, F, i, k, a2, a3, ah int32
	var ai, h, aj, ak, al, am, a4, a5, a6, a7, s, an, ao, ap, aq, a8 int32
	var t, ar, as, at, au, av, aw, ax, f, g, a9, u, ba, ay, v, G int32
	_, _ = aH, aL
	H = 0
	az = m.G0
	b = az - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aA {
	case 0:
		goto r
	case 1:
		goto s
	default:
		G = H
	}
f:
	m.G0 = b + 32
	return G
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn970(m, l0)
	a = m.M
	G = v
	goto f
a:
	Fn924(m, g)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn924(m, a9)
	a = m.M
	Fn924(m, f)
	a = m.M
	u = 0
	Fn924(m, u)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ba == u {
		v = u
		goto b
	}
	ay = m.G1
	Fn1150(m)
	a = m.M
	Fn956(m, ay+26275, 962, ay+2608)
	a = m.M
	v = u
	goto b
g:
	q = 0
	aV = Fn1114(m, d, D, b+24, q, b+20, C)
	a = m.M
	switch aV + 1 {
	case 0:
		f = q
		g = d
		goto a
	case 1:
		goto t
	default:
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aW
	if r == 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ab {
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ac
	if ac != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
d:
	ad = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[14])))
	E = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[15])))
	aY = *(*int32)(unsafe.Add(a, uint32(E)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aX, E, aY)
	a = m.M
	if n == 0 {
		goto u
	}
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ae {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ae + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	i = n
w:
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a3 = m.G29
	if a2 != a3 {
		goto x
	}
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ah {
		h = k
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ah + 1
	h = k
h:
	aj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+52))
	al = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	if al == 0 {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if am == 0 {
		goto i
	}
	a4 = m.T0[am].(func(*base.Module, int32, int32) int32)(m, i, h)
	a = m.M
	s = a4
j:
	if s != 0 {
		goto y
	}
	f = h
	g = d
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	d = Y
	C = Z
	D = aa
	goto g
l:
	Y = j
	Z = S
	aa = 0
	goto k
s:
	X = *(*int32)(unsafe.Add(a, uint32(c)+16))
	B = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = B
	aS = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aS
	if l2 == B {
		f = B
		g = X
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+24))
	d = X
	C = aT
	D = aU
	goto g
r:
	aB = m.G5
	if l2 == aB {
		goto z
	}
	I = 0
	if l2 == I {
		goto A
	}
	aC = m.G1
	aD = m.G15
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+26685)
	a = m.M
A:
	f = 0
	g = I
	goto a
z:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = J
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e == 0 {
		K = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = K + 95682
		aF = m.G43
		aG = *(*int32)(unsafe.Add(a, uint32(aF)))
		aH = m.Env.PyErr_Format(m, aG, K+7274, b)
		a = m.M
		f = 0
		g = J
		goto a
	}
	aI = m.G5
	if e != aI {
		goto B
	}
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L + 18574
	aJ = m.G4
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, L+102649, b+16)
	a = m.M
C:
	W = 0
	f = W
	g = W
	goto a
B:
	N = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aM = m.G9
	aN = m.G1
	if N == aM {
		goto D
	}
	O = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[16])))
	aO = m.G33
	if N != aO {
		goto E
	}
D:
	P = m.Env.PyDict_Size(m, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if Q <= 1073741823 {
		goto F
	}
	l = e
	z = 1
	A = P
m:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	if l != 0 {
		Y = l
		Z = z
		aa = A
		goto k
	}
	goto C
E:
	if O == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	S = 0
	j = m.Env.PyObject_VectorcallMethod(m, O, b+28, int32(-2147483647), S)
	a = m.M
	if j != 0 {
		goto H
	}
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	f = w
	g = w
	goto a
F:
	R = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q + R
	l = e
	z = R
	A = P
	goto m
c:
	l = o
	z = 0
	A = p
	goto m
G:
	aR = m.Env.PyObject_GetIter(m, e)
	a = m.M
	o = aR
	p = 0
	goto c
H:
	T = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aP = m.G29
	if T == aP {
		goto l
	}
	aQ = m.G12
	if T == aQ {
		goto l
	}
	x = m.Env.PyObject_GetIter(m, j)
	a = m.M
	y = 0
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		o = x
		p = y
		goto c
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	if V != 0 {
		o = x
		p = y
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	o = x
	p = y
	goto c
t:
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
	av = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aw {
		v = av
		goto b
	}
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(ax))) = aw + 1
	v = ax
	goto b
u:
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto o
	}
	aZ = m.G17
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_GivenExceptionMatches(m, af, a0)
	a = m.M
	if a1 != 0 {
		goto I
	}
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ag
	f = ag
	g = d
	goto a
o:
	F = Fn959(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = F
	if F == 0 {
		f = q
		g = d
		goto a
	}
	i = F
	goto w
I:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
x:
	ai = m.Env.PySequence_Tuple(m, k)
	a = m.M
	if ai == 0 {
		f = q
		g = d
		goto a
	}
	h = ai
	goto h
i:
	if ak == 0 {
		goto J
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	if a5 != 0 {
		a6 = Fn960(m, i, h)
		a = m.M
		s = a6
		goto j
	}
J:
	a7 = Fn961(m, i, h)
	a = m.M
	s = a7
	goto j
y:
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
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
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = D
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a8
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		goto e
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = as
	if as != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	G = s
	goto f
}
func Fn1547(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aw, ax, ay, H, t, az, aA, aB, aC, I, u, aD, J, aE, aF, d int32
	var e, f, aG, aH, aI, aJ, K, v, L, aK, w, aL, g, N, O, aM int32
	var aN, aO, P, x, Q, aP, y, aQ, h, R, S, aR, aS, aT, T, z int32
	var U, aU, A, aV, i, V, W, aW, aX, aY, X, Y, Z, aa, B, k int32
	var ab, ac, C, l, ad, ae, D, n, af, ag, ah, ai, aj, aZ, ak, a0 int32
	var E, a1, o, al, am, a2, a3, a4, an, a5, F, a6, p, ao, ap, a7 int32
	var a8, a9, aq, G, ar, j, q, as, at, b, c, r, ba, au, s, av int32
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aw {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	case 4:
		goto u
	default:
		av = 0
	}
v:
	return av
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1328(m, l0)
	a = m.M
	av = s
	goto v
a:
	r = 0
	Fn1261(m, r)
	a = m.M
	Fn1261(m, c)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ba == r {
		s = r
		goto b
	}
	au = m.G1
	Fn1532(m)
	a = m.M
	Fn1309(m, au+82517, b, au+1774)
	a = m.M
	s = r
	goto b
k:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		goto l
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	aZ = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[18])))
	if ah == 0 {
		goto w
	}
	a0 = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[20])))
	a1 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, ak, E, a1)
	a = m.M
	if o == 0 {
		goto x
	}
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741824 <= al {
		j = o
		goto c
	}
	G = o
	ar = al
y:
	*(*int32)(unsafe.Add(a, uint32(G))) = ar + 1
	j = G
c:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if q == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < as {
		goto d
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = at
	if at != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	return j
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		goto f
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ag
	if ag != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	return D
g:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ad {
		goto h
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ae
	if ae != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	return C
i:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ab {
		goto j
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ac
	if ac != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	return B
u:
	if l2 != 0 {
		goto z
	}
	b = 303
	c = 0
	goto a
t:
	z = 0
	if l2 != 0 {
		goto A
	}
	b = 302
	c = z
	goto a
s:
	x = 0
	if l2 != 0 {
		goto B
	}
	b = 301
	c = x
	goto a
r:
	v = 0
	if l2 != 0 {
		goto C
	}
	b = 300
	c = v
	goto a
q:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ay = m.G5
	if l2 == ay {
		goto D
	}
	H = 298
	t = 0
	if l2 == t {
		b = H
		c = t
		goto a
	}
	az = m.G1
	aA = m.G15
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	m.Env.PyErr_SetString(m, aB, az+26685)
	a = m.M
	b = H
	c = t
	goto a
D:
	aC = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[17])))
	u = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(u)+4))
	J = *(*int32)(unsafe.Add(a, uint32(aD)+72))
	if J == 0 {
		goto E
	}
	aE = m.T0[J].(func(*base.Module, int32, int32) int32)(m, u, I)
	a = m.M
	d = aE
F:
	e = 300
	f = 0
	if d == f {
		b = e
		c = f
		goto a
	}
	aG = m.G23
	if d == aG {
		goto m
	}
	aH = m.G24
	if d == aH {
		goto m
	}
	aI = m.G5
	if d != aI {
		goto G
	}
m:
	aJ = m.G23
	ah = base.B2i32(d == aJ)
	goto k
E:
	aF = m.Env.PyObject_GetAttr(m, u, I)
	a = m.M
	d = aF
	goto F
G:
	K = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= K {
		ah = K
		goto k
	}
	b = e
	c = d
	goto a
C:
	L = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[18])))
	w = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[21])))
	aL = *(*int32)(unsafe.Add(a, uint32(w)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, aK, w, aL)
	a = m.M
	if g == 0 {
		goto H
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		D = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = N + 1
	D = g
	goto e
H:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto n
	}
	aM = m.G17
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_GivenExceptionMatches(m, O, aN)
	a = m.M
	if aO != 0 {
		goto I
	}
	b = 301
	c = v
	goto a
n:
	P = Fn1312(m, w)
	a = m.M
	if P != 0 {
		D = P
		goto e
	}
	b = 301
	c = v
	goto a
I:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
B:
	Q = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[18])))
	y = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[22])))
	aQ = *(*int32)(unsafe.Add(a, uint32(y)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, aP, y, aQ)
	a = m.M
	if h == 0 {
		goto J
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < R {
		C = h
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = R + 1
	C = h
	goto g
J:
	S = m.Env.PyErr_Occurred(m)
	a = m.M
	if S == 0 {
		goto o
	}
	aR = m.G17
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_GivenExceptionMatches(m, S, aS)
	a = m.M
	if aT != 0 {
		goto K
	}
	b = 302
	c = x
	goto a
o:
	T = Fn1312(m, y)
	a = m.M
	if T != 0 {
		C = T
		goto g
	}
	b = 302
	c = x
	goto a
K:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
A:
	U = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[18])))
	A = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[23])))
	aV = *(*int32)(unsafe.Add(a, uint32(A)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aU, A, aV)
	a = m.M
	if i == 0 {
		goto L
	}
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < V {
		B = i
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = V + 1
	B = i
	goto i
L:
	W = m.Env.PyErr_Occurred(m)
	a = m.M
	if W == 0 {
		goto p
	}
	aW = m.G17
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_GivenExceptionMatches(m, W, aX)
	a = m.M
	if aY != 0 {
		goto M
	}
	b = 303
	c = z
	goto a
p:
	X = Fn1312(m, A)
	a = m.M
	if X != 0 {
		B = X
		goto i
	}
	b = 303
	c = z
	goto a
M:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
z:
	Y = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		s = Y
		goto b
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	s = aa
	goto b
w:
	a5 = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[19])))
	a6 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, ak, F, a6)
	a = m.M
	if p == 0 {
		goto N
	}
	ao = *(*int32)(unsafe.Add(a, uint32(p)))
	if ao < 1073741824 {
		G = p
		ar = ao
		goto y
	}
	j = p
	goto c
x:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto O
	}
	a2 = m.G17
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_GivenExceptionMatches(m, am, a3)
	a = m.M
	if a4 == 0 {
		b = e
		c = f
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	an = Fn1312(m, E)
	a = m.M
	if an == 0 {
		b = e
		c = f
		goto a
	}
	j = an
	goto c
N:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto P
	}
	a7 = m.G17
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_GivenExceptionMatches(m, ap, a8)
	a = m.M
	if a9 == 0 {
		b = e
		c = f
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	aq = Fn1312(m, F)
	a = m.M
	if aq == 0 {
		b = e
		c = f
		goto a
	}
	j = aq
	goto c
}
func Fn1747(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aK = m.G35
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	m.Env.PyErr_SetString(m, aL, aJ+45484)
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
	aM = m.G40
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
	a0 = Fn1750(m, c)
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
	aE = Fn1735(m, l0, w, b+32)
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
	bb = m.G41
	if ba == bb {
		s = l3
		goto i
	}
	bc = m.G1
	bd = m.G15
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	m.Env.PyErr_SetString(m, be, bc+55931)
	a = m.M
	goto a
C:
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[24])))
	if a2 != a3 {
		goto E
	}
	ag = Fn1747(m, c, l1, l2, l3)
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
	aS = m.G20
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
	aY = m.G20
	if f == aY {
		i = p
		goto e
	}
	goto d
S:
	Fn1740(m, l0)
	a = m.M
	goto f
E:
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[25])))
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
	r = Fn1714(m, j, b+32|4, ak+base.B2i32(l3 != 0)|-2147483648)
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
	aq = Fn1734(m, l0, b+60)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ap)
	ar = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aq == 1 {
		e = ar
		goto b
	}
	Fn1736(m, aq, ar, 0)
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
	bh = m.G15
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	m.Env.PyErr_SetString(m, bi, bg+48811)
	a = m.M
	goto a
s:
	bu = m.G1
	bv = m.G15
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	m.Env.PyErr_SetString(m, bw, bu+37251)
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
	br = m.G15
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, bq+94311, b)
	a = m.M
	v = l
	goto ab
D:
	Fn1736(m, aE, aF, 0)
	a = m.M
	e = w
	goto b
}
func Fn2130(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aN = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[27])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 21592
	as = m.G15
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, l+102398, b)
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
	Fn1902(m, ao+76520, 639, ao+1577)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 21592
	aK = m.G15
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, n+102398, b+32)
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
	Q = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[28])))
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
	Fn1902(m, ab+76520, aa, ab+1577)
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
	aw = Fn2040(m, l3, F, b+64, y, b+80, l2, k, av+78734, y)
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
	ar = Fn2040(m, l3, F, b+64, u, b+80, l2, k, aq+78734, u)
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
	U = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[29])))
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
func Fn2139(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, ar, b, as, u, v, C, w, at, au, f, o, av, aw, ax, p int32
	var D, q, E, ay, x, az, i, F, r, aA, aB, aC, G, H, I, aD int32
	var aE, aF, J, d, aG, aH, y, z, K, L, N, O, h, j, P, Q int32
	var R, c, S, T, U, V, aI, aJ, aK, aL, W, X, Y, Z, aa, ab int32
	var ac, ad, aM, A, aN, k, ae, af, aO, aP, aQ, ag, g, ah, ai, aj int32
	var aR, aS, l, ak, s, al, am, an, e, t, ao, ap, aq, n int32
	var aT int64
	_, _ = ax, aC
	B = 0
	ar = m.G0
	b = ar - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	as = m.G1
	aT = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aT
	if l3 == B {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto b
	}
	if u == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 57161
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 102944
	aA = m.G15
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, r+102398, b)
	a = m.M
b:
	aq = m.G1
	Fn1902(m, aq+57143, 717, aq+1577)
	a = m.M
	n = 0
d:
	m.G0 = b + 64
	return n
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if t == 0 {
		n = e
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		n = e
		goto d
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ap
	if ap != 0 {
		n = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	n = e
	goto d
a:
	an = m.G1
	Fn1902(m, an+57143, 718, an+1577)
	a = m.M
	e = 0
	goto c
e:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aH = m.G28
	if aG == aH {
		goto s
	}
	h = 0
	j = d
	P = b + 60
	Q = -2147483647
t:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	R = 0
	c = Fn1895(m, j, P, Q, R)
	a = m.M
	if h == R {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < S {
		goto f
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = T
	if T != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
f:
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		goto j
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	if V != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	if c == 0 {
		goto a
	}
	aI = m.G23
	if c == aI {
		goto k
	}
	aJ = m.G24
	if c == aJ {
		goto k
	}
	aK = m.G5
	if c != aK {
		goto u
	}
k:
	aL = m.G23
	X = base.B2i32(c == aL)
v:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto l
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if X == 0 {
		goto w
	}
	aa = m.G24
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		e = aa
		goto c
	}
	ac = m.G24
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	e = ac
	goto c
x:
	I = m.Env.PyErr_Occurred(m)
	a = m.M
	if I == 0 {
		goto y
	}
	aD = m.G17
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_GivenExceptionMatches(m, I, aE)
	a = m.M
	if aF == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
y:
	J = Fn1905(m, x)
	a = m.M
	if J == 0 {
		goto a
	}
	d = J
	goto e
z:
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
	goto b
g:
	E = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[31])))
	x = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[32])))
	az = *(*int32)(unsafe.Add(a, uint32(x)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, ay, x, az)
	a = m.M
	if i == 0 {
		goto x
	}
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < F {
		d = i
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = F + 1
	d = i
	goto e
h:
	if l2 != 1 {
		goto r
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < D {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = D + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	q = p
	goto g
i:
	w = 0
	at = m.G1
	au = Fn2040(m, l3, l1+l2<<2, b+56, w, b+52, l2, u, at+57161, w)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if au < w {
		goto z
	}
	if l2 != 0 {
		q = f
		goto g
	}
	if f != 0 {
		q = f
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 57161
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 102944
	av = m.G15
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, o+102398, b+32)
	a = m.M
	goto b
q:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < C {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = C + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	goto i
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
C:
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
D:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		goto m
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if O != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	h = z
	j = y
	P = b + 56
	Q = 2
	goto t
n:
	al = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < al {
		goto a
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = am
	if am != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto a
u:
	W = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if W < 0 {
		s = c
		goto n
	}
	X = W
	goto v
w:
	ad = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[31])))
	A = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[33])))
	aN = *(*int32)(unsafe.Add(a, uint32(A)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aM, A, aN)
	a = m.M
	if k == 0 {
		goto E
	}
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ae {
		g = k
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ae + 1
	g = k
o:
	ah = m.Env.PySequence_Contains(m, g, q)
	a = m.M
	if ah < 0 {
		s = g
		goto n
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ai {
		goto p
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aj
	if aj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	aR = m.G23
	aS = m.G24
	if ah != 0 {
		goto F
	}
	l = aR
G:
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ak {
		e = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ak + 1
	e = l
	goto c
E:
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto H
	}
	aO = m.G17
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_GivenExceptionMatches(m, af, aP)
	a = m.M
	if aQ == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
H:
	ag = Fn1905(m, A)
	a = m.M
	if ag == 0 {
		goto a
	}
	g = ag
	goto o
F:
	l = aS
	goto G
}
func Fn2403(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, E, at, j, F, v, G, w, H, au, av, x, I, y, J int32
	var k, aw, ax, ay, az, aA, K, z, A, L, aB, N, O, B, e, f int32
	var aC, aD, aE, aF, P, Q, l, C, D, R, aG, S, T, n, aH, aI int32
	var U, V, W, X, c, Y, Z, aJ, o, aK, aL, aa, aM, p, ab, ac int32
	var g, ad, ae, af, ag, ah, ai, d, q, aj, ak, r, al, am, h, s int32
	var aN, aO, aP, t, an, ao, u, ap, aq, ar, i int32
	var aQ int64
	_, _, _ = ay, aH, aP
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aQ = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aQ
	if l3 == 0 {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto b
	}
	if j == 0 {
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
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 14268
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 21592
	aw = m.G15
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, k+102398, b)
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
	Fn2173(m, ar+14245, 699, ar+1168)
	a = m.M
	i = 0
d:
	m.G0 = b + 80
	return i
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 14268
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 21592
	aN = m.G15
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, s+102398, b+32)
	a = m.M
	goto b
r:
	h = e + 2
	goto a
s:
	h = e + 3
	goto a
e:
	Q = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[36])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[37])))
	if R < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if aG != 80 {
		goto l
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[37]))) = T
	n = *(*int32)(unsafe.Add(a, uint32(S+879140+T<<2)+2452))
	base.MemoryFill(m, n, int32(0), int32(80))
	aH = m.Env.PyObject_Init(m, n, l)
	a = m.M
	m.Env.PyObject_GC_Track(m, n)
	a = m.M
	c = n
t:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = D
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
	o = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[38])))
	aL = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[39])))
	aa = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[40])))
	aM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[41])))
	p = Fn2401(m, aK, aJ+1158, aL, c, aa, aa, aM)
	a = m.M
	if p == 0 {
		g = c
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
		i = d
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		i = d
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = am
	if am != 0 {
		i = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	i = d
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
		h = z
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
		h = e
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aD != 0 {
		goto z
	}
	h = e + 1
	goto a
o:
	az = m.G1
	aA = Fn2300(m, l3, F, b+56, b+72, l2, j, az+14268)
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
	av = Fn2300(m, l3, F, b+56, b+72, l2, j, au+14268)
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
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	d = ah
	goto f
h:
	ad = m.G1
	Fn2173(m, ad+14245, 699, ad+1168)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		d = 0
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	ag = 0
	if af != 0 {
		d = ag
		goto f
	}
	ah = ag
	ai = g
	goto m
l:
	aI = *(*int32)(unsafe.Add(a, uint32(l)+152))
	U = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, l, 0)
	a = m.M
	if U != 0 {
		c = U
		goto t
	}
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		g = V
		goto h
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	g = X
	goto h
}
func Fn2460(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aK = m.G35
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	m.Env.PyErr_SetString(m, aL, aJ+45484)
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
	aM = m.G40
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
	a0 = Fn2463(m, c)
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
	aE = Fn2446(m, l0, w, b+32)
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
	bb = m.G41
	if ba == bb {
		s = l3
		goto i
	}
	bc = m.G1
	bd = m.G15
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	m.Env.PyErr_SetString(m, be, bc+55931)
	a = m.M
	goto a
C:
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[42])))
	if a2 != a3 {
		goto E
	}
	ag = Fn2460(m, c, l1, l2, l3)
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
	aS = m.G20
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
	aY = m.G20
	if f == aY {
		i = p
		goto e
	}
	goto d
S:
	Fn2451(m, l0)
	a = m.M
	goto f
E:
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[43])))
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
	r = Fn2455(m, j, b+32|4, ak+base.B2i32(l3 != 0)|-2147483648)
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
	aq = Fn2445(m, l0, b+60)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ap)
	ar = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aq == 1 {
		e = ar
		goto b
	}
	Fn2447(m, aq, ar, 0)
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
	bh = m.G15
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	m.Env.PyErr_SetString(m, bi, bg+48811)
	a = m.M
	goto a
s:
	bu = m.G1
	bv = m.G15
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	m.Env.PyErr_SetString(m, bw, bu+37251)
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
	br = m.G15
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, bq+94311, b)
	a = m.M
	v = l
	goto ab
D:
	Fn2447(m, aE, aF, 0)
	a = m.M
	e = w
	goto b
}
func Fn3903(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ar = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar
	aP = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[45])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 18652
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21592
	au = m.G15
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, n+102398, b)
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
	Fn3701(m, ap+18608, 918, ap+2189)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 18652
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 21592
	aM = m.G15
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, q+102398, b+32)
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
	aF = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[46])))
	A = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[47])))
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
	aL = m.G28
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
	ab = Fn3687(m, h, Z, aa)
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
	Fn3701(m, ag+18608, 922, ag+2189)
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
	ay = Fn3786(m, l3, E, b+56, b+72, l2, l, ax+18652, K)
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
	at = Fn3786(m, l3, E, b+56, b+72, l2, l, as+18652, H)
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
	aH = m.G17
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_GivenExceptionMatches(m, T, aI)
	a = m.M
	if aJ == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
G:
	U = Fn3704(m, A)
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
func Fn4107(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a3 = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[48])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 18873
	aD = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aD
	if -1 < l2 {
		goto v
	}
	O = f + 5666
w:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
	if -1 < l2 {
		goto x
	}
	P = f + 21592
y:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P
	aE = m.G15
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, f+102398, b)
	a = m.M
a:
	ay = m.G1
	Fn4061(m, ay+18865, 33, ay+1025)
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
	aI = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[49])))
	C = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[52])))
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
	aS = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[49])))
	D = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[50])))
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
	ae = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[51])))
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
	a2 = m.G28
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
	an = Fn4059(m, o, al, am)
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
	aC = Fn4101(m, l3, l1+l2<<2, b+24, b+20, l2, w, aB+18873)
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
	O = f + 4913
	goto w
x:
	P = f + 102944
	goto y
i:
	at = m.G1
	Fn4061(m, at+18865, I, at+1025)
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
	aK = m.G17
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
	X = Fn4063(m, C)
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
	aU = m.G17
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_GivenExceptionMatches(m, ac, aV)
	a = m.M
	if aW == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	ad = Fn4063(m, D)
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
func Fn4229(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aH = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[53])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 102944
	ar = m.G15
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, l+102398, b)
	a = m.M
a:
	ad = m.G1
	Fn4131(m, ad+74151, 336, ad+1148)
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
	Fn4131(m, ae+74151, 337, ae+1148)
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
	n = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[54])))
	s = *(*int32)(unsafe.Add(a, uint32(n)+4))
	au = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[55])))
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
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[56])))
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
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[57])))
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
	U = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[58])))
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
	m.Env.PyErr_SetString(m, aq, ao+42410)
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
	ak = Fn4171(m, l3, l1+l2<<2, b+64, b+60, l2, q, aj+78734)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 102944
	al = m.G15
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, j+102398, b+32)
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
	Fn4131(m, ac+74151, 338, ac+1148)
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
func Fn4240(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, ak, b, al, r, s, x, am, an, f, j, ao, ap, aq, k, y int32
	var e, ar, z, as, A, at, l, au, av, aw, B, C, ax, c, D, E int32
	var F, ay, az, n, G, t, H, I, J, K, L, g, aA, aB, aC, N int32
	var O, P, o, u, aD, aE, aF, Q, R, aG, aH, d, S, T, U, V int32
	var W, aI, aJ, p, X, v, Y, Z, aa, ab, ac, ad, ae, af, h, ag int32
	var i, ah, ai, aj, q int32
	var aK int64
	_, _ = aq, aw
	w = 0
	ak = m.G0
	b = ak - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	al = m.G1
	aK = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aK
	if l3 == w {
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
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 53166
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 102944
	au = m.G15
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, l+102398, b)
	a = m.M
a:
	aj = m.G1
	Fn4131(m, aj+52367, 465, aj+1148)
	a = m.M
	q = 0
d:
	m.G0 = b + 80
	return q
i:
	D = 466
	if c == 0 {
		h = D
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = E + 1
q:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	n = m.Env.PyObject_VectorcallMethod(m, az, b+64, int32(-2147483647), F)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto e
	}
	t = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t != 0 {
		I = t
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto e
	}
	I = H
r:
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
e:
	if n == 0 {
		h = D
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < K {
		goto j
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = L
	if L != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto s
	}
	aA = m.G1
	aB = m.G6
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	m.Env.PyErr_SetString(m, aC, aA+42410)
	a = m.M
	h = 467
b:
	ag = m.G1
	Fn4131(m, ag+52367, h, ag+1148)
	a = m.M
	i = 0
k:
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		q = i
		goto d
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		q = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	q = i
	goto d
t:
	ax = m.Env.PyObject_GetAttr(m, e, z)
	a = m.M
	c = ax
	goto i
u:
	if f == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
c:
	ar = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[58])))
	as = *(*int32)(unsafe.Add(a, uint32(e)+4))
	A = *(*int32)(unsafe.Add(a, uint32(as)+72))
	if A == 0 {
		goto t
	}
	at = m.T0[A].(func(*base.Module, int32, int32) int32)(m, e, z)
	a = m.M
	c = at
	goto i
g:
	if l2 != 1 {
		goto p
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < y {
		e = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = y + 1
	e = k
	goto c
h:
	am = m.G1
	an = Fn4171(m, l3, l1+l2<<2, b+64, b+60, l2, r, am+53166)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if an < 0 {
		goto u
	}
	if l2 != 0 {
		e = f
		goto c
	}
	if f != 0 {
		e = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 53166
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 102944
	ao = m.G15
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, j+102398, b+32)
	a = m.M
	goto a
o:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < x {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = x + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	goto h
s:
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = N + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	O = b + 68
	P = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[54])))
	u = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[55])))
	if u != aD {
		goto x
	}
	Q = 24
y:
	R = *(*int32)(unsafe.Add(a, uint32(o+Q)))
	if R == 0 {
		goto l
	}
	aG = m.T0[R].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, O, -2147483646, 0)
	a = m.M
	d = aG
z:
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		goto m
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	if T != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	U = 467
	if d == 0 {
		h = U
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = V + 1
A:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	p = m.Env.PyObject_VectorcallMethod(m, aJ, b+64, int32(-2147483647), W)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto f
	}
	v = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		Z = v
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto f
	}
	Z = Y
B:
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	if p == 0 {
		h = U
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ab {
		goto n
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ac
	if ac != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	ad = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ae {
		i = ad
		goto k
	}
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(af))) = ae + 1
	i = af
	goto k
l:
	aH = m.Env.PyObject_VectorcallDict(m, o, O, int32(-2147483646), int32(0))
	a = m.M
	d = aH
	goto z
x:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(u)+85)))
	if aE&8 == 0 {
		goto l
	}
	aF = *(*int32)(unsafe.Add(a, uint32(u)+28))
	Q = aF
	goto y
}
func Fn4242(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, ak, b, al, r, s, x, am, an, f, j, ao, ap, aq, k, y int32
	var e, ar, z, as, A, at, l, au, av, aw, B, C, ax, c, D, E int32
	var F, ay, az, n, G, t, H, I, J, K, L, g, aA, aB, aC, N int32
	var O, P, o, u, aD, aE, aF, Q, R, aG, aH, d, S, T, U, V int32
	var W, aI, aJ, p, X, v, Y, Z, aa, ab, ac, ad, ae, af, h, ag int32
	var i, ah, ai, aj, q int32
	var aK int64
	_, _ = aq, aw
	w = 0
	ak = m.G0
	b = ak - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	al = m.G1
	aK = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aK
	if l3 == w {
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
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 53166
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 102944
	au = m.G15
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, l+102398, b)
	a = m.M
a:
	aj = m.G1
	Fn4131(m, aj+52335, 481, aj+1148)
	a = m.M
	q = 0
d:
	m.G0 = b + 80
	return q
i:
	D = 482
	if c == 0 {
		h = D
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = E + 1
q:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	n = m.Env.PyObject_VectorcallMethod(m, az, b+64, int32(-2147483647), F)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto e
	}
	t = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t != 0 {
		I = t
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto e
	}
	I = H
r:
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
e:
	if n == 0 {
		h = D
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < K {
		goto j
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = L
	if L != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto s
	}
	aA = m.G1
	aB = m.G6
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	m.Env.PyErr_SetString(m, aC, aA+42410)
	a = m.M
	h = 483
b:
	ag = m.G1
	Fn4131(m, ag+52335, h, ag+1148)
	a = m.M
	i = 0
k:
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		q = i
		goto d
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		q = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	q = i
	goto d
t:
	ax = m.Env.PyObject_GetAttr(m, e, z)
	a = m.M
	c = ax
	goto i
u:
	if f == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
c:
	ar = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[58])))
	as = *(*int32)(unsafe.Add(a, uint32(e)+4))
	A = *(*int32)(unsafe.Add(a, uint32(as)+72))
	if A == 0 {
		goto t
	}
	at = m.T0[A].(func(*base.Module, int32, int32) int32)(m, e, z)
	a = m.M
	c = at
	goto i
g:
	if l2 != 1 {
		goto p
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < y {
		e = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = y + 1
	e = k
	goto c
h:
	am = m.G1
	an = Fn4171(m, l3, l1+l2<<2, b+64, b+60, l2, r, am+53166)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if an < 0 {
		goto u
	}
	if l2 != 0 {
		e = f
		goto c
	}
	if f != 0 {
		e = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 53166
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 102944
	ao = m.G15
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, j+102398, b+32)
	a = m.M
	goto a
o:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < x {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = x + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	goto h
s:
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = N + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	O = b + 68
	P = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[54])))
	u = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[55])))
	if u != aD {
		goto x
	}
	Q = 24
y:
	R = *(*int32)(unsafe.Add(a, uint32(o+Q)))
	if R == 0 {
		goto l
	}
	aG = m.T0[R].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, O, -2147483646, 0)
	a = m.M
	d = aG
z:
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		goto m
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	if T != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	U = 483
	if d == 0 {
		h = U
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = V + 1
A:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	p = m.Env.PyObject_VectorcallMethod(m, aJ, b+64, int32(-2147483647), W)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto f
	}
	v = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		Z = v
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto f
	}
	Z = Y
B:
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	if p == 0 {
		h = U
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ab {
		goto n
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ac
	if ac != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	ad = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ae {
		i = ad
		goto k
	}
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(af))) = ae + 1
	i = af
	goto k
l:
	aH = m.Env.PyObject_VectorcallDict(m, o, O, int32(-2147483646), int32(0))
	a = m.M
	d = aH
	goto z
x:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(u)+85)))
	if aE&8 == 0 {
		goto l
	}
	aF = *(*int32)(unsafe.Add(a, uint32(u)+28))
	Q = aF
	goto y
}
func Fn4750(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aK = m.G35
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	m.Env.PyErr_SetString(m, aL, aJ+45484)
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
	aM = m.G40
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
	a0 = Fn4753(m, c)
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
	aE = Fn4737(m, l0, w, b+32)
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
	bb = m.G41
	if ba == bb {
		s = l3
		goto i
	}
	bc = m.G1
	bd = m.G15
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	m.Env.PyErr_SetString(m, be, bc+55931)
	a = m.M
	goto a
C:
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[60])))
	if a2 != a3 {
		goto E
	}
	ag = Fn4750(m, c, l1, l2, l3)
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
	aS = m.G20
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
	aY = m.G20
	if f == aY {
		i = p
		goto e
	}
	goto d
S:
	Fn4742(m, l0)
	a = m.M
	goto f
E:
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[61])))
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
	r = Fn4720(m, j, b+32|4, ak+base.B2i32(l3 != 0)|-2147483648)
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
	aq = Fn4736(m, l0, b+60)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ap)
	ar = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aq == 1 {
		e = ar
		goto b
	}
	Fn4738(m, aq, ar, 0)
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
	bh = m.G15
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	m.Env.PyErr_SetString(m, bi, bg+48811)
	a = m.M
	goto a
s:
	bu = m.G1
	bv = m.G15
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	m.Env.PyErr_SetString(m, bw, bu+37251)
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
	br = m.G15
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, bq+94311, b)
	a = m.M
	v = l
	goto ab
D:
	Fn4738(m, aE, aF, 0)
	a = m.M
	e = w
	goto b
}
func Fn5009(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aC = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aC
	aW = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[64])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 38710
	aS = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto s
	}
	aq = c + 4913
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
	as = c + 21592
x:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = as
	aT = m.G15
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, c+102398, b)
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
	Fn4841(m, az+38703, 841, az+890)
	a = m.M
	d = 0
b:
	m.G0 = b + 112
	return d
g:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+96))
	k = Fn5010(m, aR, H, G, F)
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
	aE = Fn4920(m, l3, l1+l2<<2, b+64, b+96, l2, u, aD+38710)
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
	aH = m.G24
	T = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < T {
		goto E
	}
	aI = m.G24
	*(*int32)(unsafe.Add(a, uint32(aI))) = T + 1
E:
	U = m.G24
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 38710
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 102944
	aK = m.G15
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, f+102398, b+32)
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
	aP = m.G24
	ag = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ag {
		goto N
	}
	aQ = m.G24
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ag + 1
N:
	ah = m.G24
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
	aq = c + 5666
	goto t
u:
	ar = 1
	goto v
w:
	as = c + 102944
	goto x
}
func Fn5016(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aU = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[67])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 30682
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 102944
	aR = m.G15
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, p+102398, b)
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
	Fn4841(m, au+30675, 910, au+890)
	a = m.M
	c = 0
b:
	m.G0 = b + 128
	return c
h:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	i = Fn5017(m, aQ, G, E, D, F)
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
	aM = m.G24
	h = *(*int32)(unsafe.Add(a, uint32(aM)))
	if h < 1073741824 {
		goto u
	}
	aN = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aN
o:
	C = m.G24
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
	ay = Fn4920(m, l3, l1+l2<<2, b+64, b+96, l2, v, ax+30682)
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
	aB = m.G24
	R = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < R {
		goto A
	}
	aC = m.G24
	*(*int32)(unsafe.Add(a, uint32(aC))) = R + 1
A:
	S = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S
	z = S
z:
	T = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if T != 0 {
		A = T
		goto B
	}
	aD = m.G24
	U = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < U {
		goto C
	}
	aE = m.G24
	*(*int32)(unsafe.Add(a, uint32(aE))) = U + 1
C:
	V = m.G24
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 30682
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 102944
	aG = m.G15
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, e+102398, b+32)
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
	ab = m.G24
	*(*int32)(unsafe.Add(a, uint32(ab))) = h + 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ab
	if h == 1073741823 {
		goto o
	}
	aO = m.G24
	*(*int32)(unsafe.Add(a, uint32(aO))) = h + 2
	goto o
}
func Fn5543(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, am, b, F, l, G, s, H, t, I, u, J, v, an, ao, w int32
	var K, x, L, y, N, n, ap, aq, ar, z, as, at, O, P, A, B int32
	var au, C, D, d, e, av, aw, ax, ay, Q, az, R, h, i, f, aA int32
	var S, aB, aC, c, aD, T, U, V, W, X, Y, g, Z, aa, ab, ac int32
	var ad, ae, j, o, aE, aF, aG, p, af, ag, q, ah, ai, r, aj, ak int32
	var al, k int32
	var aH, aI int64
	_, _ = ar, aG
	E = 0
	am = m.G0
	b = am - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	F = m.G1
	aH = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aI
	if l3 == E {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto i
	}
	G = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 32442
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21592
	ap = m.G15
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, n+102398, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if q == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ah {
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ai
	if ai != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if r == 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aj {
		goto g
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ak
	if ak != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	al = m.G1
	Fn5439(m, al+32335, 109, al+1454)
	a = m.M
	k = 0
d:
	m.G0 = b + 96
	return k
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if p == 0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < af {
		goto c
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ag
	if ag != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 32442
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 21592
	aE = m.G15
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, o+102398, b+32)
	a = m.M
	goto b
t:
	j = e + 2
	goto a
u:
	j = e + 3
	goto a
v:
	j = l2 + B
	goto a
e:
	az = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[70])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+88))
	i = *(*int32)(unsafe.Add(a, uint32(b)+84))
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aA)+72))
	if S == 0 {
		goto w
	}
	aB = m.T0[S].(func(*base.Module, int32, int32) int32)(m, f, R)
	a = m.M
	c = aB
x:
	if c == 0 {
		goto l
	}
	aD = m.Env.PyObject_SetItem(m, c, i, h)
	a = m.M
	if aD < 0 {
		goto l
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto m
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		g = V
		goto n
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	g = X
n:
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		goto o
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if i == 0 {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		goto h
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	if h == 0 {
		k = g
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ad {
		k = g
		goto d
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		k = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	k = g
	goto d
p:
	O = 3
	P = l2 & O
	if P == O {
		D = l2
		goto y
	}
	A = b + 80 + l2<<2
	B = 0
z:
	au = *(*int32)(unsafe.Add(a, uint32(A)))
	if au == 0 {
		goto v
	}
	C = B + 1
	if P^C != 3 {
		A = A + 4
		B = C
		goto z
	}
	D = l2 + C
y:
	if uint32(l2) < 3 {
		goto e
	}
	d = b + 80 + D<<2
	e = D
A:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if av == 0 {
		j = e
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aw != 0 {
		goto B
	}
	j = e + 1
	goto a
q:
	z = 0
	as = m.G1
	at = Fn5526(m, l3, G, b+64, z, b+80, l2, l, as+32442, z)
	a = m.M
	if at < z {
		goto b
	}
	goto p
i:
	if l2 != 3 {
		goto s
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	goto e
j:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < J {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = J + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	v = 0
	an = m.G1
	ao = Fn5526(m, l3, G, b+64, v, b+80, l2, l, an+32442, v)
	a = m.M
	if ao < v {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto p
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < I {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = I + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	goto j
r:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < H {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = H + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	goto k
B:
	ax = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ax == 0 {
		goto t
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ay == 0 {
		goto u
	}
	Q = e + 4
	if Q != 3 {
		d = d + 16
		e = Q
		goto A
	}
	goto e
w:
	aC = m.Env.PyObject_GetAttr(m, f, R)
	a = m.M
	c = aC
	goto x
l:
	Fn5424(m, c)
	a = m.M
	Y = m.G1
	Fn5439(m, Y+32335, 114, Y+1454)
	a = m.M
	g = 0
	goto n
}
func Fn5747(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aq, b, H, ar, j, I, t, J, u, K, as, at, v, L, w, N int32
	var k, au, av, aw, ax, ay, O, x, y, P, az, Q, R, z, f, g int32
	var aA, aB, aC, aD, S, d, A, T, B, aE, aF, U, V, aG, l, C int32
	var W, c, aH, aI, X, aJ, aK, Y, aL, aM, aN, aO, aP, aQ, Z, aa int32
	var ab, D, ac, ad, ae, E, af, aR, F, G, n, ag, e, o, ah, ai int32
	var p, aj, ak, h, q, aS, aT, aU, r, al, am, s, an, ao, ap, i int32
	var aV int64
	_, _ = aw, aU
	aq = m.G0
	b = aq - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	H = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar
	aV = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aV
	if l3 == 0 {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto b
	}
	if j == 0 {
		goto j
	}
	I = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto k
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 45922
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 21592
	au = m.G15
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, k+102398, b)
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
	Fn5690(m, ap+45706, 49, ap+1117)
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 45922
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 21592
	aS = m.G15
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, q+102398, b+32)
	a = m.M
	goto b
s:
	h = f + 2
	goto a
t:
	h = f + 3
	goto a
e:
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		B = A
		goto u
	}
	T = A + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	B = T
u:
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aF = m.G25
	if aE != aF {
		goto v
	}
	if B <= 1073741823 {
		goto w
	}
	c = d
g:
	aH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[73])))
	if aI == 0 {
		goto l
	}
	X = 51
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[74])))
	Y = Fn5748(m, c, aK)
	a = m.M
	if Y < 0 {
		D = X
		goto m
	}
	if Y != 0 {
		goto l
	}
	aL = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[75])))
	aN = m.G44
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	Fn5736(m, aO, aM)
	a = m.M
	D = X
m:
	ac = c
	ad = D
x:
	ae = m.G1
	Fn5690(m, ae+45706, ad, ae+1117)
	a = m.M
	E = ac
	af = 0
y:
	aR = *(*int32)(unsafe.Add(a, uint32(E)))
	F = aR
	G = E
	n = af
z:
	if 1073741823 < F {
		e = n
		goto h
	}
	ag = F + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ag
	if ag != 0 {
		e = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	e = n
h:
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == 0 {
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ah {
		goto i
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ai
	if ai != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
i:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		i = e
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aj {
		i = e
		goto d
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ak
	if ak != 0 {
		i = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	i = e
	goto d
n:
	O = (2 - l2) & 3
	if O == 0 {
		z = l2
		goto A
	}
	x = l2
	y = b + 72 + l2<<2
	P = O
B:
	az = *(*int32)(unsafe.Add(a, uint32(y)))
	if az == 0 {
		h = x
		goto a
	}
	Q = x + 1
	R = P + -1
	if R != 0 {
		x = Q
		y = y + 4
		P = R
		goto B
	}
	z = Q
A:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = z
	g = b + 72 + z<<2
C:
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if aA == 0 {
		h = f
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aB != 0 {
		goto D
	}
	h = f + 1
	goto a
p:
	ax = m.G1
	ay = Fn5735(m, l3, I, b+56, b+72, l2, j, ax+45922)
	a = m.M
	if ay < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto r
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < L {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = L + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < N {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = N + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto e
k:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	as = m.G1
	at = Fn5735(m, l3, I, b+56, b+72, l2, j, as+45922)
	a = m.M
	if at < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
q:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < J {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = J + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto k
D:
	aC = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aC == 0 {
		goto s
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aD == 0 {
		goto t
	}
	S = f + 4
	if S != 2 {
		f = S
		g = g + 16
		goto C
	}
	goto e
o:
	if 1073741823 < C {
		c = l
		goto g
	}
	W = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		c = l
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = l
	goto g
v:
	V = m.Env.PyNumber_Long(m, d)
	a = m.M
	if V != 0 {
		goto I
	}
	ac = d
	ad = 50
	goto x
w:
	U = B + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	l = d
	C = U
	goto o
I:
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	l = V
	C = aG
	goto o
l:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aQ = m.G11
	if aP != aQ {
		goto J
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if Z <= 1073741823 {
		goto K
	}
	e = c
	goto h
J:
	ab = m.Env.PyObject_Str(m, c)
	a = m.M
	if ab == 0 {
		goto L
	}
	E = c
	af = ab
	goto y
K:
	aa = Z + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	F = aa
	G = c
	n = c
	goto z
L:
	D = 52
	goto m
}
func Fn5925(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aX = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[76])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 12759
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 102944
	aB = m.G15
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, s+102398, b)
	a = m.M
b:
	aq = m.G1
	Fn5790(m, aq+12730, 74, aq+1713)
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
	Fn5790(m, an+12730, g, an+1713)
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
	ag = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[77])))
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
	aE = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[78])))
	A = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[79])))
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
	P = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[80])))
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
	aO = m.G28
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
	f = Fn5785(m, i, t, u, V)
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
	ac = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[77])))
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
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[77])))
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
	au = Fn5908(m, l3, l1+l2<<2, b+56, z, b+52, l2, x, at+12759, z)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 12759
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 102944
	av = m.G15
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, q+102398, b+32)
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
	aG = m.G17
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_GivenExceptionMatches(m, N, aH)
	a = m.M
	if aI == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
F:
	O = Fn5793(m, A)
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
func Fn6018(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	av = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	aU = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[82])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 50120
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21592
	ay = m.G15
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, n+102398, b)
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
	Fn5790(m, as+49941, 475, as+1713)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 50120
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 21592
	aR = m.G15
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, s+102398, b+32)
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
	o = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[83])))
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[84])))
	if T < 1 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aI != 20 {
		goto l
	}
	U = m.G1
	V = T + -1
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[84]))) = V
	g = *(*int32)(unsafe.Add(a, uint32(U+913092+V<<2)+2760))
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
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[85])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[86])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[87])))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[88])))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[89])))
	p = Fn5971(m, aM, aL+3104, aN, c, aO, aP, aQ)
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
	aC = Fn5908(m, l3, H, b+56, A, b+72, l2, l, aB+50120, A)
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
	ax = Fn5908(m, l3, H, b+56, x, b+72, l2, l, aw+50120, x)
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
	Fn5790(m, ae+49941, 475, ae+1713)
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
func Fn6025(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	av = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	aU = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[91])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 43861
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21592
	ay = m.G15
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, n+102398, b)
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
	Fn5790(m, as+43825, 490, as+1713)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 43861
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 21592
	aR = m.G15
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, s+102398, b+32)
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
	o = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[92])))
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[93])))
	if T < 1 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aI != 16 {
		goto l
	}
	U = m.G1
	V = T + -1
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[93]))) = V
	g = *(*int32)(unsafe.Add(a, uint32(U+913092+V<<2)+2832))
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
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[85])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[94])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[95])))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[96])))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[89])))
	p = Fn5971(m, aM, aL+3106, aN, c, aO, aP, aQ)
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
	aC = Fn5908(m, l3, H, b+56, A, b+72, l2, l, aB+43861, A)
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
	ax = Fn5908(m, l3, H, b+56, x, b+72, l2, l, aw+43861, x)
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
	Fn5790(m, ae+43825, 490, ae+1713)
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
func Fn6056(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, am, b, F, l, G, s, H, t, I, u, J, v, an, ao, w int32
	var K, x, L, y, N, n, ap, aq, ar, z, as, at, O, P, A, B int32
	var au, C, D, d, e, av, aw, ax, ay, Q, az, R, h, i, f, aA int32
	var S, aB, aC, c, aD, T, U, V, W, X, Y, g, Z, aa, ab, ac int32
	var ad, ae, j, o, aE, aF, aG, p, af, ag, q, ah, ai, r, aj, ak int32
	var al, k int32
	var aH, aI int64
	_, _ = ar, aG
	E = 0
	am = m.G0
	b = am - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	F = m.G1
	aH = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aI
	if l3 == E {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto i
	}
	G = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 83191
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21592
	ap = m.G15
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, n+102398, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if q == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ah {
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ai
	if ai != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if r == 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aj {
		goto g
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ak
	if ak != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	al = m.G1
	Fn5790(m, al+83138, 699, al+1713)
	a = m.M
	k = 0
d:
	m.G0 = b + 96
	return k
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if p == 0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < af {
		goto c
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ag
	if ag != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 83191
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 21592
	aE = m.G15
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, o+102398, b+32)
	a = m.M
	goto b
t:
	j = e + 2
	goto a
u:
	j = e + 3
	goto a
v:
	j = l2 + B
	goto a
e:
	az = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[99])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+88))
	i = *(*int32)(unsafe.Add(a, uint32(b)+84))
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aA)+72))
	if S == 0 {
		goto w
	}
	aB = m.T0[S].(func(*base.Module, int32, int32) int32)(m, f, R)
	a = m.M
	c = aB
x:
	if c == 0 {
		goto l
	}
	aD = m.Env.PyObject_SetItem(m, c, i, h)
	a = m.M
	if aD < 0 {
		goto l
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto m
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		g = V
		goto n
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	g = X
n:
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		goto o
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if i == 0 {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		goto h
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	if h == 0 {
		k = g
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ad {
		k = g
		goto d
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		k = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	k = g
	goto d
p:
	O = 3
	P = l2 & O
	if P == O {
		D = l2
		goto y
	}
	A = b + 80 + l2<<2
	B = 0
z:
	au = *(*int32)(unsafe.Add(a, uint32(A)))
	if au == 0 {
		goto v
	}
	C = B + 1
	if P^C != 3 {
		A = A + 4
		B = C
		goto z
	}
	D = l2 + C
y:
	if uint32(l2) < 3 {
		goto e
	}
	d = b + 80 + D<<2
	e = D
A:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if av == 0 {
		j = e
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aw != 0 {
		goto B
	}
	j = e + 1
	goto a
q:
	z = 0
	as = m.G1
	at = Fn5908(m, l3, G, b+64, z, b+80, l2, l, as+83191, z)
	a = m.M
	if at < z {
		goto b
	}
	goto p
i:
	if l2 != 3 {
		goto s
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	goto e
j:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < J {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = J + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	v = 0
	an = m.G1
	ao = Fn5908(m, l3, G, b+64, v, b+80, l2, l, an+83191, v)
	a = m.M
	if ao < v {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto p
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < I {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = I + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	goto j
r:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < H {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = H + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	goto k
B:
	ax = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ax == 0 {
		goto t
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ay == 0 {
		goto u
	}
	Q = e + 4
	if Q != 3 {
		d = d + 16
		e = Q
		goto A
	}
	goto e
w:
	aC = m.Env.PyObject_GetAttr(m, f, R)
	a = m.M
	c = aC
	goto x
l:
	Fn5765(m, c)
	a = m.M
	Y = m.G1
	Fn5790(m, Y+83138, 700, Y+1713)
	a = m.M
	g = 0
	goto n
}
func Fn6063(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, am, b, F, l, G, s, H, t, I, u, J, v, an, ao, w int32
	var K, x, L, y, N, n, ap, aq, ar, z, as, at, O, P, A, B int32
	var au, C, D, d, e, av, aw, ax, ay, Q, az, R, h, i, f, aA int32
	var S, aB, aC, c, aD, T, U, V, W, X, Y, g, Z, aa, ab, ac int32
	var ad, ae, j, o, aE, aF, aG, p, af, ag, q, ah, ai, r, aj, ak int32
	var al, k int32
	var aH, aI int64
	_, _ = ar, aG
	E = 0
	am = m.G0
	b = am - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	F = m.G1
	aH = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aI
	if l3 == E {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto i
	}
	G = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 89091
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21592
	ap = m.G15
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, n+102398, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if q == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ah {
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ai
	if ai != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if r == 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aj {
		goto g
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ak
	if ak != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	al = m.G1
	Fn5790(m, al+89060, 715, al+1713)
	a = m.M
	k = 0
d:
	m.G0 = b + 96
	return k
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if p == 0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < af {
		goto c
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ag
	if ag != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 89091
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 21592
	aE = m.G15
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, o+102398, b+32)
	a = m.M
	goto b
t:
	j = e + 2
	goto a
u:
	j = e + 3
	goto a
v:
	j = l2 + B
	goto a
e:
	az = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[99])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+88))
	i = *(*int32)(unsafe.Add(a, uint32(b)+84))
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aA)+72))
	if S == 0 {
		goto w
	}
	aB = m.T0[S].(func(*base.Module, int32, int32) int32)(m, f, R)
	a = m.M
	c = aB
x:
	if c == 0 {
		goto l
	}
	aD = m.Env.PyObject_SetItem(m, c, i, h)
	a = m.M
	if aD < 0 {
		goto l
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto m
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		g = V
		goto n
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	g = X
n:
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		goto o
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if i == 0 {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		goto h
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	if h == 0 {
		k = g
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ad {
		k = g
		goto d
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		k = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	k = g
	goto d
p:
	O = 3
	P = l2 & O
	if P == O {
		D = l2
		goto y
	}
	A = b + 80 + l2<<2
	B = 0
z:
	au = *(*int32)(unsafe.Add(a, uint32(A)))
	if au == 0 {
		goto v
	}
	C = B + 1
	if P^C != 3 {
		A = A + 4
		B = C
		goto z
	}
	D = l2 + C
y:
	if uint32(l2) < 3 {
		goto e
	}
	d = b + 80 + D<<2
	e = D
A:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if av == 0 {
		j = e
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aw != 0 {
		goto B
	}
	j = e + 1
	goto a
q:
	z = 0
	as = m.G1
	at = Fn5908(m, l3, G, b+64, z, b+80, l2, l, as+89091, z)
	a = m.M
	if at < z {
		goto b
	}
	goto p
i:
	if l2 != 3 {
		goto s
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	goto e
j:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < J {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = J + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	v = 0
	an = m.G1
	ao = Fn5908(m, l3, G, b+64, v, b+80, l2, l, an+89091, v)
	a = m.M
	if ao < v {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto p
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < I {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = I + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	goto j
r:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < H {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = H + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	goto k
B:
	ax = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ax == 0 {
		goto t
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ay == 0 {
		goto u
	}
	Q = e + 4
	if Q != 3 {
		d = d + 16
		e = Q
		goto A
	}
	goto e
w:
	aC = m.Env.PyObject_GetAttr(m, f, R)
	a = m.M
	c = aC
	goto x
l:
	Fn5765(m, c)
	a = m.M
	Y = m.G1
	Fn5790(m, Y+89060, 716, Y+1713)
	a = m.M
	g = 0
	goto n
}
func Fn6128(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a6 = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[100])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 84154
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 102944
	au = m.G15
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, o+102398, b)
	a = m.M
a:
	aj = m.G1
	Fn6082(m, aj+83766, 15, aj+1381)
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
	ay = m.G11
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
	Q = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[103])))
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
	Fn6069(m, u)
	a = m.M
	Fn6069(m, t)
	a = m.M
	Fn6069(m, v)
	a = m.M
	ac = m.G1
	Fn6082(m, ac+83766, 16, ac+1381)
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
	H = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[101])))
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
	an = Fn6122(m, l3, l1+l2<<2, b+64, b+60, l2, x, am+84154)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 84154
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 102944
	ao = m.G15
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, l+102398, b+32)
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
	az = m.G25
	if z != az {
		goto D
	}
	aA = m.G25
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
	aD = m.G22
	if z == aD {
		aE = m.G22
		aF = *(*int32)(unsafe.Add(a, uint32(aE)+44))
		aG = m.T0[aF].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		p = aG
		goto m
	}
	aH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[102])))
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
	aP = m.G11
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
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[104])))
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
	aa = Fn6129(m, b+64, 3, a4+a5+D, W<<(uint(X)%32)>>(uint(Y)%32)+int32(uint32(W)>>(uint(D)%32))&Z|(V<<(uint(X)%32)>>(uint(Y)%32)+int32(uint32(V)>>(uint(D)%32))&Z))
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
	aQ = m.G25
	if B != aQ {
		goto H
	}
	aR = m.G25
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
	aU = m.G22
	if B == aU {
		aV = m.G22
		aW = *(*int32)(unsafe.Add(a, uint32(aV)+44))
		aX = m.T0[aW].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		r = aX
		goto o
	}
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[102])))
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
func Fn6133(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a6 = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[100])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 84154
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 102944
	au = m.G15
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, o+102398, b)
	a = m.M
a:
	aj = m.G1
	Fn6082(m, aj+83718, 28, aj+1381)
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
	ay = m.G11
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
	Q = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[106])))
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
	Fn6069(m, u)
	a = m.M
	Fn6069(m, t)
	a = m.M
	Fn6069(m, v)
	a = m.M
	ac = m.G1
	Fn6082(m, ac+83718, 29, ac+1381)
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
	H = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[105])))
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
	an = Fn6122(m, l3, l1+l2<<2, b+64, b+60, l2, x, am+84154)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 84154
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 102944
	ao = m.G15
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, l+102398, b+32)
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
	az = m.G25
	if z != az {
		goto D
	}
	aA = m.G25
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
	aD = m.G22
	if z == aD {
		aE = m.G22
		aF = *(*int32)(unsafe.Add(a, uint32(aE)+44))
		aG = m.T0[aF].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		p = aG
		goto m
	}
	aH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[102])))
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
	aP = m.G11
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
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[104])))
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
	aa = Fn6129(m, b+64, 3, a4+a5+D, W<<(uint(X)%32)>>(uint(Y)%32)+int32(uint32(W)>>(uint(D)%32))&Z|(V<<(uint(X)%32)>>(uint(Y)%32)+int32(uint32(V)>>(uint(D)%32))&Z))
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
	aQ = m.G25
	if B != aQ {
		goto H
	}
	aR = m.G25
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
	aU = m.G22
	if B == aU {
		aV = m.G22
		aW = *(*int32)(unsafe.Add(a, uint32(aV)+44))
		aX = m.T0[aW].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		r = aX
		goto o
	}
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[102])))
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
func Fn6514(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aL = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[108])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 21592
	aq = m.G15
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, l+102398, b)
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
	Fn6403(m, am+77149, 33, am+848)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 21592
	aI = m.G15
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, n+102398, b+32)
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
	O = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[109])))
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
	Fn6403(m, Z+77149, Y, Z+848)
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
	au = Fn6509(m, l3, D, b+64, b+80, l2, k, at+78734)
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
	ap = Fn6509(m, l3, D, b+64, b+80, l2, k, ao+78734)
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
	S = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[110])))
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
func Fn6540(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	at = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[112])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 8680
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21592
	aw = m.G15
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+102398, b)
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
	Fn6403(m, aq+8622, 115, aq+848)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 8680
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 21592
	aP = m.G15
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+102398, b+32)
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
	o = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[113])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[114])))
	if R < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 20 {
		goto l
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[114]))) = T
	g = *(*int32)(unsafe.Add(a, uint32(S+918244+T<<2)+772))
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
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[115])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[116])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[117])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[118])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[119])))
	p = Fn6517(m, aK, aJ+3458, aL, c, aM, aN, aO)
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
	aA = Fn6509(m, l3, F, b+56, b+72, l2, l, az+8680)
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
	av = Fn6509(m, l3, F, b+56, b+72, l2, l, au+8680)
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
	Fn6403(m, ac+8622, 115, ac+848)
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
func Fn6695(m *base.Module) int32 {
	a := m.M
	var J, b, r, c, e, K, L, N, O, P, s, Q, R, S, T, U int32
	var t, n, V, W, X, Y, Z, u, k, aa, ab, ac, ad, ae, af, v int32
	var i, ag, ah, ai, aj, ak, al, am, an, w, f, ao, ap, aq, ar, as int32
	var at, au, av, aw, ax, x, g, ay, az, aA, aB, aC, y, aD, aE, aF int32
	var aG, z, d, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, aV, A, l, aW, aX, aY, aZ, a0, a1, B, h, a2, a3, a4, a5 int32
	var a6, a7, a8, a9, ba, C, j, bb, bc, bd, be, bf, bg, bh, D, E int32
	var F, p, G, q, H, I, o int32
	var bi int64
	J = m.G0
	b = J - 96
	m.G0 = b
	r = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		o = r
		goto b
	}
	e = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = K
	L = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
	N = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = N
	O = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	P = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	s = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	Q = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Q
	bi = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bi
	R = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R
	S = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[129])))
	T = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[130])))
	U = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[131])))
	t = Fn6707(m, b+44, b+48, S, T, U, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[132]))) = t
	if t == 0 {
		goto a
	}
	n = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = V
	W = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = W
	X = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[129])))
	Y = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[125])))
	Z = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[135])))
	u = Fn6707(m, b+40, b+48, X, Y, Z, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[136]))) = u
	if u == 0 {
		goto a
	}
	k = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[129])))
	ae = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[140])))
	af = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[141])))
	v = Fn6707(m, b+36, b+48, ad, ae, af, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[142]))) = v
	if v == 0 {
		goto a
	}
	i = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[129])))
	am = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[147])))
	an = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[148])))
	w = Fn6707(m, b+32, b+48, al, am, an, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[149]))) = w
	if w == 0 {
		goto a
	}
	f = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	at = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = at
	au = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = au
	av = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[129])))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[154])))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[155])))
	x = Fn6707(m, b+28, b+48, av, aw, ax, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[156]))) = x
	if x == 0 {
		goto a
	}
	g = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aC
	y = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	aD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[129])))
	aF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[161])))
	aG = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[162])))
	z = Fn6707(m, b+24, b+48, aE, aF, aG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[163]))) = z
	if z == 0 {
		goto a
	}
	d = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[129])))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[172])))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[173])))
	A = Fn6707(m, b+20, b+48, aT, aU, aV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[174]))) = A
	if A == 0 {
		goto a
	}
	l = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[129])))
	a0 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[176])))
	a1 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[177])))
	B = Fn6707(m, b+16, b+48, aZ, a0, a1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[178]))) = B
	if B == 0 {
		goto a
	}
	h = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[129])))
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[182])))
	ba = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[183])))
	C = Fn6707(m, b+12, b+48, a8, a9, ba, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[184]))) = C
	if C == 0 {
		goto a
	}
	j = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[129])))
	bg = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[186])))
	bh = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[187])))
	D = Fn6707(m, b+8, b+48, bf, bg, bh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[188]))) = D
	if D == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		o = 0
		goto b
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	p = 0
	if F == p {
		I = p
		goto c
	}
	o = p
b:
	m.G0 = b + 96
	return o
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = I
	goto b
a:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		o = r
		goto b
	}
	q = -1
	H = G + q
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		o = q
		goto b
	}
	I = q
	goto c
}
func Fn7164(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	at = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[190])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 39564
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 21592
	aw = m.G15
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, o+102398, b)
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
	Fn7016(m, ar+39520, 106, ar+1873)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 39564
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 21592
	aP = m.G15
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, t+102398, b+32)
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
	p = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[191])))
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[192])))
	if S < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aG != 40 {
		goto l
	}
	T = m.G1
	U = S + -1
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[192]))) = U
	c = *(*int32)(unsafe.Add(a, uint32(T+921924+U<<2)+1108))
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
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[193])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[194])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[195])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[196])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[197])))
	q = Fn7155(m, aK, aJ+3814, aL, d, aM, aN, aO)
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
	aA = Fn7148(m, l3, G, b+56, b+72, l2, n, az+39564)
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
	av = Fn7148(m, l3, G, b+56, b+72, l2, n, au+39564)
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
	Fn7016(m, ad+39520, 106, ad+1873)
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
func Fn7193(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aJ, b, c, aK, aL, aM, aN, aO, g, N, aP, aQ, aR, r, aS, aT int32
	var O, P, s, aU, Q, t, z, R, S, aV, h, A, f, aW, T, aX int32
	var B, U, C, V, W, D, E, X, j, F, Y, Z, aY, aZ, a0, k int32
	var aa, ab, ac, ad, ae, af, l, ag, ah, u, ai, aj, n, ak, al, a1 int32
	var a2, o, am, an, d, ao, ap, aq, G, a3, a4, e, ar, H, as, at int32
	var au, av, I, a5, a6, aw, ax, J, ay, az, aA, v, aB, aC, aD, p int32
	var q, w, x, aE, aF, i, aG, aH, K, a7, aI, y, L int32
	_ = aR
	aJ = m.G0
	b = aJ - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aK {
	case 0:
		goto u
	case 1:
		goto v
	default:
		L = 0
	}
k:
	m.G0 = b + 16
	return L
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7027(m, l0)
	a = m.M
	L = y
	goto k
a:
	K = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a7 == K {
		y = K
		goto c
	}
	aI = m.G1
	Fn7158(m)
	a = m.M
	Fn7016(m, aI+26275, 230, aI+1873)
	a = m.M
	y = K
	goto c
d:
	if i == 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aG {
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aH
	if aH != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
l:
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aE {
		i = x
		goto d
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aF
	if aF != 0 {
		i = x
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	i = x
	goto d
b:
	if p == 0 {
		i = q
		goto d
	}
	w = p
	x = q
	goto l
m:
	p = aD
	q = 0
	goto b
n:
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ag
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
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ak {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ak + 1
w:
	al = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = m.Env.PyObject_VectorcallMethod(m, a2, b+8, int32(-2147483646), int32(0))
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < am {
		goto o
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = an
	if an != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	if o == 0 {
		aD = l
		goto m
	}
	d = Fn7167(m, o)
	a = m.M
	if d == 0 {
		p = l
		q = o
		goto b
	}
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
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aq + 1
x:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	e = m.Env.PyObject_VectorcallMethod(m, a4, b+8, int32(-2147483647), G)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto g
	}
	H = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H != 0 {
		at = H
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto g
	}
	at = as
y:
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	if e == 0 {
		p = l
		q = G
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = av + 1
z:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	aw = m.Env.PyObject_VectorcallMethod(m, a6, b+8, int32(-2147483647), I)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto h
	}
	J = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J != 0 {
		az = J
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		goto h
	}
	az = ay
A:
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	if aw == 0 {
		p = l
		q = I
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = af
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if v == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aB {
		goto i
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aC
	if aC != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	L = aw
	goto k
e:
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aa {
		goto q
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ab
	if ab != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	ac = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ad {
		y = ac
		goto c
	}
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad + 1
	y = ae
	goto c
r:
	Y = m.T0[F].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if Y != 0 {
		af = X
		l = j
		ag = Y
		ah = F
		goto n
	}
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		k = j
		goto e
	}
	aY = m.G30
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = Fn7050(m, Z, aZ)
	a = m.M
	if a0 == 0 {
		aD = j
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	k = j
	goto e
j:
	aW = m.G12
	T = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if A != aW {
		goto B
	}
	if T <= h {
		k = f
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f)+12))
	B = *(*int32)(unsafe.Add(a, uint32(aX+h<<2)))
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	if U < 1073741824 {
		W = U
		D = B
		goto s
	}
	E = B
t:
	af = h + 1
	l = f
	ag = E
	ah = 0
	goto n
v:
	t = *(*int32)(unsafe.Add(a, uint32(c)+16))
	z = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = z
	if l2 == z {
		p = t
		q = z
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+20))
	S = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if S != 0 {
		X = R
		j = t
		F = S
		goto r
	}
	aV = *(*int32)(unsafe.Add(a, uint32(t)+4))
	h = R
	A = aV
	f = t
	goto j
u:
	aL = m.G5
	if l2 == aL {
		goto C
	}
	if l2 == 0 {
		goto a
	}
	aM = m.G1
	aN = m.G15
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	m.Env.PyErr_SetString(m, aO, aM+26685)
	a = m.M
	goto a
C:
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g == 0 {
		N = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = N + 95682
		aP = m.G43
		aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
		aR = m.Env.PyErr_Format(m, aQ, N+7274, b)
		a = m.M
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aS = m.G12
	if r == aS {
		goto D
	}
	aT = m.G29
	if r != aT {
		goto E
	}
D:
	O = 0
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		h = O
		A = r
		f = g
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = P + 1
	h = O
	A = r
	f = g
	goto j
E:
	s = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if s == 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(s)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aU)+112))
	if Q != 0 {
		X = -1
		j = s
		F = Q
		goto r
	}
	w = s
	x = 0
	goto l
s:
	*(*int32)(unsafe.Add(a, uint32(D))) = W + 1
	E = D
	goto t
B:
	if T <= h {
		k = f
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(f+h<<2+16)))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		E = C
		goto t
	}
	W = V
	D = C
	goto s
}
func Fn7582(m *base.Module, l0 int32) {
	a := m.M
	var au, av, aw, ax, ay, az, aA, b, z, A, c, B, C, d, D, E int32
	var e, F, G, f, H, I, g, J, K, h, L, N, i, O, P, j int32
	var Q, R, k, S, T, l, U, V, n, W, X, o, Y, Z, p, aa int32
	var ab, q, ac, ad, r, ae, af, s, ag, ah, t, ai, aj, u, ak, al int32
	var v, am, an, w, ao, ap, x, aq, ar, aB, as, y, aC, at, aD int32
	au = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+196))
	if av == 0 {
		goto a
	}
	aw = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if aw != 0 {
		goto a
	}
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+24))
	if az != ax+4056 {
		goto a
	}
	aA = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if aA != 0 {
		goto x
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < z {
		goto b
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	if A != 0 {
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
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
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
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		goto d
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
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
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		goto e
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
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
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		goto f
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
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
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		goto g
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	if K != 0 {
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
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < L {
		goto h
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = N
	if N != 0 {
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
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		goto i
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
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
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto j
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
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
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < S {
		goto k
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	if T != 0 {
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
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		goto l
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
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
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < W {
		goto m
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	if X != 0 {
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
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Y {
		goto n
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Z
	if Z != 0 {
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
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aa {
		goto o
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ab
	if ab != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if q == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ac {
		goto p
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ad
	if ad != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if r == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ae {
		goto q
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = af
	if af != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if s == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	ag = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ag {
		goto r
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ah
	if ah != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if t == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ai {
		goto s
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aj
	if aj != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if u == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ak {
		goto t
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = al
	if al != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if v == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 0
	am = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < am {
		goto u
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = an
	if an != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if w == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ao {
		goto v
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ap
	if ap != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if x == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 0
	aq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aq {
		goto w
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ar
	if ar != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
w:
	aB = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[202])))
	if 7 < y {
		goto y
	}
	aC = *(*int32)(unsafe.Add(a, uint32(as)+16))
	if aC != 96 {
		goto y
	}
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[202]))) = y + 1
	*(*int32)(unsafe.Add(a, uint32(at+924372+y<<2+1816))) = l0
	return
x:
	return
y:
	aD = *(*int32)(unsafe.Add(a, uint32(as)+160))
	m.T0[aD].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto x
}
func Fn7697(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var au, b, H, av, l, I, v, J, w, K, x, aw, ax, y, L, z int32
	var N, n, ay, az, aA, A, aB, aC, O, B, C, P, aD, Q, R, D int32
	var f, g, aE, aF, aG, aH, S, T, o, E, F, U, aI, V, W, e int32
	var aJ, aK, X, Y, Z, aa, c, ab, ac, aL, h, aM, aN, aO, aP, aQ int32
	var p, ad, ae, i, af, ag, ah, ai, aj, ak, d, q, al, am, r, an int32
	var ao, j, s, aR, aS, aT, t, ap, aq, u, ar, as, at, k int32
	var aU, G int64
	_, _, _ = aA, aJ, aT
	au = m.G0
	b = au - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	H = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	aU = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[204])))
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
	I = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 54035
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21592
	ay = m.G15
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, n+102398, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ar {
		goto g
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = as
	if as != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	at = m.G1
	Fn7453(m, at+54008, 348, at+996)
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
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ap {
		goto c
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aq
	if aq != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 54035
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 21592
	aR = m.G15
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, s+102398, b+32)
	a = m.M
	goto b
r:
	j = f + 2
	goto a
s:
	j = f + 3
	goto a
e:
	T = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[205])))
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[206])))
	if U < 1 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aI != 28 {
		goto l
	}
	V = m.G1
	W = U + -1
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[206]))) = W
	e = *(*int32)(unsafe.Add(a, uint32(V+924372+W<<2)+1924))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	G = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = G
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(e))) = G
	aJ = m.Env.PyObject_Init(m, e, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
t:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = F
	ab = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ab {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ab + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = E
	ac = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ac {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ac + 1
v:
	aL = m.G2
	h = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[207])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[208])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[209])))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[210])))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[211])))
	p = Fn7672(m, aM, aL+4075, aN, c, aO, aP, aQ)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		d = p
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae == 0 {
		aj = p
		ak = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < al {
		goto i
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = am
	if am != 0 {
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
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		k = d
		goto d
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ao
	if ao != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
	goto d
n:
	O = (2 - l2) & 3
	if O == 0 {
		D = l2
		goto w
	}
	B = l2
	C = b + 72 + l2<<2
	P = O
x:
	aD = *(*int32)(unsafe.Add(a, uint32(C)))
	if aD == 0 {
		j = B
		goto a
	}
	Q = B + 1
	R = P + -1
	if R != 0 {
		B = Q
		C = C + 4
		P = R
		goto x
	}
	D = Q
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = D
	g = b + 72 + D<<2
y:
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if aE == 0 {
		j = f
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aF != 0 {
		goto z
	}
	j = f + 1
	goto a
o:
	A = 0
	aB = m.G1
	aC = Fn7638(m, l3, I, b+56, A, b+72, l2, l, aB+54035, A)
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
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	x = 0
	aw = m.G1
	ax = Fn7638(m, l3, I, b+56, x, b+72, l2, l, aw+54035, x)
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
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aG = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aG == 0 {
		goto r
	}
	aH = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aH == 0 {
		goto s
	}
	S = f + 4
	if S != 2 {
		f = S
		g = g + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	d = aj
	goto f
h:
	af = m.G1
	Fn7453(m, af+54008, 348, af+996)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		d = 0
		goto f
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	ai = 0
	if ah != 0 {
		d = ai
		goto f
	}
	aj = ai
	ak = i
	goto m
l:
	aK = *(*int32)(unsafe.Add(a, uint32(o)+152))
	X = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if X != 0 {
		c = X
		goto t
	}
	Y = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		i = Y
		goto h
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	i = aa
	goto h
}
func Fn7991(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	at = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[213])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 10245
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21592
	aw = m.G15
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+102398, b)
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
	Fn7741(m, aq+10207, 247, aq+1683)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 10245
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 21592
	aP = m.G15
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+102398, b+32)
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
	o = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[214])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[215])))
	if R < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 20 {
		goto l
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[215]))) = T
	g = *(*int32)(unsafe.Add(a, uint32(S+927092+T<<2)+2404))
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
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[216])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[217])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[218])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[219])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[220])))
	p = Fn7978(m, aK, aJ+4260, aL, c, aM, aN, aO)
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
	aA = Fn7951(m, l3, F, b+56, b+72, l2, l, az+10245)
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
	av = Fn7951(m, l3, F, b+56, b+72, l2, l, au+10245)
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
	Fn7741(m, ac+10207, 247, ac+1683)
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
func Fn7993(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	at = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[222])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 53585
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21592
	aw = m.G15
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+102398, b)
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
	Fn7741(m, ar+53547, 253, ar+1683)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 53585
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 21592
	aP = m.G15
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+102398, b+32)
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
	o = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[223])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[224])))
	if S < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 24 {
		goto l
	}
	T = m.G1
	U = S + -1
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[224]))) = U
	g = *(*int32)(unsafe.Add(a, uint32(T+927092+U<<2)+2440))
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
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[216])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[225])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[226])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[227])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[220])))
	p = Fn7978(m, aK, aJ+4261, aL, c, aM, aN, aO)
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
	aA = Fn7951(m, l3, G, b+56, b+72, l2, l, az+53585)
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
	av = Fn7951(m, l3, G, b+56, b+72, l2, l, au+53585)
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
	Fn7741(m, ad+53547, 253, ad+1683)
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
func Fn8959(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 4677
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21592
	aw = m.G15
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+102398, b)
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
	Fn8718(m, aq+4646, 171, aq+1043)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 4677
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 21592
	aP = m.G15
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+102398, b+32)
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
	if aG != 16 {
		goto l
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[231]))) = T
	g = *(*int32)(unsafe.Add(a, uint32(S+936436+T<<2)+1372))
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
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[232])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[233])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[234])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[235])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[236])))
	p = Fn8922(m, aK, aJ+4847, aL, c, aM, aN, aO)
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
	aA = Fn8909(m, l3, F, b+56, b+72, l2, l, az+4677)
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
	av = Fn8909(m, l3, F, b+56, b+72, l2, l, au+4677)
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
	Fn8718(m, ac+4646, 171, ac+1043)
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
func Fn8961(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 19101
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21592
	aw = m.G15
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+102398, b)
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
	Fn8718(m, aq+19070, 174, aq+1043)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 19101
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 21592
	aP = m.G15
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+102398, b+32)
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
	o = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[237])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[238])))
	if R < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 16 {
		goto l
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[238]))) = T
	g = *(*int32)(unsafe.Add(a, uint32(S+936436+T<<2)+1408))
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
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[232])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[239])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[240])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[241])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[236])))
	p = Fn8922(m, aK, aJ+4848, aL, c, aM, aN, aO)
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
	aA = Fn8909(m, l3, F, b+56, b+72, l2, l, az+19101)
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
	av = Fn8909(m, l3, F, b+56, b+72, l2, l, au+19101)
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
	Fn8718(m, ac+19070, 174, ac+1043)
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
func Fn8967(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	at = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[243])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 53696
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21592
	aw = m.G15
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+102398, b)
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
	Fn8718(m, aq+53665, 189, aq+1043)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 53696
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 21592
	aP = m.G15
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+102398, b+32)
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
	o = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[244])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[245])))
	if R < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 16 {
		goto l
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[245]))) = T
	g = *(*int32)(unsafe.Add(a, uint32(S+936436+T<<2)+1516))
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
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[232])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[246])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[247])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[248])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[236])))
	p = Fn8922(m, aK, aJ+4851, aL, c, aM, aN, aO)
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
	aA = Fn8909(m, l3, F, b+56, b+72, l2, l, az+53696)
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
	av = Fn8909(m, l3, F, b+56, b+72, l2, l, au+53696)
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
	Fn8718(m, ac+53665, 189, ac+1043)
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
func Fn9098(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ar = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ar
	aN = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[250])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[251])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 17384
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 21592
	au = m.G15
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, h+102398, b)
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
	Fn8996(m, ao+17367, 278, ao+2734)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 17384
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 21592
	aK = m.G15
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, n+102398, b+32)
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
	ay = Fn9058(m, l3, G, b+64, C, b+96, l2, g, ax+17384, C)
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
	at = Fn9058(m, l3, G, b+64, x, b+96, l2, g, as+17384, x)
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
func Fn9677(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	an = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = an
	aH = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[253])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 16966
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 21592
	aq = m.G15
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, k+102398, b)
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
	Fn9551(m, al+16945, 341, al+1909)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 16966
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 21592
	aE = m.G15
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, q+102398, b+32)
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
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[254])))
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
	Fn9551(m, aa+16945, Z, aa+1909)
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
	au = Fn9625(m, l3, D, b+56, y, b+72, l2, j, at+16966, y)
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
	ap = Fn9625(m, l3, D, b+56, v, b+72, l2, j, ao+16966, v)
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
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[255])))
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
func Fn9814(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, ao, b, ap, t, u, A, v, aq, ar, g, n, as, at, au, o int32
	var B, c, C, av, w, aw, j, D, p, ax, ay, az, E, F, G, aA int32
	var aB, aC, H, I, d, aD, aE, x, y, J, K, L, N, h, k, O int32
	var P, Q, e, R, S, T, U, q, aF, V, aG, W, aH, aI, X, r int32
	var Y, aJ, Z, aK, aa, aL, aM, aN, aO, ab, ac, ad, ae, aP, af, aQ int32
	var aR, ag, ah, ai, aj, ak, f, al, i, s, am, an, l int32
	var aS int64
	_, _ = au, az
	z = 0
	ao = m.G0
	b = ao - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	ap = m.G1
	aS = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[256])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	if l3 == z {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto b
	}
	if t == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 102944
	ax = m.G15
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, p+102398, b)
	a = m.M
b:
	I = m.G1
	Fn9710(m, I+76115, 150, I+2355)
	a = m.M
	l = 0
c:
	m.G0 = b + 64
	return l
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if s == 0 {
		l = i
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < am {
		l = i
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = an
	if an != 0 {
		l = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	l = i
	goto c
a:
	al = m.G1
	Fn9710(m, al+76115, f, al+2355)
	a = m.M
	i = 0
	goto d
e:
	aD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aE = m.G28
	if aD == aE {
		goto p
	}
	h = 0
	k = d
	O = b + 60
	P = -2147483648
q:
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	e = Fn9722(m, k, O, P)
	a = m.M
	if h == Q {
		goto f
	}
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
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < T {
		goto j
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = U
	if U != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	q = 151
	if e == 0 {
		f = q
		goto a
	}
	aF = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[259])))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aG)+76))
	if W == 0 {
		goto r
	}
	aH = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, c, V, e)
	a = m.M
	X = aH
s:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if X < 0 {
		goto t
	}
	if 1073741823 < r {
		goto k
	}
	Y = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	aJ = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[260])))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(aK)+76))
	if aa == 0 {
		goto u
	}
	aL = m.G5
	aM = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, c, Z, aL)
	a = m.M
	ab = aM
v:
	if 0 <= ab {
		goto w
	}
	f = 152
	goto a
x:
	G = m.Env.PyErr_Occurred(m)
	a = m.M
	if G == 0 {
		goto l
	}
	aA = m.G17
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_GivenExceptionMatches(m, G, aB)
	a = m.M
	if aC != 0 {
		goto y
	}
	f = 151
	goto a
z:
	if g == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < E {
		goto b
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	if F != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
g:
	C = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[257])))
	w = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[258])))
	aw = *(*int32)(unsafe.Add(a, uint32(w)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, av, w, aw)
	a = m.M
	if j == 0 {
		goto x
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < D {
		d = j
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = D + 1
	d = j
	goto e
h:
	if l2 != 1 {
		goto o
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < B {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = B + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	c = o
	goto g
i:
	v = 0
	aq = m.G1
	ar = Fn9802(m, l3, l1+l2<<2, b+56, v, b+52, l2, t, aq+78734, v)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ar < v {
		goto z
	}
	if l2 != 0 {
		c = g
		goto g
	}
	if g != 0 {
		c = g
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 102944
	as = m.G15
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, n+102398, b+32)
	a = m.M
	goto b
n:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < A {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = A + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	goto i
l:
	H = Fn9729(m, w)
	a = m.M
	if H != 0 {
		d = H
		goto e
	}
	f = 151
	goto a
y:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
p:
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
C:
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
D:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto m
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	h = y
	k = x
	O = b + 56
	P = 1
	goto q
r:
	aI = m.Env.PyObject_SetAttr(m, c, V, e)
	a = m.M
	X = aI
	goto s
t:
	if 1073741823 < r {
		f = q
		goto a
	}
	ak = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		f = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = q
	goto a
u:
	aN = m.G5
	aO = m.Env.PyObject_SetAttr(m, c, Z, aN)
	a = m.M
	ab = aO
	goto v
w:
	ac = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[261])))
	ae = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[262])))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(aP)+76))
	if af == 0 {
		goto E
	}
	aQ = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, c, ae, ad)
	a = m.M
	ag = aQ
F:
	if 0 <= ag {
		goto G
	}
	f = 153
	goto a
E:
	aR = m.Env.PyObject_SetAttr(m, c, ae, ad)
	a = m.M
	ag = aR
	goto F
G:
	ah = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ai {
		i = ah
		goto d
	}
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai + 1
	i = aj
	goto d
}
func Fn9853(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, ap, b, aq, u, v, D, w, ar, as, f, q, at, au, av, r int32
	var E, e, aw, F, ax, G, ay, s, az, aA, aB, H, I, aC, c, k int32
	var J, aD, x, aE, l, K, L, aF, aG, aH, N, d, aI, aJ, y, z int32
	var O, P, Q, R, S, n, h, T, U, i, V, W, X, Y, Z, aa int32
	var ab, ac, ad, aK, A, ae, aL, aM, aN, af, aO, ag, aP, aQ, B, o int32
	var ah, ai, aj, ak, j, al, g, t, am, an, ao, p int32
	var aR int64
	_, _ = av, aB
	C = 0
	ap = m.G0
	b = ap - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	aq = m.G1
	aR = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[256])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aR
	if l3 == C {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto a
	}
	if u == 0 {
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
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 6921
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 102944
	az = m.G15
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, s+102398, b)
	a = m.M
a:
	ao = m.G1
	Fn9710(m, ao+6904, 264, ao+2355)
	a = m.M
	p = 0
c:
	m.G0 = b + 64
	return p
j:
	k = 265
	if c == 0 {
		j = k
		goto b
	}
	J = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[257])))
	x = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[263])))
	aE = *(*int32)(unsafe.Add(a, uint32(x)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aD, x, aE)
	a = m.M
	if l == 0 {
		goto t
	}
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < K {
		d = l
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = K + 1
	d = l
k:
	aI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aJ = m.G28
	if aI == aJ {
		goto u
	}
	S = b + 60
	n = d
	h = 0
	T = -2147483648
v:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	i = Fn9722(m, n, S, T)
	a = m.M
	if h == U {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < V {
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	if W != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < X {
		goto l
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Y
	if Y != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	if i == 0 {
		goto e
	}
	Z = Fn9835(m, c, i)
	a = m.M
	if Z < 0 {
		o = i
		goto m
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto n
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		goto o
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	if Z == 0 {
		goto w
	}
	aK = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[261])))
	ae = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ae {
		g = A
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ae + 1
	aL = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[261])))
	g = aM
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if t == 0 {
		p = g
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		p = g
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		p = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	p = g
	goto c
x:
	aC = m.Env.PyObject_GetAttr(m, e, F)
	a = m.M
	c = aC
	goto j
y:
	if f == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
g:
	aw = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[260])))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+4))
	G = *(*int32)(unsafe.Add(a, uint32(ax)+72))
	if G == 0 {
		goto x
	}
	ay = m.T0[G].(func(*base.Module, int32, int32) int32)(m, e, F)
	a = m.M
	c = ay
	goto j
h:
	if l2 != 1 {
		goto s
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < E {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	e = r
	goto g
i:
	w = 0
	ar = m.G1
	as = Fn9802(m, l3, l1+l2<<2, b+56, w, b+52, l2, u, ar+6921, w)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if as < w {
		goto y
	}
	if l2 != 0 {
		e = f
		goto g
	}
	if f != 0 {
		e = f
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 6921
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 102944
	at = m.G15
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, q+102398, b+32)
	a = m.M
	goto a
r:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < D {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = D + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	goto i
b:
	al = m.G1
	Fn9710(m, al+6904, j, al+2355)
	a = m.M
	g = 0
	goto f
m:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto p
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if o == 0 {
		j = k
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aj {
		j = k
		goto b
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ak
	if ak != 0 {
		j = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	j = k
	goto b
e:
	o = 0
	goto m
t:
	L = m.Env.PyErr_Occurred(m)
	a = m.M
	if L == 0 {
		goto B
	}
	aF = m.G17
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_GivenExceptionMatches(m, L, aG)
	a = m.M
	if aH == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
B:
	N = Fn9729(m, x)
	a = m.M
	if N == 0 {
		goto e
	}
	d = N
	goto k
u:
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < O {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = O + 1
C:
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < P {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = P + 1
D:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto q
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	S = b + 56
	n = y
	h = z
	T = 1
	goto v
w:
	aN = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[262])))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(aO)+72))
	if ag == 0 {
		goto E
	}
	aP = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, e, af)
	a = m.M
	B = aP
F:
	if B != 0 {
		g = B
		goto f
	}
	j = 267
	goto b
E:
	aQ = m.Env.PyObject_GetAttr(m, e, af)
	a = m.M
	B = aQ
	goto F
}
func Fn9983(m *base.Module) int32 {
	a := m.M
	var t, b, j, c, d, u, v, w, x, y, k, e, z, A, B, C int32
	var D, l, f, E, F, G, H, I, n, o, p, h, q, i, r, s int32
	var g int32
	t = m.G0
	b = t - 16
	m.G0 = b
	j = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		g = j
		goto a
	}
	d = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	w = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[266])))
	x = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[267])))
	y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[268])))
	k = Fn9992(m, b+8, b+12, w, x, y, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[269]))) = k
	if k == 0 {
		goto b
	}
	e = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	A = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
	B = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[266])))
	C = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[271])))
	D = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[272])))
	l = Fn9992(m, b+4, b+12, B, C, D, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[273]))) = l
	if l == 0 {
		goto b
	}
	f = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
	F = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	G = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[266])))
	H = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[275])))
	I = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[276])))
	n = Fn9992(m, b, b+12, G, H, I, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[277]))) = n
	if n == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		g = 0
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	h = 0
	if p == h {
		s = h
		goto c
	}
	g = h
a:
	m.G0 = b + 16
	return g
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = s
	goto a
b:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		g = j
		goto a
	}
	i = -1
	r = q + i
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		g = i
		goto a
	}
	s = i
	goto c
}
func Fn11416(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	at = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[279])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 8879
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21592
	aw = m.G15
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+102398, b)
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
	Fn11252(m, ar+8864, 217, ar+2891)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 8879
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 21592
	aP = m.G15
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+102398, b+32)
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
	o = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[280])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[281])))
	if S < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 24 {
		goto l
	}
	T = m.G1
	U = S + -1
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[281]))) = U
	g = *(*int32)(unsafe.Add(a, uint32(T+960804+U<<2)+uint32(_consts[282])))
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
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[283])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[284])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[285])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[286])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[287])))
	p = Fn11418(m, aK, aJ+6278, aL, c, aM, aN, aO)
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
	aA = Fn11405(m, l3, G, b+56, b+72, l2, l, az+8879)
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
	av = Fn11405(m, l3, G, b+56, b+72, l2, l, au+8879)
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
	Fn11252(m, ad+8864, 217, ad+2891)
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
