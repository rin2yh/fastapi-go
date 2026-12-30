//go:build !arm64 && !amd64

package p118

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p117"
	"unsafe"
)

func Fn610(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, aj, b, ak, q, r, C, s, al, am, h, n, an, ao, ap, o int32
	var D, d, aq, E, ar, F, as, p, at, au, av, G, H, aw, c, t int32
	var I, ax, J, u, ay, az, aA, aB, j, v, K, L, aC, N, aD, aE int32
	var aF, aG, aH, O, aI, P, aJ, k, aK, Q, i, R, S, aL, T, aM int32
	var U, aN, aO, e, V, aP, aQ, aR, aS, W, X, Y, Z, aT, w, aa int32
	var aU, aV, aW, x, ab, aX, aY, aZ, y, ac, a0, a1, ad, z, A, ae int32
	var af, f, g, ag, ah, ai, l int32
	var a2 int64
	_, _ = ap, av
	B = 0
	aj = m.G0
	b = aj - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	ak = m.G1
	a2 = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a2
	if l3 == B {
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 189
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 98896
	at = m.G10
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, p+98279, b)
	a = m.M
a:
	ai = m.G1
	Fn393(m, ai+170, 777, ai+1936)
	a = m.M
	l = 0
d:
	m.G0 = b + 80
	return l
j:
	t = 0
	I = 784
	if c == t {
		ad = I
		goto k
	}
	ax = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[2])))
	if c != J {
		goto q
	}
	i = 1
c:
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
	if i == 0 {
		goto r
	}
	aL = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[4])))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aM)+72))
	if U == 0 {
		goto s
	}
	aN = m.T0[U].(func(*base.Module, int32, int32) int32)(m, d, T)
	a = m.M
	e = aN
t:
	V = 785
	if e == 0 {
		ad = V
		goto k
	}
	aP = m.G31
	if e == aP {
		goto m
	}
	aQ = m.G30
	if e == aQ {
		goto m
	}
	aR = m.G5
	if e != aR {
		goto u
	}
m:
	aS = m.G31
	X = base.B2i32(e == aS)
v:
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto n
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	if X == 0 {
		goto w
	}
	aT = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[5])))
	aa = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aa {
		f = d
		g = w
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aa + 1
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[5])))
	f = d
	g = aV
b:
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ag {
		l = g
		goto d
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	if ah != 0 {
		l = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	l = g
	goto d
x:
	aw = m.Env.PyObject_GetAttr(m, d, E)
	a = m.M
	c = aw
	goto j
y:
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
f:
	aq = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[1])))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+4))
	F = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if F == 0 {
		goto x
	}
	as = m.T0[F].(func(*base.Module, int32, int32) int32)(m, d, E)
	a = m.M
	c = as
	goto j
h:
	if l2 != 1 {
		goto p
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < D {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = D + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	d = o
	goto f
i:
	s = 0
	al = m.G1
	am = Fn529(m, l3, l1+l2<<2, b+64, s, b+76, l2, q, al+189, s)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if am < s {
		goto y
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 189
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 98896
	an = m.G10
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, n+98279, b+32)
	a = m.M
	goto a
o:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < C {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = C + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto i
g:
	Fn373(m, z)
	a = m.M
	ae = m.G1
	Fn393(m, ae+170, A, ae+1936)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if af == 0 {
		l = t
		goto d
	}
	f = af
	g = t
	goto b
k:
	z = 0
	A = ad
	goto g
q:
	u = 0
	ay = m.G5
	if c == ay {
		i = u
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aA = m.G17
	if az != aA {
		goto B
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aB != 1 {
		i = u
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+16))
	v = j & 32
	K = int32(uint32(j)>>2) & 7
	if K == 1 {
		goto C
	}
	if K != 2 {
		goto D
	}
	if v == 0 {
		goto E
	}
	if j&64 != 0 {
		goto F
	}
	L = 28
G:
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(c+L))))
	k = aC
e:
	if k != 70 {
		i = u
		goto c
	}
	i = 1
	goto c
B:
	aK = m.Env.PyObject_RichCompare(m, c, J, int32(2))
	a = m.M
	Q = Fn428(m, aK)
	a = m.M
	if Q < 0 {
		z = c
		A = I
		goto g
	}
	i = Q
	goto c
D:
	if v == 0 {
		goto H
	}
	if j&64 != 0 {
		goto I
	}
	O = 28
J:
	P = c + O
K:
	aJ = *(*int32)(unsafe.Add(a, uint32(P)))
	k = aJ
	goto e
E:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(aG))))
	k = aH
	goto e
C:
	if v == 0 {
		goto L
	}
	if j&64 != 0 {
		goto M
	}
	N = 28
N:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c+N))))
	k = aD
	goto e
F:
	L = 20
	goto G
L:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	k = aF
	goto e
M:
	N = 20
	goto N
H:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+28))
	P = aI
	goto K
I:
	O = 20
	goto J
r:
	aZ = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[3])))
	ac = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ac {
		f = d
		g = y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ac + 1
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[3])))
	f = d
	g = a1
	goto b
s:
	aO = m.Env.PyObject_GetAttr(m, d, T)
	a = m.M
	e = aO
	goto t
u:
	W = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if W < 0 {
		z = e
		A = V
		goto g
	}
	X = W
	goto v
w:
	aW = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[6])))
	ab = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ab {
		f = d
		g = x
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ab + 1
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[6])))
	f = d
	g = aY
	goto b
}
func Fn790(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, C, am, k, D, s, E, t, F, u, an, ao, v, G, w int32
	var H, l, ap, aq, ar, x, as, at, I, y, z, J, au, K, L, A int32
	var f, g, av, aw, ax, ay, N, c, O, e, P, az, aA, d, Q, R int32
	var aB, S, aC, T, aD, aE, U, n, V, W, X, Y, Z, aa, ab, B int32
	var h, ac, ad, i, ae, af, j, o, aF, aG, aH, p, ag, ah, q, ai int32
	var aj, ak, r int32
	var aI int64
	_, _ = ar, aH
	al = m.G0
	b = al - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	C = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am
	aI = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aI
	if l3 == 0 {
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
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 24710
	ap = m.G10
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, l+98279, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto e
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	ak = m.G1
	Fn393(m, ak+80420, 3941, ak+1936)
	a = m.M
	r = 0
f:
	m.G0 = b + 80
	return r
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ag {
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ah
	if ah != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 24710
	aF = m.G10
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, o+98279, b+32)
	a = m.M
	goto b
r:
	j = f + 2
	goto a
s:
	j = f + 3
	goto a
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = O + 1
t:
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	d = m.Env.PyObject_VectorcallMethod(m, aA, b+56, int32(-2147483647), P)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto k
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if d == 0 {
		goto u
	}
	aB = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[10])))
	aC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aC)+76))
	if T == 0 {
		goto v
	}
	aD = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, e, S, d)
	a = m.M
	U = aD
w:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if U < 0 {
		goto x
	}
	if 1073741823 < n {
		goto l
	}
	V = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	W = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
		h = W
		goto g
	}
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(Y))) = X + 1
	h = Y
g:
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ac {
		i = h
		goto h
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		i = h
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = h
h:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		r = i
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		r = i
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	r = i
	goto f
m:
	I = (2 - l2) & 3
	if I == 0 {
		A = l2
		goto y
	}
	y = l2
	z = b + 72 + l2<<2
	J = I
z:
	au = *(*int32)(unsafe.Add(a, uint32(z)))
	if au == 0 {
		j = y
		goto a
	}
	K = y + 1
	L = J + -1
	if L != 0 {
		y = K
		z = z + 4
		J = L
		goto z
	}
	A = K
y:
	if uint32(l2+1) < 3 {
		goto d
	}
	f = A
	g = b + 72 + A<<2
A:
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	if av == 0 {
		j = f
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aw != 0 {
		goto B
	}
	j = f + 1
	goto a
o:
	x = 0
	as = m.G1
	at = Fn529(m, l3, D, b+56, x, b+72, l2, k, as+81865, x)
	a = m.M
	if at < x {
		goto b
	}
	goto m
i:
	if l2 != 2 {
		goto q
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto d
j:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < F {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = F + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = 0
	an = m.G1
	ao = Fn529(m, l3, D, b+56, u, b+72, l2, k, an+81865, u)
	a = m.M
	if ao < u {
		goto b
	}
	if 1 < uint32(l2) {
		goto d
	}
	goto m
p:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < E {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = E + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto j
B:
	ax = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if ax == 0 {
		goto r
	}
	ay = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if ay == 0 {
		goto s
	}
	N = f + 4
	if N != 2 {
		f = N
		g = g + 16
		goto A
	}
	goto d
u:
	ab = m.G1
	Fn393(m, ab+80420, 3942, ab+1936)
	a = m.M
	B = 0
	if e == B {
		i = B
		goto h
	}
	h = B
	goto g
v:
	aE = m.Env.PyObject_SetAttr(m, e, S, d)
	a = m.M
	U = aE
	goto w
x:
	if 1073741823 < n {
		goto n
	}
	Z = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	aa = m.G1
	Fn393(m, aa+80420, 3942, aa+1936)
	a = m.M
	h = 0
	goto g
}
func Fn818(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, ak, b, al, s, t, B, u, am, an, f, o, ao, ap, aq, p int32
	var C, e, ar, D, as, E, at, q, au, av, aw, F, G, ax, g, l int32
	var ay, H, az, I, aA, aB, h, c, J, K, L, N, O, P, aC, aD int32
	var i, v, Q, R, S, aE, aF, aG, aH, aI, aJ, aK, aL, T, U, aM int32
	var j, d, V, W, aN, aO, X, Y, Z, aP, w, aa, ab, ac, ad, x int32
	var y, z, ae, k, r, af, ag, ah, n int32
	var aQ, aR, aS, ai, aj int64
	var aT float64
	_, _ = aq, aw
	A = 0
	ak = m.G0
	b = ak - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	al = m.G1
	aQ = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aQ
	if l3 == A {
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
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 2472
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 98896
	au = m.G10
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, q+98279, b)
	a = m.M
a:
	ah = m.G1
	Fn393(m, ah+2453, 4148, ah+1936)
	a = m.M
	n = 0
c:
	m.G0 = b + 80
	return n
g:
	l = 0
	if g == l {
		x = l
		y = l
		z = l
		goto h
	}
	ay = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[12])))
	az = *(*int32)(unsafe.Add(a, uint32(e)+4))
	I = *(*int32)(unsafe.Add(a, uint32(az)+72))
	if I == 0 {
		goto s
	}
	aA = m.T0[I].(func(*base.Module, int32, int32) int32)(m, e, H)
	a = m.M
	h = aA
t:
	if h != 0 {
		goto u
	}
	J = 0
v:
	x = 0
	y = J
	z = g
h:
	Fn373(m, z)
	a = m.M
	Fn373(m, y)
	a = m.M
	Fn373(m, x)
	a = m.M
	ae = m.G1
	Fn393(m, ae+2453, 4150, ae+1936)
	a = m.M
	k = l
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		n = k
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		n = k
		goto c
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ag
	if ag != 0 {
		n = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	n = k
	goto c
w:
	ax = m.Env.PyObject_GetAttr(m, e, D)
	a = m.M
	g = ax
	goto g
x:
	if f == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	if G != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
d:
	ar = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[11])))
	as = *(*int32)(unsafe.Add(a, uint32(e)+4))
	E = *(*int32)(unsafe.Add(a, uint32(as)+72))
	if E == 0 {
		goto w
	}
	at = m.T0[E].(func(*base.Module, int32, int32) int32)(m, e, D)
	a = m.M
	g = at
	goto g
e:
	if l2 != 1 {
		goto r
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < C {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = C + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	e = p
	goto d
f:
	u = 0
	am = m.G1
	an = Fn529(m, l3, l1+l2<<2, b+64, u, b+76, l2, s, am+2472, u)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if an < u {
		goto x
	}
	if l2 != 0 {
		e = f
		goto d
	}
	if f != 0 {
		e = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 2472
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 98896
	ao = m.G10
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, o+98279, b+32)
	a = m.M
	goto a
q:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < B {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = B + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto f
s:
	aB = m.Env.PyObject_GetAttr(m, e, H)
	a = m.M
	h = aB
	goto t
A:
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < K {
		goto j
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = L
	if L != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		goto k
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	if O != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aC = m.G36
	aD = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[6])))
	if P != aC {
		goto B
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if v&1 == 0 {
		goto C
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Q {
		d = i
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Q + 1
	d = i
l:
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
	aN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aO = m.G36
	if aN != aO {
		goto D
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if X <= 1073741823 {
		goto E
	}
	k = d
	goto i
u:
	c = Fn399(m, g, h, 0)
	a = m.M
	if c != 0 {
		goto A
	}
	J = h
	goto v
n:
	x = ac
	y = ad
	z = 0
	goto h
b:
	if j != 0 {
		d = j
		goto l
	}
	ac = c
	ad = 0
	goto n
F:
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if R != 0 {
		goto G
	}
	U = T
H:
	aM = m.Env.PyLong_FromLong(m, U+1)
	a = m.M
	j = aM
	goto b
B:
	aJ = m.G35
	if P != aJ {
		goto I
	}
	aT = *(*float64)(unsafe.Add(a, uint32(c)+8))
	aK = m.Env.PyFloat_FromDouble(m, base.F64_add(aT, float64(1)))
	a = m.M
	j = aK
	goto b
C:
	R = v & 2
	S = int32(uint32(v) >> 3)
	if S == 1 {
		goto F
	}
	if S != 2 {
		goto J
	}
	aR = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	aS = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	ai = aR<<30 | aS
	if R != 0 {
		goto K
	}
	aj = ai
L:
	aE = m.Env.PyLong_FromLongLong(m, aj+1)
	a = m.M
	j = aE
	goto b
J:
	aF = m.G36
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+48))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, c, i)
	a = m.M
	j = aI
	goto b
K:
	aj = 0 - ai
	goto L
I:
	aL = m.Env.PyNumber_Add(m, c, i)
	a = m.M
	j = aL
	goto b
G:
	U = 0 - T
	goto H
o:
	if 1073741823 < w {
		goto p
	}
	ab = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	k = aa
	goto i
D:
	Z = m.Env.PyNumber_Long(m, d)
	a = m.M
	if Z != 0 {
		goto M
	}
	ac = 0
	ad = d
	goto n
E:
	Y = X + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	w = Y
	aa = d
	goto o
M:
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	w = aP
	aa = Z
	goto o
}
func Fn819(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, ak, b, al, s, t, B, u, am, an, f, o, ao, ap, aq, p int32
	var C, e, ar, D, as, E, at, q, au, av, aw, F, G, ax, g, l int32
	var ay, H, az, I, aA, aB, h, c, J, K, L, N, O, P, aC, aD int32
	var i, v, Q, R, S, aE, aF, aG, aH, aI, aJ, aK, aL, T, U, aM int32
	var j, d, V, W, aN, aO, X, Y, Z, aP, w, aa, ab, ac, ad, x int32
	var y, z, ae, k, r, af, ag, ah, n int32
	var aQ, aR, aS, ai, aj int64
	var aT float64
	_, _ = aq, aw
	A = 0
	ak = m.G0
	b = ak - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	al = m.G1
	aQ = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aQ
	if l3 == A {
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
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 37173
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 98896
	au = m.G10
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, q+98279, b)
	a = m.M
a:
	ah = m.G1
	Fn393(m, ah+37154, 4152, ah+1936)
	a = m.M
	n = 0
c:
	m.G0 = b + 80
	return n
g:
	l = 0
	if g == l {
		x = l
		y = l
		z = l
		goto h
	}
	ay = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[12])))
	az = *(*int32)(unsafe.Add(a, uint32(e)+4))
	I = *(*int32)(unsafe.Add(a, uint32(az)+72))
	if I == 0 {
		goto s
	}
	aA = m.T0[I].(func(*base.Module, int32, int32) int32)(m, e, H)
	a = m.M
	h = aA
t:
	if h != 0 {
		goto u
	}
	J = 0
v:
	x = 0
	y = J
	z = g
h:
	Fn373(m, z)
	a = m.M
	Fn373(m, y)
	a = m.M
	Fn373(m, x)
	a = m.M
	ae = m.G1
	Fn393(m, ae+37154, 4154, ae+1936)
	a = m.M
	k = l
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		n = k
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		n = k
		goto c
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ag
	if ag != 0 {
		n = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	n = k
	goto c
w:
	ax = m.Env.PyObject_GetAttr(m, e, D)
	a = m.M
	g = ax
	goto g
x:
	if f == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	if G != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
d:
	ar = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[13])))
	as = *(*int32)(unsafe.Add(a, uint32(e)+4))
	E = *(*int32)(unsafe.Add(a, uint32(as)+72))
	if E == 0 {
		goto w
	}
	at = m.T0[E].(func(*base.Module, int32, int32) int32)(m, e, D)
	a = m.M
	g = at
	goto g
e:
	if l2 != 1 {
		goto r
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < C {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = C + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	e = p
	goto d
f:
	u = 0
	am = m.G1
	an = Fn529(m, l3, l1+l2<<2, b+64, u, b+76, l2, s, am+37173, u)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if an < u {
		goto x
	}
	if l2 != 0 {
		e = f
		goto d
	}
	if f != 0 {
		e = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 37173
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 98896
	ao = m.G10
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, o+98279, b+32)
	a = m.M
	goto a
q:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < B {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = B + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto f
s:
	aB = m.Env.PyObject_GetAttr(m, e, H)
	a = m.M
	h = aB
	goto t
A:
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < K {
		goto j
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = L
	if L != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		goto k
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	if O != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aC = m.G36
	aD = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[6])))
	if P != aC {
		goto B
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if v&1 == 0 {
		goto C
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Q {
		d = i
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Q + 1
	d = i
l:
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
	aN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aO = m.G36
	if aN != aO {
		goto D
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if X <= 1073741823 {
		goto E
	}
	k = d
	goto i
u:
	c = Fn399(m, g, h, 0)
	a = m.M
	if c != 0 {
		goto A
	}
	J = h
	goto v
n:
	x = ac
	y = ad
	z = 0
	goto h
b:
	if j != 0 {
		d = j
		goto l
	}
	ac = c
	ad = 0
	goto n
F:
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if R != 0 {
		goto G
	}
	U = T
H:
	aM = m.Env.PyLong_FromLong(m, U+1)
	a = m.M
	j = aM
	goto b
B:
	aJ = m.G35
	if P != aJ {
		goto I
	}
	aT = *(*float64)(unsafe.Add(a, uint32(c)+8))
	aK = m.Env.PyFloat_FromDouble(m, base.F64_add(aT, float64(1)))
	a = m.M
	j = aK
	goto b
C:
	R = v & 2
	S = int32(uint32(v) >> 3)
	if S == 1 {
		goto F
	}
	if S != 2 {
		goto J
	}
	aR = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	aS = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	ai = aR<<30 | aS
	if R != 0 {
		goto K
	}
	aj = ai
L:
	aE = m.Env.PyLong_FromLongLong(m, aj+1)
	a = m.M
	j = aE
	goto b
J:
	aF = m.G36
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+48))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, c, i)
	a = m.M
	j = aI
	goto b
K:
	aj = 0 - ai
	goto L
I:
	aL = m.Env.PyNumber_Add(m, c, i)
	a = m.M
	j = aL
	goto b
G:
	U = 0 - T
	goto H
o:
	if 1073741823 < w {
		goto p
	}
	ab = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	k = aa
	goto i
D:
	Z = m.Env.PyNumber_Long(m, d)
	a = m.M
	if Z != 0 {
		goto M
	}
	ac = 0
	ad = d
	goto n
E:
	Y = X + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	w = Y
	aa = d
	goto o
M:
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	w = aP
	aa = Z
	goto o
}
func Fn1347(m *base.Module) int32 {
	a := m.M
	var H, b, o, I, p, J, q, K, L, N, O, P, Q, f, R, r int32
	var S, s, T, U, V, W, X, Y, g, Z, t, aa, u, ab, ac, ad int32
	var ae, af, ag, h, ah, v, ai, w, aj, ak, al, am, an, ao, i, ap int32
	var x, aq, y, ar, as, at, au, av, aw, j, ax, z, ay, A, az, aA int32
	var aB, aC, aD, aE, k, aF, B, aG, C, aH, aI, aJ, aK, aL, aM, l int32
	var aN, D, aO, E, aP, aQ, aR, aS, aT, aU, n, aV, F, aW, G, aX int32
	var aY, aZ, a0, a1, a2, c, e, d int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = J, P, S, X, aa, af, ai, an, aq, av, ay, aD, aG, aL, aO, aT
	_, _ = aW, a1
	H = m.G0
	b = H - 144
	m.G0 = b
	o = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[14])))
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[15])))
	J = m.Env.PyObject_GetOptionalAttr(m, I, p, b+140)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if q != 0 {
		f = m.G1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[16]))) = q
		R = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[14])))
		r = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[17])))
		S = m.Env.PyObject_GetOptionalAttr(m, R, r, b+140)
		a = m.M
		s = *(*int32)(unsafe.Add(a, uint32(b)+140))
		if s != 0 {
			g = m.G1
			*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[18]))) = s
			Z = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[14])))
			t = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[19])))
			aa = m.Env.PyObject_GetOptionalAttr(m, Z, t, b+140)
			a = m.M
			u = *(*int32)(unsafe.Add(a, uint32(b)+140))
			if u != 0 {
				h = m.G1
				*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[20]))) = u
				ah = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[14])))
				v = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[21])))
				ai = m.Env.PyObject_GetOptionalAttr(m, ah, v, b+140)
				a = m.M
				w = *(*int32)(unsafe.Add(a, uint32(b)+140))
				if w != 0 {
					i = m.G1
					*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[22]))) = w
					ap = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[14])))
					x = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[23])))
					aq = m.Env.PyObject_GetOptionalAttr(m, ap, x, b+140)
					a = m.M
					y = *(*int32)(unsafe.Add(a, uint32(b)+140))
					if y != 0 {
						j = m.G1
						*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[24]))) = y
						ax = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[14])))
						z = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[25])))
						ay = m.Env.PyObject_GetOptionalAttr(m, ax, z, b+140)
						a = m.M
						A = *(*int32)(unsafe.Add(a, uint32(b)+140))
						if A != 0 {
							k = m.G1
							*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[26]))) = A
							aF = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[14])))
							B = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[27])))
							aG = m.Env.PyObject_GetOptionalAttr(m, aF, B, b+140)
							a = m.M
							C = *(*int32)(unsafe.Add(a, uint32(b)+140))
							if C != 0 {
								l = m.G1
								*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[28]))) = C
								aN = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[14])))
								D = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[29])))
								aO = m.Env.PyObject_GetOptionalAttr(m, aN, D, b+140)
								a = m.M
								E = *(*int32)(unsafe.Add(a, uint32(b)+140))
								if E != 0 {
									n = m.G1
									*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[30]))) = E
									aV = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[14])))
									F = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[31])))
									aW = m.Env.PyObject_GetOptionalAttr(m, aV, F, b+140)
									a = m.M
									G = *(*int32)(unsafe.Add(a, uint32(b)+140))
									if G != 0 {
										c = m.G1
										e = m.G9
										*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[32]))) = e
										*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[33]))) = e
										*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = e
										*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = e
										*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[36]))) = G
										*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[37]))) = c + 784616
										*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[38]))) = c + 784632
										*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[39]))) = c + 784460
										*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[40]))) = c + 784268
										d = 0
									} else {
										aX = m.Env.PyErr_Occurred(m)
										a = m.M
										if aX != 0 {
										} else {
											*(*int32)(unsafe.Add(a, uint32(b)+128)) = F
											aY = m.G1
											aZ = m.G15
											a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
											a1 = m.Env.PyErr_Format(m, a0, aY+73342, b+128)
											a = m.M
										}
										a2 = m.G1
										*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[36]))) = 0
										d = -1
									}
								} else {
									aP = m.Env.PyErr_Occurred(m)
									a = m.M
									if aP != 0 {
									} else {
										*(*int32)(unsafe.Add(a, uint32(b)+112)) = D
										aQ = m.G1
										aR = m.G15
										aS = *(*int32)(unsafe.Add(a, uint32(aR)))
										aT = m.Env.PyErr_Format(m, aS, aQ+73342, b+112)
										a = m.M
									}
									aU = m.G1
									*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[30]))) = 0
									d = -1
								}
							} else {
								aH = m.Env.PyErr_Occurred(m)
								a = m.M
								if aH != 0 {
								} else {
									*(*int32)(unsafe.Add(a, uint32(b)+96)) = B
									aI = m.G1
									aJ = m.G15
									aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
									aL = m.Env.PyErr_Format(m, aK, aI+73342, b+96)
									a = m.M
								}
								aM = m.G1
								*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[28]))) = 0
								d = -1
							}
						} else {
							az = m.Env.PyErr_Occurred(m)
							a = m.M
							if az != 0 {
							} else {
								*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
								aA = m.G1
								aB = m.G15
								aC = *(*int32)(unsafe.Add(a, uint32(aB)))
								aD = m.Env.PyErr_Format(m, aC, aA+73342, b+80)
								a = m.M
							}
							aE = m.G1
							*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[26]))) = 0
							d = -1
						}
					} else {
						ar = m.Env.PyErr_Occurred(m)
						a = m.M
						if ar != 0 {
						} else {
							*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
							as = m.G1
							at = m.G15
							au = *(*int32)(unsafe.Add(a, uint32(at)))
							av = m.Env.PyErr_Format(m, au, as+73342, b+64)
							a = m.M
						}
						aw = m.G1
						*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[24]))) = 0
						d = -1
					}
				} else {
					aj = m.Env.PyErr_Occurred(m)
					a = m.M
					if aj != 0 {
					} else {
						*(*int32)(unsafe.Add(a, uint32(b)+48)) = v
						ak = m.G1
						al = m.G15
						am = *(*int32)(unsafe.Add(a, uint32(al)))
						an = m.Env.PyErr_Format(m, am, ak+73342, b+48)
						a = m.M
					}
					ao = m.G1
					*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[22]))) = 0
					d = -1
				}
			} else {
				ab = m.Env.PyErr_Occurred(m)
				a = m.M
				if ab != 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(b)+32)) = t
					ac = m.G1
					ad = m.G15
					ae = *(*int32)(unsafe.Add(a, uint32(ad)))
					af = m.Env.PyErr_Format(m, ae, ac+73342, b+32)
					a = m.M
				}
				ag = m.G1
				*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[20]))) = 0
				d = -1
			}
		} else {
			T = m.Env.PyErr_Occurred(m)
			a = m.M
			if T != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
				U = m.G1
				V = m.G15
				W = *(*int32)(unsafe.Add(a, uint32(V)))
				X = m.Env.PyErr_Format(m, W, U+73342, b+16)
				a = m.M
			}
			Y = m.G1
			*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[18]))) = 0
			d = -1
		}
	} else {
		K = m.Env.PyErr_Occurred(m)
		a = m.M
		if K != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			L = m.G1
			N = m.G15
			O = *(*int32)(unsafe.Add(a, uint32(N)))
			P = m.Env.PyErr_Format(m, O, L+73342, b)
			a = m.M
		}
		Q = m.G1
		*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[16]))) = 0
		d = -1
	}
	m.G0 = b + 144
	return d
}
func Fn1584(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var au, g, av, o, k, C, aw, ax, ay, D, az, aA, E, F, p, aB int32
	var G, b, r, H, h, aC, aD, I, aE, s, J, t, K, u, L, v int32
	var N, O, aF, aG, aH, P, Q, R, S, T, U, V, q, W, X, aI int32
	var Y, w, aJ, Z, aK, aL, d, x, aa, ab, aM, aN, c, ac, y, ad int32
	var ae, af, aO, l, aP, aQ, z, aR, aS, aT, e, aU, aV, aW, aX, aY int32
	var A, ag, ah, aZ, n, ai, aj, a0, ak, a1, al, a2, am, a3, a4, an int32
	var i, f, ao, ap, aq, ar, B, a5, as, j, at int32
	_ = ay
	au = m.G0
	g = au - 16
	m.G0 = g
	av = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if av != 0 {
		at = 0
		goto q
	}
	if l2 == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if k != 0 {
		goto r
	}
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(g))) = C + 91938
	aw = m.G27
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, C+11032, g)
	a = m.M
a:
	B = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a5 == B {
		j = B
		goto b
	}
	as = m.G1
	Fn1569(m)
	a = m.M
	Fn1375(m, as+29334, 672, as+2201)
	a = m.M
	j = B
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1386(m, l0)
	a = m.M
	at = j
q:
	m.G0 = g + 16
	return at
r:
	D = *(*int32)(unsafe.Add(a, uint32(k)+4))
	az = m.G20
	if D == az {
		goto s
	}
	aA = m.G21
	if D != aA {
		goto t
	}
s:
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < E {
		F = 0
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = E + 1
	F = 0
u:
	b = k
	r = F
	H = 0
v:
	h = H
w:
	if r != 0 {
		goto x
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aD = m.G20
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aC != aD {
		goto y
	}
	if I <= h {
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+12))
	s = *(*int32)(unsafe.Add(a, uint32(aE+h<<2)))
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	if J < 1073741824 {
		u = s
		L = J
		goto i
	}
	v = s
j:
	U = v
	V = h + 1
z:
	q = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = U
	if q == 0 {
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < W {
		goto g
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = X
	if X != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	aI = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[41])))
	w = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(aJ)+72))
	if Z == 0 {
		goto A
	}
	aK = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, w, Y)
	a = m.M
	d = aK
B:
	x = 0
	if d == x {
		i = b
		f = x
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aa + 1
C:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ab
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = d
	c = m.Env.PyObject_VectorcallMethod(m, aN, g+8, int32(-2147483647), ab)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto h
	}
	y = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		ae = y
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto h
	}
	ae = ad
D:
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	if c == 0 {
		i = b
		f = x
		goto c
	}
	aO = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[43])))
	aP = m.G5
	if l != aP {
		goto E
	}
	aQ = m.G5
	if c != aQ {
		goto e
	}
	n = 1
f:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto k
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if n == 0 {
		h = V
		goto w
	}
	a0 = m.G31
	ak = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ak {
		goto F
	}
	a1 = m.G31
	*(*int32)(unsafe.Add(a, uint32(a1))) = ak + 1
F:
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	a2 = m.G31
	if 1073741823 < al {
		j = a2
		goto b
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	a3 = m.G31
	if am != 0 {
		j = a3
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	a4 = m.G31
	j = a4
	goto b
c:
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ao {
		goto l
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ap
	if ap != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	if f == 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aq {
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ar
	if ar != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
m:
	i = an
	f = 0
	goto c
t:
	p = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if p == 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(p)+4))
	G = *(*int32)(unsafe.Add(a, uint32(aB)+112))
	if G == 0 {
		an = p
		goto m
	}
	b = p
	r = G
	H = -1
	goto v
d:
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < P {
		goto n
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	if Q != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
n:
	R = m.G30
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < S {
		j = R
		goto b
	}
	T = m.G30
	*(*int32)(unsafe.Add(a, uint32(T))) = S + 1
	j = T
	goto b
x:
	N = m.T0[r].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if N != 0 {
		U = N
		V = h
		goto z
	}
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto d
	}
	aF = m.G22
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = Fn1397(m, O, aG)
	a = m.M
	if aH == 0 {
		an = b
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(u))) = L + 1
	v = u
	goto j
y:
	if I <= h {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(b+16+h<<2)))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		v = t
		goto j
	}
	u = t
	L = K
	goto i
A:
	aL = m.Env.PyObject_GetAttr(m, w, Y)
	a = m.M
	d = aL
	goto B
G:
	aZ = m.Env.PyUnicode_Equal(m, c, l)
	a = m.M
	n = base.B2i32(aZ != 0)
	goto f
e:
	e = m.Env.PyObject_RichCompare(m, c, l, int32(2))
	a = m.M
	if e != 0 {
		goto H
	}
	i = b
	f = c
	goto c
E:
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aR = m.G35
	if z == aR {
		goto e
	}
	aS = m.G36
	if z != aS {
		goto I
	}
	if c != l {
		goto e
	}
	n = 1
	goto f
I:
	aT = m.G17
	if z != aT {
		goto e
	}
	if c != l {
		goto G
	}
	n = 1
	goto f
H:
	aU = m.G31
	if e == aU {
		goto o
	}
	aV = m.G30
	if e == aV {
		goto o
	}
	aW = m.G5
	if e != aW {
		goto J
	}
o:
	aX = m.G31
	A = base.B2i32(e == aX)
K:
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		goto p
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	if ah != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	if 0 <= A {
		n = A
		goto f
	}
	i = b
	f = c
	goto c
J:
	aY = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	A = aY
	goto K
}
func Fn1616(m *base.Module) int32 {
	a := m.M
	var I, b, o, J, p, K, q, L, N, O, P, Q, R, e, S, r int32
	var T, s, U, V, W, X, Y, Z, f, aa, t, ab, u, ac, ad, ae int32
	var af, ag, ah, g, ai, v, aj, w, ak, al, am, an, ao, ap, h, aq int32
	var x, ar, y, as, at, au, av, aw, ax, i, ay, z, az, A, aA, aB int32
	var aC, aD, aE, aF, j, aG, B, aH, C, D, aI, aJ, aK, aL, aM, k int32
	var aN, E, aO, F, aP, aQ, aR, aS, aT, aU, l, aV, G, aW, H, aX int32
	var aY, aZ, a0, a1, a2, d, n, c int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = K, Q, T, Y, ab, ag, aj, ao, ar, aw, az, aE, aH, aM, aO, aT
	_, _ = aW, a1
	I = m.G0
	b = I - 144
	m.G0 = b
	o = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[44])))
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[45])))
	K = m.Env.PyObject_GetOptionalAttr(m, J, p, b+140)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if q != 0 {
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[46]))) = q
		S = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[44])))
		r = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[47])))
		T = m.Env.PyObject_GetOptionalAttr(m, S, r, b+140)
		a = m.M
		s = *(*int32)(unsafe.Add(a, uint32(b)+140))
		if s != 0 {
			f = m.G1
			*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[48]))) = s
			aa = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[44])))
			t = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[49])))
			ab = m.Env.PyObject_GetOptionalAttr(m, aa, t, b+140)
			a = m.M
			u = *(*int32)(unsafe.Add(a, uint32(b)+140))
			if u != 0 {
				g = m.G1
				*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[50]))) = u
				ai = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[44])))
				v = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[51])))
				aj = m.Env.PyObject_GetOptionalAttr(m, ai, v, b+140)
				a = m.M
				w = *(*int32)(unsafe.Add(a, uint32(b)+140))
				if w != 0 {
					h = m.G1
					*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[52]))) = w
					aq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[44])))
					x = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[53])))
					ar = m.Env.PyObject_GetOptionalAttr(m, aq, x, b+140)
					a = m.M
					y = *(*int32)(unsafe.Add(a, uint32(b)+140))
					if y != 0 {
						i = m.G1
						*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[54]))) = y
						ay = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[44])))
						z = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[55])))
						az = m.Env.PyObject_GetOptionalAttr(m, ay, z, b+140)
						a = m.M
						A = *(*int32)(unsafe.Add(a, uint32(b)+140))
						if A != 0 {
							j = m.G1
							*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[56]))) = A
							aG = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[44])))
							B = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[57])))
							aH = m.Env.PyObject_GetOptionalAttr(m, aG, B, b+140)
							a = m.M
							C = *(*int32)(unsafe.Add(a, uint32(b)+140))
							if C != 0 {
								k = m.G1
								*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[58]))) = C
								aN = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[44])))
								E = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[59])))
								aO = m.Env.PyObject_GetOptionalAttr(m, aN, E, b+140)
								a = m.M
								F = *(*int32)(unsafe.Add(a, uint32(b)+140))
								if F != 0 {
									l = m.G1
									*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[60]))) = F
									aV = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[44])))
									G = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[61])))
									aW = m.Env.PyObject_GetOptionalAttr(m, aV, G, b+140)
									a = m.M
									H = *(*int32)(unsafe.Add(a, uint32(b)+140))
									if H != 0 {
										d = m.G1
										n = m.G9
										*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[62]))) = n
										*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[63]))) = n
										*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[64]))) = n
										*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[65]))) = H
										*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[66]))) = d + 786972
										*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[67]))) = d + 786816
										*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[68]))) = d + 786616
										c = 0
									} else {
										aX = m.Env.PyErr_Occurred(m)
										a = m.M
										if aX != 0 {
										} else {
											*(*int32)(unsafe.Add(a, uint32(b)+128)) = G
											aY = m.G1
											aZ = m.G15
											a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
											a1 = m.Env.PyErr_Format(m, a0, aY+73342, b+128)
											a = m.M
										}
										a2 = m.G1
										*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[65]))) = 0
										c = -1
									}
								} else {
									aP = m.Env.PyErr_Occurred(m)
									a = m.M
									if aP != 0 {
									} else {
										*(*int32)(unsafe.Add(a, uint32(b)+112)) = E
										aQ = m.G1
										aR = m.G15
										aS = *(*int32)(unsafe.Add(a, uint32(aR)))
										aT = m.Env.PyErr_Format(m, aS, aQ+73342, b+112)
										a = m.M
									}
									aU = m.G1
									*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[60]))) = 0
									c = -1
								}
							} else {
								D = -1
								aI = m.Env.PyErr_Occurred(m)
								a = m.M
								if aI != 0 {
									c = D
								} else {
									*(*int32)(unsafe.Add(a, uint32(b)+96)) = B
									aJ = m.G1
									aK = m.G15
									aL = *(*int32)(unsafe.Add(a, uint32(aK)))
									aM = m.Env.PyErr_Format(m, aL, aJ+73342, b+96)
									a = m.M
									c = D
								}
							}
						} else {
							aA = m.Env.PyErr_Occurred(m)
							a = m.M
							if aA != 0 {
							} else {
								*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
								aB = m.G1
								aC = m.G15
								aD = *(*int32)(unsafe.Add(a, uint32(aC)))
								aE = m.Env.PyErr_Format(m, aD, aB+73342, b+80)
								a = m.M
							}
							aF = m.G1
							*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[56]))) = 0
							c = -1
						}
					} else {
						as = m.Env.PyErr_Occurred(m)
						a = m.M
						if as != 0 {
						} else {
							*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
							at = m.G1
							au = m.G15
							av = *(*int32)(unsafe.Add(a, uint32(au)))
							aw = m.Env.PyErr_Format(m, av, at+73342, b+64)
							a = m.M
						}
						ax = m.G1
						*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[54]))) = 0
						c = -1
					}
				} else {
					ak = m.Env.PyErr_Occurred(m)
					a = m.M
					if ak != 0 {
					} else {
						*(*int32)(unsafe.Add(a, uint32(b)+48)) = v
						al = m.G1
						am = m.G15
						an = *(*int32)(unsafe.Add(a, uint32(am)))
						ao = m.Env.PyErr_Format(m, an, al+73342, b+48)
						a = m.M
					}
					ap = m.G1
					*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[52]))) = 0
					c = -1
				}
			} else {
				ac = m.Env.PyErr_Occurred(m)
				a = m.M
				if ac != 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(b)+32)) = t
					ad = m.G1
					ae = m.G15
					af = *(*int32)(unsafe.Add(a, uint32(ae)))
					ag = m.Env.PyErr_Format(m, af, ad+73342, b+32)
					a = m.M
				}
				ah = m.G1
				*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[50]))) = 0
				c = -1
			}
		} else {
			U = m.Env.PyErr_Occurred(m)
			a = m.M
			if U != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
				V = m.G1
				W = m.G15
				X = *(*int32)(unsafe.Add(a, uint32(W)))
				Y = m.Env.PyErr_Format(m, X, V+73342, b+16)
				a = m.M
			}
			Z = m.G1
			*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[48]))) = 0
			c = -1
		}
	} else {
		L = m.Env.PyErr_Occurred(m)
		a = m.M
		if L != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			N = m.G1
			O = m.G15
			P = *(*int32)(unsafe.Add(a, uint32(O)))
			Q = m.Env.PyErr_Format(m, P, N+73342, b)
			a = m.M
		}
		R = m.G1
		*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[46]))) = 0
		c = -1
	}
	m.G0 = b + 144
	return c
}
func Fn2125(m *base.Module, l0 int32) {
	a := m.M
	var ar, as, at, au, av, aw, ax, b, y, z, c, A, B, d, C, D int32
	var e, E, F, f, G, H, g, I, J, h, K, L, i, N, O, j int32
	var P, Q, k, R, S, l, T, U, n, V, W, o, X, Y, p, Z int32
	var aa, q, ab, ac, r, ad, ae, s, af, ag, t, ah, ai, u, aj, ak int32
	var v, al, am, w, an, ao, ay, ap, x, az, aq, aA int32
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+196))
	if as == 0 {
		goto a
	}
	at = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if at != 0 {
		goto a
	}
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+24))
	if aw != au+1014 {
		goto a
	}
	ax = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if ax != 0 {
		goto w
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < y {
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	if z != 0 {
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
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		goto c
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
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
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		goto d
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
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
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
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
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < G {
		goto f
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	if H != 0 {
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
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto g
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	if J != 0 {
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
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < K {
		goto h
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	if L != 0 {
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
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		goto i
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	if O != 0 {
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
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < P {
		goto j
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Q
	if Q != 0 {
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
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = S
	if S != 0 {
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
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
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
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < V {
		goto m
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = W
	if W != 0 {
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
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		goto n
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Y
	if Y != 0 {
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
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Z {
		goto o
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aa
	if aa != 0 {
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
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ab {
		goto p
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ac
	if ac != 0 {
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
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ad {
		goto q
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ae
	if ae != 0 {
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
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < af {
		goto r
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ag
	if ag != 0 {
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
	ah = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ah {
		goto s
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ai
	if ai != 0 {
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
	aj = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aj {
		goto t
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ak
	if ak != 0 {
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
	al = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < al {
		goto u
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = am
	if am != 0 {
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
	an = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < an {
		goto v
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ao
	if ao != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	ay = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[69])))
	if 7 < x {
		goto x
	}
	az = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	if az != 92 {
		goto x
	}
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[69]))) = x + 1
	*(*int32)(unsafe.Add(a, uint32(aq+787972+x<<2)+uint32(_consts[70]))) = l0
	return
w:
	return
x:
	aA = *(*int32)(unsafe.Add(a, uint32(ap)+160))
	m.T0[aA].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto w
}
func Fn2319(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aM, e, b, aN, aO, aP, aQ, aR, g, O, aS, aT, aU, q, aV, aW int32
	var P, Q, r, aX, R, s, B, S, T, aY, h, C, f, aZ, U, a0 int32
	var D, V, E, W, X, F, G, Y, j, H, Z, aa, a1, a2, a3, k int32
	var ab, ac, ad, ae, af, ag, l, ah, ai, t, aj, ak, al, a4, I, a5 int32
	var o, am, an, a6, a7, a8, ao, c, a9, ap, ba, aq, bb, bc, d, ar int32
	var as, bd, be, J, K, at, au, av, aw, ax, p, n, ay, bf, az, aA int32
	var aB, aC, aD, aE, u, aF, aG, v, w, x, y, z, aH, aI, i, aJ int32
	var aK, L, bg, aL, A, N int32
	_ = aU
	aM = m.G0
	e = aM - 16
	m.G0 = e
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aN {
	case 0:
		goto v
	case 1:
		goto w
	default:
		N = 0
	}
k:
	m.G0 = e + 16
	return N
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1986(m, l0)
	a = m.M
	N = A
	goto k
a:
	L = 0
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bg == L {
		A = L
		goto b
	}
	aL = m.G1
	Fn2290(m)
	a = m.M
	Fn1958(m, aL+29334, 336, aL+1003)
	a = m.M
	A = L
	goto b
c:
	if i == 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aJ {
		goto a
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aK
	if aK != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
l:
	aH = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aH {
		i = y
		goto c
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aI
	if aI != 0 {
		i = y
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	i = y
	goto c
f:
	if x == 0 {
		i = w
		goto c
	}
	y = w
	z = x
	goto l
d:
	w = 0
	x = v
	goto f
m:
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ah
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
	a4 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[71])))
	I = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[72])))
	a5 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, a4, I, a5)
	a = m.M
	if o == 0 {
		goto x
	}
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < am {
		c = o
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = am + 1
	c = o
n:
	a9 = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[73])))
	ba = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(ba)+72))
	if aq == 0 {
		goto y
	}
	bb = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, c, ap)
	a = m.M
	d = bb
z:
	if d == 0 {
		w = c
		x = l
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto o
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	bd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	be = m.G43
	if bd == be {
		goto A
	}
	ax = e + 12
	p = d
	n = 0
	ay = -2147483647
B:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = n
	bf = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bf
	az = 0
	aA = Fn1968(m, p, ax, ay, az)
	a = m.M
	if n == az {
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aB {
		goto h
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aC
	if aC != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
h:
	aD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aD {
		goto p
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aE
	if aE != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	if aA == 0 {
		v = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ag
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if u == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aF {
		goto i
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aG
	if aG != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	N = aA
	goto k
e:
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ab {
		goto q
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ac
	if ac != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	ad = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ae {
		A = ad
		goto b
	}
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(af))) = ae + 1
	A = af
	goto b
r:
	Z = m.T0[H].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if Z != 0 {
		ag = Y
		l = j
		ah = Z
		ai = H
		goto m
	}
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		k = j
		goto e
	}
	a1 = m.G22
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = Fn2008(m, aa, a2)
	a = m.M
	if a3 == 0 {
		v = j
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	k = j
	goto e
j:
	aZ = m.G20
	U = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if C != aZ {
		goto C
	}
	if U <= h {
		k = f
		goto e
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	D = *(*int32)(unsafe.Add(a, uint32(a0+h<<2)))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if V < 1073741824 {
		X = V
		F = D
		goto s
	}
	G = D
t:
	ag = h + 1
	l = f
	ah = G
	ai = 0
	goto m
w:
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B
	if l2 == B {
		w = B
		x = s
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+20))
	T = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if T != 0 {
		Y = S
		j = s
		H = T
		goto r
	}
	aY = *(*int32)(unsafe.Add(a, uint32(s)+4))
	h = S
	C = aY
	f = s
	goto j
v:
	aO = m.G5
	if l2 == aO {
		goto D
	}
	if l2 == 0 {
		goto a
	}
	aP = m.G1
	aQ = m.G10
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	m.Env.PyErr_SetString(m, aR, aP+30419)
	a = m.M
	goto a
D:
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g == 0 {
		O = m.G1
		*(*int32)(unsafe.Add(a, uint32(e))) = O + 91938
		aS = m.G27
		aT = *(*int32)(unsafe.Add(a, uint32(aS)))
		aU = m.Env.PyErr_Format(m, aT, O+11032, e)
		a = m.M
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aV = m.G20
	if q == aV {
		goto E
	}
	aW = m.G21
	if q != aW {
		goto F
	}
E:
	P = 0
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Q {
		h = P
		C = q
		f = g
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	h = P
	C = q
	f = g
	goto j
F:
	r = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if r == 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(r)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aX)+112))
	if R != 0 {
		Y = -1
		j = r
		H = R
		goto r
	}
	y = 0
	z = r
	goto l
s:
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
	G = F
	goto t
C:
	if U <= h {
		k = f
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(f+h<<2+16)))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		G = E
		goto t
	}
	X = W
	F = E
	goto s
x:
	an = m.Env.PyErr_Occurred(m)
	a = m.M
	if an == 0 {
		goto G
	}
	a6 = m.G11
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_GivenExceptionMatches(m, an, a7)
	a = m.M
	if a8 == 0 {
		v = l
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
G:
	ao = Fn1978(m, I)
	a = m.M
	if ao == 0 {
		v = l
		goto d
	}
	c = ao
	goto n
y:
	bc = m.Env.PyObject_GetAttr(m, c, ap)
	a = m.M
	d = bc
	goto z
A:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	K = *(*int32)(unsafe.Add(a, uint32(d)+12))
	at = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < at {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = at + 1
H:
	au = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < au {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = au + 1
I:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		goto u
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	ax = e + 8
	p = J
	n = K
	ay = 2
	goto B
}
func Fn2332(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, an, b, ao, v, w, B, x, ap, aq, e, p, ar, as, at, q int32
	var C, r, D, au, y, av, j, E, s, aw, ax, ay, F, G, H, az int32
	var aA, aB, I, c, aC, J, aD, K, aE, aF, d, t, L, aG, aH, h int32
	var f, N, O, P, Q, aI, R, z, aJ, S, g, k, l, T, U, V int32
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, i, ag, ah, ai, aj, n int32
	var u, ak, al, am, o int32
	var aK int64
	_, _ = at, ay
	A = 0
	an = m.G0
	b = an - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	ao = m.G1
	aK = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aK
	if l3 == A {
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
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 61959
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 98896
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, s+98279, b)
	a = m.M
b:
	am = m.G1
	Fn1958(m, am+61925, 461, am+1003)
	a = m.M
	o = 0
c:
	m.G0 = b + 64
	return o
j:
	u = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if u == 0 {
		o = n
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ak {
		o = n
		goto c
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = al
	if al != 0 {
		o = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	o = n
	goto c
a:
	aj = m.G1
	Fn1958(m, aj+61925, 463, aj+1003)
	a = m.M
	n = 0
	goto j
e:
	aC = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[76])))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aD)+72))
	if K == 0 {
		goto r
	}
	aE = m.T0[K].(func(*base.Module, int32, int32) int32)(m, c, J)
	a = m.M
	d = aE
s:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto t
	}
	if 1073741823 < t {
		goto k
	}
	L = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aH = m.G43
	if aG != aH {
		goto u
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = N + 1
v:
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < O {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = O + 1
w:
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		goto l
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	aI = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[77])))
	if R == 0 {
		goto x
	}
	g = R
	k = h
	l = f
	T = b + 56
	U = 1
y:
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = V + 1
z:
	W = m.Env.PyObject_Vectorcall(m, k, T, U, g)
	a = m.M
	if l == 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto f
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
f:
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Z {
		goto m
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	if aa != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ab {
		goto n
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ac
	if ac != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	if W == 0 {
		goto a
	}
	n = W
	goto j
A:
	H = m.Env.PyErr_Occurred(m)
	a = m.M
	if H == 0 {
		goto B
	}
	az = m.G11
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_GivenExceptionMatches(m, H, aA)
	a = m.M
	if aB == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
B:
	I = Fn1978(m, y)
	a = m.M
	if I == 0 {
		goto a
	}
	c = I
	goto e
C:
	if e == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		goto b
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
g:
	D = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[71])))
	y = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[75])))
	av = *(*int32)(unsafe.Add(a, uint32(y)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, au, y, av)
	a = m.M
	if j == 0 {
		goto A
	}
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < E {
		c = j
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = E + 1
	c = j
	goto e
h:
	if l2 != 1 {
		goto q
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	r = q
	goto g
i:
	x = 0
	ap = m.G1
	aq = Fn2256(m, l3, l1+l2<<2, b+56, x, b+52, l2, v, ap+61959, x)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aq < x {
		goto C
	}
	if l2 != 0 {
		r = e
		goto g
	}
	if e != 0 {
		r = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 61959
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 98896
	ar = m.G10
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, p+98279, b+32)
	a = m.M
	goto b
p:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < B {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = B + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	goto i
r:
	aF = m.Env.PyObject_GetAttr(m, c, J)
	a = m.M
	d = aF
	goto s
o:
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	goto a
d:
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	if ah != 0 {
		goto a
	}
	ai = i
	goto o
F:
	i = d
	goto d
t:
	if 1073741823 < t {
		goto a
	}
	af = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af == 0 {
		ai = c
		goto o
	}
	goto a
x:
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		i = h
		goto d
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	if ae != 0 {
		i = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = h
	goto d
u:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	aJ = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[77])))
	if S == z {
		goto F
	}
	g = S
	k = d
	l = z
	T = b + 60
	U = -2147483648
	goto y
}
func Fn2362(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aq, b, B, ar, t, u, C, v, D, w, as, at, E, au, F, av int32
	var G, x, aw, j, ax, ay, az, k, H, I, l, J, y, z, K, aA int32
	var L, aB, N, e, O, n, A, P, aC, Q, R, o, aD, f, aE, S int32
	var T, U, aF, aG, aH, p, V, W, X, aI, Y, Z, aa, ab, c, ac int32
	var ad, aJ, g, aK, aL, aM, aN, aO, q, ae, af, h, ag, ah, ai, aj int32
	var ak, al, d, r, am, an, s, ao, ap, i int32
	var aP int64
	_, _, _, _ = az, aD, aE, aH
	aq = m.G0
	b = aq - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	B = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar
	aP = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aP
	if l3 == 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto e
	}
	if t == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 29727
	aE = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto r
	}
	S = f + 5792
s:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	if l2 < 1 {
		goto t
	}
	T = 2
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = T
	if l2 < 1 {
		goto v
	}
	U = f + 24710
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U
	aF = m.G10
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, f+98279, b)
	a = m.M
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < V {
		goto f
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = W
	if W != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	X = m.G1
	Fn1958(m, X+29693, 600, X+1003)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
a:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		goto g
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	if an != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		i = d
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ao {
		i = d
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ap
	if ap != 0 {
		i = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	i = d
	goto c
l:
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	d = al
	goto a
h:
	ag = m.G1
	Fn1958(m, ag+29693, 600, ag+1003)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ah {
		d = 0
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ai
	aj = 0
	if ai != 0 {
		d = aj
		goto a
	}
	ak = h
	al = aj
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
	ac = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ac {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ac + 1
x:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ad + 1
y:
	aJ = m.G2
	g = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[82])))
	aL = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[83])))
	aM = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[84])))
	aN = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[85])))
	aO = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[86])))
	q = Fn2282(m, aK, aJ+1064, aL, c, aM, aN, aO)
	a = m.M
	if q == 0 {
		h = c
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		d = q
		goto a
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af == 0 {
		ak = c
		al = q
		goto l
	}
	d = q
	goto a
n:
	aI = *(*int32)(unsafe.Add(a, uint32(n)+152))
	Y = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if Y != 0 {
		c = Y
		goto m
	}
	Z = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aa {
		h = Z
		goto h
	}
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa + 1
	h = ab
	goto h
d:
	O = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[80])))
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[81])))
	if P < 1 {
		goto n
	}
	aC = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aC != 68 {
		goto n
	}
	Q = m.G1
	R = P + -1
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[81]))) = R
	o = *(*int32)(unsafe.Add(a, uint32(Q+787972+R<<2)+uint32(_consts[87])))
	base.MemoryFill(m, o, int32(0), int32(68))
	aD = m.Env.PyObject_Init(m, o, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, o)
	a = m.M
	c = o
	goto m
i:
	switch l2 + -1 {
	case 0:
		y = 0
		goto o
	case 1:
		goto z
	default:
		goto q
	}
e:
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if k == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < H {
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = I
	if I != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
j:
	w = 0
	as = m.G1
	at = Fn2256(m, l3, l1+l2<<2, b+56, w, b+72, l2, t, as+29727, w)
	a = m.M
	if at < w {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E != 0 {
		x = E
		goto A
	}
	au = m.G5
	F = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < F {
		goto B
	}
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = F + 1
B:
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	x = G
A:
	if l2 != 0 {
		e = x
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aw != 0 {
		e = x
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 29727
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 98896
	ax = m.G10
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, j+98279, b+32)
	a = m.M
	goto e
k:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < D {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = D + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	goto j
p:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto k
o:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	if y != 0 {
		e = y
		goto d
	}
	aA = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < L {
		goto F
	}
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(aB))) = L + 1
F:
	N = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	e = N
	goto d
z:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < J {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = J + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	y = l
	goto o
r:
	S = f + 6863
	goto s
t:
	T = 1
	goto u
v:
	U = f + 98896
	goto w
}
func Fn2635(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	if 1073741823 < a {
	} else {
		*(*int32)(unsafe.Add(b, uint32(l0))) = a + 1
	}
	return l0
}
func Fn3259(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, aj, b, ak, t, u, x, al, am, f, n, an, ao, ap, o, y int32
	var d, aq, z, ar, A, as, p, at, au, av, B, C, aw, c, h, D int32
	var ax, ay, i, v, E, F, G, az, aA, aB, aC, aD, aE, aF, aG, H int32
	var I, aH, j, e, J, K, aI, L, aJ, N, aK, aL, O, q, P, Q int32
	var R, aM, aN, r, S, T, U, V, W, X, Y, Z, aa, ab, ac, g int32
	var ad, k, s, ae, af, ag, l int32
	var aO, aP, aQ, ah, ai int64
	var aR float64
	_, _ = ap, av
	w = 0
	aj = m.G0
	b = aj - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	ak = m.G1
	aO = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	if l3 == w {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto a
	}
	if t == 0 {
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 61755
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 98896
	at = m.G10
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, p+98279, b)
	a = m.M
a:
	ag = m.G1
	Fn3033(m, ag+61731, 428, ag+1449)
	a = m.M
	l = 0
d:
	m.G0 = b + 64
	return l
h:
	h = 434
	if c == 0 {
		g = h
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = m.G36
	ay = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[90])))
	if D != ax {
		goto r
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if v&1 == 0 {
		goto s
	}
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < E {
		e = i
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = E + 1
	e = i
i:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto j
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	aI = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[89])))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aJ)+76))
	if N == 0 {
		goto t
	}
	aK = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, d, L, e)
	a = m.M
	O = aK
u:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if O < 0 {
		goto v
	}
	if 1073741823 < q {
		goto k
	}
	P = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Q + 1
w:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	r = m.Env.PyObject_VectorcallMethod(m, aN, b+56, int32(-2147483647), R)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		goto l
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	if r != 0 {
		goto x
	}
	g = 435
b:
	ad = m.G1
	Fn3033(m, ad+61731, g, ad+1449)
	a = m.M
	k = 0
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if s == 0 {
		l = k
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ae {
		l = k
		goto d
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = af
	if af != 0 {
		l = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	l = k
	goto d
y:
	aw = m.Env.PyObject_GetAttr(m, d, z)
	a = m.M
	c = aw
	goto h
z:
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
e:
	aq = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[89])))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+4))
	A = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if A == 0 {
		goto y
	}
	as = m.T0[A].(func(*base.Module, int32, int32) int32)(m, d, z)
	a = m.M
	c = as
	goto h
f:
	if l2 != 1 {
		goto q
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < y {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = y + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	d = o
	goto e
g:
	al = m.G1
	am = Fn3205(m, l3, l1+l2<<2, b+56, b+52, l2, t, al+61755)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if am < 0 {
		goto z
	}
	if l2 != 0 {
		d = f
		goto e
	}
	if f != 0 {
		d = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 61755
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 98896
	an = m.G10
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, n+98279, b+32)
	a = m.M
	goto a
p:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < x {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = x + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	goto g
n:
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	g = h
	goto b
v:
	if 1073741823 < q {
		g = h
		goto b
	}
	ab = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	if ab != 0 {
		g = h
		goto b
	}
	ac = e
	goto n
C:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		g = h
		goto b
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa == 0 {
		ac = c
		goto n
	}
	g = h
	goto b
c:
	if j == 0 {
		goto C
	}
	e = j
	goto i
D:
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if F != 0 {
		goto E
	}
	I = H
F:
	aH = m.Env.PyLong_FromLong(m, I+1)
	a = m.M
	j = aH
	goto c
r:
	aE = m.G35
	if D != aE {
		goto G
	}
	aR = *(*float64)(unsafe.Add(a, uint32(c)+8))
	aF = m.Env.PyFloat_FromDouble(m, base.F64_add(aR, float64(1)))
	a = m.M
	j = aF
	goto c
s:
	F = v & 2
	G = int32(uint32(v) >> 3)
	if G == 1 {
		goto D
	}
	if G != 2 {
		goto H
	}
	aP = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	aQ = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	ah = aP<<30 | aQ
	if F != 0 {
		goto I
	}
	ai = ah
J:
	az = m.Env.PyLong_FromLongLong(m, ai+1)
	a = m.M
	j = az
	goto c
H:
	aA = m.G36
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+48))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, c, i)
	a = m.M
	j = aD
	goto c
I:
	ai = 0 - ah
	goto J
G:
	aG = m.Env.PyNumber_InPlaceAdd(m, c, i)
	a = m.M
	j = aG
	goto c
E:
	I = 0 - H
	goto F
t:
	aL = m.Env.PyObject_SetAttr(m, d, L, e)
	a = m.M
	O = aL
	goto u
x:
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < U {
		goto o
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = V
	if V != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
o:
	W = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
		k = W
		goto m
	}
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(Y))) = X + 1
	k = Y
	goto m
}
func Fn3583(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, b, z, ai, k, A, s, B, t, C, aj, ak, u, D, v, E int32
	var l, al, am, an, ao, ap, F, w, x, G, aq, H, I, y, e, f int32
	var ar, as, at, au, J, av, K, d, g, aw, L, ax, ay, c, az, aA int32
	var N, n, O, aB, aC, aD, P, o, Q, R, aE, S, T, U, V, W int32
	var X, h, Y, Z, aa, ab, i, p, aF, aG, aH, q, ac, ad, r, ae int32
	var af, ag, j int32
	var aI int64
	_, _ = an, aH
	ah = m.G0
	b = ah - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	z = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	aI = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aI
	if l3 == 0 {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto i
	}
	A = l1 + l2<<2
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 5382
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 24710
	al = m.G10
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+98279, b)
	a = m.M
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ae {
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = af
	if af != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	ag = m.G1
	Fn3470(m, ag+5361, 66, ag+1529)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ac {
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ad
	if ad != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 5382
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 24710
	aF = m.G10
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, p+98279, b+32)
	a = m.M
	goto b
s:
	i = e + 2
	goto a
t:
	i = e + 3
	goto a
e:
	av = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[94])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	L = *(*int32)(unsafe.Add(a, uint32(aw)+72))
	if L == 0 {
		goto u
	}
	ax = m.T0[L].(func(*base.Module, int32, int32) int32)(m, g, K)
	a = m.M
	c = ax
v:
	if c == 0 {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aA = m.G20
	if az != aA {
		goto w
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if N <= n {
		goto k
	}
	if n <= N>>1 {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = O + 1
x:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n + 1
	aB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(aB+n<<2))) = d
f:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		h = V
		goto m
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	h = X
m:
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Y {
		goto n
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	if Z != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if d == 0 {
		j = h
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		j = h
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = h
	goto d
o:
	F = (2 - l2) & 3
	if F == 0 {
		y = l2
		goto y
	}
	w = l2
	x = b + 72 + l2<<2
	G = F
z:
	aq = *(*int32)(unsafe.Add(a, uint32(x)))
	if aq == 0 {
		i = w
		goto a
	}
	H = w + 1
	I = G + -1
	if I != 0 {
		w = H
		x = x + 4
		G = I
		goto z
	}
	y = H
y:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = y
	f = b + 72 + y<<2
A:
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if ar == 0 {
		i = e
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if as != 0 {
		goto B
	}
	i = e + 1
	goto a
p:
	ao = m.G1
	ap = Fn3576(m, l3, A, b+56, b+72, l2, k, ao+5382)
	a = m.M
	if ap < 0 {
		goto b
	}
	goto o
i:
	if l2 != 2 {
		goto r
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < E {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = E + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto e
j:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	aj = m.G1
	ak = Fn3576(m, l3, A, b+56, b+72, l2, k, aj+5382)
	a = m.M
	if ak < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto o
q:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto j
B:
	at = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if at == 0 {
		goto s
	}
	au = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if au == 0 {
		goto t
	}
	J = e + 4
	if J != 2 {
		e = J
		f = f + 16
		goto A
	}
	goto e
u:
	ay = m.Env.PyObject_GetAttr(m, g, K)
	a = m.M
	c = ay
	goto v
h:
	Fn3447(m, c)
	a = m.M
	S = m.G1
	Fn3470(m, S+5361, 67, S+1529)
	a = m.M
	h = 0
	goto m
k:
	aE = m.Env.PyList_Append(m, c, d)
	a = m.M
	if 0 <= aE {
		goto f
	}
	goto h
w:
	aC = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	P = 0
	o = m.Env.PyObject_VectorcallMethod(m, aD, b+56, int32(-2147483646), P)
	a = m.M
	if o == P {
		goto h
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
	goto f
}
func Fn3625(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, b, z, ai, k, A, s, B, t, C, aj, ak, u, D, v, E int32
	var l, al, am, an, ao, ap, F, w, x, G, aq, H, I, y, e, f int32
	var ar, as, at, au, J, av, K, d, g, aw, L, ax, ay, c, az, aA int32
	var N, n, O, aB, aC, aD, P, o, Q, R, aE, S, T, U, V, W int32
	var X, h, Y, Z, aa, ab, i, p, aF, aG, aH, q, ac, ad, r, ae int32
	var af, ag, j int32
	var aI int64
	_, _ = an, aH
	ah = m.G0
	b = ah - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	z = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	aI = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aI
	if l3 == 0 {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto i
	}
	A = l1 + l2<<2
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 5382
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 24710
	al = m.G10
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+98279, b)
	a = m.M
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ae {
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = af
	if af != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	ag = m.G1
	Fn3470(m, ag+5331, 305, ag+1529)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ac {
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ad
	if ad != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 5382
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 24710
	aF = m.G10
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, p+98279, b+32)
	a = m.M
	goto b
s:
	i = e + 2
	goto a
t:
	i = e + 3
	goto a
e:
	av = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[94])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	L = *(*int32)(unsafe.Add(a, uint32(aw)+72))
	if L == 0 {
		goto u
	}
	ax = m.T0[L].(func(*base.Module, int32, int32) int32)(m, g, K)
	a = m.M
	c = ax
v:
	if c == 0 {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aA = m.G20
	if az != aA {
		goto w
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if N <= n {
		goto k
	}
	if n <= N>>1 {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = O + 1
x:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n + 1
	aB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(aB+n<<2))) = d
f:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		h = V
		goto m
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	h = X
m:
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Y {
		goto n
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	if Z != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if d == 0 {
		j = h
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		j = h
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = h
	goto d
o:
	F = (2 - l2) & 3
	if F == 0 {
		y = l2
		goto y
	}
	w = l2
	x = b + 72 + l2<<2
	G = F
z:
	aq = *(*int32)(unsafe.Add(a, uint32(x)))
	if aq == 0 {
		i = w
		goto a
	}
	H = w + 1
	I = G + -1
	if I != 0 {
		w = H
		x = x + 4
		G = I
		goto z
	}
	y = H
y:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = y
	f = b + 72 + y<<2
A:
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if ar == 0 {
		i = e
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if as != 0 {
		goto B
	}
	i = e + 1
	goto a
p:
	ao = m.G1
	ap = Fn3576(m, l3, A, b+56, b+72, l2, k, ao+5382)
	a = m.M
	if ap < 0 {
		goto b
	}
	goto o
i:
	if l2 != 2 {
		goto r
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < E {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = E + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto e
j:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	aj = m.G1
	ak = Fn3576(m, l3, A, b+56, b+72, l2, k, aj+5382)
	a = m.M
	if ak < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto o
q:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto j
B:
	at = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if at == 0 {
		goto s
	}
	au = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if au == 0 {
		goto t
	}
	J = e + 4
	if J != 2 {
		e = J
		f = f + 16
		goto A
	}
	goto e
u:
	ay = m.Env.PyObject_GetAttr(m, g, K)
	a = m.M
	c = ay
	goto v
h:
	Fn3447(m, c)
	a = m.M
	S = m.G1
	Fn3470(m, S+5331, 306, S+1529)
	a = m.M
	h = 0
	goto m
k:
	aE = m.Env.PyList_Append(m, c, d)
	a = m.M
	if 0 <= aE {
		goto f
	}
	goto h
w:
	aC = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	P = 0
	o = m.Env.PyObject_VectorcallMethod(m, aD, b+56, int32(-2147483646), P)
	a = m.M
	if o == P {
		goto h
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
	goto f
}
func Fn3638(m *base.Module) int32 {
	a := m.M
	var O, b, t, c, k, P, Q, R, S, T, u, v, q, U, V, W int32
	var X, w, g, Y, Z, aa, ab, ac, ad, ae, x, l, af, ag, ah, ai int32
	var aj, y, h, ak, al, am, an, ao, ap, z, j, aq, ar, as, at, au int32
	var av, A, n, aw, ax, ay, az, aA, B, d, aB, aC, aD, C, aE, aF int32
	var aG, aH, aI, aJ, aK, D, o, aL, aM, aN, aO, aP, E, e, aQ, aR int32
	var aS, aT, aU, aV, aW, aX, F, f, aY, aZ, a0, a1, a2, a3, a4, a5 int32
	var G, i, a6, a7, a8, a9, ba, bb, bc, H, I, J, r, K, s, L int32
	var N, p int32
	var bd int64
	O = m.G0
	b = O - 80
	m.G0 = b
	t = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		p = t
		goto b
	}
	k = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[98])))
	S = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[99])))
	T = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[100])))
	u = Fn3650(m, b+44, b+48, R, S, T, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[101]))) = u
	if u == 0 {
		goto a
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v
	q = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = U
	V = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[98])))
	W = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[103])))
	X = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[104])))
	w = Fn3650(m, b+40, b+48, V, W, X, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[105]))) = w
	if w == v {
		goto a
	}
	g = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[98])))
	ad = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[110])))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[111])))
	x = Fn3650(m, b+36, b+48, ac, ad, ae, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[112]))) = x
	if x == 0 {
		goto a
	}
	l = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[98])))
	ai = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[114])))
	aj = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[115])))
	y = Fn3650(m, b+32, b+48, ah, ai, aj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[116]))) = y
	if y == 0 {
		goto a
	}
	h = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ak
	bd = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = bd
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = am
	an = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[98])))
	ao = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[120])))
	ap = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[121])))
	z = Fn3650(m, b+28, b+48, an, ao, ap, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[122]))) = z
	if z == 0 {
		goto a
	}
	j = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = as
	at = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[98])))
	au = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[125])))
	av = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[126])))
	A = Fn3650(m, b+24, b+48, at, au, av, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[127]))) = A
	if A == 0 {
		goto a
	}
	n = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[98])))
	az = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[129])))
	aA = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[130])))
	B = Fn3650(m, b+20, b+48, ay, az, aA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[131]))) = B
	if B == 0 {
		goto a
	}
	d = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aD
	C = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	aE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[98])))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[137])))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[138])))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aK
	D = Fn3650(m, b+16, b+48, aH, aI, aJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[140]))) = D
	if D == 0 {
		goto a
	}
	o = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[98])))
	aO = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[142])))
	aP = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[143])))
	E = Fn3650(m, b+12, b+48, aN, aO, aP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[144]))) = E
	if E == 0 {
		goto a
	}
	e = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[98])))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[149])))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[150])))
	F = Fn3650(m, b+8, b+48, aV, aW, aX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[151]))) = F
	if F == 0 {
		goto a
	}
	f = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[98])))
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[137])))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[155])))
	G = Fn3650(m, b+4, b+48, a3, a4, a5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[156]))) = G
	if G == 0 {
		goto a
	}
	i = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[98])))
	bb = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[159])))
	bc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[160])))
	H = Fn3650(m, b, b+48, ba, bb, bc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[161]))) = H
	if H == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		p = 0
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	r = 0
	if J == r {
		N = r
		goto c
	}
	p = r
b:
	m.G0 = b + 80
	return p
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	p = N
	goto b
a:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		p = t
		goto b
	}
	s = -1
	L = K + s
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		p = s
		goto b
	}
	N = s
	goto c
}
func Fn3757(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, Z, d, aa, ab, ac, s, ad, ae, af, ag, b, n, ah, ai, aj int32
	var ak, al, am, t, u, an, v, w, x, y, ao, ap, aq, ar, z, as int32
	var at, j, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, A int32
	var e, aH, o, aI, aJ, aK, aL, aM, p, B, C, aN, aO, aP, aQ, aR int32
	var aS, q, D, E, c, aT, F, aU, aV, aW, aX, aY, aZ, G, H, a0 int32
	var I, J, h, K, L, a1, N, a2, O, P, Q, R, a3, a4, k, S int32
	var T, U, g, i, l, V, W, f, a5, X, a6, Y int32
	_, _ = aG, aM
	r = 0
	Z = m.G0
	d = Z - 32
	m.G0 = d
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = r
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ab {
	case 0:
		goto p
	case 1:
		goto q
	default:
		Y = r
	}
r:
	m.G0 = d + 32
	return Y
h:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	Y = a6
	goto r
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn3660(m, l0)
	a = m.M
	goto h
a:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a5 == 0 {
		goto d
	}
	X = m.G1
	Fn3762(m)
	a = m.M
	Fn3649(m, X+67192, f, X+1173)
	a = m.M
	goto d
i:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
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
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto h
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = i
	goto i
b:
	if g == 1 {
		goto i
	}
	if g == 0 {
		goto d
	}
	f = 100
	goto a
j:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = U
	goto b
s:
	a3 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	a4 = Fn3680(m, a3, d+24)
	a = m.M
	if a4 != 0 {
		goto t
	}
	k = 0
u:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		g = k
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		g = k
		goto b
	}
	U = k
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = Q
	i = R
	goto c
g:
	aT = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[162])))
	if F != aU {
		goto v
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aV == 0 {
		goto w
	}
	aW = m.G1
	aX = m.G6
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	m.Env.PyErr_SetString(m, aY, aW+2995)
	a = m.M
	h = -1
l:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		g = h
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L == 0 {
		U = h
		goto j
	}
	g = h
	goto b
e:
	if e != 0 {
		goto x
	}
	Fn3761(m, b)
	a = m.M
	f = 100
	goto a
q:
	if l2 != 0 {
		goto y
	}
	f = 100
	goto a
p:
	ac = m.G5
	if l2 == ac {
		goto z
	}
	s = 99
	if l2 == 0 {
		f = s
		goto a
	}
	ad = m.G1
	ae = m.G10
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+64609)
	a = m.M
	f = s
	goto a
z:
	ag = m.G1
	b = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[162])))
	if n != ah {
		goto A
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ai == 0 {
		goto B
	}
	aj = m.G1
	ak = m.G6
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	m.Env.PyErr_SetString(m, al, aj+2995)
	a = m.M
	f = 100
	goto a
A:
	x = *(*int32)(unsafe.Add(a, uint32(n)+40))
	if x == 0 {
		goto m
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y == 0 {
		goto m
	}
	ao = m.T0[y].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	e = ao
	goto e
B:
	am = m.G5
	t = Fn3665(m, b, am, d+24)
	a = m.M
	if t != 1 {
		g = t
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < u {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 1
C:
	an = *(*int32)(unsafe.Add(a, uint32(b)+4))
	v = *(*int32)(unsafe.Add(a, uint32(an)+40))
	if v == 0 {
		i = b
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if w != 0 {
		Q = w
		R = b
		goto k
	}
	i = b
	goto c
m:
	ap = m.G67
	if n != ap {
		goto n
	}
	aq = m.Env.PyGen_GetCode(m, b)
	a = m.M
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+25)))
	if ar&1 == 0 {
		goto n
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741824 <= z {
		c = b
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 1
	c = b
	goto g
n:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = b
	as = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[163])))
	j = m.Env.PyObject_VectorcallMethod(m, at, d+28, int32(-2147483647), int32(0))
	a = m.M
	if j != 0 {
		e = j
		goto e
	}
	au = m.G4
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_ExceptionMatches(m, av)
	a = m.M
	if aw == 0 {
		e = j
		goto e
	}
	ax = m.G1
	ay = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[163])))
	aA = m.Env.PyObject_HasAttr(m, b, az)
	a = m.M
	m.Env.PyErr_SetRaisedException(m, ay)
	a = m.M
	if aA != 0 {
		e = j
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aC
	aD = m.G1
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, aD+42173, d+16)
	a = m.M
	f = 100
	goto a
y:
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < A {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = A + 1
D:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = l2
	goto d
x:
	aH = m.Env.PyIter_Check(m, e)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aH != 0 {
		goto E
	}
	aI = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	aJ = m.G1
	aK = m.G10
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, aJ+98628, d)
	a = m.M
	p = 100
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		f = p
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		f = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = p
	goto a
E:
	aN = m.G68
	aO = m.G1
	if o == aN {
		goto F
	}
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[162])))
	if o != aP {
		c = e
		goto g
	}
F:
	aQ = m.G1
	aR = m.G10
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	m.Env.PyErr_SetString(m, aS, aQ+64736)
	a = m.M
	q = 100
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		f = q
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		f = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = q
	goto a
v:
	a1 = *(*int32)(unsafe.Add(a, uint32(F)+112))
	N = m.T0[a1].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = N
	if N == 0 {
		goto s
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O = *(*int32)(unsafe.Add(a, uint32(a2)+40))
	if O == 0 {
		i = c
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if P == 0 {
		i = c
		goto c
	}
	Q = P
	R = c
	goto k
w:
	aZ = m.G5
	G = Fn3665(m, c, aZ, d+24)
	a = m.M
	if G != 1 {
		h = G
		goto l
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
G:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = *(*int32)(unsafe.Add(a, uint32(a0)+40))
	if I == 0 {
		goto o
	}
	J = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if J == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = J
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
	h = 1
	goto l
t:
	k = -1
	goto u
}
func Fn4486(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, am, b, an, s, t, y, u, ao, ap, g, n, aq, ar, as, o int32
	var z, c, at, A, au, B, av, p, aw, ax, ay, C, D, az, h, i int32
	var E, F, G, aA, H, aB, I, aC, aD, d, aE, aF, aG, aH, J, K int32
	var L, N, aI, O, aJ, P, aK, aL, e, Q, R, S, aM, aN, q, T int32
	var v, U, V, W, X, Y, aO, Z, aP, aa, aQ, aR, aS, aT, ab, ac int32
	var ad, ae, r, af, ag, f, ah, w, ai, j, k, aj, ak, al, l int32
	var aU int64
	_, _ = as, ay
	x = 0
	am = m.G0
	b = am - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	an = m.G1
	aU = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aU
	if l3 == x {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto b
	}
	if s == 0 {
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 7979
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 98896
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, p+98279, b)
	a = m.M
b:
	al = m.G1
	Fn4344(m, al+7935, 108, al+1095)
	a = m.M
	l = 0
c:
	m.G0 = b + 64
	return l
i:
	i = 109
	if h == 0 {
		f = i
		goto a
	}
	E = m.Env.PyObject_Size(m, h)
	a = m.M
	if E == -1 {
		r = h
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < F {
		goto k
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = G
	if G != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	if E != 0 {
		goto d
	}
	aA = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[166])))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aB)+72))
	if I == 0 {
		goto r
	}
	aC = m.T0[I].(func(*base.Module, int32, int32) int32)(m, c, H)
	a = m.M
	d = aC
s:
	if d == 0 {
		f = i
		goto a
	}
	aE = m.G31
	if d == aE {
		goto l
	}
	aF = m.G30
	if d == aF {
		goto l
	}
	aG = m.G5
	if d != aG {
		goto t
	}
l:
	aH = m.G31
	K = base.B2i32(d == aH)
u:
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
	if K == 0 {
		goto d
	}
	aI = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[167])))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aJ)+72))
	if P == 0 {
		goto v
	}
	aK = m.T0[P].(func(*base.Module, int32, int32) int32)(m, c, O)
	a = m.M
	e = aK
w:
	Q = 110
	if e == 0 {
		f = Q
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = R + 1
x:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	q = m.Env.PyObject_VectorcallMethod(m, aN, b+56, int32(-2147483647), S)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		goto e
	}
	v = T + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		V = v
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		goto e
	}
	V = U
y:
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	if W != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	if q == 0 {
		f = Q
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < X {
		goto n
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Y
	if Y != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	aO = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[167])))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(aP)+76))
	if aa == 0 {
		goto z
	}
	aQ = m.G5
	aR = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, c, Z, aQ)
	a = m.M
	ab = aR
A:
	if 0 <= ab {
		goto d
	}
	f = 111
a:
	ah = m.G1
	Fn4344(m, ah+7935, f, ah+1095)
	a = m.M
	w = 0
	ai = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ai == w {
		l = w
		goto c
	}
	j = w
	k = ai
o:
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aj {
		l = j
		goto c
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ak
	if ak != 0 {
		l = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	l = j
	goto c
B:
	az = m.Env.PyObject_GetAttr(m, c, A)
	a = m.M
	h = az
	goto i
C:
	if g == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < C {
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	if D != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
f:
	at = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[165])))
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B = *(*int32)(unsafe.Add(a, uint32(au)+72))
	if B == 0 {
		goto B
	}
	av = m.T0[B].(func(*base.Module, int32, int32) int32)(m, c, A)
	a = m.M
	h = av
	goto i
g:
	if l2 != 1 {
		goto q
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < z {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = z + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	c = o
	goto f
h:
	u = 0
	ao = m.G1
	ap = Fn4471(m, l3, l1+l2<<2, b+56, u, b+52, l2, s, ao+7979, u)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ap < u {
		goto C
	}
	if l2 != 0 {
		c = g
		goto f
	}
	if g != 0 {
		c = g
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 7979
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 98896
	aq = m.G10
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, n+98279, b+32)
	a = m.M
	goto b
p:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < y {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = y + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	goto h
j:
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		f = i
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ag
	if ag != 0 {
		f = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	f = i
	goto a
d:
	ac = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ad {
		j = ac
		k = c
		goto o
	}
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad + 1
	j = ae
	k = c
	goto o
r:
	aD = m.Env.PyObject_GetAttr(m, c, H)
	a = m.M
	d = aD
	goto s
t:
	J = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if J < 0 {
		r = d
		goto j
	}
	K = J
	goto u
v:
	aL = m.Env.PyObject_GetAttr(m, c, O)
	a = m.M
	e = aL
	goto w
z:
	aS = m.G5
	aT = m.Env.PyObject_SetAttr(m, c, Z, aS)
	a = m.M
	ab = aT
	goto A
}
func Fn4498(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, b, B, ak, k, C, r, D, s, E, t, al, am, u, F, v int32
	var G, l, an, ao, ap, w, aq, ar, H, x, y, I, as, J, K, z int32
	var d, e, at, au, av, aw, L, ax, N, h, f, ay, O, az, aA, c int32
	var P, aB, aC, n, Q, A, R, S, T, U, V, W, X, Y, Z, g int32
	var aa, ab, ac, ad, i, o, aD, aE, aF, p, ae, af, q, ag, ah, ai int32
	var j int32
	var aG int64
	_, _ = ap, aF
	aj = m.G0
	b = aj - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	B = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	aG = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aG
	if l3 == 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto h
	}
	C = l1 + l2<<2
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 47808
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 24710
	an = m.G10
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, l+98279, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		goto f
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	ai = m.G1
	Fn4344(m, ai+47781, 139, ai+1095)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	if af != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 47808
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 24710
	aD = m.G10
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, o+98279, b+32)
	a = m.M
	goto b
r:
	i = d + 2
	goto a
s:
	i = d + 3
	goto a
e:
	ax = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[167])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+4))
	O = *(*int32)(unsafe.Add(a, uint32(ay)+72))
	if O == 0 {
		goto t
	}
	az = m.T0[O].(func(*base.Module, int32, int32) int32)(m, f, N)
	a = m.M
	c = az
u:
	if c == 0 {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = P + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	n = m.Env.PyObject_VectorcallMethod(m, aC, b+56, int32(-2147483646), int32(0))
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto g
	}
	A = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		S = A
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto g
	}
	S = R
w:
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if n == 0 {
		goto j
	}
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < U {
		goto k
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = V
	if V != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	W = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
		g = W
		goto l
	}
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(Y))) = X + 1
	g = Y
l:
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aa {
		goto m
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	if h == 0 {
		j = g
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		j = g
		goto d
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad != 0 {
		j = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = g
	goto d
n:
	H = (2 - l2) & 3
	if H == 0 {
		z = l2
		goto x
	}
	x = l2
	y = b + 72 + l2<<2
	I = H
y:
	as = *(*int32)(unsafe.Add(a, uint32(y)))
	if as == 0 {
		i = x
		goto a
	}
	J = x + 1
	K = I + -1
	if K != 0 {
		x = J
		y = y + 4
		I = K
		goto y
	}
	z = J
x:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = z
	e = b + 72 + z<<2
z:
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if at == 0 {
		i = d
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if au != 0 {
		goto A
	}
	i = d + 1
	goto a
o:
	w = 0
	aq = m.G1
	ar = Fn4471(m, l3, C, b+56, w, b+72, l2, k, aq+47808, w)
	a = m.M
	if ar < w {
		goto b
	}
	goto n
h:
	if l2 != 2 {
		goto q
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < E {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = E + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = 0
	al = m.G1
	am = Fn4471(m, l3, C, b+56, t, b+72, l2, k, al+47808, t)
	a = m.M
	if am < t {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < D {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = D + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto i
A:
	av = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if av == 0 {
		goto r
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aw == 0 {
		goto s
	}
	L = d + 4
	if L != 2 {
		d = L
		e = e + 16
		goto z
	}
	goto e
t:
	aA = m.Env.PyObject_GetAttr(m, f, N)
	a = m.M
	c = aA
	goto u
j:
	Z = m.G1
	Fn4344(m, Z+47781, 140, Z+1095)
	a = m.M
	g = 0
	goto l
}
func Fn4509(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ar, b, C, as, t, u, D, v, E, w, at, au, F, av, G, aw int32
	var H, x, ax, k, ay, az, aA, l, I, J, n, K, y, z, L, aB int32
	var N, aC, O, f, P, o, A, Q, aD, R, S, e, aE, g, aF, T int32
	var U, V, aG, aH, aI, p, W, X, Y, aJ, Z, aa, ab, ac, c, ad int32
	var ae, aK, h, aL, aM, aN, aO, aP, q, af, ag, i, ah, ai, aj, ak int32
	var al, am, d, r, an, ao, s, ap, aq, j int32
	var aQ, B int64
	_, _, _, _ = aA, aE, aF, aI
	ar = m.G0
	b = ar - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	C = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	aQ = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aQ
	if l3 == 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto e
	}
	if t == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 59820
	aF = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto r
	}
	T = g + 5792
s:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	if l2 < 1 {
		goto t
	}
	U = 2
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	if l2 < 1 {
		goto v
	}
	V = g + 24710
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V
	aG = m.G10
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, g+98279, b)
	a = m.M
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = X
	if X != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	Y = m.G1
	Fn4344(m, Y+59793, 188, Y+1095)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
a:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		j = d
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ap {
		j = d
		goto c
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aq
	if aq != 0 {
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	j = d
	goto c
l:
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	d = am
	goto a
h:
	ah = m.G1
	Fn4344(m, ah+59793, 188, ah+1095)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ai {
		d = 0
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aj
	ak = 0
	if aj != 0 {
		d = ak
		goto a
	}
	al = i
	am = ak
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
	ad = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ad {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ad + 1
x:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ae + 1
y:
	aK = m.G2
	h = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[176])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[177])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[178])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[179])))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[180])))
	q = Fn4493(m, aL, aK+2470, aM, c, aN, aO, aP)
	a = m.M
	if q == 0 {
		i = c
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		d = q
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag == 0 {
		al = c
		am = q
		goto l
	}
	d = q
	goto a
n:
	aJ = *(*int32)(unsafe.Add(a, uint32(o)+152))
	Z = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if Z != 0 {
		c = Z
		goto m
	}
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		i = aa
		goto h
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	i = ac
	goto h
d:
	P = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[174])))
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[175])))
	if Q < 1 {
		goto n
	}
	aD = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aD != 28 {
		goto n
	}
	R = m.G1
	S = Q + -1
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[175]))) = S
	e = *(*int32)(unsafe.Add(a, uint32(R+807844+S<<2)+1188))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	B = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = B
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(e))) = B
	aE = m.Env.PyObject_Init(m, e, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
	goto m
i:
	switch l2 + -1 {
	case 0:
		y = 0
		goto o
	case 1:
		goto z
	default:
		goto q
	}
e:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < I {
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = J
	if J != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
j:
	w = 0
	at = m.G1
	au = Fn4471(m, l3, l1+l2<<2, b+56, w, b+72, l2, t, at+59820, w)
	a = m.M
	if au < w {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F != 0 {
		x = F
		goto A
	}
	av = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < G {
		goto B
	}
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(aw))) = G + 1
B:
	H = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	x = H
A:
	if l2 != 0 {
		f = x
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ax != 0 {
		f = x
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 59820
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 98896
	ay = m.G10
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, k+98279, b+32)
	a = m.M
	goto e
k:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	goto j
p:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto k
o:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	if y != 0 {
		f = y
		goto d
	}
	aB = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < N {
		goto F
	}
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC))) = N + 1
F:
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	f = O
	goto d
z:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	y = n
	goto o
r:
	T = g + 6863
	goto s
t:
	U = 1
	goto u
v:
	V = g + 98896
	goto w
}
func Fn4949(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ar, b, C, as, u, v, D, w, E, x, at, au, F, av, G, aw int32
	var H, y, ax, k, ay, az, aA, l, I, J, n, K, z, A, L, aB int32
	var N, aC, O, f, P, o, B, Q, aD, R, S, e, aE, g, aF, T int32
	var U, V, aG, aH, aI, p, W, X, Y, aJ, Z, aa, ab, ac, c, ad int32
	var ae, aK, h, aL, aM, aN, aO, aP, q, af, ag, i, ah, ai, aj, ak int32
	var al, am, d, r, an, ao, s, ap, aq, j int32
	var aQ, t int64
	_, _, _, _ = aA, aE, aF, aI
	ar = m.G0
	b = ar - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	C = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	aQ = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aQ
	if l3 == 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto e
	}
	if u == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 64259
	aF = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto r
	}
	T = g + 5792
s:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	if l2 < 1 {
		goto t
	}
	U = 2
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	if l2 < 1 {
		goto v
	}
	V = g + 24710
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V
	aG = m.G10
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, g+98279, b)
	a = m.M
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = X
	if X != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	Y = m.G1
	Fn4709(m, Y+64224, 627, Y+1425)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
a:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		j = d
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ap {
		j = d
		goto c
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aq
	if aq != 0 {
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	j = d
	goto c
l:
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	d = am
	goto a
h:
	ah = m.G1
	Fn4709(m, ah+64224, 627, ah+1425)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ai {
		d = 0
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aj
	ak = 0
	if aj != 0 {
		d = ak
		goto a
	}
	al = i
	am = ak
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = B
	ad = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ad {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ad + 1
x:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ae + 1
y:
	aK = m.G2
	h = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[185])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[186])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[187])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[188])))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[189])))
	q = Fn4921(m, aL, aK+2700, aM, c, aN, aO, aP)
	a = m.M
	if q == 0 {
		i = c
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		d = q
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag == 0 {
		al = c
		am = q
		goto l
	}
	d = q
	goto a
n:
	aJ = *(*int32)(unsafe.Add(a, uint32(o)+152))
	Z = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if Z != 0 {
		c = Z
		goto m
	}
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		i = aa
		goto h
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	i = ac
	goto h
d:
	P = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[183])))
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[184])))
	if Q < 1 {
		goto n
	}
	aD = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aD != 32 {
		goto n
	}
	R = m.G1
	S = Q + -1
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[184]))) = S
	e = *(*int32)(unsafe.Add(a, uint32(R+810052+S<<2)+2348))
	t = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(e))) = t
	aE = m.Env.PyObject_Init(m, e, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
	goto m
i:
	switch l2 + -1 {
	case 0:
		z = 0
		goto o
	case 1:
		goto z
	default:
		goto q
	}
e:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < I {
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = J
	if J != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
j:
	x = 0
	at = m.G1
	au = Fn4877(m, l3, l1+l2<<2, b+56, x, b+72, l2, u, at+64259, x)
	a = m.M
	if au < x {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F != 0 {
		y = F
		goto A
	}
	av = m.G30
	G = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < G {
		goto B
	}
	aw = m.G30
	*(*int32)(unsafe.Add(a, uint32(aw))) = G + 1
B:
	H = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	y = H
A:
	if l2 != 0 {
		f = y
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ax != 0 {
		f = y
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 64259
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 98896
	ay = m.G10
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, k+98279, b+32)
	a = m.M
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	goto j
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < D {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = D + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
o:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	if z != 0 {
		f = z
		goto d
	}
	aB = m.G30
	N = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < N {
		goto F
	}
	aC = m.G30
	*(*int32)(unsafe.Add(a, uint32(aC))) = N + 1
F:
	O = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	f = O
	goto d
z:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	z = n
	goto o
r:
	T = g + 6863
	goto s
t:
	U = 1
	goto u
v:
	V = g + 98896
	goto w
}
func Fn4954(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, C, at, t, u, D, v, E, w, au, av, F, aw, G, ax int32
	var H, x, ay, j, az, aA, aB, k, I, J, l, K, y, z, L, aC int32
	var N, aD, O, f, P, n, A, Q, aE, R, S, e, aF, g, aG, T int32
	var U, V, aH, aI, aJ, o, W, X, Y, aK, Z, aa, ab, ac, c, ad int32
	var ae, aL, p, aM, aN, af, aO, q, ag, ah, h, ai, aj, ak, al, am int32
	var an, d, r, ao, ap, s, aq, ar, i int32
	var aP, B int64
	_, _, _, _ = aB, aF, aG, aJ
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	C = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aP = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aP
	if l3 == 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto e
	}
	if t == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 38155
	aG = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto r
	}
	T = g + 5792
s:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	if l2 < 1 {
		goto t
	}
	U = 2
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	if l2 < 1 {
		goto v
	}
	V = g + 24710
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, g+98279, b)
	a = m.M
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = X
	if X != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	Y = m.G1
	Fn4709(m, Y+38141, 710, Y+1425)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
a:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		i = d
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aq {
		i = d
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ar
	if ar != 0 {
		i = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	i = d
	goto c
l:
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	d = an
	goto a
h:
	ai = m.G1
	Fn4709(m, ai+38141, 710, ai+1425)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aj {
		d = 0
		goto a
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	al = 0
	if ak != 0 {
		d = al
		goto a
	}
	am = h
	an = al
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A
	ad = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ad {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ad + 1
x:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ae + 1
y:
	aL = m.G2
	p = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[185])))
	aN = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[194])))
	af = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[195])))
	aO = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[189])))
	q = Fn4921(m, aM, aL+2702, aN, c, af, af, aO)
	a = m.M
	if q == 0 {
		h = c
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		d = q
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah == 0 {
		am = c
		an = q
		goto l
	}
	d = q
	goto a
n:
	aK = *(*int32)(unsafe.Add(a, uint32(n)+152))
	Z = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if Z != 0 {
		c = Z
		goto m
	}
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		h = aa
		goto h
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	h = ac
	goto h
d:
	P = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[192])))
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[193])))
	if Q < 1 {
		goto n
	}
	aE = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aE != 28 {
		goto n
	}
	R = m.G1
	S = Q + -1
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[193]))) = S
	e = *(*int32)(unsafe.Add(a, uint32(R+810052+S<<2)+2420))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	B = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = B
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(e))) = B
	aF = m.Env.PyObject_Init(m, e, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
	goto m
i:
	switch l2 + -1 {
	case 0:
		y = 0
		goto o
	case 1:
		goto z
	default:
		goto q
	}
e:
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if k == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < I {
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	if J != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
j:
	w = 0
	au = m.G1
	av = Fn4877(m, l3, l1+l2<<2, b+56, w, b+72, l2, t, au+38155, w)
	a = m.M
	if av < w {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F != 0 {
		x = F
		goto A
	}
	aw = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < G {
		goto B
	}
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(ax))) = G + 1
B:
	H = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	x = H
A:
	if l2 != 0 {
		f = x
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ay != 0 {
		f = x
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 38155
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 98896
	az = m.G10
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, j+98279, b+32)
	a = m.M
	goto e
k:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	goto j
p:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto k
o:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	if y != 0 {
		f = y
		goto d
	}
	aC = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < N {
		goto F
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = N + 1
F:
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	f = O
	goto d
z:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	y = l
	goto o
r:
	T = g + 6863
	goto s
t:
	U = 1
	goto u
v:
	V = g + 98896
	goto w
}
func Fn4967(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, al, b, am, r, s, z, t, an, ao, e, k, ap, aq, ar, l int32
	var A, u, B, C, as, v, at, h, D, n, au, av, aw, E, F, G int32
	var ax, ay, az, H, d, aA, I, aB, J, aC, aD, c, o, K, aE, aF int32
	var aG, w, x, L, N, O, P, i, f, Q, R, aH, S, p, T, U int32
	var V, W, X, Y, Z, aa, ab, ac, ad, aI, aJ, aK, ae, af, ag, ah int32
	var g, q, ai, aj, ak, j int32
	var aL int64
	_, _, _ = ar, aw, aK
	y = 0
	al = m.G0
	b = al - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	am = m.G1
	aL = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aL
	if l3 == y {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto b
	}
	if r == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n + 49719
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n + 98896
	au = m.G10
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, n+98279, b+16)
	a = m.M
b:
	ak = m.G1
	Fn4709(m, ak+49698, 987, ak+1425)
	a = m.M
	j = 0
c:
	m.G0 = b + 96
	return j
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		j = g
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		j = g
		goto c
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		j = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = g
	goto c
a:
	ah = m.G1
	Fn4709(m, ah+49698, 988, ah+1425)
	a = m.M
	g = 0
	goto d
e:
	aA = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[199])))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	J = *(*int32)(unsafe.Add(a, uint32(aB)+72))
	if J == 0 {
		goto q
	}
	aC = m.T0[J].(func(*base.Module, int32, int32) int32)(m, d, I)
	a = m.M
	c = aC
r:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto s
	}
	if 1073741823 < o {
		goto j
	}
	K = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	aE = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if aE == 0 {
		goto t
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aG = m.G43
	if aF == aG {
		goto u
	}
	i = c
	f = 0
	Q = b + 84
	R = -2147483646
v:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	aH = *(*int32)(unsafe.Add(a, uint32(C)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aH
	S = 0
	p = Fn4697(m, i, Q, R, S)
	a = m.M
	if f == S {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto f
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < V {
		goto k
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = W
	if W != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	if p == 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < X {
		goto l
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Y
	if Y != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	Z = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aa {
		g = Z
		goto d
	}
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa + 1
	g = ab
	goto d
w:
	G = m.Env.PyErr_Occurred(m)
	a = m.M
	if G == 0 {
		goto x
	}
	ax = m.G11
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_GivenExceptionMatches(m, G, ay)
	a = m.M
	if az == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
x:
	H = Fn4712(m, v)
	a = m.M
	if H == 0 {
		goto a
	}
	d = H
	goto e
y:
	if e == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto b
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
g:
	B = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	as = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[197])))
	v = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[198])))
	at = *(*int32)(unsafe.Add(a, uint32(v)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, as, v, at)
	a = m.M
	if h == 0 {
		goto w
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < D {
		d = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = D + 1
	d = h
	goto e
h:
	if l2 != 1 {
		goto p
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < A {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = A + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	u = l
	goto g
i:
	t = 0
	an = m.G1
	ao = Fn4877(m, l3, l1+l2<<2, b+80, t, b+76, l2, r, an+49719, t)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ao < t {
		goto y
	}
	if l2 != 0 {
		u = e
		goto g
	}
	if e != 0 {
		u = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k + 49719
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k + 98896
	ap = m.G10
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, k+98279, b+48)
	a = m.M
	goto b
o:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < z {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = z + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto i
q:
	aD = m.Env.PyObject_GetAttr(m, d, I)
	a = m.M
	c = aD
	goto r
m:
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto a
t:
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ad + 48320
	aI = m.G15
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, ad+63452, b)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto a
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto a
	}
	ag = c
	goto m
s:
	if 1073741823 < o {
		goto a
	}
	ac = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac == 0 {
		ag = d
		goto m
	}
	goto a
u:
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
B:
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < N {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = N + 1
C:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto n
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	i = w
	f = x
	Q = b + 80
	R = 3
	goto v
}
func Fn4975(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, av, b, H, aw, ax, ay, I, J, K, L, q, g, N, az, aA int32
	var u, O, P, aB, k, Q, c, l, v, aC, aD, aE, n, R, aF, o int32
	var S, T, w, U, V, j, aG, aH, aI, aJ, aK, x, W, aL, y, z int32
	var X, aM, Y, Z, aN, A, aO, B, aa, aP, C, aQ, aR, D, ab, ac int32
	var E, ad, aS, r, p, F, ae, af, e, aT, aU, ag, s, ah, G, ai int32
	var aj, ak, aV, aW, d, h, al, am, an, ao, ap, aq, aX, aY, aZ, ar int32
	var as, at, au, f, i int32
	_ = aZ
	t = 0
	av = m.G0
	b = av - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = m.G28
	ax = m.G9
	ay = m.G1
	I = base.B2i32(H != ax) & base.B2i32(H != aw)
	if I != 0 {
		goto q
	}
	J = m.Env.PyDict_Size(m, l1)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	if K <= 1073741823 {
		goto r
	}
	c = l1
	l = J
c:
	j = 0
f:
	if I != 0 {
		goto s
	}
	aG = m.Env.PyDict_Size(m, c)
	a = m.M
	if l == aG {
		goto t
	}
	aH = m.G1
	aI = m.G6
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	m.Env.PyErr_SetString(m, aJ, aH+42035)
	a = m.M
	r = j
	p = -1
g:
	if p < 0 {
		f = c
		goto a
	}
	if p != 0 {
		d = r
		goto h
	}
i:
	F = 0
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		i = F
		goto b
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		i = F
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = F
b:
	m.G0 = b + 48
	return i
a:
	Fn4672(m, f)
	a = m.M
	i = -1
	goto b
j:
	v = 0
	aC = m.G4
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_ExceptionMatches(m, aD)
	a = m.M
	if aE == v {
		f = v
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.Env.PyTuple_Pack(m, int32(1), b)
	a = m.M
	if n == 0 {
		f = v
		goto a
	}
	R = 0
	aF = m.G9
	o = m.Env.PyObject_Call(m, aF, n, R)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < S {
		goto k
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = T
	if T != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	if o == 0 {
		f = R
		goto a
	}
	w = Fn4974(m, l0, o)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < U {
		i = w
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = V
	if V != 0 {
		i = w
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	i = w
	goto b
q:
	L = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[200])))
	if L == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l1
	q = 0
	g = m.Env.PyObject_VectorcallMethod(m, L, b+44, int32(-2147483647), q)
	a = m.M
	if g == q {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)+4))
	az = m.G21
	if N != az {
		goto v
	}
	c = g
	l = q
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(l1))) = K + 1
	c = l1
	l = J
	goto c
d:
	Q = 0
	if k == Q {
		goto j
	}
	c = k
	l = Q
	goto c
u:
	aB = m.Env.PyObject_GetIter(m, l1)
	a = m.M
	k = aB
	goto d
v:
	aA = m.G20
	if N == aA {
		c = g
		l = q
		goto c
	}
	u = m.Env.PyObject_GetIter(m, g)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		k = u
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
		k = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	k = u
	goto d
l:
	if al != 1 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aq + 41571
	aX = m.G10
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, aq+98801, b+16)
	a = m.M
w:
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto m
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < at {
		f = c
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = au
	if au != 0 {
		f = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	f = c
	goto a
h:
	h = *(*int32)(unsafe.Add(a, uint32(b)+32))
	al = m.Env.PyDict_SetDefaultRef(m, l0, d, h, int32(0))
	a = m.M
	if al != 0 {
		goto l
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto n
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ao {
		j = d
		goto f
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	if ap != 0 {
		j = d
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = d
	goto f
e:
	aT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+87)))
	if aU&4 == 0 {
		goto x
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ag != 2 {
		goto y
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ah {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ah + 1
z:
	G = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ai {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ai + 1
A:
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		goto o
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s
	d = s
	goto h
s:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aN = m.G21
	if Z != aN {
		goto B
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aO <= A {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A + 1
	B = *(*int32)(unsafe.Add(a, uint32(c+16+A<<2)))
	aa = *(*int32)(unsafe.Add(a, uint32(B)))
	if aa < 1073741824 {
		ac = aa
		E = B
		goto p
	}
	e = B
	goto e
t:
	aK = m.Env.PyDict_Next(m, c, b+28, b+44, b+40)
	a = m.M
	if aK == 0 {
		r = j
		p = 0
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+44))
	W = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < W {
		y = x
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = W + 1
	aL = *(*int32)(unsafe.Add(a, uint32(b)+44))
	y = aL
C:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	z = *(*int32)(unsafe.Add(a, uint32(b)+40))
	X = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < X {
		Y = z
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = X + 1
	aM = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Y = aM
D:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Y
	r = y
	p = 1
	goto g
E:
	ad = m.Env.PyIter_Next(m, c)
	a = m.M
	if ad != 0 {
		e = ad
		goto e
	}
	aS = Fn4941(m)
	a = m.M
	r = j
	p = aS
	goto g
p:
	*(*int32)(unsafe.Add(a, uint32(E))) = ac + 1
	e = E
	goto e
B:
	aP = m.G20
	if Z != aP {
		goto E
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aQ <= C {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C + 1
	aR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = *(*int32)(unsafe.Add(a, uint32(aR+C<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741824 <= ab {
		e = D
		goto e
	}
	ac = ab
	E = D
	goto p
x:
	aV = Fn4977(m, e, b+36, b+32)
	a = m.M
	if aV != 0 {
		f = c
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+36))
	d = aW
	goto h
y:
	if ag < 0 {
		f = c
		goto a
	}
	Fn4976(m, e)
	a = m.M
	f = c
	goto a
	goto l
}
func Fn5417(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, b, B, ak, k, C, r, D, s, E, t, al, am, u, F, v int32
	var G, l, an, ao, ap, w, aq, ar, H, x, y, I, as, J, K, z int32
	var d, e, at, au, av, aw, L, ax, N, h, f, ay, O, az, aA, c int32
	var P, aB, aC, n, Q, A, R, S, T, U, V, W, X, Y, Z, g int32
	var aa, ab, ac, ad, i, o, aD, aE, aF, p, ae, af, q, ag, ah, ai int32
	var j int32
	var aG int64
	_, _ = ap, aF
	aj = m.G0
	b = aj - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	B = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	aG = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[202])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aG
	if l3 == 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto h
	}
	C = l1 + l2<<2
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 40289
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 24710
	an = m.G10
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, l+98279, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		goto f
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	ai = m.G1
	Fn5357(m, ai+40185, 65, ai+1957)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	if af != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 40289
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 24710
	aD = m.G10
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, o+98279, b+32)
	a = m.M
	goto b
r:
	i = d + 2
	goto a
s:
	i = d + 3
	goto a
e:
	ax = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[203])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+4))
	O = *(*int32)(unsafe.Add(a, uint32(ay)+72))
	if O == 0 {
		goto t
	}
	az = m.T0[O].(func(*base.Module, int32, int32) int32)(m, f, N)
	a = m.M
	c = az
u:
	if c == 0 {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = P + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	n = m.Env.PyObject_VectorcallMethod(m, aC, b+56, int32(-2147483646), int32(0))
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto g
	}
	A = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		S = A
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto g
	}
	S = R
w:
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if n == 0 {
		goto j
	}
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < U {
		goto k
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = V
	if V != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	W = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
		g = W
		goto l
	}
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(Y))) = X + 1
	g = Y
l:
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aa {
		goto m
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	if h == 0 {
		j = g
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		j = g
		goto d
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad != 0 {
		j = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = g
	goto d
n:
	H = (2 - l2) & 3
	if H == 0 {
		z = l2
		goto x
	}
	x = l2
	y = b + 72 + l2<<2
	I = H
y:
	as = *(*int32)(unsafe.Add(a, uint32(y)))
	if as == 0 {
		i = x
		goto a
	}
	J = x + 1
	K = I + -1
	if K != 0 {
		x = J
		y = y + 4
		I = K
		goto y
	}
	z = J
x:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = z
	e = b + 72 + z<<2
z:
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if at == 0 {
		i = d
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if au != 0 {
		goto A
	}
	i = d + 1
	goto a
o:
	w = 0
	aq = m.G1
	ar = Fn5397(m, l3, C, b+56, w, b+72, l2, k, aq+40289, w)
	a = m.M
	if ar < w {
		goto b
	}
	goto n
h:
	if l2 != 2 {
		goto q
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < E {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = E + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = 0
	al = m.G1
	am = Fn5397(m, l3, C, b+56, t, b+72, l2, k, al+40289, t)
	a = m.M
	if am < t {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < D {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = D + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto i
A:
	av = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if av == 0 {
		goto r
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aw == 0 {
		goto s
	}
	L = d + 4
	if L != 2 {
		d = L
		e = e + 16
		goto z
	}
	goto e
t:
	aA = m.Env.PyObject_GetAttr(m, f, N)
	a = m.M
	c = aA
	goto u
j:
	Z = m.G1
	Fn5357(m, Z+40185, 68, Z+1957)
	a = m.M
	g = 0
	goto l
}
func Fn5418(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, as, b, d, x, y, f, z, A, at, v, w, B, C, D, au int32
	var av, g, E, F, G, H, I, J, K, L, N, O, q, P, r, aw int32
	var ax, ay, j, az, Q, aA, R, aB, aC, h, p, aD, S, aE, T, aF int32
	var aG, c, U, V, e, aH, W, aI, aJ, X, aK, aL, aM, aN, Y, Z int32
	var aa, ab, ac, ad, k, l, ae, af, s, t, ag, ah, o, ai, aj, ak int32
	var al, am, u, aO, aP, aQ, an, ao, ap, aq, ar, n int32
	var aR int64
	_, _ = ay, aQ
	i = 0
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == i {
		n = i
		goto b
	}
	x = 1
	if x < l2 {
		goto p
	}
	y = x
q:
	f = m.Env.PyTuple_FromArray(m, l1+4, y+-1)
	a = m.M
	if f != 0 {
		goto r
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		n = i
		goto b
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A == 0 {
		am = i
		goto f
	}
	n = i
b:
	m.G0 = b + 80
	return n
a:
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto h
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	ar = m.G1
	Fn5357(m, ar+9486, 70, ar+1957)
	a = m.M
	n = i
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 9517
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 98896
	aO = m.G10
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, u+98279, b+32)
	a = m.M
	goto a
f:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	n = am
	goto b
r:
	at = m.G1
	aR = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[205])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
	if l3 == 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto a
	}
	if v == 0 {
		goto j
	}
	if l2 == 0 {
		goto s
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < B {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = B + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
s:
	C = 1
	if l2 < C {
		goto u
	}
	D = C
v:
	au = m.G1
	av = Fn5397(m, l3, l1+l2<<2, b+64, d, b+76, D, v, au+9517, 1)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if av < 0 {
		goto w
	}
	if 0 < l2 {
		j = g
		goto d
	}
	E = (1 - l2) & 7
	if E == 0 {
		J = l2
		goto x
	}
	F = l2
	G = E
y:
	if g == 0 {
		goto i
	}
	H = F + 1
	I = G + -1
	if I != 0 {
		F = H
		G = I
		goto y
	}
	J = H
x:
	if uint32(l2+6) < 7 {
		j = g
		goto d
	}
	K = J + -1
z:
	if g == 0 {
		goto i
	}
	L = K + 8
	if L != 0 {
		K = L
		goto z
	}
	j = g
d:
	az = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[203])))
	aA = *(*int32)(unsafe.Add(a, uint32(j)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aA)+72))
	if R == 0 {
		goto A
	}
	aB = m.T0[R].(func(*base.Module, int32, int32) int32)(m, j, Q)
	a = m.M
	h = aB
B:
	p = 0
	if h == p {
		k = p
		l = p
		goto c
	}
	aD = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[206])))
	aE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aE)+72))
	if T == 0 {
		goto C
	}
	aF = m.T0[T].(func(*base.Module, int32, int32) int32)(m, h, S)
	a = m.M
	c = aF
D:
	if c != 0 {
		goto E
	}
	k = 0
	l = h
c:
	Fn5346(m, l)
	a = m.M
	Fn5346(m, k)
	a = m.M
	ae = m.G1
	Fn5357(m, ae+9486, 71, ae+1957)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if af == 0 {
		o = p
		goto e
	}
	s = af
	t = p
F:
	ag = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ag {
		o = t
		goto e
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ah
	if ah != 0 {
		o = t
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	o = t
e:
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto k
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		n = o
		goto b
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		n = o
		goto b
	}
	am = o
	goto f
p:
	y = l2
	goto q
j:
	if l2 < 1 {
		goto G
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < P {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = P + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	j = q
	goto d
u:
	D = l2
	goto v
w:
	if g == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	if O != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 9517
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 98896
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, r+98279, b)
	a = m.M
	goto a
A:
	aC = m.Env.PyObject_GetAttr(m, j, Q)
	a = m.M
	h = aC
	goto B
C:
	aG = m.Env.PyObject_GetAttr(m, h, S)
	a = m.M
	c = aG
	goto D
E:
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		goto l
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	e = m.Env.PyDict_Copy(m, d)
	a = m.M
	if e == 0 {
		k = c
		l = 0
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aH)+64))
	if W == 0 {
		goto I
	}
	aI = m.G1
	aJ = m.Env.Py_EnterRecursiveCall(m, aI+15237)
	a = m.M
	if aJ != 0 {
		k = c
		l = e
		goto c
	}
	X = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, c, f, e)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if X != 0 {
		Z = X
		goto m
	}
	aK = m.Env.PyErr_Occurred(m)
	a = m.M
	if aK != 0 {
		k = c
		l = e
		goto c
	}
	aL = m.G1
	aM = m.G12
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	m.Env.PyErr_SetString(m, aN, aL+46857)
	a = m.M
	k = c
	l = e
	goto c
m:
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
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ac {
		goto o
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	s = j
	t = Z
	goto F
I:
	Y = m.Env.PyObject_Call(m, c, f, e)
	a = m.M
	if Y == 0 {
		k = c
		l = e
		goto c
	}
	Z = Y
	goto m
}
func Fn5610(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, av, b, H, aw, ax, ay, I, J, K, L, q, g, N, az, aA int32
	var u, O, P, aB, k, Q, c, l, v, aC, aD, aE, n, R, aF, o int32
	var S, T, w, U, V, j, aG, aH, aI, aJ, aK, x, W, aL, y, z int32
	var X, aM, Y, Z, aN, A, aO, B, aa, aP, C, aQ, aR, D, ab, ac int32
	var E, ad, aS, r, p, F, ae, af, e, aT, aU, ag, s, ah, G, ai int32
	var aj, ak, aV, aW, d, h, al, am, an, ao, ap, aq, aX, aY, aZ, ar int32
	var as, at, au, f, i int32
	_ = aZ
	t = 0
	av = m.G0
	b = av - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = m.G28
	ax = m.G9
	ay = m.G1
	I = base.B2i32(H != ax) & base.B2i32(H != aw)
	if I != 0 {
		goto q
	}
	J = m.Env.PyDict_Size(m, l1)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	if K <= 1073741823 {
		goto r
	}
	c = l1
	l = J
c:
	j = 0
f:
	if I != 0 {
		goto s
	}
	aG = m.Env.PyDict_Size(m, c)
	a = m.M
	if l == aG {
		goto t
	}
	aH = m.G1
	aI = m.G6
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	m.Env.PyErr_SetString(m, aJ, aH+42035)
	a = m.M
	r = j
	p = -1
g:
	if p < 0 {
		f = c
		goto a
	}
	if p != 0 {
		d = r
		goto h
	}
i:
	F = 0
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		i = F
		goto b
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		i = F
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = F
b:
	m.G0 = b + 48
	return i
a:
	Fn5428(m, f)
	a = m.M
	i = -1
	goto b
j:
	v = 0
	aC = m.G4
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_ExceptionMatches(m, aD)
	a = m.M
	if aE == v {
		f = v
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.Env.PyTuple_Pack(m, int32(1), b)
	a = m.M
	if n == 0 {
		f = v
		goto a
	}
	R = 0
	aF = m.G9
	o = m.Env.PyObject_Call(m, aF, n, R)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < S {
		goto k
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = T
	if T != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	if o == 0 {
		f = R
		goto a
	}
	w = Fn5609(m, l0, o)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < U {
		i = w
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = V
	if V != 0 {
		i = w
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	i = w
	goto b
q:
	L = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[207])))
	if L == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l1
	q = 0
	g = m.Env.PyObject_VectorcallMethod(m, L, b+44, int32(-2147483647), q)
	a = m.M
	if g == q {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)+4))
	az = m.G21
	if N != az {
		goto v
	}
	c = g
	l = q
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(l1))) = K + 1
	c = l1
	l = J
	goto c
d:
	Q = 0
	if k == Q {
		goto j
	}
	c = k
	l = Q
	goto c
u:
	aB = m.Env.PyObject_GetIter(m, l1)
	a = m.M
	k = aB
	goto d
v:
	aA = m.G20
	if N == aA {
		c = g
		l = q
		goto c
	}
	u = m.Env.PyObject_GetIter(m, g)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		k = u
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
		k = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	k = u
	goto d
l:
	if al != 1 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aq + 41571
	aX = m.G10
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, aq+98801, b+16)
	a = m.M
w:
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto m
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < at {
		f = c
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = au
	if au != 0 {
		f = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	f = c
	goto a
h:
	h = *(*int32)(unsafe.Add(a, uint32(b)+32))
	al = m.Env.PyDict_SetDefaultRef(m, l0, d, h, int32(0))
	a = m.M
	if al != 0 {
		goto l
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto n
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ao {
		j = d
		goto f
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	if ap != 0 {
		j = d
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = d
	goto f
e:
	aT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+87)))
	if aU&4 == 0 {
		goto x
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ag != 2 {
		goto y
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ah {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ah + 1
z:
	G = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ai {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ai + 1
A:
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		goto o
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s
	d = s
	goto h
s:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aN = m.G21
	if Z != aN {
		goto B
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aO <= A {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A + 1
	B = *(*int32)(unsafe.Add(a, uint32(c+16+A<<2)))
	aa = *(*int32)(unsafe.Add(a, uint32(B)))
	if aa < 1073741824 {
		ac = aa
		E = B
		goto p
	}
	e = B
	goto e
t:
	aK = m.Env.PyDict_Next(m, c, b+28, b+44, b+40)
	a = m.M
	if aK == 0 {
		r = j
		p = 0
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+44))
	W = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < W {
		y = x
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = W + 1
	aL = *(*int32)(unsafe.Add(a, uint32(b)+44))
	y = aL
C:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	z = *(*int32)(unsafe.Add(a, uint32(b)+40))
	X = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < X {
		Y = z
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = X + 1
	aM = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Y = aM
D:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Y
	r = y
	p = 1
	goto g
E:
	ad = m.Env.PyIter_Next(m, c)
	a = m.M
	if ad != 0 {
		e = ad
		goto e
	}
	aS = Fn5614(m)
	a = m.M
	r = j
	p = aS
	goto g
p:
	*(*int32)(unsafe.Add(a, uint32(E))) = ac + 1
	e = E
	goto e
B:
	aP = m.G20
	if Z != aP {
		goto E
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aQ <= C {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C + 1
	aR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = *(*int32)(unsafe.Add(a, uint32(aR+C<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741824 <= ab {
		e = D
		goto e
	}
	ac = ab
	E = D
	goto p
x:
	aV = Fn5616(m, e, b+36, b+32)
	a = m.M
	if aV != 0 {
		f = c
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+36))
	d = aW
	goto h
y:
	if ag < 0 {
		f = c
		goto a
	}
	Fn5615(m, e)
	a = m.M
	f = c
	goto a
	goto l
}
func Fn6340(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, b, z, ak, k, A, s, B, t, C, al, D, am, u, E, v int32
	var F, l, an, ao, ap, aq, G, ar, H, w, x, I, as, J, K, y int32
	var e, f, at, au, av, aw, L, ax, N, d, g, ay, O, az, aA, c int32
	var aB, aC, P, n, Q, aD, aE, aF, R, o, S, T, aG, U, V, W int32
	var X, Y, Z, h, aa, ab, ac, ad, i, p, aH, aI, aJ, q, ae, af int32
	var r, ag, ah, ai, j int32
	var aK int64
	_, _ = ap, aJ
	aj = m.G0
	b = aj - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	z = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	aK = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aK
	if l3 == 0 {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto i
	}
	A = l1 + l2<<2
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 11685
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 24710
	an = m.G10
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, l+98279, b)
	a = m.M
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		goto g
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ah
	if ah != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	ai = m.G1
	Fn6214(m, ai+11652, 59, ai+2050)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 11685
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 24710
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, p+98279, b+32)
	a = m.M
	goto b
s:
	i = e + 2
	goto a
t:
	i = e + 3
	goto a
e:
	ax = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[210])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+4))
	O = *(*int32)(unsafe.Add(a, uint32(ay)+72))
	if O == 0 {
		goto u
	}
	az = m.T0[O].(func(*base.Module, int32, int32) int32)(m, g, N)
	a = m.M
	c = az
v:
	if c == 0 {
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aC = m.G20
	if aB != aC {
		goto w
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+16))
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if P <= n {
		goto k
	}
	if n <= P>>1 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Q + 1
x:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n + 1
	aD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(aD+n<<2))) = d
f:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto l
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	X = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		h = X
		goto m
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
	h = Z
m:
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		goto n
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if d == 0 {
		j = h
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		j = h
		goto d
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = h
	goto d
o:
	H = (2 - l2) & 3
	if H == 0 {
		y = l2
		goto y
	}
	w = l2
	x = b + 72 + l2<<2
	I = H
z:
	as = *(*int32)(unsafe.Add(a, uint32(x)))
	if as == 0 {
		i = w
		goto a
	}
	J = w + 1
	K = I + -1
	if K != 0 {
		w = J
		x = x + 4
		I = K
		goto z
	}
	y = J
y:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = y
	f = b + 72 + y<<2
A:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if at == 0 {
		i = e
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if au != 0 {
		goto B
	}
	i = e + 1
	goto a
p:
	aq = m.G1
	G = 0
	ar = Fn6335(m, l3, A, b+56, b+72, l2, k, aq+11685, G)
	a = m.M
	if ar < G {
		goto b
	}
	goto o
i:
	if l2 != 2 {
		goto r
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto e
j:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	al = m.G1
	D = 0
	am = Fn6335(m, l3, A, b+56, b+72, l2, k, al+11685, D)
	a = m.M
	if am < D {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto o
q:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto j
B:
	av = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if av == 0 {
		goto s
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aw == 0 {
		goto t
	}
	L = e + 4
	if L != 2 {
		e = L
		f = f + 16
		goto A
	}
	goto e
u:
	aA = m.Env.PyObject_GetAttr(m, g, N)
	a = m.M
	c = aA
	goto v
h:
	Fn6185(m, c)
	a = m.M
	U = m.G1
	Fn6214(m, U+11652, 60, U+2050)
	a = m.M
	h = 0
	goto m
k:
	aG = m.Env.PyList_Append(m, c, d)
	a = m.M
	if 0 <= aG {
		goto f
	}
	goto h
w:
	aE = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	R = 0
	o = m.Env.PyObject_VectorcallMethod(m, aF, b+56, int32(-2147483646), R)
	a = m.M
	if o == R {
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < S {
		goto f
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = T
	if T != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto f
}
func Fn6341(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, b, z, ak, k, A, s, B, t, C, al, D, am, u, E, v int32
	var F, l, an, ao, ap, aq, G, ar, H, w, x, I, as, J, K, y int32
	var e, f, at, au, av, aw, L, ax, N, d, g, ay, O, az, aA, c int32
	var aB, aC, P, n, Q, aD, aE, aF, R, o, S, T, aG, U, V, W int32
	var X, Y, Z, h, aa, ab, ac, ad, i, p, aH, aI, aJ, q, ae, af int32
	var r, ag, ah, ai, j int32
	var aK int64
	_, _ = ap, aJ
	aj = m.G0
	b = aj - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	z = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	aK = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aK
	if l3 == 0 {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto i
	}
	A = l1 + l2<<2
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 40939
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 24710
	an = m.G10
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, l+98279, b)
	a = m.M
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		goto g
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ah
	if ah != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	ai = m.G1
	Fn6214(m, ai+40906, 62, ai+2050)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 40939
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 24710
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, p+98279, b+32)
	a = m.M
	goto b
s:
	i = e + 2
	goto a
t:
	i = e + 3
	goto a
e:
	ax = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[210])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+4))
	O = *(*int32)(unsafe.Add(a, uint32(ay)+72))
	if O == 0 {
		goto u
	}
	az = m.T0[O].(func(*base.Module, int32, int32) int32)(m, g, N)
	a = m.M
	c = az
v:
	if c == 0 {
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aC = m.G20
	if aB != aC {
		goto w
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+16))
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if P <= n {
		goto k
	}
	if n <= P>>1 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Q + 1
x:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n + 1
	aD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(aD+n<<2))) = d
f:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto l
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	X = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		h = X
		goto m
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
	h = Z
m:
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		goto n
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if d == 0 {
		j = h
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		j = h
		goto d
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = h
	goto d
o:
	H = (2 - l2) & 3
	if H == 0 {
		y = l2
		goto y
	}
	w = l2
	x = b + 72 + l2<<2
	I = H
z:
	as = *(*int32)(unsafe.Add(a, uint32(x)))
	if as == 0 {
		i = w
		goto a
	}
	J = w + 1
	K = I + -1
	if K != 0 {
		w = J
		x = x + 4
		I = K
		goto z
	}
	y = J
y:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = y
	f = b + 72 + y<<2
A:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if at == 0 {
		i = e
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if au != 0 {
		goto B
	}
	i = e + 1
	goto a
p:
	aq = m.G1
	G = 0
	ar = Fn6335(m, l3, A, b+56, b+72, l2, k, aq+40939, G)
	a = m.M
	if ar < G {
		goto b
	}
	goto o
i:
	if l2 != 2 {
		goto r
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto e
j:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	al = m.G1
	D = 0
	am = Fn6335(m, l3, A, b+56, b+72, l2, k, al+40939, D)
	a = m.M
	if am < D {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto o
q:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto j
B:
	av = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if av == 0 {
		goto s
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aw == 0 {
		goto t
	}
	L = e + 4
	if L != 2 {
		e = L
		f = f + 16
		goto A
	}
	goto e
u:
	aA = m.Env.PyObject_GetAttr(m, g, N)
	a = m.M
	c = aA
	goto v
h:
	Fn6185(m, c)
	a = m.M
	U = m.G1
	Fn6214(m, U+40906, 63, U+2050)
	a = m.M
	h = 0
	goto m
k:
	aG = m.Env.PyList_Append(m, c, d)
	a = m.M
	if 0 <= aG {
		goto f
	}
	goto h
w:
	aE = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	R = 0
	o = m.Env.PyObject_VectorcallMethod(m, aF, b+56, int32(-2147483646), R)
	a = m.M
	if o == R {
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < S {
		goto f
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = T
	if T != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto f
}
func Fn6342(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, b, z, ak, k, A, s, B, t, C, al, D, am, u, E, v int32
	var F, l, an, ao, ap, aq, G, ar, H, w, x, I, as, J, K, y int32
	var e, f, at, au, av, aw, L, ax, N, d, g, ay, O, az, aA, c int32
	var aB, aC, P, n, Q, aD, aE, aF, R, o, S, T, aG, U, V, W int32
	var X, Y, Z, h, aa, ab, ac, ad, i, p, aH, aI, aJ, q, ae, af int32
	var r, ag, ah, ai, j int32
	var aK int64
	_, _ = ap, aJ
	aj = m.G0
	b = aj - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	z = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	aK = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aK
	if l3 == 0 {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto i
	}
	A = l1 + l2<<2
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 73694
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 24710
	an = m.G10
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, l+98279, b)
	a = m.M
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		goto g
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ah
	if ah != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	ai = m.G1
	Fn6214(m, ai+73661, 65, ai+2050)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 73694
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 24710
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, p+98279, b+32)
	a = m.M
	goto b
s:
	i = e + 2
	goto a
t:
	i = e + 3
	goto a
e:
	ax = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[210])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+4))
	O = *(*int32)(unsafe.Add(a, uint32(ay)+72))
	if O == 0 {
		goto u
	}
	az = m.T0[O].(func(*base.Module, int32, int32) int32)(m, g, N)
	a = m.M
	c = az
v:
	if c == 0 {
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aC = m.G20
	if aB != aC {
		goto w
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+16))
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if P <= n {
		goto k
	}
	if n <= P>>1 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Q + 1
x:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n + 1
	aD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(aD+n<<2))) = d
f:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto l
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	X = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		h = X
		goto m
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
	h = Z
m:
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		goto n
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if d == 0 {
		j = h
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		j = h
		goto d
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = h
	goto d
o:
	H = (2 - l2) & 3
	if H == 0 {
		y = l2
		goto y
	}
	w = l2
	x = b + 72 + l2<<2
	I = H
z:
	as = *(*int32)(unsafe.Add(a, uint32(x)))
	if as == 0 {
		i = w
		goto a
	}
	J = w + 1
	K = I + -1
	if K != 0 {
		w = J
		x = x + 4
		I = K
		goto z
	}
	y = J
y:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = y
	f = b + 72 + y<<2
A:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if at == 0 {
		i = e
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if au != 0 {
		goto B
	}
	i = e + 1
	goto a
p:
	aq = m.G1
	G = 0
	ar = Fn6335(m, l3, A, b+56, b+72, l2, k, aq+73694, G)
	a = m.M
	if ar < G {
		goto b
	}
	goto o
i:
	if l2 != 2 {
		goto r
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto e
j:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	al = m.G1
	D = 0
	am = Fn6335(m, l3, A, b+56, b+72, l2, k, al+73694, D)
	a = m.M
	if am < D {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto o
q:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto j
B:
	av = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if av == 0 {
		goto s
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aw == 0 {
		goto t
	}
	L = e + 4
	if L != 2 {
		e = L
		f = f + 16
		goto A
	}
	goto e
u:
	aA = m.Env.PyObject_GetAttr(m, g, N)
	a = m.M
	c = aA
	goto v
h:
	Fn6185(m, c)
	a = m.M
	U = m.G1
	Fn6214(m, U+73661, 66, U+2050)
	a = m.M
	h = 0
	goto m
k:
	aG = m.Env.PyList_Append(m, c, d)
	a = m.M
	if 0 <= aG {
		goto f
	}
	goto h
w:
	aE = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	R = 0
	o = m.Env.PyObject_VectorcallMethod(m, aF, b+56, int32(-2147483646), R)
	a = m.M
	if o == R {
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < S {
		goto f
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = T
	if T != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto f
}
func Fn6386(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, B, at, u, v, C, w, D, au, E, av, F, aw, G, ax int32
	var H, x, ay, k, az, aA, aB, l, I, J, n, K, y, z, L, aC int32
	var N, aD, O, f, P, o, A, Q, aE, R, S, c, aF, g, aG, T int32
	var U, V, aH, aI, aJ, p, W, X, Y, aK, Z, aa, ab, ac, d, ad int32
	var ae, aL, q, aM, aN, af, aO, r, ag, ah, i, ai, aj, ak, al, am int32
	var an, e, s, ao, ap, t, aq, ar, j int32
	var aP, h int64
	_, _, _, _ = aB, aF, aG, aJ
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	B = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aP = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[213])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aP
	if l3 == 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto e
	}
	if u == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 72662
	aG = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto r
	}
	T = g + 5792
s:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	if l2 < 1 {
		goto t
	}
	U = 2
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	if l2 < 1 {
		goto v
	}
	V = g + 24710
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, g+98279, b)
	a = m.M
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = X
	if X != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	Y = m.G1
	Fn6214(m, Y+72637, 193, Y+2050)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
a:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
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
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		j = e
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aq {
		j = e
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ar
	if ar != 0 {
		j = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	j = e
	goto c
l:
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	e = an
	goto a
h:
	ai = m.G1
	Fn6214(m, ai+72637, 193, ai+2050)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aj {
		e = 0
		goto a
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ak
	al = 0
	if ak != 0 {
		e = al
		goto a
	}
	am = i
	an = al
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = A
	ad = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ad {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ad + 1
x:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = f
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ae + 1
y:
	aL = m.G2
	q = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[216])))
	aN = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[217])))
	af = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[218])))
	aO = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[219])))
	r = Fn6363(m, aM, aL+3538, aN, d, af, af, aO)
	a = m.M
	if r == 0 {
		i = d
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		e = r
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah == 0 {
		am = d
		an = r
		goto l
	}
	e = r
	goto a
n:
	aK = *(*int32)(unsafe.Add(a, uint32(o)+152))
	Z = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if Z != 0 {
		d = Z
		goto m
	}
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		i = aa
		goto h
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	i = ac
	goto h
d:
	P = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[214])))
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[215])))
	if Q < 1 {
		goto n
	}
	aE = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aE != 48 {
		goto n
	}
	R = m.G1
	S = Q + -1
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[215]))) = S
	c = *(*int32)(unsafe.Add(a, uint32(R+821588+S<<2)+1696))
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(c))) = h
	aF = m.Env.PyObject_Init(m, c, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	d = c
	goto m
i:
	switch l2 + -1 {
	case 0:
		y = 0
		goto o
	case 1:
		goto z
	default:
		goto q
	}
e:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < I {
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = J
	if J != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
j:
	au = m.G1
	E = 0
	av = Fn6335(m, l3, l1+l2<<2, b+56, b+72, l2, u, au+72662, E)
	a = m.M
	if av < E {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F != 0 {
		x = F
		goto A
	}
	aw = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < G {
		goto B
	}
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(ax))) = G + 1
B:
	H = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	x = H
A:
	if l2 != 0 {
		f = x
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ay != 0 {
		f = x
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 72662
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 98896
	az = m.G10
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, k+98279, b+32)
	a = m.M
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < D {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = D + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	goto j
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
o:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	if y != 0 {
		f = y
		goto d
	}
	aC = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < N {
		goto F
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = N + 1
F:
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	f = O
	goto d
z:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	y = n
	goto o
r:
	T = g + 6863
	goto s
t:
	U = 1
	goto u
v:
	V = g + 98896
	goto w
}
func Fn7667(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aq, b, t, ar, k, H, u, I, v, J, w, K, x, L, y, as int32
	var at, z, N, A, O, B, P, C, Q, l, au, av, aw, D, ax, ay int32
	var R, S, E, T, F, az, U, V, G, c, d, aA, aB, aC, aD, W int32
	var X, e, f, g, h, n, Y, Z, aa, ab, ac, ad, ae, af, i, o int32
	var aE, aF, aG, p, ag, ah, q, ai, aj, r, ak, al, s, am, an, ao int32
	var j int32
	var ap, aH, aI int64
	_, _ = aw, aG
	aq = m.G0
	b = aq - 112
	m.G0 = b
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ap
	t = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ar
	aH = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aI
	if l3 == 0 {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto c
	}
	if k == 0 {
		goto l
	}
	H = l1 + l2<<2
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 29402
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 24710
	au = m.G10
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, l+98279, b)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if q == 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if r == 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		goto g
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if s == 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < am {
		goto h
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = an
	if an != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	ao = m.G1
	Fn7465(m, ao+29386, 578, ao+1473)
	a = m.M
	j = 0
e:
	m.G0 = b + 112
	return j
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if p == 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ag {
		goto d
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ah
	if ah != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 29402
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 24710
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, o+98279, b+32)
	a = m.M
	goto c
t:
	i = d + 2
	goto a
u:
	i = d + 3
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+96))
	f = *(*int32)(unsafe.Add(a, uint32(b)+100))
	g = *(*int32)(unsafe.Add(a, uint32(b)+104))
	h = *(*int32)(unsafe.Add(a, uint32(b)+108))
	n = Fn7668(m, e, f, g, h)
	a = m.M
	if e == 0 {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto i
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	if f == 0 {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aa {
		goto j
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if g == 0 {
		goto k
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		goto k
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	if ad != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	if h == 0 {
		j = n
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ae {
		j = n
		goto e
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = af
	if af != 0 {
		j = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = n
	goto e
p:
	R = 0
	S = (R - l2) & 3
	if S == R {
		G = l2
		goto v
	}
	E = b + 96 + l2<<2
	T = S
	F = l2
w:
	az = *(*int32)(unsafe.Add(a, uint32(E)))
	if az == 0 {
		i = F
		goto a
	}
	U = F + 1
	V = T + -1
	if V != 0 {
		E = E + 4
		T = V
		F = U
		goto w
	}
	G = U
v:
	if uint32(l2+-1) < 3 {
		goto b
	}
	c = b + 96 + G<<2
	d = G
x:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if aA == 0 {
		i = d
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if aB != 0 {
		goto y
	}
	i = d + 1
	goto a
q:
	D = 0
	ax = m.G1
	ay = Fn7598(m, l3, H, b+64, D, b+96, l2, k, ax+29402, D)
	a = m.M
	if ay < D {
		goto c
	}
	goto p
l:
	if l2 != 4 {
		goto s
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C
	goto b
m:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = x
	y = 0
	as = m.G1
	at = Fn7598(m, l3, H, b+64, y, b+96, l2, k, as+29402, y)
	a = m.M
	if at < y {
		goto c
	}
	if 3 < uint32(l2) {
		goto b
	}
	goto p
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = w
	goto m
o:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
	goto n
r:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < I {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = I + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	goto o
y:
	aC = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if aC == 0 {
		goto t
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if aD == 0 {
		goto u
	}
	W = 4
	X = d + W
	if X != W {
		c = c + 16
		d = X
		goto x
	}
	goto b
	goto b
}
func Fn8130(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, am, b, an, t, u, B, v, ao, ap, e, l, aq, ar, as, n int32
	var C, c, D, o, E, at, F, G, f, au, p, av, aw, ax, H, I int32
	var ay, J, K, L, N, O, g, P, az, i, aA, aB, aC, aD, aE, d int32
	var j, Q, R, S, T, U, aF, V, aG, W, aH, aI, h, X, Y, q int32
	var w, aJ, aK, aL, Z, aa, aM, aN, x, ab, ac, ad, ae, af, ag, ah int32
	var ai, y, aj, r, s, ak, al, k int32
	var aO, z int64
	_, _, _ = as, au, ax
	A = 0
	am = m.G0
	b = am - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	an = m.G1
	aO = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aO
	if l3 == A {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto a
	}
	if t == 0 {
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 19131
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 98896
	av = m.G10
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, p+98279, b)
	a = m.M
a:
	O = m.G1
	Fn7966(m, O+19046, 153, O+1698)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
h:
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		k = s
		goto c
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		k = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = s
	goto c
b:
	ai = m.G1
	Fn7966(m, ai+19046, 155, ai+1698)
	a = m.M
	y = 0
	aj = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aj == y {
		k = y
		goto c
	}
	r = aj
	s = y
	goto h
i:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	goto b
r:
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < T {
		goto j
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	if U != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	aF = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[231])))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aG)+72))
	if W == 0 {
		goto s
	}
	aH = m.T0[W].(func(*base.Module, int32, int32) int32)(m, c, V)
	a = m.M
	h = aH
t:
	if h == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	X = b + 68
	Y = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[232])))
	w = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[233])))
	if w != aJ {
		goto v
	}
	Z = 24
w:
	aa = *(*int32)(unsafe.Add(a, uint32(q+Z)))
	if aa == 0 {
		goto k
	}
	aM = m.T0[aa].(func(*base.Module, int32, int32, int32, int32) int32)(m, q, X, -2147483646, 0)
	a = m.M
	x = aM
x:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto l
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ad {
		goto m
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if x == 0 {
		goto b
	}
	r = c
	s = x
	goto h
d:
	Q = m.G1
	Fn7966(m, Q+27842, 155, Q+1698)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < R {
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = S
	if S == 0 {
		ah = j
		goto i
	}
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = P + 1
y:
	az = m.G2
	i = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[226])))
	aB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[227])))
	aC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[228])))
	aD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[229])))
	aE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[230])))
	d = Fn8124(m, aA, az+4544, aB, g, aC, aD, aE)
	a = m.M
	if d != 0 {
		goto r
	}
	j = g
	goto d
o:
	ay = *(*int32)(unsafe.Add(a, uint32(o)+152))
	J = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if J != 0 {
		g = J
		goto n
	}
	K = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < L {
		j = K
		goto d
	}
	N = m.G5
	*(*int32)(unsafe.Add(a, uint32(N))) = L + 1
	j = N
	goto d
z:
	if e == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < H {
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	if I != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
e:
	D = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[224])))
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[225])))
	if E < 1 {
		goto o
	}
	at = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if at != 28 {
		goto o
	}
	F = m.G1
	G = E + -1
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[225]))) = G
	f = *(*int32)(unsafe.Add(a, uint32(F+835812+G<<2)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
	z = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(f))) = z
	au = m.Env.PyObject_Init(m, f, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, f)
	a = m.M
	g = f
	goto n
f:
	if l2 != 1 {
		goto q
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < C {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = C + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	c = n
	goto e
g:
	v = 0
	ao = m.G1
	ap = Fn8112(m, l3, l1+l2<<2, b+64, v, b+60, l2, t, ao+19131, v)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ap < v {
		goto z
	}
	if l2 != 0 {
		c = e
		goto e
	}
	if e != 0 {
		c = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 19131
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 98896
	aq = m.G10
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, l+98279, b+32)
	a = m.M
	goto a
p:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < B {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = B + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	goto g
s:
	aI = m.Env.PyObject_GetAttr(m, c, V)
	a = m.M
	h = aI
	goto t
u:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto b
	}
	ah = d
	goto i
k:
	aN = m.Env.PyObject_VectorcallDict(m, q, X, int32(-2147483646), int32(0))
	a = m.M
	x = aN
	goto x
v:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(w)+85)))
	if aK&8 == 0 {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)+28))
	Z = aL
	goto w
}
func Fn8140(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, b, A, al, r, s, B, t, C, u, am, an, D, ao, j, E int32
	var v, ap, k, aq, ar, as, l, F, G, n, H, w, x, I, at, o int32
	var J, d, c, y, K, z, au, e, L, av, aw, h, N, O, P, Q int32
	var ax, ay, p, R, S, T, U, V, W, X, f, az, Y, Z, aa, aA int32
	var aB, aC, q, ab, ac, ad, ae, af, g, ag, ah, ai, aj, i int32
	var aD int64
	_, _, _ = as, az, aC
	ak = m.G0
	b = ak - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	A = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = al
	aD = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[236])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
	if l3 == 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto e
	}
	if r == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 9907
	az = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto s
	}
	Y = f + 5792
t:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	if l2 < 1 {
		goto u
	}
	Z = 2
v:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Z
	if l2 < 1 {
		goto w
	}
	aa = f + 24710
x:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa
	aA = m.G10
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, f+98279, b)
	a = m.M
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	ad = m.G1
	Fn7966(m, ad+9827, 180, ad+1698)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
g:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto k
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if d == 0 {
		i = g
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		i = g
		goto c
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		i = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = g
	goto c
a:
	af = m.G1
	Fn7966(m, af+9827, 181, af+1698)
	a = m.M
	g = 0
	goto g
y:
	if 1073741823 < z {
		goto a
	}
	ae = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		z = y
		goto z
	}
	K = y + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	z = K
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	au = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[238])))
	if e == 0 {
		goto y
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < L {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = L + 1
A:
	av = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[239])))
	h = m.Env.PyObject_VectorcallMethod(m, aw, b+56, int32(-2147483647), e)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto l
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		goto m
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if h == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	ax = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	p = Fn7958(m, ay, b+60, -2147483647)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < R {
		goto n
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = S
	if S != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	if p == 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < T {
		goto o
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = U
	if U != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		g = V
		goto g
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	g = X
	goto g
h:
	switch l2 + -1 {
	case 0:
		w = 0
		goto p
	case 1:
		goto B
	default:
		goto r
	}
e:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < F {
		goto b
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = G
	if G != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
i:
	u = 0
	am = m.G1
	an = Fn8112(m, l3, l1+l2<<2, b+56, u, b+72, l2, r, am+9907, u)
	a = m.M
	if an < u {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D != 0 {
		v = D
		goto C
	}
	ao = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[237])))
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < E {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = E + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	v = j
C:
	if l2 != 0 {
		d = v
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ap != 0 {
		d = v
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 9907
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 98896
	aq = m.G10
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, k+98279, b+32)
	a = m.M
	goto e
j:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	goto i
q:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto j
p:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	if w != 0 {
		d = w
		goto d
	}
	at = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[237])))
	J = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < J {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = J + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	d = o
	goto d
B:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < H {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = H + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	w = n
	goto p
s:
	Y = f + 6863
	goto t
u:
	Z = 1
	goto v
w:
	aa = f + 98896
	goto x
}
func Fn8142(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ar, b, E, as, w, x, F, y, G, z, at, au, H, av, k, I int32
	var A, aw, l, ax, ay, az, n, J, K, o, L, B, C, N, aA, p int32
	var O, f, P, q, D, Q, aB, R, S, c, aC, g, aD, T, U, V int32
	var aE, aF, aG, r, W, X, Y, aH, Z, aa, ab, ac, d, ad, ae, aI int32
	var h, aJ, aK, aL, aM, aN, s, af, ag, i, ah, ai, aj, ak, al, am int32
	var e, t, an, ao, u, ap, aq, j int32
	var aO, v int64
	_, _, _, _ = az, aC, aD, aG
	ar = m.G0
	b = ar - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	aO = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[236])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	if l3 == 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto e
	}
	if w == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 37098
	aD = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto r
	}
	T = g + 5792
s:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	if l2 < 1 {
		goto t
	}
	U = 2
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	if l2 < 1 {
		goto v
	}
	V = g + 24710
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, g+98279, b)
	a = m.M
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = X
	if X != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	Y = m.G1
	Fn7966(m, Y+37021, 186, Y+1698)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
a:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		j = e
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		j = e
		goto c
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	if aq != 0 {
		j = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	j = e
	goto c
l:
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	e = am
	goto a
h:
	ah = m.G1
	Fn7966(m, ah+37021, 186, ah+1698)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ai {
		e = 0
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aj
	ak = 0
	if aj != 0 {
		e = ak
		goto a
	}
	al = i
	am = ak
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = D
	ad = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ad {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ad + 1
x:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ae + 1
y:
	aI = m.G2
	h = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[226])))
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[243])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[244])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[245])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[230])))
	s = Fn8124(m, aJ, aI+4545, aK, d, aL, aM, aN)
	a = m.M
	if s == 0 {
		i = d
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		e = s
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag == 0 {
		al = d
		am = s
		goto l
	}
	e = s
	goto a
n:
	aH = *(*int32)(unsafe.Add(a, uint32(q)+152))
	Z = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, q, 0)
	a = m.M
	if Z != 0 {
		d = Z
		goto m
	}
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		i = aa
		goto h
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	i = ac
	goto h
d:
	P = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[241])))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[242])))
	if Q < 1 {
		goto n
	}
	aB = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if aB != 36 {
		goto n
	}
	R = m.G1
	S = Q + -1
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[242]))) = S
	c = *(*int32)(unsafe.Add(a, uint32(R+835812+S<<2)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	v = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(c))) = v
	aC = m.Env.PyObject_Init(m, c, q)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	d = c
	goto m
i:
	switch l2 + -1 {
	case 0:
		B = 0
		goto o
	case 1:
		goto z
	default:
		goto q
	}
e:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < J {
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = K
	if K != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
j:
	z = 0
	at = m.G1
	au = Fn8112(m, l3, l1+l2<<2, b+56, z, b+72, l2, w, at+37098, z)
	a = m.M
	if au < z {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H != 0 {
		A = H
		goto A
	}
	av = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[237])))
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < I {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = I + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	A = k
A:
	if l2 != 0 {
		f = A
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aw != 0 {
		f = A
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 37098
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 98896
	ax = m.G10
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, l+98279, b+32)
	a = m.M
	goto e
k:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = G + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	goto j
p:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < F {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = F + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto k
o:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < N {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = N + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	if B != 0 {
		f = B
		goto d
	}
	aA = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[237])))
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < O {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = O + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	f = p
	goto d
z:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < L {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = L + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	B = o
	goto o
r:
	T = g + 6863
	goto s
t:
	U = 1
	goto u
v:
	V = g + 98896
	goto w
}
func Fn8162(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, aq, b, ar, u, v, C, w, as, at, d, n, au, av, aw, o int32
	var D, g, E, p, F, ax, G, H, e, ay, q, az, aA, aB, I, J int32
	var aC, K, L, N, O, P, f, Q, aD, i, aE, aF, aG, aH, aI, c int32
	var j, R, S, T, U, V, W, X, Y, k, Z, aa, r, x, aJ, aK int32
	var aL, ab, ac, aM, aN, y, ad, ae, af, ag, ah, ai, aj, ak, al, h int32
	var am, z, an, s, t, ao, ap, l int32
	var aO, A int64
	_, _, _ = aw, ay, aB
	B = 0
	aq = m.G0
	b = aq - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	ar = m.G1
	aO = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aO
	if l3 == B {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto a
	}
	if u == 0 {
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
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 22722
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 98896
	az = m.G10
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, q+98279, b)
	a = m.M
a:
	P = m.G1
	Fn7966(m, P+22548, 319, P+1698)
	a = m.M
	l = 0
c:
	m.G0 = b + 80
	return l
h:
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ao {
		l = t
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ap
	if ap != 0 {
		l = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	l = t
	goto c
b:
	am = m.G1
	Fn7966(m, am+22548, h, am+1698)
	a = m.M
	z = 0
	an = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if an == z {
		l = z
		goto c
	}
	s = an
	t = z
	goto h
i:
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	h = al
	goto b
r:
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		goto j
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	Y = 0
	k = m.Env.PyList_New(m, Y)
	a = m.M
	if k == Y {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	Z = b + 68
	aa = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[232])))
	x = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[233])))
	if x != aJ {
		goto t
	}
	ab = 24
u:
	ac = *(*int32)(unsafe.Add(a, uint32(r+ab)))
	if ac == 0 {
		goto k
	}
	aM = m.T0[ac].(func(*base.Module, int32, int32, int32, int32) int32)(m, r, Z, -2147483646, 0)
	a = m.M
	y = aM
v:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto l
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < af {
		goto m
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ag
	if ag != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	if y != 0 {
		s = g
		t = y
		goto h
	}
	h = 321
	goto b
d:
	R = 321
	S = m.G1
	Fn7966(m, S+28116, R, S+1698)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		h = R
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	V = 321
	if U == 0 {
		ak = j
		al = V
		goto i
	}
	h = V
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Q {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
w:
	aD = m.G2
	i = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[226])))
	aF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[249])))
	aG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[228])))
	aH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[250])))
	aI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[230])))
	c = Fn8124(m, aE, aD+4549, aF, f, aG, aH, aI)
	a = m.M
	if c != 0 {
		goto r
	}
	j = f
	goto d
o:
	aC = *(*int32)(unsafe.Add(a, uint32(p)+152))
	K = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if K != 0 {
		f = K
		goto n
	}
	L = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < N {
		j = L
		goto d
	}
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(O))) = N + 1
	j = O
	goto d
x:
	if d == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
e:
	E = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[247])))
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[248])))
	if F < 1 {
		goto o
	}
	ax = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if ax != 28 {
		goto o
	}
	G = m.G1
	H = F + -1
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[248]))) = H
	e = *(*int32)(unsafe.Add(a, uint32(G+835812+H<<2)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	A = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = A
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(e))) = A
	ay = m.Env.PyObject_Init(m, e, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	f = e
	goto n
f:
	if l2 != 1 {
		goto q
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < D {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = D + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	g = o
	goto e
g:
	w = 0
	as = m.G1
	at = Fn8112(m, l3, l1+l2<<2, b+64, w, b+60, l2, u, as+22722, w)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if at < w {
		goto x
	}
	if l2 != 0 {
		g = d
		goto e
	}
	if d != 0 {
		g = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 22722
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 98896
	au = m.G10
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, n+98279, b+32)
	a = m.M
	goto a
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < C {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = C + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	goto g
s:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if ah <= 1073741823 {
		goto A
	}
	h = 322
	goto b
k:
	aN = m.Env.PyObject_VectorcallDict(m, r, Z, int32(-2147483646), int32(0))
	a = m.M
	y = aN
	goto v
t:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(x)+85)))
	if aK&8 == 0 {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(x)+28))
	ab = aL
	goto u
A:
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	aj = 322
	if ai != 0 {
		h = aj
		goto b
	}
	ak = c
	al = aj
	goto i
}
func Fn8163(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aw, o, d, ax, ay, O, u, az, aA, aB, i, P, aC, aD, aE, Q int32
	var R, aF, aG, S, T, U, v, p, aH, V, W, w, aI, aJ, q, b int32
	var k, j, aK, aL, X, aM, x, Y, y, Z, aa, z, A, ab, ac, aN int32
	var aO, aP, ad, ae, af, ag, ah, B, ai, r, aj, ak, aQ, al, C, aR int32
	var am, aS, aT, c, D, E, aU, l, aV, aW, F, aX, aY, aZ, e, a0 int32
	var a1, a2, a3, a4, G, an, ao, a5, n, ap, aq, a6, ar, H, a7, as int32
	var a8, a9, I, s, at, au, J, K, f, g, h, L, ba, av, t, N int32
	_ = aE
	aw = m.G0
	o = aw - 16
	m.G0 = o
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ax {
	case 0:
		goto q
	case 1:
		goto r
	default:
		N = 0
	}
j:
	m.G0 = o + 16
	return N
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7977(m, l0)
	a = m.M
	N = t
	goto j
a:
	Fn7932(m, h)
	a = m.M
	Fn7932(m, g)
	a = m.M
	L = 0
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ba == L {
		t = L
		goto b
	}
	av = m.G1
	Fn8125(m)
	a = m.M
	Fn7966(m, av+29334, f, av+1698)
	a = m.M
	t = L
	goto b
g:
	f = J
	g = K
	h = 0
	goto a
c:
	j = q
s:
	if k != 0 {
		goto t
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aL = m.G20
	X = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aK != aL {
		goto u
	}
	if X <= j {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = *(*int32)(unsafe.Add(a, uint32(aM+j<<2)))
	Y = *(*int32)(unsafe.Add(a, uint32(x)))
	if Y < 1073741824 {
		aa = Y
		z = x
		goto k
	}
	A = x
l:
	B = j + 1
	ai = A
v:
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ai
	if r == 0 {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aj {
		goto h
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ak
	if ak != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	aQ = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[252])))
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(C)+4))
	am = *(*int32)(unsafe.Add(a, uint32(aR)+72))
	if am == 0 {
		goto w
	}
	aS = m.T0[am].(func(*base.Module, int32, int32) int32)(m, C, al)
	a = m.M
	c = aS
x:
	D = 322
	E = 0
	if c == E {
		f = D
		g = E
		h = b
		goto a
	}
	aU = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[253])))
	aV = m.G5
	if l != aV {
		goto y
	}
	aW = m.G5
	if c != aW {
		goto e
	}
	n = 1
f:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto m
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if n == 0 {
		j = B
		goto s
	}
	a6 = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[254])))
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	as = *(*int32)(unsafe.Add(a, uint32(a7)+72))
	if as == 0 {
		goto z
	}
	a8 = m.T0[as].(func(*base.Module, int32, int32) int32)(m, H, ar)
	a = m.M
	I = a8
A:
	if I != 0 {
		goto B
	}
	f = 321
	g = E
	h = b
	goto a
r:
	W = *(*int32)(unsafe.Add(a, uint32(d)+16))
	w = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = w
	if l2 == w {
		goto C
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	q = aJ
	b = W
	k = aI
	goto c
q:
	ay = m.G5
	if l2 == ay {
		goto D
	}
	O = 321
	u = 0
	if l2 == u {
		J = O
		K = u
		goto g
	}
	az = m.G1
	aA = m.G10
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	m.Env.PyErr_SetString(m, aB, az+30419)
	a = m.M
	J = O
	K = u
	goto g
D:
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i == 0 {
		P = m.G1
		*(*int32)(unsafe.Add(a, uint32(o))) = P + 91938
		aC = m.G27
		aD = *(*int32)(unsafe.Add(a, uint32(aC)))
		aE = m.Env.PyErr_Format(m, aD, P+11032, o)
		a = m.M
		Q = 0
		f = 322
		g = Q
		h = Q
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aF = m.G20
	if R == aF {
		goto E
	}
	aG = m.G21
	if R != aG {
		goto F
	}
E:
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if S <= 1073741823 {
		goto G
	}
	q = 0
	b = i
	k = 0
	goto c
F:
	U = 322
	v = 0
	p = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if p == v {
		J = U
		K = v
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(p)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aH)+112))
	if V == 0 {
		f = U
		g = v
		h = p
		goto a
	}
	q = -1
	b = p
	k = V
	goto c
G:
	*(*int32)(unsafe.Add(a, uint32(i))) = S + 1
	T = 0
	q = T
	b = i
	k = T
	goto c
C:
	f = 321
	g = w
	h = W
	goto a
d:
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ad {
		goto n
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	if ae != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
n:
	af = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ag {
		t = af
		goto b
	}
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag + 1
	t = ah
	goto b
t:
	ab = m.T0[k].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if ab != 0 {
		B = j
		ai = ab
		goto v
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto d
	}
	aN = m.G22
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = Fn7990(m, ac, aO)
	a = m.M
	if aP != 0 {
		goto H
	}
	f = 322
	g = 0
	h = b
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(z))) = aa + 1
	A = z
	goto l
u:
	if X <= j {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(b+16+j<<2)))
	Z = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Z {
		A = y
		goto l
	}
	aa = Z
	z = y
	goto k
H:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d
w:
	aT = m.Env.PyObject_GetAttr(m, C, al)
	a = m.M
	c = aT
	goto x
I:
	a5 = m.Env.PyUnicode_Equal(m, c, l)
	a = m.M
	n = base.B2i32(a5 != 0)
	goto f
e:
	e = m.Env.PyObject_RichCompare(m, c, l, int32(2))
	a = m.M
	if e != 0 {
		goto J
	}
	f = D
	g = c
	h = b
	goto a
y:
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = m.G35
	if F == aX {
		goto e
	}
	aY = m.G36
	if F != aY {
		goto K
	}
	if c != l {
		goto e
	}
	n = 1
	goto f
K:
	aZ = m.G17
	if F != aZ {
		goto e
	}
	if c != l {
		goto I
	}
	n = 1
	goto f
J:
	a0 = m.G31
	if e == a0 {
		goto o
	}
	a1 = m.G30
	if e == a1 {
		goto o
	}
	a2 = m.G5
	if e != a2 {
		goto L
	}
o:
	a3 = m.G31
	G = base.B2i32(e == a3)
M:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	if 0 <= G {
		n = G
		goto f
	}
	f = D
	g = c
	h = b
	goto a
L:
	a4 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	G = a4
	goto M
z:
	a9 = m.Env.PyObject_GetAttr(m, H, ar)
	a = m.M
	I = a9
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = B
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if s == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < at {
		goto i
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = au
	if au != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	N = I
	goto j
}
func Fn8165(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aw, o, d, ax, ay, O, u, az, aA, aB, i, P, aC, aD, aE, Q int32
	var R, aF, aG, S, T, U, v, p, aH, V, W, w, aI, aJ, q, b int32
	var k, j, aK, aL, X, aM, x, Y, y, Z, aa, z, A, ab, ac, aN int32
	var aO, aP, ad, ae, af, ag, ah, B, ai, r, aj, ak, aQ, al, C, aR int32
	var am, aS, aT, c, D, E, aU, l, aV, aW, F, aX, aY, aZ, e, a0 int32
	var a1, a2, a3, a4, G, an, ao, a5, n, ap, aq, a6, ar, H, a7, as int32
	var a8, a9, I, s, at, au, J, K, f, g, h, L, ba, av, t, N int32
	_ = aE
	aw = m.G0
	o = aw - 16
	m.G0 = o
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ax {
	case 0:
		goto q
	case 1:
		goto r
	default:
		N = 0
	}
j:
	m.G0 = o + 16
	return N
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7977(m, l0)
	a = m.M
	N = t
	goto j
a:
	Fn7932(m, h)
	a = m.M
	Fn7932(m, g)
	a = m.M
	L = 0
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ba == L {
		t = L
		goto b
	}
	av = m.G1
	Fn8125(m)
	a = m.M
	Fn7966(m, av+29334, f, av+1698)
	a = m.M
	t = L
	goto b
g:
	f = J
	g = K
	h = 0
	goto a
c:
	j = q
s:
	if k != 0 {
		goto t
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aL = m.G20
	X = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aK != aL {
		goto u
	}
	if X <= j {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = *(*int32)(unsafe.Add(a, uint32(aM+j<<2)))
	Y = *(*int32)(unsafe.Add(a, uint32(x)))
	if Y < 1073741824 {
		aa = Y
		z = x
		goto k
	}
	A = x
l:
	B = j + 1
	ai = A
v:
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ai
	if r == 0 {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aj {
		goto h
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ak
	if ak != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	aQ = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[252])))
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(C)+4))
	am = *(*int32)(unsafe.Add(a, uint32(aR)+72))
	if am == 0 {
		goto w
	}
	aS = m.T0[am].(func(*base.Module, int32, int32) int32)(m, C, al)
	a = m.M
	c = aS
x:
	D = 327
	E = 0
	if c == E {
		f = D
		g = E
		h = b
		goto a
	}
	aU = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[253])))
	aV = m.G5
	if l != aV {
		goto y
	}
	aW = m.G5
	if c != aW {
		goto e
	}
	n = 1
f:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto m
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if n == 0 {
		j = B
		goto s
	}
	a6 = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[255])))
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	as = *(*int32)(unsafe.Add(a, uint32(a7)+72))
	if as == 0 {
		goto z
	}
	a8 = m.T0[as].(func(*base.Module, int32, int32) int32)(m, H, ar)
	a = m.M
	I = a8
A:
	if I != 0 {
		goto B
	}
	f = 326
	g = E
	h = b
	goto a
r:
	W = *(*int32)(unsafe.Add(a, uint32(d)+16))
	w = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = w
	if l2 == w {
		goto C
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	q = aJ
	b = W
	k = aI
	goto c
q:
	ay = m.G5
	if l2 == ay {
		goto D
	}
	O = 326
	u = 0
	if l2 == u {
		J = O
		K = u
		goto g
	}
	az = m.G1
	aA = m.G10
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	m.Env.PyErr_SetString(m, aB, az+30419)
	a = m.M
	J = O
	K = u
	goto g
D:
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i == 0 {
		P = m.G1
		*(*int32)(unsafe.Add(a, uint32(o))) = P + 91938
		aC = m.G27
		aD = *(*int32)(unsafe.Add(a, uint32(aC)))
		aE = m.Env.PyErr_Format(m, aD, P+11032, o)
		a = m.M
		Q = 0
		f = 327
		g = Q
		h = Q
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aF = m.G20
	if R == aF {
		goto E
	}
	aG = m.G21
	if R != aG {
		goto F
	}
E:
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if S <= 1073741823 {
		goto G
	}
	q = 0
	b = i
	k = 0
	goto c
F:
	U = 327
	v = 0
	p = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if p == v {
		J = U
		K = v
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(p)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aH)+112))
	if V == 0 {
		f = U
		g = v
		h = p
		goto a
	}
	q = -1
	b = p
	k = V
	goto c
G:
	*(*int32)(unsafe.Add(a, uint32(i))) = S + 1
	T = 0
	q = T
	b = i
	k = T
	goto c
C:
	f = 326
	g = w
	h = W
	goto a
d:
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ad {
		goto n
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	if ae != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
n:
	af = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ag {
		t = af
		goto b
	}
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag + 1
	t = ah
	goto b
t:
	ab = m.T0[k].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if ab != 0 {
		B = j
		ai = ab
		goto v
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto d
	}
	aN = m.G22
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = Fn7990(m, ac, aO)
	a = m.M
	if aP != 0 {
		goto H
	}
	f = 327
	g = 0
	h = b
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(z))) = aa + 1
	A = z
	goto l
u:
	if X <= j {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(b+16+j<<2)))
	Z = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Z {
		A = y
		goto l
	}
	aa = Z
	z = y
	goto k
H:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d
w:
	aT = m.Env.PyObject_GetAttr(m, C, al)
	a = m.M
	c = aT
	goto x
I:
	a5 = m.Env.PyUnicode_Equal(m, c, l)
	a = m.M
	n = base.B2i32(a5 != 0)
	goto f
e:
	e = m.Env.PyObject_RichCompare(m, c, l, int32(2))
	a = m.M
	if e != 0 {
		goto J
	}
	f = D
	g = c
	h = b
	goto a
y:
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = m.G35
	if F == aX {
		goto e
	}
	aY = m.G36
	if F != aY {
		goto K
	}
	if c != l {
		goto e
	}
	n = 1
	goto f
K:
	aZ = m.G17
	if F != aZ {
		goto e
	}
	if c != l {
		goto I
	}
	n = 1
	goto f
J:
	a0 = m.G31
	if e == a0 {
		goto o
	}
	a1 = m.G30
	if e == a1 {
		goto o
	}
	a2 = m.G5
	if e != a2 {
		goto L
	}
o:
	a3 = m.G31
	G = base.B2i32(e == a3)
M:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	if 0 <= G {
		n = G
		goto f
	}
	f = D
	g = c
	h = b
	goto a
L:
	a4 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	G = a4
	goto M
z:
	a9 = m.Env.PyObject_GetAttr(m, H, ar)
	a = m.M
	I = a9
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = B
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if s == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < at {
		goto i
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = au
	if au != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	N = I
	goto j
}
func Fn8359(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aq, b, t, ar, k, H, u, I, v, J, w, K, x, L, y, as int32
	var at, z, N, A, O, B, P, C, Q, l, au, av, aw, D, ax, ay int32
	var R, S, E, T, F, az, U, V, G, c, d, aA, aB, aC, aD, W int32
	var X, e, f, g, h, n, Y, Z, aa, ab, ac, ad, ae, af, i, o int32
	var aE, aF, aG, p, ag, ah, q, ai, aj, r, ak, al, s, am, an, ao int32
	var j int32
	var ap, aH, aI int64
	_, _ = aw, aG
	aq = m.G0
	b = aq - 112
	m.G0 = b
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ap
	t = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ar
	aH = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[257])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[258])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aI
	if l3 == 0 {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto c
	}
	if k == 0 {
		goto l
	}
	H = l1 + l2<<2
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 19821
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 24710
	au = m.G10
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, l+98279, b)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if q == 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if r == 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		goto g
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if s == 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < am {
		goto h
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = an
	if an != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	ao = m.G1
	Fn7966(m, ao+19794, 3143, ao+1698)
	a = m.M
	j = 0
e:
	m.G0 = b + 112
	return j
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if p == 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ag {
		goto d
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ah
	if ah != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 19821
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 24710
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, o+98279, b+32)
	a = m.M
	goto c
t:
	i = d + 2
	goto a
u:
	i = d + 3
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+96))
	f = *(*int32)(unsafe.Add(a, uint32(b)+100))
	g = *(*int32)(unsafe.Add(a, uint32(b)+104))
	h = *(*int32)(unsafe.Add(a, uint32(b)+108))
	n = Fn8360(m, e, f, g, h)
	a = m.M
	if e == 0 {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto i
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	if f == 0 {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aa {
		goto j
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if g == 0 {
		goto k
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		goto k
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	if ad != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	if h == 0 {
		j = n
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ae {
		j = n
		goto e
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = af
	if af != 0 {
		j = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = n
	goto e
p:
	R = 0
	S = (R - l2) & 3
	if S == R {
		G = l2
		goto v
	}
	E = b + 96 + l2<<2
	T = S
	F = l2
w:
	az = *(*int32)(unsafe.Add(a, uint32(E)))
	if az == 0 {
		i = F
		goto a
	}
	U = F + 1
	V = T + -1
	if V != 0 {
		E = E + 4
		T = V
		F = U
		goto w
	}
	G = U
v:
	if uint32(l2+-1) < 3 {
		goto b
	}
	c = b + 96 + G<<2
	d = G
x:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if aA == 0 {
		i = d
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if aB != 0 {
		goto y
	}
	i = d + 1
	goto a
q:
	D = 0
	ax = m.G1
	ay = Fn8112(m, l3, H, b+64, D, b+96, l2, k, ax+19821, D)
	a = m.M
	if ay < D {
		goto c
	}
	goto p
l:
	if l2 != 4 {
		goto s
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C
	goto b
m:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = x
	y = 0
	as = m.G1
	at = Fn8112(m, l3, H, b+64, y, b+96, l2, k, as+19821, y)
	a = m.M
	if at < y {
		goto c
	}
	if 3 < uint32(l2) {
		goto b
	}
	goto p
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = w
	goto m
o:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
	goto n
r:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < I {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = I + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	goto o
y:
	aC = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if aC == 0 {
		goto t
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if aD == 0 {
		goto u
	}
	W = 4
	X = d + W
	if X != W {
		c = c + 16
		d = X
		goto x
	}
	goto b
	goto b
}
func Fn8418(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, ap, b, aq, v, w, F, ar, as, f, G, o, at, au, av, p int32
	var H, x, I, aw, y, ax, h, J, q, ay, az, aA, K, L, N, aB int32
	var aC, aD, O, d, aE, aF, z, A, P, Q, R, S, g, i, T, U int32
	var c, V, W, X, Y, aG, aH, aI, aJ, Z, aa, ab, ac, ad, j, ae int32
	var af, aK, aL, aM, aN, aO, aP, ag, ah, ai, k, l, aj, r, s, ak int32
	var B, aQ, C, t, D, al, e, u, am, an, ao, n int32
	var aR int64
	_, _ = av, aA
	E = 0
	ap = m.G0
	b = ap - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	aq = m.G1
	aR = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aR
	if l3 == E {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto a
	}
	if v == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 48
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 98896
	ay = m.G10
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, q+98279, b)
	a = m.M
a:
	ao = m.G1
	Fn8378(m, ao+31, 45, ao+1789)
	a = m.M
	n = 0
d:
	m.G0 = b + 64
	return n
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if u == 0 {
		n = e
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < am {
		n = e
		goto d
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = an
	if an != 0 {
		n = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	n = e
	goto d
l:
	if 1073741823 < C {
		e = t
		goto b
	}
	al = C + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = al
	if al != 0 {
		e = t
		goto b
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	e = t
	goto b
m:
	aQ = *(*int32)(unsafe.Add(a, uint32(B)))
	C = aQ
	t = ak
	D = B
	goto l
e:
	if s == 0 {
		e = r
		goto b
	}
	ak = r
	B = s
	goto m
c:
	aj = m.G1
	Fn8378(m, aj+31, k, aj+1789)
	a = m.M
	r = 0
	s = l
	goto e
f:
	k = 50
	l = 0
	goto c
g:
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aF = m.G43
	if aE == aF {
		goto t
	}
	g = 0
	i = d
	T = b + 60
	U = -2147483647
u:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	c = Fn8385(m, i, T, U)
	a = m.M
	if g == 0 {
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		goto h
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < X {
		goto n
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Y
	if Y != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	if c == 0 {
		goto f
	}
	aG = m.G31
	if c == aG {
		goto o
	}
	aH = m.G30
	if c == aH {
		goto o
	}
	aI = m.G5
	if c != aI {
		goto v
	}
o:
	aJ = m.G31
	aa = base.B2i32(c == aJ)
w:
	if aa != 0 {
		goto x
	}
	ab = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ac {
		r = ab
		s = c
		goto e
	}
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(ad))) = ac + 1
	r = ad
	s = c
	goto e
y:
	N = m.Env.PyErr_Occurred(m)
	a = m.M
	if N == 0 {
		goto z
	}
	aB = m.G11
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_GivenExceptionMatches(m, N, aC)
	a = m.M
	if aD == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
z:
	O = Fn8384(m, y)
	a = m.M
	if O == 0 {
		goto f
	}
	d = O
	goto g
A:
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
i:
	I = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[260])))
	y = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[261])))
	ax = *(*int32)(unsafe.Add(a, uint32(y)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, aw, y, ax)
	a = m.M
	if h == 0 {
		goto y
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		d = h
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = J + 1
	d = h
	goto g
j:
	if l2 != 1 {
		goto s
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < H {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = H + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	x = p
	goto i
k:
	ar = m.G1
	as = Fn8419(m, l3, l1+l2<<2, b+56, b+52, l2, v, ar+48)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if as < 0 {
		goto A
	}
	if l2 != 0 {
		x = f
		goto i
	}
	if f != 0 {
		x = f
		goto i
	}
	G = 48
	*(*int32)(unsafe.Add(a, uint32(b+G))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + G
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 98896
	at = m.G10
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, o+98279, b+32)
	a = m.M
	goto a
r:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < F {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = F + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	goto k
t:
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < P {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = P + 1
D:
	Q = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Q {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Q + 1
E:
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
	g = A
	i = z
	T = b + 56
	U = 2
	goto u
v:
	Z = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= Z {
		aa = Z
		goto w
	}
	k = 51
	l = c
	goto c
x:
	j = Fn8420(m, c, 9, 0)
	a = m.M
	if j == 0 {
		k = 53
		l = c
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ae {
		goto q
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = af
	if af != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	aK = m.G5
	if j != aK {
		goto F
	}
	aL = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[262])))
	aN = Fn8421(m, c, 9, aM)
	a = m.M
	if !(0 <= aN) {
		k = 54
		l = c
		goto c
	}
F:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aP = m.G21
	if aO != aP {
		goto G
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if ag <= 1073741823 {
		goto H
	}
	e = c
	goto b
G:
	ai = m.Env.PySequence_Tuple(m, c)
	a = m.M
	if ai != 0 {
		ak = ai
		B = c
		goto m
	}
	k = 55
	l = c
	goto c
H:
	ah = ag + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	C = ah
	t = c
	D = c
	goto l
}
func Fn8628(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, ah, b, E, k, F, r, G, s, H, t, I, u, ai, aj, v int32
	var J, w, K, x, L, l, ak, al, am, y, an, ao, N, O, z, A int32
	var ap, B, C, d, e, aq, ar, as, at, P, f, g, c, Q, au, av int32
	var h, R, S, T, U, V, W, X, Y, Z, i, n, aw, ax, ay, o int32
	var aa, ab, p, ac, ad, q, ae, af, ag, j int32
	var az, aA int64
	_, _ = am, ay
	D = 0
	ah = m.G0
	b = ah - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	E = m.G1
	az = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
	if l3 == D {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto c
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 59955
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 24710
	ak = m.G10
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, l+98279, b)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if p == 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ad
	if ad != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if q == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	ag = m.G1
	Fn8517(m, ag+59928, 329, ag+2022)
	a = m.M
	j = 0
e:
	m.G0 = b + 96
	return j
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if o == 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aa {
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	if ab != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 59955
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 24710
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+98279, b+32)
	a = m.M
	goto c
r:
	i = e + 2
	goto a
s:
	i = e + 3
	goto a
t:
	i = l2 + A
	goto a
b:
	f = *(*int32)(unsafe.Add(a, uint32(b)+88))
	g = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Q + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	h = m.Env.PyObject_VectorcallMethod(m, av, b+64, int32(-2147483645), int32(0))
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
	if h != 0 {
		goto v
	}
	T = m.G1
	Fn8517(m, T+59928, 334, T+2022)
	a = m.M
v:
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
	if g == 0 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < W {
		goto h
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	if X != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	if f == 0 {
		j = h
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Y {
		j = h
		goto e
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if Z != 0 {
		j = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = h
	goto e
n:
	N = 3
	O = l2 & N
	if O == N {
		C = l2
		goto w
	}
	z = b + 80 + l2<<2
	A = 0
x:
	ap = *(*int32)(unsafe.Add(a, uint32(z)))
	if ap == 0 {
		goto t
	}
	B = A + 1
	if O^B != 3 {
		z = z + 4
		A = B
		goto x
	}
	C = l2 + B
w:
	if uint32(l2) < 3 {
		goto b
	}
	d = b + 80 + C<<2
	e = C
y:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if aq == 0 {
		i = e
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ar != 0 {
		goto z
	}
	i = e + 1
	goto a
o:
	y = 0
	an = m.G1
	ao = Fn8592(m, l3, F, b+64, y, b+80, l2, k, an+59955, y)
	a = m.M
	if ao < y {
		goto c
	}
	goto n
i:
	if l2 != 3 {
		goto q
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	goto b
j:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < I {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = I + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	u = 0
	ai = m.G1
	aj = Fn8592(m, l3, F, b+64, u, b+80, l2, k, ai+59955, u)
	a = m.M
	if aj < u {
		goto c
	}
	if 2 < uint32(l2) {
		goto b
	}
	goto n
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < H {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = H + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	goto j
p:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	goto k
z:
	as = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if as == 0 {
		goto r
	}
	at = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if at == 0 {
		goto s
	}
	P = e + 4
	if P != 3 {
		d = d + 16
		e = P
		goto y
	}
	goto b
	goto b
}
func Fn9189(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, b, z, ai, k, A, s, B, t, C, aj, ak, u, D, v, E int32
	var l, al, am, an, ao, ap, F, w, x, G, aq, H, I, y, e, f int32
	var ar, as, at, au, J, av, K, d, g, aw, L, ax, ay, c, az, aA int32
	var N, n, O, aB, aC, aD, P, o, Q, R, aE, S, T, U, V, W int32
	var X, h, Y, Z, aa, ab, i, p, aF, aG, aH, q, ac, ad, r, ae int32
	var af, ag, j int32
	var aI int64
	_, _ = an, aH
	ah = m.G0
	b = ah - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	z = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	aI = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[267])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aI
	if l3 == 0 {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto i
	}
	A = l1 + l2<<2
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 34548
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 24710
	al = m.G10
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+98279, b)
	a = m.M
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ae {
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = af
	if af != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	ag = m.G1
	Fn9098(m, ag+34515, 65, ag+1671)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ac {
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ad
	if ad != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 34548
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 24710
	aF = m.G10
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, p+98279, b+32)
	a = m.M
	goto b
s:
	i = e + 2
	goto a
t:
	i = e + 3
	goto a
e:
	av = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[268])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	L = *(*int32)(unsafe.Add(a, uint32(aw)+72))
	if L == 0 {
		goto u
	}
	ax = m.T0[L].(func(*base.Module, int32, int32) int32)(m, g, K)
	a = m.M
	c = ax
v:
	if c == 0 {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aA = m.G20
	if az != aA {
		goto w
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if N <= n {
		goto k
	}
	if n <= N>>1 {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = O + 1
x:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n + 1
	aB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(aB+n<<2))) = d
f:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		h = V
		goto m
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	h = X
m:
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Y {
		goto n
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	if Z != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if d == 0 {
		j = h
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		j = h
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = h
	goto d
o:
	F = (2 - l2) & 3
	if F == 0 {
		y = l2
		goto y
	}
	w = l2
	x = b + 72 + l2<<2
	G = F
z:
	aq = *(*int32)(unsafe.Add(a, uint32(x)))
	if aq == 0 {
		i = w
		goto a
	}
	H = w + 1
	I = G + -1
	if I != 0 {
		w = H
		x = x + 4
		G = I
		goto z
	}
	y = H
y:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = y
	f = b + 72 + y<<2
A:
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if ar == 0 {
		i = e
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if as != 0 {
		goto B
	}
	i = e + 1
	goto a
p:
	ao = m.G1
	ap = Fn9184(m, l3, A, b+56, b+72, l2, k, ao+34548)
	a = m.M
	if ap < 0 {
		goto b
	}
	goto o
i:
	if l2 != 2 {
		goto r
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < E {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = E + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto e
j:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	aj = m.G1
	ak = Fn9184(m, l3, A, b+56, b+72, l2, k, aj+34548)
	a = m.M
	if ak < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto o
q:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto j
B:
	at = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if at == 0 {
		goto s
	}
	au = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if au == 0 {
		goto t
	}
	J = e + 4
	if J != 2 {
		e = J
		f = f + 16
		goto A
	}
	goto e
u:
	ay = m.Env.PyObject_GetAttr(m, g, K)
	a = m.M
	c = ay
	goto v
h:
	Fn9077(m, c)
	a = m.M
	S = m.G1
	Fn9098(m, S+34515, 66, S+1671)
	a = m.M
	h = 0
	goto m
k:
	aE = m.Env.PyList_Append(m, c, d)
	a = m.M
	if 0 <= aE {
		goto f
	}
	goto h
w:
	aC = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	P = 0
	o = m.Env.PyObject_VectorcallMethod(m, aD, b+56, int32(-2147483646), P)
	a = m.M
	if o == P {
		goto h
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
	goto f
}
func Fn9416(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, aq, b, ar, v, w, B, as, at, e, n, au, av, aw, o, C int32
	var c, D, p, E, ax, F, G, f, ay, q, az, aA, aB, H, I, aC int32
	var J, K, L, N, O, g, P, aD, j, aE, aF, aG, aH, aI, d, k int32
	var Q, R, S, T, U, V, W, aJ, X, aK, Y, aL, aM, h, Z, aa int32
	var r, x, aN, aO, aP, ab, ac, aQ, aR, y, ad, ae, af, ag, ah, ai int32
	var aj, ak, al, i, am, z, an, s, t, ao, ap, l int32
	var aS, u int64
	_, _, _ = aw, ay, aB
	A = 0
	aq = m.G0
	b = aq - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	ar = m.G1
	aS = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[270])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aS
	if l3 == A {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto a
	}
	if v == 0 {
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
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 88012
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 98896
	az = m.G10
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, q+98279, b)
	a = m.M
a:
	O = m.G1
	Fn9254(m, O+87956, 564, O+1766)
	a = m.M
	l = 0
c:
	m.G0 = b + 80
	return l
h:
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ao {
		l = t
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ap
	if ap != 0 {
		l = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	l = t
	goto c
b:
	am = m.G1
	Fn9254(m, am+87956, i, am+1766)
	a = m.M
	z = 0
	an = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if an == z {
		l = z
		goto c
	}
	s = an
	t = z
	goto h
i:
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	i = ak
	goto b
r:
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		goto j
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	aJ = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[278])))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aK)+72))
	if Y == 0 {
		goto s
	}
	aL = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, c, X)
	a = m.M
	h = aL
t:
	if h == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	Z = b + 68
	aa = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[279])))
	x = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[280])))
	if x != aN {
		goto v
	}
	ab = 24
w:
	ac = *(*int32)(unsafe.Add(a, uint32(r+ab)))
	if ac == 0 {
		goto k
	}
	aQ = m.T0[ac].(func(*base.Module, int32, int32, int32, int32) int32)(m, r, Z, -2147483646, 0)
	a = m.M
	y = aQ
x:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto l
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < af {
		goto m
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ag
	if ag != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if y != 0 {
		s = c
		t = y
		goto h
	}
	i = 565
	goto b
d:
	Q = 565
	R = m.G1
	Fn9254(m, R+29226, Q, R+1766)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < S {
		i = Q
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	U = 565
	if T == 0 {
		ak = U
		al = k
		goto i
	}
	i = U
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = P + 1
y:
	aD = m.G2
	j = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[273])))
	aF = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[274])))
	aG = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[275])))
	aH = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[276])))
	aI = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[277])))
	d = Fn9407(m, aE, aD+5242, aF, g, aG, aH, aI)
	a = m.M
	if d != 0 {
		goto r
	}
	k = g
	goto d
o:
	aC = *(*int32)(unsafe.Add(a, uint32(p)+152))
	J = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if J != 0 {
		g = J
		goto n
	}
	K = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < L {
		k = K
		goto d
	}
	N = m.G5
	*(*int32)(unsafe.Add(a, uint32(N))) = L + 1
	k = N
	goto d
z:
	if e == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < H {
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	if I != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
e:
	D = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[271])))
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[272])))
	if E < 1 {
		goto o
	}
	ax = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if ax != 32 {
		goto o
	}
	F = m.G1
	G = E + -1
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[272]))) = G
	f = *(*int32)(unsafe.Add(a, uint32(F+848532+G<<2)+1420))
	u = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(f))) = u
	ay = m.Env.PyObject_Init(m, f, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, f)
	a = m.M
	g = f
	goto n
f:
	if l2 != 1 {
		goto q
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < C {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = C + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	c = o
	goto e
g:
	as = m.G1
	at = Fn9343(m, l3, l1+l2<<2, b+64, b+60, l2, v, as+88012)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if at < 0 {
		goto z
	}
	if l2 != 0 {
		c = e
		goto e
	}
	if e != 0 {
		c = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 88012
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 98896
	au = m.G10
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, n+98279, b+32)
	a = m.M
	goto a
p:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < B {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = B + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	goto g
s:
	aM = m.Env.PyObject_GetAttr(m, c, X)
	a = m.M
	h = aM
	goto t
u:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if ah <= 1073741823 {
		goto C
	}
	i = 566
	goto b
k:
	aR = m.Env.PyObject_VectorcallDict(m, r, Z, int32(-2147483646), int32(0))
	a = m.M
	y = aR
	goto x
v:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(x)+85)))
	if aO&8 == 0 {
		goto k
	}
	aP = *(*int32)(unsafe.Add(a, uint32(x)+28))
	ab = aP
	goto w
C:
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	aj = 566
	if ai != 0 {
		i = aj
		goto b
	}
	ak = aj
	al = d
	goto i
}
func Fn9420(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var an, b, y, ao, q, r, z, s, A, ap, aq, B, ar, C, as, D int32
	var t, at, j, au, av, aw, k, E, F, l, G, u, v, H, ax, I int32
	var ay, J, c, g, K, az, aA, L, d, aB, N, O, P, aC, aD, aE int32
	var n, Q, R, S, aF, T, aG, U, aH, e, V, W, X, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, Y, Z, aa, aQ, ab, aR, aS, ac, ad, ae, af int32
	var w, x, ag, f, h, ah, ai, o, aj, ak, p, al, am, i int32
	var aT int64
	_, _, _, _ = aw, aB, aE, aM
	an = m.G0
	b = an - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	y = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ao
	aT = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[282])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aT
	if l3 == 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto d
	}
	if q == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 14123
	aB = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto r
	}
	N = d + 5792
s:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N
	if l2 < 1 {
		goto t
	}
	O = 2
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	if l2 < 1 {
		goto v
	}
	P = d + 24710
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P
	aC = m.G10
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, d+98279, b)
	a = m.M
a:
	n = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if n == 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		goto e
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	if R != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
e:
	S = m.G1
	Fn9254(m, S+14069, 572, S+1766)
	a = m.M
	i = 0
b:
	m.G0 = b + 96
	return i
f:
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ah {
		goto l
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ai
	if ai != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	o = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if o == 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aj {
		goto g
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ak
	if ak != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
g:
	p = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if p == 0 {
		i = f
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < al {
		i = f
		goto b
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = am
	if am != 0 {
		i = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	i = f
	goto b
h:
	ag = m.G1
	Fn9254(m, ag+14069, w, ag+1766)
	a = m.M
	f = 0
	h = x
	goto f
m:
	V = *(*int32)(unsafe.Add(a, uint32(g)+4))
	W = *(*int32)(unsafe.Add(a, uint32(V)+56))
	if W == 0 {
		goto x
	}
	X = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if X != 0 {
		goto y
	}
x:
	aI = *(*int32)(unsafe.Add(a, uint32(V)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aI
	aJ = m.G1
	aK = m.G10
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, aJ+11081, b+32)
	a = m.M
z:
	w = 575
	x = e
	goto h
A:
	aF = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < T {
		goto n
	}
	aG = m.G5
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = U
	if U != 0 {
		goto n
	}
	aH = m.G5
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
n:
	e = L
	goto m
c:
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 1
B:
	az = m.G5
	if c != az {
		e = c
		goto m
	}
	aA = m.G5
	L = m.Env.PyList_New(m, int32(0))
	a = m.M
	if L != 0 {
		goto A
	}
	w = 574
	x = aA
	goto h
i:
	switch l2 + -1 {
	case 0:
		u = 0
		goto o
	case 1:
		goto C
	default:
		goto q
	}
d:
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if k == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < E {
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = F
	if F != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
j:
	ap = m.G1
	aq = Fn9343(m, l3, l1+l2<<2, b+72, b+88, l2, q, ap+14123)
	a = m.M
	if aq < 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if B != 0 {
		t = B
		goto D
	}
	ar = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < C {
		goto E
	}
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(as))) = C + 1
E:
	D = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = D
	t = D
D:
	if l2 != 0 {
		c = t
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if at != 0 {
		c = t
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j + 14123
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j + 98896
	au = m.G10
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, j+98279, b+48)
	a = m.M
	goto d
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < A {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = A + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	goto j
p:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < z {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = z + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = r
	goto k
o:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	if u != 0 {
		c = u
		goto c
	}
	ax = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < I {
		goto I
	}
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(ay))) = I + 1
I:
	J = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = J
	c = J
	goto c
C:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < G {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = G + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	u = l
	goto o
r:
	N = d + 6863
	goto s
t:
	O = 1
	goto u
v:
	P = d + 98896
	goto w
y:
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[283])))
	aP = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, g, aO, e)
	a = m.M
	if aP < 0 {
		goto z
	}
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[284])))
	aa = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[278])))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aQ)+76))
	if ab == 0 {
		goto K
	}
	aR = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, g, aa, Z)
	a = m.M
	ac = aR
L:
	if 0 <= ac {
		goto M
	}
	w = 576
	x = e
	goto h
K:
	aS = m.Env.PyObject_SetAttr(m, g, aa, Z)
	a = m.M
	ac = aS
	goto L
M:
	ad = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ae {
		f = ad
		h = e
		goto f
	}
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(af))) = ae + 1
	f = af
	h = e
	goto f
}
func Fn9735(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ar, b, B, as, u, v, C, w, D, at, au, E, av, F, aw, G int32
	var x, ax, j, ay, az, aA, k, H, I, l, J, y, z, K, aB, L int32
	var aC, N, f, O, n, A, P, aD, Q, R, c, aE, g, aF, S, T int32
	var U, aG, aH, aI, o, V, W, X, aJ, Y, Z, aa, ab, d, ac, ad int32
	var aK, p, aL, aM, ae, aN, q, af, ag, h, ah, ai, aj, ak, al, am int32
	var e, r, an, ao, s, ap, aq, i int32
	var aO, t int64
	_, _, _, _ = aA, aE, aF, aI
	ar = m.G0
	b = ar - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	B = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	aO = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	if l3 == 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto e
	}
	if u == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 30258
	aF = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto r
	}
	S = g + 5792
s:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	if l2 < 1 {
		goto t
	}
	T = 2
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = T
	if l2 < 1 {
		goto v
	}
	U = g + 24710
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U
	aG = m.G10
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, g+98279, b)
	a = m.M
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < V {
		goto f
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = W
	if W != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	X = m.G1
	Fn9635(m, X+30242, 32, X+1124)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
a:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		i = e
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ap {
		i = e
		goto c
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aq
	if aq != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	i = e
	goto c
l:
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	e = am
	goto a
h:
	ah = m.G1
	Fn9635(m, ah+30242, 32, ah+1124)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ai {
		e = 0
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aj
	ak = 0
	if aj != 0 {
		e = ak
		goto a
	}
	al = h
	am = ak
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = A
	ac = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ac {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ac + 1
x:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ad + 1
y:
	aK = m.G2
	p = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[289])))
	aM = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[290])))
	ae = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[291])))
	aN = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[292])))
	q = Fn9726(m, aL, aK+5456, aM, d, ae, ae, aN)
	a = m.M
	if q == 0 {
		h = d
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		e = q
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag == 0 {
		al = d
		am = q
		goto l
	}
	e = q
	goto a
n:
	aJ = *(*int32)(unsafe.Add(a, uint32(n)+152))
	Y = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if Y != 0 {
		d = Y
		goto m
	}
	Z = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aa {
		h = Z
		goto h
	}
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa + 1
	h = ab
	goto h
d:
	O = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[287])))
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[288])))
	if P < 1 {
		goto n
	}
	aD = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aD != 36 {
		goto n
	}
	Q = m.G1
	R = P + -1
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[288]))) = R
	c = *(*int32)(unsafe.Add(a, uint32(Q+851924+R<<2)+464))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	t = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(c))) = t
	aE = m.Env.PyObject_Init(m, c, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	d = c
	goto m
i:
	switch l2 + -1 {
	case 0:
		y = 0
		goto o
	case 1:
		goto z
	default:
		goto q
	}
e:
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if k == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < H {
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = I
	if I != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
j:
	at = m.G1
	au = Fn9724(m, l3, l1+l2<<2, b+56, b+72, l2, u, at+30258)
	a = m.M
	if au < 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E != 0 {
		x = E
		goto A
	}
	av = m.G30
	F = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < F {
		goto B
	}
	aw = m.G30
	*(*int32)(unsafe.Add(a, uint32(aw))) = F + 1
B:
	G = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	x = G
A:
	if l2 != 0 {
		f = x
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ax != 0 {
		f = x
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 30258
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 98896
	ay = m.G10
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, j+98279, b+32)
	a = m.M
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < D {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = D + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	goto j
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
o:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	if y != 0 {
		f = y
		goto d
	}
	aB = m.G30
	L = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < L {
		goto F
	}
	aC = m.G30
	*(*int32)(unsafe.Add(a, uint32(aC))) = L + 1
F:
	N = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	f = N
	goto d
z:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < J {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = J + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	y = l
	goto o
r:
	S = g + 6863
	goto s
t:
	T = 1
	goto u
v:
	U = g + 98896
	goto w
}
func Fn9972(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, aj, b, ak, r, s, y, t, al, am, f, l, an, ao, ap, n int32
	var z, c, A, aq, B, ar, C, as, o, at, au, av, D, E, aw, d int32
	var u, F, ax, ay, g, G, az, aA, j, H, I, J, K, L, N, aB int32
	var h, O, aC, aD, P, Q, R, S, T, U, V, e, i, W, X, Y int32
	var Z, aa, v, ab, ac, ad, ae, w, af, p, q, ag, ah, ai, k int32
	var aE int64
	_, _ = ap, av
	x = 0
	aj = m.G0
	b = aj - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	ak = m.G1
	aE = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[293])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aE
	if l3 == x {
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
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 84124
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 98896
	at = m.G10
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, o+98279, b)
	a = m.M
a:
	ai = m.G1
	Fn9771(m, ai+83531, 1014, ai+2156)
	a = m.M
	k = 0
c:
	m.G0 = b + 64
	return k
i:
	u = 0
	if d != 0 {
		goto s
	}
	e = 0
	i = u
d:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto j
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if i == 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		goto e
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Z
	if Z != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if e == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto b
	}
	v = aa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		ac = v
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ab {
		goto b
	}
	ac = ab
t:
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
b:
	ae = m.G1
	Fn9771(m, ae+83531, 1015, ae+2156)
	a = m.M
	w = 0
	af = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if af == w {
		k = w
		goto c
	}
	p = w
	q = af
u:
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		k = p
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
		k = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	k = p
	goto c
v:
	aw = m.Env.PyObject_GetAttr(m, c, B)
	a = m.M
	d = aw
	goto i
w:
	if f == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < D {
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
f:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = A + 1
x:
	aq = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[294])))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if C == 0 {
		goto v
	}
	as = m.T0[C].(func(*base.Module, int32, int32) int32)(m, c, B)
	a = m.M
	d = as
	goto i
g:
	if l2 != 1 {
		goto r
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < z {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = z + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	c = n
	goto f
h:
	t = 0
	al = m.G1
	am = Fn9873(m, l3, l1+l2<<2, b+56, t, b+52, l2, r, al+84124, t)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if am < t {
		goto w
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 84124
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 98896
	an = m.G10
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, l+98279, b+32)
	a = m.M
	goto a
q:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < y {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = y + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	goto h
s:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < F {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = F + 1
A:
	ax = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	ay = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[295])))
	if g == 0 {
		e = d
		i = u
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < G {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = G + 1
B:
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[296])))
	j = m.Env.PyObject_VectorcallMethod(m, aA, b+56, int32(-2147483647), g)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		goto k
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		goto l
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	if K != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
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
	if j == 0 {
		e = 0
		i = u
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	aB = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[297])))
	if h == 0 {
		goto C
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < O {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = O + 1
D:
	aC = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[298])))
	P = m.Env.PyObject_VectorcallMethod(m, aD, b+56, int32(-2147483647), h)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto n
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		goto o
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		goto p
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	if P == 0 {
		goto b
	}
	p = P
	q = c
	goto u
C:
	e = 0
	i = j
	goto d
}
