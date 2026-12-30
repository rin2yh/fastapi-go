//go:build !arm64 && !amd64

package p112

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p111"
	"unsafe"
)

func Fn282(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aD, b, t, aE, l, G, u, H, v, I, w, J, x, K, aF, aG int32
	var y, L, z, N, A, O, B, P, n, aH, aI, aJ, aK, aL, Q, R int32
	var C, S, D, aM, T, U, E, d, e, aN, aO, aP, aQ, V, W, aR int32
	var X, f, g, h, c, aS, Y, aT, aU, Z, aa, aV, ab, aW, ac, aX int32
	var aY, ad, aZ, ae, a0, af, a1, a2, ag, ah, ai, aj, F, ak, i, al int32
	var am, an, ao, ap, aq, ar, as, j, o, a3, a4, a5, p, at, au, q int32
	var av, aw, r, ax, ay, s, az, aA, aB, k int32
	var aC, a6, a7 int64
	_, _ = aJ, a5
	aD = m.G0
	b = aD - 112
	m.G0 = b
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aC
	t = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aE
	a6 = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a7
	if l3 == 0 {
		goto k
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto k
	}
	G = l1 + l2<<2
	switch l2 {
	case 0:
		goto s
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	case 4:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 24710
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, n+98279, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if q == 0 {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < av {
		goto f
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aw
	if aw != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if r == 0 {
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ax {
		goto g
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ay
	if ay != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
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
	aB = m.G1
	Fn243(m, aB+81572, 83, aB+2415)
	a = m.M
	k = 0
d:
	m.G0 = b + 112
	return k
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if p == 0 {
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < at {
		goto c
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = au
	if au != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 24710
	a3 = m.G10
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, o+98279, b+32)
	a = m.M
	goto b
v:
	j = e + 2
	goto a
w:
	j = e + 3
	goto a
e:
	aR = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[3])))
	f = *(*int32)(unsafe.Add(a, uint32(b)+108))
	g = *(*int32)(unsafe.Add(a, uint32(b)+104))
	h = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aS)+76))
	if Y == 0 {
		goto x
	}
	aT = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, c, X, h)
	a = m.M
	Z = aT
y:
	aa = 0
	if aa <= Z {
		goto z
	}
	F = 84
o:
	ak = m.G1
	Fn243(m, ak+81572, F, ak+2415)
	a = m.M
	i = aa
p:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto q
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if h == 0 {
		goto i
	}
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < an {
		goto i
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ao
	if ao != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	if g == 0 {
		goto j
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ap {
		goto j
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aq
	if aq != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	if f == 0 {
		k = i
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ar {
		k = i
		goto d
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = as
	if as != 0 {
		k = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	k = i
	goto d
r:
	Q = 0
	R = (Q - l2) & 3
	if R == Q {
		E = l2
		goto A
	}
	C = b + 96 + l2<<2
	S = R
	D = l2
B:
	aM = *(*int32)(unsafe.Add(a, uint32(C)))
	if aM == 0 {
		j = D
		goto a
	}
	T = D + 1
	U = S + -1
	if U != 0 {
		C = C + 4
		S = U
		D = T
		goto B
	}
	E = T
A:
	if uint32(l2+-1) < 3 {
		goto e
	}
	d = b + 96 + E<<2
	e = E
C:
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if aN == 0 {
		j = e
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aO != 0 {
		goto D
	}
	j = e + 1
	goto a
s:
	aK = m.G1
	aL = Fn283(m, l3, G, b+64, b+96, l2, l, aK+81865)
	a = m.M
	if aL < 0 {
		goto b
	}
	goto r
k:
	if l2 != 4 {
		goto u
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	goto e
l:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = x
	aF = m.G1
	aG = Fn283(m, l3, G, b+64, b+96, l2, l, aF+81865)
	a = m.M
	if aG < 0 {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto r
m:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = w
	goto l
n:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
	goto m
t:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	goto n
D:
	aP = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if aP == 0 {
		goto v
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if aQ == 0 {
		goto w
	}
	V = 4
	W = e + V
	if W != V {
		d = d + 16
		e = W
		goto C
	}
	goto e
x:
	aU = m.Env.PyObject_SetAttr(m, c, X, h)
	a = m.M
	Z = aU
	goto y
z:
	aV = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[4])))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(aW)+76))
	if ac == 0 {
		goto M
	}
	aX = m.T0[ac].(func(*base.Module, int32, int32, int32) int32)(m, c, ab, g)
	a = m.M
	ad = aX
N:
	if 0 <= ad {
		goto O
	}
	F = 85
	goto o
M:
	aY = m.Env.PyObject_SetAttr(m, c, ab, g)
	a = m.M
	ad = aY
	goto N
O:
	aZ = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[5])))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(a0)+76))
	if af == 0 {
		goto P
	}
	a1 = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, c, ae, f)
	a = m.M
	ag = a1
Q:
	if 0 <= ag {
		goto R
	}
	F = 86
	goto o
P:
	a2 = m.Env.PyObject_SetAttr(m, c, ae, f)
	a = m.M
	ag = a2
	goto Q
R:
	ah = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ai {
		i = ah
		goto p
	}
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai + 1
	i = aj
	goto p
}
func Fn691(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, b, B, ad, k, C, s, D, t, E, u, ae, af, v, F, w int32
	var G, l, ag, ah, ai, x, aj, ak, H, y, z, I, al, J, K, A int32
	var f, g, am, an, ao, ap, L, h, c, N, aq, ar, d, O, P, n int32
	var o, Q, R, S, e, T, U, V, W, i, p, as, at, au, q, X int32
	var Y, r, Z, aa, ab, j int32
	var av int64
	_, _ = ai, au
	ac = m.G0
	b = ac - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	B = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	av = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = av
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
	C = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto j
	case 2:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 36886
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 24710
	ag = m.G10
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, l+98279, b)
	a = m.M
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Z {
		goto g
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aa
	if aa != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	ab = m.G1
	Fn393(m, ab+36867, 1822, ab+1936)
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
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < X {
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Y
	if Y != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 36886
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 24710
	as = m.G10
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, p+98279, b+32)
	a = m.M
	goto b
q:
	i = f + 2
	goto a
r:
	i = f + 3
	goto a
e:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = N + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	aq = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	d = m.Env.PyObject_VectorcallMethod(m, ar, b+56, int32(-2147483646), int32(0))
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto k
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if d == 0 {
		goto f
	}
	n = m.Env.PyNumber_Negative(m, d)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if n == 0 {
		goto t
	}
	if 1073741823 < o {
		e = n
		goto h
	}
	Q = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		e = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = n
h:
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
	if h == 0 {
		j = e
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < V {
		j = e
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	if W != 0 {
		j = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = e
	goto d
m:
	H = (2 - l2) & 3
	if H == 0 {
		A = l2
		goto u
	}
	y = l2
	z = b + 72 + l2<<2
	I = H
v:
	al = *(*int32)(unsafe.Add(a, uint32(z)))
	if al == 0 {
		i = y
		goto a
	}
	J = y + 1
	K = I + -1
	if K != 0 {
		y = J
		z = z + 4
		I = K
		goto v
	}
	A = J
u:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = A
	g = b + 72 + A<<2
w:
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if am == 0 {
		i = f
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if an != 0 {
		goto x
	}
	i = f + 1
	goto a
n:
	x = 0
	aj = m.G1
	ak = Fn529(m, l3, C, b+56, x, b+72, l2, k, aj+36886, x)
	a = m.M
	if ak < x {
		goto b
	}
	goto m
i:
	if l2 != 2 {
		goto p
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto e
j:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < E {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = E + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = 0
	ae = m.G1
	af = Fn529(m, l3, C, b+56, u, b+72, l2, k, ae+36886, u)
	a = m.M
	if af < u {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto m
o:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto j
x:
	ao = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if ao == 0 {
		goto q
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if ap == 0 {
		goto r
	}
	L = f + 4
	if L != 2 {
		f = L
		g = g + 16
		goto w
	}
	goto e
f:
	S = m.G1
	Fn393(m, S+36867, 1824, S+1936)
	a = m.M
	e = 0
	goto h
t:
	if 1073741823 < o {
		goto f
	}
	R = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto f
}
func Fn1079(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aC, b, E, aD, F, v, w, G, x, H, aE, aF, I, l, J, y int32
	var aG, n, aH, aI, aJ, o, K, L, p, N, z, A, O, q, P, c int32
	var aK, Q, aL, aM, g, aN, R, S, T, aO, aP, aQ, r, U, V, W int32
	var B, C, X, Y, Z, aa, ab, h, ac, i, ad, e, ae, af, ag, ah int32
	var aR, aS, ai, aT, aj, aU, aV, d, ak, aW, aX, s, al, D, am, an int32
	var ao, ap, aq, ar, as, at, au, av, j, aw, ax, f, t, ay, az, u int32
	var aA, aB, k int32
	var aY int64
	_, _, _ = aJ, aN, aQ
	aC = m.G0
	b = aC - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aD
	aY = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aY
	F = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto d
	}
	if v == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 56475
	aN = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto v
	}
	R = g + 5792
w:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R
	if l2 < 1 {
		goto x
	}
	S = 2
y:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = S
	if l2 < 1 {
		goto z
	}
	T = g + 24710
A:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T
	aO = m.G10
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, g+98279, b)
	a = m.M
a:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < U {
		goto e
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = V
	if V != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
e:
	W = m.G1
	Fn941(m, W+56446, 15, W+825)
	a = m.M
	k = 0
b:
	m.G0 = b + 80
	return k
n:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	e = Fn966(m, i, ac, ab)
	a = m.M
	if h == ad {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ae {
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = af
	if af != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
f:
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		goto o
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	if ah != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	if e == 0 {
		goto B
	}
	aR = m.G5
	if e == aR {
		goto g
	}
	aS = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[11])))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if aj == 0 {
		goto C
	}
	aU = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, e, ai)
	a = m.M
	d = aU
D:
	if d == 0 {
		goto p
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ak + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aK
	aW = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	s = m.Env.PyObject_VectorcallMethod(m, aX, b+56, int32(-2147483646), int32(0))
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto h
	}
	D = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		an = D
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto h
	}
	an = am
F:
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	if s == 0 {
		goto p
	}
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ap {
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aq
	if aq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	ar = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < as {
		j = ar
		goto q
	}
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = as + 1
	j = at
q:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		f = j
		goto i
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		f = j
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = j
i:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ay {
		goto j
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = az
	if az != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		k = f
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aA {
		k = f
		goto b
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aB
	if aB != 0 {
		k = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	k = f
	goto b
G:
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	X = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < X {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = X + 1
H:
	Y = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Y {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Y + 1
I:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto r
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	ab = 1
	h = C
	ac = b + 56
	i = B
	goto n
c:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Q + 1
J:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = m.G43
	if aL == aM {
		goto G
	}
	ab = -2147483648
	h = 0
	ac = b + 60
	i = c
	goto n
k:
	switch l2 + -1 {
	case 0:
		z = 0
		goto s
	case 1:
		goto K
	default:
		goto u
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < K {
		goto a
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = L
	if L != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto a
l:
	aE = m.G1
	aF = Fn1073(m, l3, l1+l2<<2, b+56, b+72, l2, v, aE+56475)
	a = m.M
	if aF < 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if I != 0 {
		y = I
		goto L
	}
	l = *(*int32)(unsafe.Add(a, uint32(F)+8))
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < J {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = J + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	y = l
L:
	if l2 != 0 {
		c = y
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aG != 0 {
		c = y
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 56475
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 98896
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, n+98279, b+32)
	a = m.M
	goto d
m:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < H {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = H + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	goto l
t:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto m
s:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	if z != 0 {
		c = z
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(F)+8))
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < P {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = P + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	c = q
	goto c
K:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < N {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = N + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	z = p
	goto s
v:
	R = g + 6863
	goto w
x:
	S = 1
	goto y
z:
	T = g + 98896
	goto A
p:
	av = m.G1
	Fn941(m, av+56446, 18, av+825)
	a = m.M
	j = 0
	goto q
B:
	au = m.G1
	Fn941(m, au+56446, 16, au+825)
	a = m.M
	f = 0
	goto i
C:
	aV = m.Env.PyObject_GetAttr(m, e, ai)
	a = m.M
	d = aV
	goto D
}
func Fn1508(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aK, b, e, aL, P, y, z, Q, A, aM, aN, R, aO, S, aP, T int32
	var B, U, aQ, V, aR, W, C, X, aS, Y, aT, Z, D, aa, aU, ab int32
	var aV, ac, E, ad, f, ae, F, aW, g, aX, aY, aZ, h, af, ag, G int32
	var ah, a0, c, a1, ai, aj, a2, ak, a3, a4, al, H, a5, a6, a7, i int32
	var am, j, I, J, K, L, N, a8, k, l, an, ao, n, ap, aq, o int32
	var ar, as, p, at, au, q, av, aw, r, ax, ay, s, a9, ba, bb, t int32
	var az, aA, u, aB, aC, v, aD, aE, w, aF, aG, x, aH, aI, aJ, d int32
	var O, bc, bd, be int64
	_, _ = aZ, bb
	aK = m.G0
	b = aK - 128
	m.G0 = b
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = O
	e = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aL
	bc = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = be
	P = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto o
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto c
	}
	if y == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 59094
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 98896
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, s+98279, b)
	a = m.M
a:
	t = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if t == 0 {
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < az {
		goto d
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aA
	if aA != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if u == 0 {
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aB {
		goto e
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aC
	if aC != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if v == 0 {
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		goto f
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aE
	if aE != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+112))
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
	x = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if x == 0 {
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aH {
		goto h
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aI
	if aI != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	aJ = m.G1
	Fn1375(m, aJ+59069, 103, aJ+2201)
	a = m.M
	d = 0
b:
	m.G0 = b + 128
	return d
i:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	k = Fn1509(m, a8, I, L, N, K, J)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if l == 0 {
		goto j
	}
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		goto j
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	if ao != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	n = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if n == 0 {
		goto k
	}
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ap {
		goto k
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aq
	if aq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	o = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if o == 0 {
		goto l
	}
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ar {
		goto l
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = as
	if as != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
l:
	p = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if p == 0 {
		goto m
	}
	at = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < at {
		goto m
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = au
	if au != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
m:
	q = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if q == 0 {
		goto n
	}
	av = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < av {
		goto n
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aw
	if aw != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	r = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if r == 0 {
		d = k
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ax {
		d = k
		goto b
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ay
	if ay != 0 {
		d = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	d = k
	goto b
o:
	if l2 != 1 {
		goto s
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ah {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ah + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	a0 = m.G5
	c = *(*int32)(unsafe.Add(a, uint32(a0)))
	if c < 1073741824 {
		goto u
	}
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a1
v:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aj
	a2 = *(*int32)(unsafe.Add(a, uint32(aj)))
	H = a2
w:
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a5
	if 1073741823 < H {
		goto q
	}
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a6))) = H + 1
q:
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a7
	i = *(*int32)(unsafe.Add(a, uint32(P)+8))
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < am {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = am + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = i
	j = m.G5
	I = j
	J = i
	K = j
	L = j
	N = j
	goto i
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if h == 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < af {
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ag
	if ag != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
p:
	A = 0
	aM = m.G1
	aN = Fn1500(m, l3, l1+l2<<2, b+64, A, b+96, l2, y, aM+59094, A)
	a = m.M
	if aN < A {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if R != 0 {
		B = R
		goto y
	}
	aO = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < S {
		goto z
	}
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(aP))) = S + 1
z:
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = T
	B = T
y:
	U = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if U != 0 {
		C = U
		goto A
	}
	aQ = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < V {
		goto B
	}
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(aR))) = V + 1
B:
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = W
	C = W
A:
	X = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if X != 0 {
		D = X
		goto C
	}
	aS = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < Y {
		goto D
	}
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(aT))) = Y + 1
D:
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Z
	D = Z
C:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aa != 0 {
		E = aa
		goto E
	}
	aU = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ab {
		goto F
	}
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(aV))) = ab + 1
F:
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ac
	E = ac
E:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ad != 0 {
		F = ad
		goto G
	}
	f = *(*int32)(unsafe.Add(a, uint32(P)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ae + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f
	F = f
G:
	if l2 != 0 {
		I = B
		J = F
		K = E
		L = C
		N = D
		goto i
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aW != 0 {
		I = B
		J = F
		K = E
		L = C
		N = D
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 59094
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 98896
	aX = m.G10
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, g+98279, b+32)
	a = m.M
	goto c
r:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Q {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Q + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	goto p
J:
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(ak))) = c + 2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ak
	if c < 1073741822 {
		goto K
	}
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a3
	goto q
u:
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(ai))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ai
	if c != 1073741823 {
		goto J
	}
	goto v
K:
	a4 = m.G5
	al = c + 3
	*(*int32)(unsafe.Add(a, uint32(a4))) = al
	H = al
	goto w
}
func Fn1579(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, ax, b, ay, u, v, C, w, az, aA, f, q, aB, aC, aD, r int32
	var D, c, E, F, G, aE, x, aF, j, H, s, aG, aH, aI, I, J int32
	var K, aJ, aK, aL, L, e, aM, N, aN, O, aO, aP, d, P, Q, aQ int32
	var R, aR, aS, aT, S, y, aU, aV, k, T, U, aW, aX, z, A, V int32
	var W, X, Y, l, i, Z, aa, aY, n, ab, ac, ad, ae, af, ag, aZ int32
	var a0, ah, ai, aj, ak, al, am, g, h, an, ao, ap, aq, ar, as, at int32
	var o, t, au, av, aw, p int32
	var a1 int64
	_, _, _ = aD, aI, aT
	B = 0
	ax = m.G0
	b = ax - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	ay = m.G1
	a1 = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a1
	if l3 == B {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto a
	}
	if u == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s + 37896
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s + 98896
	aG = m.G10
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, s+98279, b+16)
	a = m.M
a:
	aw = m.G1
	Fn1375(m, aw+37854, 611, aw+2201)
	a = m.M
	p = 0
c:
	m.G0 = b + 96
	return p
l:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		p = o
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < au {
		p = o
		goto c
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = av
	if av != 0 {
		p = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	p = o
	goto c
b:
	at = m.G1
	Fn1375(m, at+37854, 612, at+2201)
	a = m.M
	o = 0
	goto l
d:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto m
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if h == 0 {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ap {
		goto e
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aq
	if aq != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
e:
	if g == 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ar {
		goto b
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	if as != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
f:
	am = 0
	g = am
	h = am
	goto d
g:
	aM = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[20])))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aN)+72))
	if O == 0 {
		goto w
	}
	aO = m.T0[O].(func(*base.Module, int32, int32) int32)(m, e, N)
	a = m.M
	d = aO
x:
	if d != 0 {
		goto y
	}
	g = 0
	h = e
	goto d
z:
	K = m.Env.PyErr_Occurred(m)
	a = m.M
	if K == 0 {
		goto A
	}
	aJ = m.G11
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_GivenExceptionMatches(m, K, aK)
	a = m.M
	if aL == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
A:
	L = Fn1378(m, x)
	a = m.M
	if L == 0 {
		goto f
	}
	e = L
	goto g
B:
	if f == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < I {
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = J
	if J != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
h:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = F + 1
C:
	G = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[18])))
	x = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[19])))
	aF = *(*int32)(unsafe.Add(a, uint32(x)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aE, x, aF)
	a = m.M
	if j == 0 {
		goto z
	}
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < H {
		e = j
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = H + 1
	e = j
	goto g
j:
	if l2 != 1 {
		goto v
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < D {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = D + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	c = r
	goto h
k:
	w = 0
	az = m.G1
	aA = Fn1500(m, l3, l1+l2<<2, b+80, w, b+76, l2, u, az+37896, w)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aA < w {
		goto B
	}
	if l2 != 0 {
		c = f
		goto h
	}
	if f != 0 {
		c = f
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = q + 37896
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q + 98896
	aB = m.G10
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, q+98279, b+48)
	a = m.M
	goto a
u:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < C {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = C + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
w:
	aP = m.Env.PyObject_GetAttr(m, e, N)
	a = m.M
	d = aP
	goto x
y:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		goto n
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	aQ = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if aQ == 0 {
		R = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = R + 37902
		aR = m.G15
		aS = *(*int32)(unsafe.Add(a, uint32(aR)))
		aT = m.Env.PyErr_Format(m, aS, R+63452, b)
		a = m.M
		g = d
		h = 0
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = S + 1
F:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	k = m.Env.PyObject_VectorcallMethod(m, aV, b+80, int32(-2147483647), y)
	a = m.M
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
	if k == 0 {
		g = d
		h = y
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aX = m.G43
	if aW == aX {
		goto G
	}
	l = d
	i = 0
	Z = b + 84
	aa = -2147483646
H:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	aY = *(*int32)(unsafe.Add(a, uint32(E)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aY
	n = Fn1367(m, l, Z, aa)
	a = m.M
	if i == 0 {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		goto i
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ad {
		goto p
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ae
	if ae != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		goto q
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	if ag != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	if n == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	ah = m.Env.PyObject_VectorcallMethod(m, a0, b+80, int32(-2147483646), int32(0))
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto r
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ak {
		goto s
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = al
	if al != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	if ah != 0 {
		o = ah
		goto l
	}
	goto b
G:
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	V = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < V {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = V + 1
I:
	W = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < W {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = W + 1
J:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto t
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	l = z
	i = A
	Z = b + 80
	aa = 3
	goto H
}
func Fn1590(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, aB, b, F, u, v, G, w, H, x, aC, aD, I, aE, J, aF int32
	var K, j, aG, y, aH, z, L, A, N, aI, O, aJ, P, k, aK, aL int32
	var aM, l, Q, aN, aO, aP, B, aQ, g, R, S, aR, aS, aT, T, d int32
	var aU, aV, C, D, U, V, W, X, c, e, Y, Z, aW, aX, f, aa int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, h, n, an, ao int32
	var o, ap, aq, p, ar, as, at, q, aY, aZ, a0, r, au, av, s, aw int32
	var ax, t, ay, az, aA, i int32
	var a1, a2 int64
	_, _ = aM, a0
	E = 0
	aB = m.G0
	b = aB - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	F = m.G1
	a1 = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a2
	if l3 == E {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto e
	}
	if u == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 41520
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 24710
	aK = m.G10
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, k+98279, b)
	a = m.M
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if s == 0 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aw {
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ax
	if ax != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ay {
		goto g
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = az
	if az != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	aA = m.G1
	Fn1375(m, aA+41506, 725, aA+2201)
	a = m.M
	i = 0
c:
	m.G0 = b + 112
	return i
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if r == 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < au {
		goto b
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = av
	if av != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 41520
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 24710
	aY = m.G10
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, q+98279, b+32)
	a = m.M
	goto e
d:
	Q = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aP = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[18])))
	B = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[25])))
	aQ = *(*int32)(unsafe.Add(a, uint32(B)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, aP, B, aQ)
	a = m.M
	if g == 0 {
		goto v
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < R {
		d = g
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = R + 1
	d = g
p:
	aU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aV = m.G43
	if aU == aV {
		goto w
	}
	c = 0
	e = d
	Y = b + 80 | 4
	Z = -2147483646
x:
	aW = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	aX = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[26])))
	if f == 0 {
		goto y
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aa {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aa + 1
z:
	ab = m.Env.PyObject_Vectorcall(m, e, Y, Z, f)
	a = m.M
	if c == 0 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto h
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto q
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if af != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		goto r
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	if ah != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	if ab == 0 {
		goto a
	}
	h = ab
A:
	n = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if n == 0 {
		goto i
	}
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < an {
		goto i
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ao
	if ao != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
i:
	o = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if o == 0 {
		goto j
	}
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ap {
		goto j
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aq
	if aq != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		i = h
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ar {
		i = h
		goto c
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = as
	if as != 0 {
		i = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	i = h
	goto c
l:
	if l2 != 2 {
		goto u
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	aI = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < O {
		goto D
	}
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aJ))) = O + 1
D:
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	l = P
	goto d
m:
	x = 0
	aC = m.G1
	aD = Fn1500(m, l3, l1+l2<<2, b+80, x, b+64, l2, u, aC+41520, x)
	a = m.M
	if aD < x {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if I != 0 {
		j = I
		goto E
	}
	aE = m.G5
	J = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < J {
		goto F
	}
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = J + 1
F:
	K = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	j = K
E:
	if 1 < uint32(l2) {
		l = j
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if aG == 0 {
		at = l2
		goto o
	}
	y = l2 + 1
	if y == 2 {
		l = j
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b+64+y<<2)))
	if aH == 0 {
		at = y
		goto o
	}
	l = j
	goto d
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	goto m
t:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	goto n
a:
	am = m.G1
	Fn1375(m, am+41506, 730, am+2201)
	a = m.M
	h = 0
	goto A
v:
	S = m.Env.PyErr_Occurred(m)
	a = m.M
	if S == 0 {
		goto I
	}
	aR = m.G11
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_GivenExceptionMatches(m, S, aS)
	a = m.M
	if aT == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
I:
	T = Fn1378(m, B)
	a = m.M
	if T == 0 {
		goto a
	}
	d = T
	goto p
w:
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
J:
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
K:
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		goto s
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	c = D
	e = C
	Y = b + 80
	Z = 3
	goto x
y:
	if c == 0 {
		goto k
	}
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
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
}
func Fn1914(m *base.Module) int32 {
	a := m.M
	var an, b, r, ao, s, t, ap, u, v, aq, w, j, ar, as, x, k int32
	var at, y, z, au, A, B, av, C, l, aw, ax, D, E, ay, F, g int32
	var az, aA, aB, G, c, aC, aD, aE, aF, aG, H, n, aH, aI, I, d int32
	var aJ, aK, aL, aM, aN, J, h, aO, aP, aQ, K, L, N, O, aR, P int32
	var Q, R, aS, S, T, e, aT, aU, aV, aW, U, f, aX, aY, aZ, a0 int32
	var V, o, a1, a2, W, X, a3, Y, i, a4, a5, a6, Z, p, a7, a8 int32
	var aa, ab, ac, ad, ae, a9, af, ba, bb, ag, ah, bc, ai, bd, aj, be int32
	var ak, q, al, am int32
	var bf, bg, bh, bi int64
	an = m.G0
	b = an - 32
	m.G0 = b
	r = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	s = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[28]))) = s
	if s == 0 {
		goto a
	}
	t = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	u = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[30]))) = u
	if u == 0 {
		goto a
	}
	v = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aq
	w = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[32]))) = w
	if w == 0 {
		goto a
	}
	j = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ar
	as = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = as
	x = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[35]))) = x
	if x == 0 {
		goto a
	}
	k = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = at
	bf = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bf
	y = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[38]))) = y
	if y == 0 {
		goto a
	}
	z = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	A = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[40]))) = A
	if A == 0 {
		goto a
	}
	B = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b))) = av
	C = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[42]))) = C
	if C == 0 {
		goto a
	}
	l = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ax
	D = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[45]))) = D
	if D == 0 {
		goto a
	}
	E = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ay
	F = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[47]))) = F
	if F == 0 {
		goto a
	}
	g = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b))) = az
	aA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aB
	G = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[51]))) = G
	if G == 0 {
		goto a
	}
	c = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aG
	H = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[53]))) = H
	if H == 0 {
		goto a
	}
	n = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aI
	I = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[56]))) = I
	if I == 0 {
		goto a
	}
	d = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aN
	J = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[59]))) = J
	if J == 0 {
		goto a
	}
	h = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aQ
	K = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[61]))) = K
	if K == 0 {
		goto a
	}
	L = m.G1
	bg = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bg
	N = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[63]))) = N
	if N == 0 {
		goto a
	}
	O = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[64])))
	P = m.G5
	Q = m.Env.PySlice_New(m, P, aR, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[65]))) = Q
	if Q == 0 {
		goto a
	}
	R = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[64])))
	S = m.G5
	T = m.Env.PySlice_New(m, aS, S, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[66]))) = T
	if T == 0 {
		goto a
	}
	e = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aW
	U = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[67]))) = U
	if U == 0 {
		goto a
	}
	f = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a0
	V = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[68]))) = V
	if V == 0 {
		goto a
	}
	o = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a2
	W = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[69]))) = W
	if W == 0 {
		goto a
	}
	X = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a3
	Y = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[71]))) = Y
	if Y == 0 {
		goto a
	}
	i = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a6
	Z = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[72]))) = Z
	if Z == 0 {
		goto a
	}
	p = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a8
	aa = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[75]))) = aa
	if aa == 0 {
		goto a
	}
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	ad = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[77]))) = ad
	if ad == 0 {
		goto a
	}
	ae = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a9
	af = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[79]))) = af
	if af == 0 {
		goto a
	}
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = ba
	bb = m.G1
	ag = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[80]))) = ag
	if ag == 0 {
		goto a
	}
	ah = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bc
	ai = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[81]))) = ai
	if ai == 0 {
		goto a
	}
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bd
	aj = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b))) = be
	ak = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[82]))) = ak
	if ak == 0 {
		goto a
	}
	q = m.G1
	bh = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bi
	al = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[85]))) = al
	if al != 0 {
		am = 0
		goto b
	}
a:
	am = -1
b:
	m.G0 = b + 32
	return am
}
func Fn2321(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, aO, b, aP, F, G, S, H, aQ, aR, i, v, aS, aT, aU, w int32
	var T, o, aV, U, aW, V, aX, x, aY, aZ, a0, W, X, a1, e, Y int32
	var Z, I, a2, a3, c, aa, J, ab, ac, ad, ae, a4, a5, af, ag, ah int32
	var p, a6, ai, a7, y, K, z, A, aj, B, d, q, h, g, a8, a9 int32
	var ak, ba, L, al, N, am, O, an, P, ao, ap, bb, bc, bd, aq, ar int32
	var as, at, au, C, f, av, aw, ax, ay, be, bf, D, az, aA, aB, aC int32
	var aD, aE, Q, aF, r, s, t, aG, aH, j, k, aI, l, n, aJ, aK int32
	var E, aL, aM, aN, u int32
	var bg int64
	_, _ = aU, a0
	R = 0
	aO = m.G0
	b = aO - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R
	aP = m.G1
	bg = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bg
	if l3 == R {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto a
	}
	if F == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 17458
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 98896
	aY = m.G10
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, x+98279, b)
	a = m.M
a:
	aN = m.G1
	Fn1958(m, aN+17431, 357, aN+1003)
	a = m.M
	u = 0
c:
	m.G0 = b + 64
	return u
m:
	Y = 358
	if e != 0 {
		goto y
	}
	j = 0
	k = Y
b:
	aI = m.G1
	Fn1958(m, aI+17431, k, aI+1003)
	a = m.M
	l = j
	n = 0
n:
	if l == 0 {
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aJ {
		goto e
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aK
	if aK != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if E == 0 {
		u = n
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aL {
		u = n
		goto c
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aM
	if aM != 0 {
		u = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	u = n
	goto c
z:
	a1 = m.Env.PyObject_GetAttr(m, o, U)
	a = m.M
	e = a1
	goto m
A:
	if i == 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		goto a
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
f:
	aV = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[87])))
	aW = *(*int32)(unsafe.Add(a, uint32(o)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aW)+72))
	if V == 0 {
		goto z
	}
	aX = m.T0[V].(func(*base.Module, int32, int32) int32)(m, o, U)
	a = m.M
	e = aX
	goto m
k:
	if l2 != 1 {
		goto x
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < T {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = T + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	o = w
	goto f
l:
	H = 0
	aQ = m.G1
	aR = Fn2256(m, l3, l1+l2<<2, b+56, H, b+52, l2, F, aQ+17458, H)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aR < H {
		goto A
	}
	if l2 != 0 {
		o = i
		goto f
	}
	if i != 0 {
		o = i
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 17458
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 98896
	aS = m.G10
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, v+98279, b+32)
	a = m.M
	goto a
w:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < S {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = S + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	goto l
y:
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = Z + 1
D:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	c = m.Env.PyObject_VectorcallMethod(m, a3, b+56, int32(-2147483647), I)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto g
	}
	J = aa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J != 0 {
		ac = J
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ab {
		goto g
	}
	ac = ab
E:
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if c == 0 {
		j = I
		k = Y
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a4 = m.G20
	if ae == a4 {
		goto F
	}
	a5 = m.G21
	if ae != a5 {
		goto G
	}
F:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if af <= 1073741823 {
		goto H
	}
	B = 0
	d = c
	q = 0
h:
	h = B
	g = 0
i:
	if q != 0 {
		goto I
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a9 = m.G20
	ak = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a8 != a9 {
		goto J
	}
	if ak <= h {
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)+12))
	L = *(*int32)(unsafe.Add(a, uint32(ba+h<<2)))
	al = *(*int32)(unsafe.Add(a, uint32(L)))
	if al < 1073741824 {
		O = L
		an = al
		goto o
	}
	P = L
p:
	C = h + 1
	f = P
K:
	if g == 0 {
		goto j
	}
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < av {
		goto j
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aw
	if aw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ax {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ax + 1
L:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ay
	be = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	D = m.Env.PyObject_VectorcallMethod(m, bf, b+56, int32(-2147483647), ay)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < az {
		goto q
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aA
	if aA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if D != 0 {
		goto M
	}
	r = f
	s = d
	t = 359
r:
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aG {
		j = r
		k = t
		goto b
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aH
	if aH != 0 {
		j = r
		k = t
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	j = r
	k = t
	goto b
s:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto t
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	Q = 0
	aF = 358
	if p == Q {
		j = Q
		k = aF
		goto b
	}
	r = Q
	s = p
	t = aF
	goto r
u:
	if 1073741823 < K {
		B = y
		d = z
		q = A
		goto h
	}
	aj = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		B = y
		d = z
		q = A
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	B = y
	d = z
	q = A
	goto h
G:
	p = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if p == 0 {
		goto s
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(a6)+112))
	if ai == 0 {
		goto s
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	y = -1
	K = a7
	z = p
	A = ai
	goto u
H:
	ag = af + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	ah = 0
	y = ah
	K = ag
	z = c
	A = ah
	goto u
d:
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
	as = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < at {
		l = g
		n = as
		goto n
	}
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(au))) = at + 1
	l = g
	n = au
	goto n
I:
	ao = m.T0[q].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if ao != 0 {
		C = h
		f = ao
		goto K
	}
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto d
	}
	bb = m.G22
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = Fn2008(m, ap, bc)
	a = m.M
	if bd != 0 {
		goto N
	}
	r = g
	s = d
	t = 358
	goto r
o:
	*(*int32)(unsafe.Add(a, uint32(O))) = an + 1
	P = O
	goto p
J:
	if ak <= h {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(d+16+h<<2)))
	am = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < am {
		P = N
		goto p
	}
	O = N
	an = am
	goto o
N:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d
M:
	aB = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aB {
		h = C
		g = f
		goto i
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aC
	if aC != 0 {
		h = C
		g = f
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	h = C
	g = f
	goto i
}
func Fn2322(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, aO, b, aP, F, G, S, H, aQ, aR, i, v, aS, aT, aU, w int32
	var T, o, aV, U, aW, V, aX, x, aY, aZ, a0, W, X, a1, e, Y int32
	var Z, I, a2, a3, c, aa, J, ab, ac, ad, ae, a4, a5, af, ag, ah int32
	var p, a6, ai, a7, y, K, z, A, aj, B, d, q, h, g, a8, a9 int32
	var ak, ba, L, al, N, am, O, an, P, ao, ap, bb, bc, bd, aq, ar int32
	var as, at, au, C, f, av, aw, ax, ay, be, bf, D, az, aA, aB, aC int32
	var aD, aE, Q, aF, r, s, t, aG, aH, j, k, aI, l, n, aJ, aK int32
	var E, aL, aM, aN, u int32
	var bg int64
	_, _ = aU, a0
	R = 0
	aO = m.G0
	b = aO - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R
	aP = m.G1
	bg = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bg
	if l3 == R {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto a
	}
	if F == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 17417
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 98896
	aY = m.G10
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, x+98279, b)
	a = m.M
a:
	aN = m.G1
	Fn1958(m, aN+17390, 361, aN+1003)
	a = m.M
	u = 0
c:
	m.G0 = b + 64
	return u
m:
	Y = 362
	if e != 0 {
		goto y
	}
	j = 0
	k = Y
b:
	aI = m.G1
	Fn1958(m, aI+17390, k, aI+1003)
	a = m.M
	l = j
	n = 0
n:
	if l == 0 {
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aJ {
		goto e
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aK
	if aK != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if E == 0 {
		u = n
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aL {
		u = n
		goto c
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aM
	if aM != 0 {
		u = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	u = n
	goto c
z:
	a1 = m.Env.PyObject_GetAttr(m, o, U)
	a = m.M
	e = a1
	goto m
A:
	if i == 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		goto a
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
f:
	aV = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[87])))
	aW = *(*int32)(unsafe.Add(a, uint32(o)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aW)+72))
	if V == 0 {
		goto z
	}
	aX = m.T0[V].(func(*base.Module, int32, int32) int32)(m, o, U)
	a = m.M
	e = aX
	goto m
k:
	if l2 != 1 {
		goto x
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < T {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = T + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	o = w
	goto f
l:
	H = 0
	aQ = m.G1
	aR = Fn2256(m, l3, l1+l2<<2, b+56, H, b+52, l2, F, aQ+17417, H)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aR < H {
		goto A
	}
	if l2 != 0 {
		o = i
		goto f
	}
	if i != 0 {
		o = i
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 17417
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 98896
	aS = m.G10
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, v+98279, b+32)
	a = m.M
	goto a
w:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < S {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = S + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	goto l
y:
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = Z + 1
D:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	c = m.Env.PyObject_VectorcallMethod(m, a3, b+56, int32(-2147483647), I)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto g
	}
	J = aa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J != 0 {
		ac = J
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ab {
		goto g
	}
	ac = ab
E:
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if c == 0 {
		j = I
		k = Y
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a4 = m.G20
	if ae == a4 {
		goto F
	}
	a5 = m.G21
	if ae != a5 {
		goto G
	}
F:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if af <= 1073741823 {
		goto H
	}
	B = 0
	d = c
	q = 0
h:
	h = B
	g = 0
i:
	if q != 0 {
		goto I
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a9 = m.G20
	ak = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a8 != a9 {
		goto J
	}
	if ak <= h {
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)+12))
	L = *(*int32)(unsafe.Add(a, uint32(ba+h<<2)))
	al = *(*int32)(unsafe.Add(a, uint32(L)))
	if al < 1073741824 {
		O = L
		an = al
		goto o
	}
	P = L
p:
	C = h + 1
	f = P
K:
	if g == 0 {
		goto j
	}
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < av {
		goto j
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aw
	if aw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ax {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ax + 1
L:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ay
	be = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	D = m.Env.PyObject_VectorcallMethod(m, bf, b+56, int32(-2147483647), ay)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < az {
		goto q
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aA
	if aA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if D != 0 {
		goto M
	}
	r = f
	s = d
	t = 363
r:
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aG {
		j = r
		k = t
		goto b
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aH
	if aH != 0 {
		j = r
		k = t
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	j = r
	k = t
	goto b
s:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto t
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	Q = 0
	aF = 362
	if p == Q {
		j = Q
		k = aF
		goto b
	}
	r = Q
	s = p
	t = aF
	goto r
u:
	if 1073741823 < K {
		B = y
		d = z
		q = A
		goto h
	}
	aj = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		B = y
		d = z
		q = A
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	B = y
	d = z
	q = A
	goto h
G:
	p = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if p == 0 {
		goto s
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(a6)+112))
	if ai == 0 {
		goto s
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	y = -1
	K = a7
	z = p
	A = ai
	goto u
H:
	ag = af + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	ah = 0
	y = ah
	K = ag
	z = c
	A = ah
	goto u
d:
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
	as = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < at {
		l = g
		n = as
		goto n
	}
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(au))) = at + 1
	l = g
	n = au
	goto n
I:
	ao = m.T0[q].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if ao != 0 {
		C = h
		f = ao
		goto K
	}
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto d
	}
	bb = m.G22
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = Fn2008(m, ap, bc)
	a = m.M
	if bd != 0 {
		goto N
	}
	r = g
	s = d
	t = 362
	goto r
o:
	*(*int32)(unsafe.Add(a, uint32(O))) = an + 1
	P = O
	goto p
J:
	if ak <= h {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(d+16+h<<2)))
	am = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < am {
		P = N
		goto p
	}
	O = N
	an = am
	goto o
N:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d
M:
	aB = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aB {
		h = C
		g = f
		goto i
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aC
	if aC != 0 {
		h = C
		g = f
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	h = C
	g = f
	goto i
}
func Fn4007(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, aE, b, N, l, O, y, P, z, Q, A, R, aF, aG, B, S int32
	var C, T, D, U, n, aH, aI, aJ, aK, aL, V, W, E, F, aM, G int32
	var H, f, g, aN, aO, aP, aQ, X, Y, o, I, J, K, Z, aR, aa int32
	var ab, e, aS, aT, ac, ad, ae, af, c, ag, ah, ai, aU, h, aV, aW int32
	var aX, aY, aZ, p, aj, ak, i, al, am, an, ao, ap, aq, d, q, ar int32
	var as, r, at, au, s, av, aw, j, t, a0, a1, a2, u, ax, ay, v int32
	var az, aA, w, aB, aC, aD, k int32
	var a3, a4, x int64
	_, _, _ = aJ, aS, a2
	L = 0
	aE = m.G0
	b = aE - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	N = m.G1
	a3 = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a4
	if l3 == L {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto l
	}
	O = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 4231
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 24710
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, n+98279, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v == 0 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto g
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		goto h
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	if aC != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	aD = m.G1
	Fn3792(m, aD+4185, 371, aD+969)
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
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		goto c
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	if ay != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 4231
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 24710
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, t+98279, b+32)
	a = m.M
	goto b
u:
	j = g + 2
	goto a
v:
	j = g + 3
	goto a
w:
	j = l2 + F
	goto a
e:
	Y = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[93])))
	I = *(*int32)(unsafe.Add(a, uint32(b)+88))
	J = *(*int32)(unsafe.Add(a, uint32(b)+84))
	K = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[94])))
	if Z < 1 {
		goto o
	}
	aR = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aR != 32 {
		goto o
	}
	aa = m.G1
	ab = Z + -1
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[94]))) = ab
	e = *(*int32)(unsafe.Add(a, uint32(aa+802388+ab<<2)+2864))
	x = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = x
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(e))) = x
	aS = m.Env.PyObject_Init(m, e, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
x:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = K
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ag {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ag + 1
y:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = J
	ah = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ah {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ah + 1
z:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = I
	ai = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ai {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ai + 1
A:
	aU = m.G2
	h = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[95])))
	aW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[96])))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[97])))
	aY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[98])))
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[99])))
	p = Fn3991(m, aV, aU+2146, aW, c, aX, aY, aZ)
	a = m.M
	if p == 0 {
		i = c
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		d = p
		goto f
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak == 0 {
		ap = c
		aq = p
		goto p
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if q == 0 {
		goto j
	}
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ar {
		goto j
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = as
	if as != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if r == 0 {
		goto k
	}
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < at {
		goto k
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = au
	if au != 0 {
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
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		k = d
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	k = d
	goto d
q:
	V = 3
	W = l2 & V
	if W == V {
		H = l2
		goto B
	}
	E = b + 80 + l2<<2
	F = 0
C:
	aM = *(*int32)(unsafe.Add(a, uint32(E)))
	if aM == 0 {
		goto w
	}
	G = F + 1
	if W^G != 3 {
		E = E + 4
		F = G
		goto C
	}
	H = l2 + G
B:
	if uint32(l2) < 3 {
		goto e
	}
	f = b + 80 + H<<2
	g = H
D:
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	if aN == 0 {
		j = g
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aO != 0 {
		goto E
	}
	j = g + 1
	goto a
r:
	aK = m.G1
	aL = Fn3958(m, l3, O, b+64, b+80, l2, l, aK+4231)
	a = m.M
	if aL < 0 {
		goto b
	}
	goto q
l:
	if l2 != 3 {
		goto t
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	goto e
m:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	aF = m.G1
	aG = Fn3958(m, l3, O, b+64, b+80, l2, l, aF+4231)
	a = m.M
	if aG < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto q
n:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Q {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Q + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	goto m
s:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = P + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	goto n
E:
	aP = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aP == 0 {
		goto u
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aQ == 0 {
		goto v
	}
	X = g + 4
	if X != 3 {
		f = f + 16
		g = X
		goto D
	}
	goto e
p:
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	d = aq
	goto f
i:
	al = m.G1
	Fn3792(m, al+4185, 371, al+969)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < am {
		d = 0
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = an
	ao = 0
	if an != 0 {
		d = ao
		goto f
	}
	ap = i
	aq = ao
	goto p
o:
	aT = *(*int32)(unsafe.Add(a, uint32(o)+152))
	ac = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if ac != 0 {
		c = ac
		goto x
	}
	ad = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ae {
		i = ad
		goto i
	}
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(af))) = ae + 1
	i = af
	goto i
}
func Fn4011(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, aE, b, N, l, O, y, P, z, Q, A, R, aF, aG, B, S int32
	var C, T, D, U, n, aH, aI, aJ, aK, aL, V, W, E, F, aM, G int32
	var H, f, g, aN, aO, aP, aQ, X, Y, o, I, J, K, Z, aR, aa int32
	var ab, e, aS, aT, ac, ad, ae, af, c, ag, ah, ai, aU, h, aV, aW int32
	var aX, aY, aZ, p, aj, ak, i, al, am, an, ao, ap, aq, d, q, ar int32
	var as, r, at, au, s, av, aw, j, t, a0, a1, a2, u, ax, ay, v int32
	var az, aA, w, aB, aC, aD, k int32
	var a3, a4, x int64
	_, _, _ = aJ, aS, a2
	L = 0
	aE = m.G0
	b = aE - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	N = m.G1
	a3 = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a4
	if l3 == L {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto l
	}
	O = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 38647
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 24710
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, n+98279, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v == 0 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto g
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		goto h
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	if aC != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	aD = m.G1
	Fn3792(m, aD+38601, 413, aD+969)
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
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		goto c
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	if ay != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 38647
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 24710
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, t+98279, b+32)
	a = m.M
	goto b
u:
	j = g + 2
	goto a
v:
	j = g + 3
	goto a
w:
	j = l2 + F
	goto a
e:
	Y = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[102])))
	I = *(*int32)(unsafe.Add(a, uint32(b)+88))
	J = *(*int32)(unsafe.Add(a, uint32(b)+84))
	K = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[103])))
	if Z < 1 {
		goto o
	}
	aR = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aR != 32 {
		goto o
	}
	aa = m.G1
	ab = Z + -1
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[103]))) = ab
	e = *(*int32)(unsafe.Add(a, uint32(aa+802388+ab<<2)+2900))
	x = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = x
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(e))) = x
	aS = m.Env.PyObject_Init(m, e, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
x:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = K
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ag {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ag + 1
y:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = J
	ah = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ah {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ah + 1
z:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	ai = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ai {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ai + 1
A:
	aU = m.G2
	h = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[95])))
	aW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[104])))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[105])))
	aY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[106])))
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[99])))
	p = Fn3991(m, aV, aU+2147, aW, c, aX, aY, aZ)
	a = m.M
	if p == 0 {
		i = c
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		d = p
		goto f
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak == 0 {
		ap = c
		aq = p
		goto p
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if q == 0 {
		goto j
	}
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ar {
		goto j
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = as
	if as != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if r == 0 {
		goto k
	}
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < at {
		goto k
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = au
	if au != 0 {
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
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		k = d
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	k = d
	goto d
q:
	V = 3
	W = l2 & V
	if W == V {
		H = l2
		goto B
	}
	E = b + 80 + l2<<2
	F = 0
C:
	aM = *(*int32)(unsafe.Add(a, uint32(E)))
	if aM == 0 {
		goto w
	}
	G = F + 1
	if W^G != 3 {
		E = E + 4
		F = G
		goto C
	}
	H = l2 + G
B:
	if uint32(l2) < 3 {
		goto e
	}
	f = b + 80 + H<<2
	g = H
D:
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	if aN == 0 {
		j = g
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aO != 0 {
		goto E
	}
	j = g + 1
	goto a
r:
	aK = m.G1
	aL = Fn3958(m, l3, O, b+64, b+80, l2, l, aK+38647)
	a = m.M
	if aL < 0 {
		goto b
	}
	goto q
l:
	if l2 != 3 {
		goto t
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	goto e
m:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	aF = m.G1
	aG = Fn3958(m, l3, O, b+64, b+80, l2, l, aF+38647)
	a = m.M
	if aG < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto q
n:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Q {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Q + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	goto m
s:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = P + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	goto n
E:
	aP = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aP == 0 {
		goto u
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aQ == 0 {
		goto v
	}
	X = g + 4
	if X != 3 {
		f = f + 16
		g = X
		goto D
	}
	goto e
p:
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	d = aq
	goto f
i:
	al = m.G1
	Fn3792(m, al+38601, 413, al+969)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < am {
		d = 0
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = an
	ao = 0
	if an != 0 {
		d = ao
		goto f
	}
	ap = i
	aq = ao
	goto p
o:
	aT = *(*int32)(unsafe.Add(a, uint32(o)+152))
	ac = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if ac != 0 {
		c = ac
		goto x
	}
	ad = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ae {
		i = ad
		goto i
	}
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(af))) = ae + 1
	i = af
	goto i
}
func Fn4014(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, aE, b, N, l, O, y, P, z, Q, A, R, aF, aG, B, S int32
	var C, T, D, U, n, aH, aI, aJ, aK, aL, V, W, E, F, aM, G int32
	var H, f, g, aN, aO, aP, aQ, X, Y, o, I, J, K, Z, aR, aa int32
	var ab, e, aS, aT, ac, ad, ae, af, c, ag, ah, ai, aU, h, aV, aW int32
	var aX, aY, aZ, p, aj, ak, i, al, am, an, ao, ap, aq, d, q, ar int32
	var as, r, at, au, s, av, aw, j, t, a0, a1, a2, u, ax, ay, v int32
	var az, aA, w, aB, aC, aD, k int32
	var a3, a4, x int64
	_, _, _ = aJ, aS, a2
	L = 0
	aE = m.G0
	b = aE - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	N = m.G1
	a3 = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a4
	if l3 == L {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto l
	}
	O = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 44280
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 24710
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, n+98279, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v == 0 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto g
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		goto h
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	if aC != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	aD = m.G1
	Fn3792(m, aD+44234, 451, aD+969)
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
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		goto c
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	if ay != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 44280
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 24710
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, t+98279, b+32)
	a = m.M
	goto b
u:
	j = g + 2
	goto a
v:
	j = g + 3
	goto a
w:
	j = l2 + F
	goto a
e:
	Y = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[109])))
	I = *(*int32)(unsafe.Add(a, uint32(b)+88))
	J = *(*int32)(unsafe.Add(a, uint32(b)+84))
	K = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[110])))
	if Z < 1 {
		goto o
	}
	aR = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aR != 32 {
		goto o
	}
	aa = m.G1
	ab = Z + -1
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[110]))) = ab
	e = *(*int32)(unsafe.Add(a, uint32(aa+802388+ab<<2)+2936))
	x = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = x
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(e))) = x
	aS = m.Env.PyObject_Init(m, e, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
x:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = K
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ag {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ag + 1
y:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = J
	ah = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ah {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ah + 1
z:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	ai = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ai {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ai + 1
A:
	aU = m.G2
	h = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[95])))
	aW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[111])))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[112])))
	aY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[113])))
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[99])))
	p = Fn3991(m, aV, aU+2148, aW, c, aX, aY, aZ)
	a = m.M
	if p == 0 {
		i = c
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		d = p
		goto f
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak == 0 {
		ap = c
		aq = p
		goto p
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if q == 0 {
		goto j
	}
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ar {
		goto j
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = as
	if as != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if r == 0 {
		goto k
	}
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < at {
		goto k
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = au
	if au != 0 {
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
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		k = d
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	k = d
	goto d
q:
	V = 3
	W = l2 & V
	if W == V {
		H = l2
		goto B
	}
	E = b + 80 + l2<<2
	F = 0
C:
	aM = *(*int32)(unsafe.Add(a, uint32(E)))
	if aM == 0 {
		goto w
	}
	G = F + 1
	if W^G != 3 {
		E = E + 4
		F = G
		goto C
	}
	H = l2 + G
B:
	if uint32(l2) < 3 {
		goto e
	}
	f = b + 80 + H<<2
	g = H
D:
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	if aN == 0 {
		j = g
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aO != 0 {
		goto E
	}
	j = g + 1
	goto a
r:
	aK = m.G1
	aL = Fn3958(m, l3, O, b+64, b+80, l2, l, aK+44280)
	a = m.M
	if aL < 0 {
		goto b
	}
	goto q
l:
	if l2 != 3 {
		goto t
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	goto e
m:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	aF = m.G1
	aG = Fn3958(m, l3, O, b+64, b+80, l2, l, aF+44280)
	a = m.M
	if aG < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto q
n:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Q {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Q + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	goto m
s:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = P + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	goto n
E:
	aP = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aP == 0 {
		goto u
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aQ == 0 {
		goto v
	}
	X = g + 4
	if X != 3 {
		f = f + 16
		g = X
		goto D
	}
	goto e
p:
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	d = aq
	goto f
i:
	al = m.G1
	Fn3792(m, al+44234, 451, al+969)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < am {
		d = 0
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = an
	ao = 0
	if an != 0 {
		d = ao
		goto f
	}
	ap = i
	aq = ao
	goto p
o:
	aT = *(*int32)(unsafe.Add(a, uint32(o)+152))
	ac = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if ac != 0 {
		c = ac
		goto x
	}
	ad = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ae {
		i = ad
		goto i
	}
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(af))) = ae + 1
	i = af
	goto i
}
func Fn4020(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, aE, b, N, l, O, y, P, z, Q, A, R, aF, aG, B, S int32
	var C, T, D, U, n, aH, aI, aJ, aK, aL, V, W, E, F, aM, G int32
	var H, f, g, aN, aO, aP, aQ, X, Y, o, I, J, K, Z, aR, aa int32
	var ab, d, aS, aT, ac, ad, ae, af, c, ag, ah, ai, aU, h, aV, aW int32
	var aX, aY, aZ, p, aj, ak, i, al, am, an, ao, ap, aq, e, q, ar int32
	var as, r, at, au, s, av, aw, j, t, a0, a1, a2, u, ax, ay, v int32
	var az, aA, w, aB, aC, aD, k int32
	var a3, a4, x int64
	_, _, _ = aJ, aS, a2
	L = 0
	aE = m.G0
	b = aE - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	N = m.G1
	a3 = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a4
	if l3 == L {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto l
	}
	O = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 46480
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 24710
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, n+98279, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v == 0 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto g
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		goto h
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	if aC != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	aD = m.G1
	Fn3792(m, aD+46434, 533, aD+969)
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
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		goto c
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	if ay != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 46480
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 24710
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, t+98279, b+32)
	a = m.M
	goto b
u:
	j = g + 2
	goto a
v:
	j = g + 3
	goto a
w:
	j = l2 + F
	goto a
e:
	Y = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[116])))
	I = *(*int32)(unsafe.Add(a, uint32(b)+88))
	J = *(*int32)(unsafe.Add(a, uint32(b)+84))
	K = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[117])))
	if Z < 1 {
		goto o
	}
	aR = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aR != 36 {
		goto o
	}
	aa = m.G1
	ab = Z + -1
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[117]))) = ab
	d = *(*int32)(unsafe.Add(a, uint32(aa+802388+ab<<2)+3008))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	x = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = x
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(d))) = x
	aS = m.Env.PyObject_Init(m, d, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	c = d
x:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = K
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ag {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ag + 1
y:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = J
	ah = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ah {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ah + 1
z:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	ai = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ai {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ai + 1
A:
	aU = m.G2
	h = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[95])))
	aW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[118])))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[119])))
	aY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[120])))
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[99])))
	p = Fn3991(m, aV, aU+2150, aW, c, aX, aY, aZ)
	a = m.M
	if p == 0 {
		i = c
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		e = p
		goto f
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak == 0 {
		ap = c
		aq = p
		goto p
	}
	e = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if q == 0 {
		goto j
	}
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ar {
		goto j
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = as
	if as != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if r == 0 {
		goto k
	}
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < at {
		goto k
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = au
	if au != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if s == 0 {
		k = e
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		k = e
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		k = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	k = e
	goto d
q:
	V = 3
	W = l2 & V
	if W == V {
		H = l2
		goto B
	}
	E = b + 80 + l2<<2
	F = 0
C:
	aM = *(*int32)(unsafe.Add(a, uint32(E)))
	if aM == 0 {
		goto w
	}
	G = F + 1
	if W^G != 3 {
		E = E + 4
		F = G
		goto C
	}
	H = l2 + G
B:
	if uint32(l2) < 3 {
		goto e
	}
	f = b + 80 + H<<2
	g = H
D:
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	if aN == 0 {
		j = g
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aO != 0 {
		goto E
	}
	j = g + 1
	goto a
r:
	aK = m.G1
	aL = Fn3958(m, l3, O, b+64, b+80, l2, l, aK+46480)
	a = m.M
	if aL < 0 {
		goto b
	}
	goto q
l:
	if l2 != 3 {
		goto t
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	goto e
m:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	aF = m.G1
	aG = Fn3958(m, l3, O, b+64, b+80, l2, l, aF+46480)
	a = m.M
	if aG < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto q
n:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Q {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Q + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	goto m
s:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = P + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	goto n
E:
	aP = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aP == 0 {
		goto u
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aQ == 0 {
		goto v
	}
	X = g + 4
	if X != 3 {
		f = f + 16
		g = X
		goto D
	}
	goto e
p:
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	e = aq
	goto f
i:
	al = m.G1
	Fn3792(m, al+46434, 533, al+969)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < am {
		e = 0
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = an
	ao = 0
	if an != 0 {
		e = ao
		goto f
	}
	ap = i
	aq = ao
	goto p
o:
	aT = *(*int32)(unsafe.Add(a, uint32(o)+152))
	ac = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if ac != 0 {
		c = ac
		goto x
	}
	ad = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ae {
		i = ad
		goto i
	}
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(af))) = ae + 1
	i = af
	goto i
}
func Fn4032(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, aE, b, N, l, O, y, P, z, Q, A, R, aF, aG, B, S int32
	var C, T, D, U, n, aH, aI, aJ, aK, aL, V, W, E, F, aM, G int32
	var H, f, g, aN, aO, aP, aQ, X, Y, o, I, J, K, Z, aR, aa int32
	var ab, e, aS, aT, ac, ad, ae, af, c, ag, ah, ai, aU, h, aV, aW int32
	var aX, aY, aZ, p, aj, ak, i, al, am, an, ao, ap, aq, d, q, ar int32
	var as, r, at, au, s, av, aw, j, t, a0, a1, a2, u, ax, ay, v int32
	var az, aA, w, aB, aC, aD, k int32
	var a3, a4, x int64
	_, _, _ = aJ, aS, a2
	L = 0
	aE = m.G0
	b = aE - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	N = m.G1
	a3 = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a4
	if l3 == L {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto l
	}
	O = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 15114
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 24710
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, n+98279, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v == 0 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto g
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		goto h
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	if aC != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	aD = m.G1
	Fn3792(m, aD+15068, 626, aD+969)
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
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		goto c
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	if ay != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 15114
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 24710
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, t+98279, b+32)
	a = m.M
	goto b
u:
	j = g + 2
	goto a
v:
	j = g + 3
	goto a
w:
	j = l2 + F
	goto a
e:
	Y = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[123])))
	I = *(*int32)(unsafe.Add(a, uint32(b)+88))
	J = *(*int32)(unsafe.Add(a, uint32(b)+84))
	K = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[124])))
	if Z < 1 {
		goto o
	}
	aR = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aR != 32 {
		goto o
	}
	aa = m.G1
	ab = Z + -1
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[124]))) = ab
	e = *(*int32)(unsafe.Add(a, uint32(aa+802388+ab<<2)+3080))
	x = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = x
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(e))) = x
	aS = m.Env.PyObject_Init(m, e, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
x:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = K
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ag {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ag + 1
y:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = J
	ah = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ah {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ah + 1
z:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I
	ai = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ai {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ai + 1
A:
	aU = m.G2
	h = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[95])))
	aW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[125])))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[126])))
	aY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[127])))
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[99])))
	p = Fn3991(m, aV, aU+2152, aW, c, aX, aY, aZ)
	a = m.M
	if p == 0 {
		i = c
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		d = p
		goto f
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak == 0 {
		ap = c
		aq = p
		goto p
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if q == 0 {
		goto j
	}
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ar {
		goto j
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = as
	if as != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if r == 0 {
		goto k
	}
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < at {
		goto k
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = au
	if au != 0 {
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
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		k = d
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	k = d
	goto d
q:
	V = 3
	W = l2 & V
	if W == V {
		H = l2
		goto B
	}
	E = b + 80 + l2<<2
	F = 0
C:
	aM = *(*int32)(unsafe.Add(a, uint32(E)))
	if aM == 0 {
		goto w
	}
	G = F + 1
	if W^G != 3 {
		E = E + 4
		F = G
		goto C
	}
	H = l2 + G
B:
	if uint32(l2) < 3 {
		goto e
	}
	f = b + 80 + H<<2
	g = H
D:
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	if aN == 0 {
		j = g
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aO != 0 {
		goto E
	}
	j = g + 1
	goto a
r:
	aK = m.G1
	aL = Fn3958(m, l3, O, b+64, b+80, l2, l, aK+15114)
	a = m.M
	if aL < 0 {
		goto b
	}
	goto q
l:
	if l2 != 3 {
		goto t
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	goto e
m:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	aF = m.G1
	aG = Fn3958(m, l3, O, b+64, b+80, l2, l, aF+15114)
	a = m.M
	if aG < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto q
n:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Q {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Q + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	goto m
s:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = P + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	goto n
E:
	aP = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aP == 0 {
		goto u
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aQ == 0 {
		goto v
	}
	X = g + 4
	if X != 3 {
		f = f + 16
		g = X
		goto D
	}
	goto e
p:
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	d = aq
	goto f
i:
	al = m.G1
	Fn3792(m, al+15068, 626, al+969)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < am {
		d = 0
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = an
	ao = 0
	if an != 0 {
		d = ao
		goto f
	}
	ap = i
	aq = ao
	goto p
o:
	aT = *(*int32)(unsafe.Add(a, uint32(o)+152))
	ac = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if ac != 0 {
		c = ac
		goto x
	}
	ad = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ae {
		i = ad
		goto i
	}
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(af))) = ae + 1
	i = af
	goto i
}
func Fn4289(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, ax, b, ay, x, y, D, az, aA, j, p, aB, aC, aD, q, E int32
	var c, aE, F, aF, G, aG, r, aH, aI, aJ, H, I, aK, d, s, aL int32
	var aM, aN, aO, t, J, K, L, N, aP, O, aQ, P, aR, aS, e, Q int32
	var R, z, aT, aU, g, S, A, T, U, V, aV, aW, W, aX, X, aY int32
	var aZ, f, Y, Z, a0, a1, u, aa, B, ab, ac, ad, ae, af, k, ag int32
	var ah, a2, a3, v, ai, aj, ak, al, am, an, ao, ap, aq, h, i, ar int32
	var l, n, as, at, w, au, av, aw, o int32
	var a4 int64
	_, _ = aD, aJ
	C = 0
	ax = m.G0
	b = ax - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	ay = m.G1
	a4 = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a4
	if l3 == C {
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
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 53075
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 98896
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, r+98279, b)
	a = m.M
b:
	aw = m.G1
	Fn4117(m, aw+53046, 726, aw+1880)
	a = m.M
	o = 0
d:
	m.G0 = b + 64
	return o
k:
	s = 727
	if d != 0 {
		goto s
	}
	h = 0
	i = s
a:
	ar = m.G1
	Fn4117(m, ar+53046, i, ar+1880)
	a = m.M
	l = h
	n = 0
l:
	if l == 0 {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < as {
		goto e
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = at
	if at != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	w = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if w == 0 {
		o = n
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < au {
		o = n
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = av
	if av != 0 {
		o = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	o = n
	goto d
t:
	aK = m.Env.PyObject_GetAttr(m, c, F)
	a = m.M
	d = aK
	goto k
u:
	if j == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < H {
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = I
	if I != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
f:
	aE = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[129])))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	G = *(*int32)(unsafe.Add(a, uint32(aF)+72))
	if G == 0 {
		goto t
	}
	aG = m.T0[G].(func(*base.Module, int32, int32) int32)(m, c, F)
	a = m.M
	d = aG
	goto k
i:
	if l2 != 1 {
		goto r
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < E {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = E + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	c = q
	goto f
j:
	az = m.G1
	aA = Fn4188(m, l3, l1+l2<<2, b+56, b+52, l2, x, az+53075)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aA < 0 {
		goto u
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 53075
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 98896
	aB = m.G10
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, p+98279, b+32)
	a = m.M
	goto b
q:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < D {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = D + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	goto j
s:
	aL = m.G31
	if d == aL {
		goto m
	}
	aM = m.G30
	if d == aM {
		goto m
	}
	aN = m.G5
	if d != aN {
		goto x
	}
m:
	aO = m.G31
	K = base.B2i32(d == aO)
y:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto n
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if K != 0 {
		k = 0
		goto c
	}
	aP = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[131])))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aQ)+72))
	if P == 0 {
		goto z
	}
	aR = m.T0[P].(func(*base.Module, int32, int32) int32)(m, c, O)
	a = m.M
	e = aR
A:
	Q = 728
	if e != 0 {
		goto B
	}
	h = 0
	i = Q
	goto a
C:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		h = t
		i = s
		goto a
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		h = t
		i = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = t
	i = s
	goto a
x:
	t = 0
	J = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if J < t {
		goto C
	}
	K = J
	goto y
c:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ag + 1
D:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ah
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	v = m.Env.PyObject_VectorcallMethod(m, a3, b+56, int32(-2147483647), ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto o
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if v != 0 {
		goto E
	}
	h = k
	i = 731
	goto a
z:
	aS = m.Env.PyObject_GetAttr(m, c, O)
	a = m.M
	e = aS
	goto A
B:
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = R + 1
F:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	g = m.Env.PyObject_VectorcallMethod(m, aU, b+56, int32(-2147483647), z)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < S {
		goto g
	}
	A = S + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		U = A
		goto G
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		goto g
	}
	U = T
G:
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if g == 0 {
		h = z
		i = Q
		goto a
	}
	aV = m.Env.PyObject_Size(m, g)
	a = m.M
	switch aV + 1 {
	case 0:
		h = g
		i = 729
		goto a
	case 1:
		k = g
		goto c
	default:
	}
	aW = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[133])))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if X == 0 {
		goto H
	}
	aY = m.T0[X].(func(*base.Module, int32, int32) int32)(m, c, W)
	a = m.M
	f = aY
I:
	Y = 730
	if f != 0 {
		goto J
	}
	h = g
	i = Y
	goto a
H:
	aZ = m.Env.PyObject_GetAttr(m, c, W)
	a = m.M
	f = aZ
	goto I
J:
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = Z + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	u = m.Env.PyObject_VectorcallMethod(m, a1, b+56, int32(-2147483646), int32(0))
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aa {
		goto h
	}
	B = aa + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	if B != 0 {
		ac = B
		goto L
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ab {
		goto h
	}
	ac = ab
L:
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	if ad != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	if u == 0 {
		h = g
		i = Y
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ae {
		k = g
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = af
	if af != 0 {
		k = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	k = g
	goto c
E:
	ak = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ak {
		goto p
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = al
	if al != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
p:
	am = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if !(an <= 1073741823) {
		l = k
		n = am
		goto l
	}
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(ao))) = an + 1
	l = k
	n = ao
	goto l
}
func Fn4307(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, aF, b, aG, C, D, K, aH, aI, i, t, aJ, aK, aL, u, L int32
	var k, N, v, O, aM, P, Q, o, aN, w, aO, aP, aQ, R, S, E int32
	var aR, T, U, V, W, X, Y, c, Z, aS, x, aT, aa, aU, ab, aV int32
	var aW, d, y, aX, aY, aZ, a0, z, ac, ad, ae, af, a1, ag, F, a2 int32
	var ah, a3, a4, a5, a6, ai, G, p, a7, a8, a9, ba, j, bb, aj, H int32
	var bc, ak, bd, be, e, al, am, bf, bg, A, an, I, ao, ap, aq, ar int32
	var as, q, at, au, av, aw, ax, f, g, h, ay, l, n, r, az, aA int32
	var aB, aC, B, aD, aE, s int32
	var bh int64
	_, _, _ = aL, aN, aQ
	J = 0
	aF = m.G0
	b = aF - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	aG = m.G1
	bh = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bh
	if l3 == J {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto b
	}
	if C == 0 {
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
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 54311
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 98896
	aO = m.G10
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, w+98279, b)
	a = m.M
b:
	Y = m.G1
	Fn4117(m, Y+54282, 874, Y+1880)
	a = m.M
	s = 0
c:
	m.G0 = b + 64
	return s
d:
	if n == 0 {
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < az {
		goto e
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aA
	if aA != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
e:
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
	B = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if B == 0 {
		s = l
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aD {
		s = l
		goto c
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aE
	if aE != 0 {
		s = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	s = l
	goto c
a:
	ay = m.G1
	Fn4117(m, ay+54282, h, ay+1880)
	a = m.M
	l = 0
	n = f
	r = g
	goto d
l:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Z {
		x = k
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = Z + 1
	aS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = aS
r:
	aT = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[137])))
	aU = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aU)+72))
	if ab == 0 {
		goto s
	}
	aV = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, x, aa)
	a = m.M
	d = aV
t:
	y = 875
	if d != 0 {
		goto u
	}
	f = 0
	g = c
	h = y
	goto a
m:
	E = 0
	aR = *(*int32)(unsafe.Add(a, uint32(v)+152))
	T = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, v, E)
	a = m.M
	if T != 0 {
		c = T
		goto l
	}
	U = 874
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		f = E
		g = V
		h = U
		goto a
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	f = E
	g = X
	h = U
	goto a
v:
	if i == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < R {
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = S
	if S != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
f:
	N = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[135])))
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[136])))
	if O < 1 {
		goto m
	}
	aM = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if aM != 12 {
		goto m
	}
	P = m.G1
	Q = O + -1
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[136]))) = Q
	o = *(*int32)(unsafe.Add(a, uint32(P+805636+Q<<2)+2116))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(o))) = 0
	aN = m.Env.PyObject_Init(m, o, v)
	a = m.M
	m.Env.PyObject_GC_Track(m, o)
	a = m.M
	c = o
	goto l
i:
	if l2 != 1 {
		goto q
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < L {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = L + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	k = u
	goto f
j:
	aH = m.G1
	aI = Fn4188(m, l3, l1+l2<<2, b+56, b+52, l2, C, aH+54311)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aI < 0 {
		goto v
	}
	if l2 != 0 {
		k = i
		goto f
	}
	if i != 0 {
		k = i
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 54311
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 98896
	aJ = m.G10
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, t+98279, b+32)
	a = m.M
	goto b
p:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < K {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = K + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	goto j
s:
	aW = m.Env.PyObject_GetAttr(m, x, aa)
	a = m.M
	d = aW
	goto t
u:
	aX = m.G31
	if d == aX {
		goto n
	}
	aY = m.G30
	if d == aY {
		goto n
	}
	aZ = m.G5
	if d != aZ {
		goto y
	}
n:
	a0 = m.G31
	ad = base.B2i32(d == a0)
z:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto o
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	if ad != 0 {
		goto A
	}
	q = 0
g:
	at = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if au <= 1073741823 {
		goto B
	}
	l = at
	n = q
	r = c
	goto d
C:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		f = z
		g = c
		h = y
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		f = z
		g = c
		h = y
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = z
	g = c
	h = y
	goto a
y:
	z = 0
	ac = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if ac < z {
		goto C
	}
	ad = ac
	goto z
A:
	a1 = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[137])))
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(a2)+76))
	if ah == 0 {
		goto D
	}
	a3 = m.G30
	a4 = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, F, ag, a3)
	a = m.M
	ai = a4
E:
	G = 0
	if G <= ai {
		goto F
	}
	f = G
	g = c
	h = 876
	goto a
D:
	a5 = m.G30
	a6 = m.Env.PyObject_SetAttr(m, F, ag, a5)
	a = m.M
	ai = a6
	goto E
F:
	p = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[138])))
	a8 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[139])))
	a9 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[140])))
	ba = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[141])))
	j = Fn4126(m, p+680956, a7, c, a8, a9, ba)
	a = m.M
	if j == 0 {
		f = G
		g = c
		h = 878
		goto a
	}
	bb = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[142])))
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bc)+72))
	if ak == 0 {
		goto G
	}
	bd = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, H, aj)
	a = m.M
	e = bd
H:
	al = 885
	if e != 0 {
		goto I
	}
	f = j
	g = c
	h = al
	goto a
G:
	be = m.Env.PyObject_GetAttr(m, H, aj)
	a = m.M
	e = be
	goto H
I:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = am + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	A = m.Env.PyObject_VectorcallMethod(m, bg, b+56, int32(-2147483646), int32(0))
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto h
	}
	I = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	if I != 0 {
		ap = I
		goto K
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		goto h
	}
	ap = ao
K:
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	if aq != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	if A == 0 {
		f = j
		g = c
		h = al
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ar {
		q = j
		goto g
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = as
	if as != 0 {
		q = j
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	q = j
	goto g
B:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = au + 1
	l = av
	n = q
	r = c
	goto d
}
func Fn4660(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, aG, b, P, n, Q, y, R, z, S, A, T, B, aH, aI, C int32
	var U, D, V, E, W, o, aJ, aK, aL, F, aM, aN, X, Y, G, H int32
	var aO, I, J, f, g, aP, aQ, aR, aS, Z, aa, p, K, L, N, ab int32
	var aT, ac, ad, c, aU, aV, ae, af, ag, ah, d, ai, aj, ak, aW, h int32
	var aX, aY, aZ, a0, a1, q, al, am, i, an, ao, ap, aq, ar, as, e int32
	var r, at, au, s, av, aw, t, ax, ay, j, u, a2, a3, a4, v, az int32
	var aA, w, aB, aC, x, aD, aE, aF, k int32
	var a5, a6, l int64
	_, _, _ = aL, aU, a4
	O = 0
	aG = m.G0
	b = aG - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	P = m.G1
	a5 = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a6
	if l3 == O {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto l
	}
	Q = l1 + l2<<2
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
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 11811
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 24710
	aJ = m.G10
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, o+98279, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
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
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x == 0 {
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aD {
		goto h
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aE
	if aE != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	aF = m.G1
	Fn4538(m, aF+11782, 86, aF+1246)
	a = m.M
	k = 0
d:
	m.G0 = b + 96
	return k
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto c
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 11811
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 24710
	a2 = m.G10
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, u+98279, b+32)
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
	aa = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[146])))
	K = *(*int32)(unsafe.Add(a, uint32(b)+88))
	L = *(*int32)(unsafe.Add(a, uint32(b)+84))
	N = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[147])))
	if ab < 1 {
		goto o
	}
	aT = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aT != 44 {
		goto o
	}
	ac = m.G1
	ad = ab + -1
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[147]))) = ad
	c = *(*int32)(unsafe.Add(a, uint32(ac+809188+ad<<2)+772))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	l = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(c))) = l
	aU = m.Env.PyObject_Init(m, c, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	d = c
x:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = N
	ai = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ai {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ai + 1
y:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = L
	aj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aj {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aj + 1
z:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = K
	ak = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ak {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ak + 1
A:
	aW = m.G2
	h = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[148])))
	aY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[149])))
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[150])))
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[151])))
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[152])))
	q = Fn4649(m, aX, aW+2586, aY, d, aZ, a0, a1)
	a = m.M
	if q == 0 {
		i = d
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		e = q
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am == 0 {
		ar = d
		as = q
		goto p
	}
	e = q
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if r == 0 {
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < at {
		goto j
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = au
	if au != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if s == 0 {
		goto k
	}
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto k
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	t = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if t == 0 {
		k = e
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		k = e
		goto d
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		k = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = e
	goto d
q:
	X = 3
	Y = l2 & X
	if Y == X {
		J = l2
		goto B
	}
	G = b + 80 + l2<<2
	H = 0
C:
	aO = *(*int32)(unsafe.Add(a, uint32(G)))
	if aO == 0 {
		goto w
	}
	I = H + 1
	if Y^I != 3 {
		G = G + 4
		H = I
		goto C
	}
	J = l2 + I
B:
	if uint32(l2) < 3 {
		goto e
	}
	f = b + 80 + J<<2
	g = J
D:
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if aP == 0 {
		j = g
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aQ != 0 {
		goto E
	}
	j = g + 1
	goto a
r:
	F = 0
	aM = m.G1
	aN = Fn4639(m, l3, Q, b+64, F, b+80, l2, n, aM+11811, F)
	a = m.M
	if aN < F {
		goto b
	}
	goto q
l:
	if l2 != 3 {
		goto t
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	goto e
m:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < T {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = T + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	B = 0
	aH = m.G1
	aI = Fn4639(m, l3, Q, b+64, B, b+80, l2, n, aH+11811, B)
	a = m.M
	if aI < B {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto q
n:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < S {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = S + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	goto m
s:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < R {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = R + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	goto n
E:
	aR = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aR == 0 {
		goto u
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aS == 0 {
		goto v
	}
	Z = g + 4
	if Z != 3 {
		f = f + 16
		g = Z
		goto D
	}
	goto e
p:
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	e = as
	goto f
i:
	an = m.G1
	Fn4538(m, an+11782, 86, an+1246)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ao {
		e = 0
		goto f
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ap
	aq = 0
	if ap != 0 {
		e = aq
		goto f
	}
	ar = i
	as = aq
	goto p
o:
	aV = *(*int32)(unsafe.Add(a, uint32(p)+152))
	ae = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if ae != 0 {
		d = ae
		goto x
	}
	af = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ag {
		i = af
		goto i
	}
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag + 1
	i = ah
	goto i
}
func Fn5017(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aS, b, aT, aU, P, aV, aW, aX, aY, Q, c, R, aZ, d, a0, a1 int32
	var a2, a3, S, a4, T, z, U, A, B, V, W, C, X, a5, i, Y int32
	var D, E, Z, a6, aa, F, f, a7, a8, a9, r, G, ab, H, ac, ba int32
	var ad, I, ae, bb, af, j, J, bc, K, bd, ag, ah, ai, s, aj, ak int32
	var be, al, bf, am, bg, bh, bi, an, bj, bk, bl, k, ao, ap, bm, aq int32
	var ar, t, as, at, g, au, av, bn, L, u, aw, ax, bo, bp, l, ay int32
	var az, aA, aB, aC, aD, bq, aE, br, bs, bt, bu, bv, v, bw, N, aF int32
	var aG, bx, by, bz, bA, w, aH, aI, bB, bC, bD, bE, aJ, aK, bF, O int32
	var h, n, aL, aM, aN, bG, bH, bI, bJ, bK, bL, bM, bN, o, p, x int32
	var bO, y, aO, aP, q, aQ, aR, e int32
	_, _, _, _ = bl, bp, bK, bO
	aS = m.G0
	b = aS - 64
	m.G0 = b
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	aU = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aU)
	if aT == 0 {
		goto y
	}
	P = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[153])))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aX = m.G25
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if aW == aV {
		goto z
	}
	Q = 51657
A:
	m.Env.PyErr_SetString(m, aY, P+Q)
	a = m.M
	e = 0
b:
	m.G0 = b + 64
	return e
y:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = R + 1
B:
	aZ = m.G29
	d = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if l1 == d {
		goto C
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+84))
	if -1 < a1 {
		goto h
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if a2&64 == 0 {
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	S = *(*int32)(unsafe.Add(a, uint32(a3)+84))
	if -1 < S {
		goto o
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if a4&64 == 0 {
		goto o
	}
	T = 1
	if l1 == d {
		i = T
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if z == 0 {
		goto D
	}
	U = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if 1 <= U {
		goto E
	}
	Y = 0
F:
	K = Y
p:
	if K == 0 {
		goto G
	}
C:
	bd = Fn5024(m, c)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto q
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ai
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s == ai {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	if 0 <= bd {
		goto g
	}
a:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	aQ = Fn5012(m, l0, q, b+32, q)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(q)
	aR = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aQ != 1 {
		goto H
	}
	e = aR
	goto b
z:
	Q = 51685
	goto A
g:
	bq = m.G5
	if l3 == bq {
		v = 0
		goto j
	}
	aE = 0
	if l3 == aE {
		v = aE
		goto j
	}
	br = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bs = m.G26
	if br == bs {
		v = l3
		goto j
	}
	bt = m.G1
	bu = m.G10
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	m.Env.PyErr_SetString(m, bv, bt+64273)
	a = m.M
	goto a
G:
	be = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[153])))
	if al != bf {
		goto I
	}
	am = Fn5017(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am
	g = am
f:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto r
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if g == 0 {
		goto J
	}
	bn = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(bn)
	e = g
	goto b
h:
	bc = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	K = bc
	goto p
o:
	if S&67108864 == 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= D {
		goto K
	}
	J = 0
s:
	K = J
	goto p
c:
	Y = i
	goto F
D:
	C = l1
L:
	if C == 0 {
		goto M
	}
	X = *(*int32)(unsafe.Add(a, uint32(C)+128))
	if X != d {
		C = X
		goto L
	}
	i = T
	goto c
E:
	A = z + 16
	B = U + -1
N:
	V = *(*int32)(unsafe.Add(a, uint32(A)))
	W = base.B2i32(V == d)
	if V == d {
		i = W
		goto c
	}
	if B != 0 {
		A = A + 4
		B = B + -1
		goto N
	}
	i = W
	goto c
M:
	a5 = m.G14
	i = base.B2i32(d == a5)
	goto c
K:
	E = d + 16
	Z = D
O:
	a6 = *(*int32)(unsafe.Add(a, uint32(E)))
	if l1 == a6 {
		goto P
	}
	aa = Z + -1
	if aa != 0 {
		E = E + 4
		Z = aa
		goto O
	}
	F = 0
Q:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+F<<2)))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+84))
	if -1 < a8 {
		goto d
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if a9&64 == 0 {
		goto d
	}
	r = 1
	if l1 == f {
		j = r
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if G == 0 {
		goto R
	}
	ab = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if ab < 1 {
		goto d
	}
	H = G + 16
	ac = ab
S:
	ba = *(*int32)(unsafe.Add(a, uint32(H)))
	if ba == f {
		j = r
		goto e
	}
	ad = ac + -1
	if ad == 0 {
		goto d
	}
	H = H + 4
	ac = ad
	goto S
P:
	J = 1
	goto s
e:
	J = j
	goto s
T:
	j = 0
	goto e
d:
	af = F + 1
	if af != D {
		F = af
		goto Q
	}
	goto T
R:
	I = l1
U:
	if I == 0 {
		goto V
	}
	ae = *(*int32)(unsafe.Add(a, uint32(I)+128))
	if ae != f {
		I = ae
		goto U
	}
	j = r
	goto e
V:
	bb = m.G14
	if f == bb {
		j = r
		goto e
	}
	goto d
W:
	Fn5013(m, l0)
	a = m.M
	goto g
I:
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[154])))
	if al == bh {
		bi = *(*int32)(unsafe.Add(a, uint32(c)+8))
		an = Fn5017(m, bi, l1, l2, l3)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+60)) = an
		g = an
		goto f
	}
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[155])))
	bl = m.Env.PyObject_GetOptionalAttr(m, c, bk, b+32)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if k != 0 {
		goto X
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto t
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	bm = m.Env.PyErr_Occurred(m)
	a = m.M
	if bm == 0 {
		goto W
	}
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aq)
	e = aq
	goto b
X:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	if l2 != 0 {
		goto Y
	}
	ar = 1
Z:
	t = Fn5020(m, k, b+32|4, ar+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	as = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < as {
		g = t
		goto f
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = at
	if at != 0 {
		g = t
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	g = t
	goto f
Y:
	ar = 2
	goto Z
J:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u == L {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aw {
		goto k
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ax
	if ax != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
k:
	bo = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bp = Fn5025(m, bo, b+32)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ay = 0
	az = Fn5012(m, l0, l, b+60, ay)
	a = m.M
	if l == ay {
		goto l
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aA {
		goto l
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aB
	if aB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aC)
	aD = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if az == 1 {
		e = aD
		goto b
	}
	Fn5015(m, az, aD, 0)
	a = m.M
	e = aC
	goto b
j:
	bw = m.G5
	if l2 == bw {
		goto aa
	}
	N = l2
ab:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+84))
	if aG&1073741824 == 0 {
		goto ac
	}
	if N != 0 {
		goto ad
	}
	o = l1
	p = 0
	x = aF
m:
	m.Env.PyErr_SetObject(m, x, o)
	a = m.M
	if v == 0 {
		goto ae
	}
	bO = m.Env.PyException_SetTraceback(m, o, v)
	a = m.M
ae:
	if p == 0 {
		goto a
	}
	y = p
af:
	aO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aO {
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aP
	if aP != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto a
aa:
	N = 0
	goto ab
ac:
	if -1 < aG {
		goto u
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if bA&64 == 0 {
		goto u
	}
	if N == 0 {
		goto ag
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(w)+84))
	if aH&1073741824 == 0 {
		aJ = aH
		goto v
	}
	aI = 0
	if w != l1 {
		goto ah
	}
	o = l2
	p = aI
	x = l1
	goto m
ad:
	bx = m.G1
	by = m.G10
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	m.Env.PyErr_SetString(m, bz, bx+58006)
	a = m.M
	goto a
u:
	bL = m.G1
	bM = m.G10
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	m.Env.PyErr_SetString(m, bN, bL+41043)
	a = m.M
	goto a
n:
	n = m.Env.PyObject_Call(m, l1, h, int32(0))
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aL {
		goto w
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aM
	if aM != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	if n == 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+87)))
	if bG&64 == 0 {
		goto ai
	}
	o = n
	p = n
	x = l1
	goto m
x:
	if O == 0 {
		goto a
	}
	h = O
	goto n
v:
	if aJ&67108864 == 0 {
		goto aj
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aK {
		h = l2
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aK + 1
	h = l2
	goto n
ak:
	bD = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+84))
	aJ = bE
	goto v
ag:
	bC = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	O = bC
	goto x
ah:
	bB = m.Env.PyObject_IsSubclass(m, w, l1)
	a = m.M
	switch bB + 1 {
	case 0:
		goto a
	case 1:
		goto ak
	default:
		o = l2
		p = aI
		x = w
		goto m
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	bF = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	O = bF
	goto x
ai:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aN
	bH = m.G1
	bI = m.G10
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, bH+91044, b)
	a = m.M
	y = n
	goto af
H:
	Fn5015(m, aQ, aR, 0)
	a = m.M
	e = q
	goto b
}
func Fn6168(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, ay, c, az, x, y, G, z, aA, aB, k, s, aC, aD, aE, t int32
	var H, d, I, f, e, J, K, aF, A, aG, n, L, N, aH, aI, aJ int32
	var O, g, aK, P, aL, Q, aM, aN, l, R, S, aO, aP, b, T, U int32
	var V, W, B, X, Y, Z, aQ, aR, aS, aT, aU, aa, C, D, ab, ac int32
	var ad, u, ae, aV, aW, aX, aY, af, ag, ah, o, ai, aj, E, ak, al int32
	var am, an, h, i, ao, p, q, ap, aq, ar, as, j, v, at, au, av int32
	var aw, w, aZ, a0, a1, ax, r int32
	var a2 int64
	_, _ = aE, a1
	F = 0
	ay = m.G0
	c = ay - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = F
	az = m.G1
	a2 = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = a2
	if l3 == F {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto b
	}
	if x == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = w + 46539
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w + 2478
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w + 98896
	aZ = m.G10
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, w+98279, c)
	a = m.M
b:
	ax = m.G1
	Fn6097(m, ax+46493, 113, ax+1329)
	a = m.M
	r = 0
d:
	m.G0 = c + 64
	return r
y:
	if k == 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < av {
		goto b
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aw
	if aw != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
e:
	I = 0
	f = m.Env.PyList_New(m, I)
	a = m.M
	if f == I {
		goto z
	}
	e = 0
i:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = J + 1
A:
	K = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[157])))
	A = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[158])))
	aG = *(*int32)(unsafe.Add(a, uint32(A)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aF, A, aG)
	a = m.M
	if n == 0 {
		goto B
	}
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < L {
		g = n
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = L + 1
	g = n
j:
	aK = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[159])))
	aL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aL)+72))
	if Q == 0 {
		goto C
	}
	aM = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, g, P)
	a = m.M
	l = aM
D:
	if l == 0 {
		o = g
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < R {
		goto l
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	if S != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = l
	aO = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = d
	b = m.Env.PyObject_VectorcallMethod(m, aP, c+56, int32(-2147483646), int32(0))
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		goto m
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < V {
		goto n
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = W
	if W != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	B = 118
	if b == 0 {
		h = e
		i = B
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < X {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = X + 1
E:
	if e == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto f
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	aQ = m.G31
	if b == aQ {
		goto o
	}
	aR = m.G30
	if b == aR {
		goto o
	}
	aS = m.G5
	if b != aS {
		goto F
	}
o:
	aT = m.G31
	aU = *(*int32)(unsafe.Add(a, uint32(b)))
	D = aU
	ab = base.B2i32(b == aT)
G:
	if 1073741823 < D {
		goto p
	}
	ac = D + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	if ac != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
p:
	if ab == 0 {
		goto H
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)+16))
	u = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ad <= u {
		goto q
	}
	if u <= ad>>1 {
		goto q
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ae {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ae + 1
I:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = u + 1
	aV = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(aV+u<<2))) = b
	e = b
	goto i
g:
	if l2 != 1 {
		goto x
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < H {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = H + 1
J:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = t
	d = t
	goto e
h:
	z = 0
	aA = m.G1
	aB = Fn6144(m, l3, l1+l2<<2, c+56, z, c+52, l2, x, aA+46539, z)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if aB < z {
		goto y
	}
	if l2 != 0 {
		d = k
		goto e
	}
	if k != 0 {
		d = k
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = s + 46539
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = s + 2478
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = s + 98896
	aC = m.G10
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, s+98279, c+32)
	a = m.M
	goto b
w:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < G {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = G + 1
K:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = y
	goto h
c:
	v = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if v == 0 {
		r = j
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < at {
		r = j
		goto d
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = au
	if au != 0 {
		r = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	r = j
	goto d
r:
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ap {
		goto s
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aq
	if aq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	if q == 0 {
		j = p
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ar {
		j = p
		goto c
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = as
	if as != 0 {
		j = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = p
	goto c
a:
	ao = m.G1
	Fn6097(m, ao+46493, i, ao+1329)
	a = m.M
	p = 0
	q = h
	goto r
t:
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	h = an
	i = 118
	goto a
k:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		goto u
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	E = 118
	if o == 0 {
		h = e
		i = E
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		h = e
		i = E
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = al
	if al != 0 {
		h = e
		i = E
		goto a
	}
	am = o
	an = e
	goto t
v:
	o = 0
	goto k
z:
	ah = m.G1
	Fn6097(m, ah+46493, 114, ah+1329)
	a = m.M
	j = 0
	goto c
L:
	if C <= 1073741823 {
		goto M
	}
	h = b
	i = B
	goto a
H:
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[161])))
	af = m.Env.PyBytes_Join(m, aY, f)
	a = m.M
	if af == 0 {
		goto N
	}
	p = af
	q = b
	goto r
O:
	h = b
	i = 119
	goto a
B:
	N = m.Env.PyErr_Occurred(m)
	a = m.M
	if N == 0 {
		goto P
	}
	aH = m.G11
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_GivenExceptionMatches(m, N, aI)
	a = m.M
	if aJ == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	O = Fn6099(m, A)
	a = m.M
	if O == 0 {
		goto v
	}
	g = O
	goto j
C:
	aN = m.Env.PyObject_GetAttr(m, g, P)
	a = m.M
	l = aN
	goto D
F:
	aa = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if aa < 0 {
		goto L
	}
	D = C
	ab = aa
	goto G
q:
	aW = m.Env.PyList_Append(m, f, b)
	a = m.M
	if aW != -1 {
		e = b
		goto i
	}
	goto O
N:
	h = b
	i = 121
	goto a
M:
	ag = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	if ag != 0 {
		h = b
		i = B
		goto a
	}
	am = b
	an = b
	goto t
}
func Fn6375(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, aH, b, N, k, O, x, P, y, Q, z, R, aI, S, aJ, A int32
	var T, B, U, C, V, l, aK, aL, aM, aN, W, aO, X, Y, D, E int32
	var aP, F, G, f, g, aQ, aR, aS, aT, Z, aa, n, H, I, J, ab int32
	var aU, ac, ad, e, aV, aW, ae, af, ag, ah, c, ai, aj, ak, aX, o int32
	var aY, aZ, al, a0, p, am, an, h, ao, ap, aq, ar, as, at, d, q int32
	var au, av, r, aw, ax, s, ay, az, i, t, a1, a2, a3, u, aA, aB int32
	var v, aC, aD, w, aE, aF, aG, j int32
	var a4, a5, K int64
	_, _, _ = aM, aV, a3
	L = 0
	aH = m.G0
	b = aH - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	N = m.G1
	a4 = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a5
	if l3 == L {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto l
	}
	O = l1 + l2<<2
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 23436
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 24710
	aK = m.G10
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, l+98279, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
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
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aE {
		goto h
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aF
	if aF != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	aG = m.G1
	Fn6214(m, aG+23411, 171, aG+2050)
	a = m.M
	j = 0
d:
	m.G0 = b + 96
	return j
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if u == 0 {
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aA {
		goto c
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aB
	if aB != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 23436
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 24710
	a1 = m.G10
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, t+98279, b+32)
	a = m.M
	goto b
u:
	i = g + 2
	goto a
v:
	i = g + 3
	goto a
w:
	i = l2 + E
	goto a
e:
	aa = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[164])))
	H = *(*int32)(unsafe.Add(a, uint32(b)+88))
	I = *(*int32)(unsafe.Add(a, uint32(b)+84))
	J = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[165])))
	if ab < 1 {
		goto o
	}
	aU = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aU != 28 {
		goto o
	}
	ac = m.G1
	ad = ab + -1
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[165]))) = ad
	e = *(*int32)(unsafe.Add(a, uint32(ac+821588+ad<<2)+1660))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	K = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = K
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(e))) = K
	aV = m.Env.PyObject_Init(m, e, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
x:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = J
	ai = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ai {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ai + 1
y:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = I
	aj = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aj {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aj + 1
z:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = H
	ak = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ak {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ak + 1
A:
	aX = m.G2
	o = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[166])))
	aZ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[167])))
	al = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[168])))
	a0 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[169])))
	p = Fn6363(m, aY, aX+3537, aZ, c, al, al, a0)
	a = m.M
	if p == 0 {
		h = c
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		d = p
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an == 0 {
		as = c
		at = p
		goto p
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if q == 0 {
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < au {
		goto j
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = av
	if av != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if r == 0 {
		goto k
	}
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aw {
		goto k
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ax
	if ax != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if s == 0 {
		j = d
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ay {
		j = d
		goto d
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = az
	if az != 0 {
		j = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	j = d
	goto d
q:
	X = 3
	Y = l2 & X
	if Y == X {
		G = l2
		goto B
	}
	D = b + 80 + l2<<2
	E = 0
C:
	aP = *(*int32)(unsafe.Add(a, uint32(D)))
	if aP == 0 {
		goto w
	}
	F = E + 1
	if Y^F != 3 {
		D = D + 4
		E = F
		goto C
	}
	G = l2 + F
B:
	if uint32(l2) < 3 {
		goto e
	}
	f = b + 80 + G<<2
	g = G
D:
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if aQ == 0 {
		i = g
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aR != 0 {
		goto E
	}
	i = g + 1
	goto a
r:
	aN = m.G1
	W = 0
	aO = Fn6335(m, l3, O, b+64, b+80, l2, k, aN+23436, W)
	a = m.M
	if aO < W {
		goto b
	}
	goto q
l:
	if l2 != 3 {
		goto t
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < T {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = T + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < U {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = U + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	goto e
m:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	aI = m.G1
	S = 0
	aJ = Fn6335(m, l3, O, b+64, b+80, l2, k, aI+23436, S)
	a = m.M
	if aJ < S {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto q
n:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Q {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Q + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	goto m
s:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = P + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	goto n
E:
	aS = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aS == 0 {
		goto u
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aT == 0 {
		goto v
	}
	Z = g + 4
	if Z != 3 {
		f = f + 16
		g = Z
		goto D
	}
	goto e
p:
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	d = at
	goto f
i:
	ao = m.G1
	Fn6214(m, ao+23411, 171, ao+2050)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ap {
		d = 0
		goto f
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aq
	ar = 0
	if aq != 0 {
		d = ar
		goto f
	}
	as = h
	at = ar
	goto p
o:
	aW = *(*int32)(unsafe.Add(a, uint32(n)+152))
	ae = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if ae != 0 {
		c = ae
		goto x
	}
	af = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ag {
		h = af
		goto i
	}
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag + 1
	h = ah
	goto i
}
func Fn6416(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, aD, b, aE, z, A, K, aF, L, aG, e, p, aH, aI, aJ, q int32
	var N, c, B, O, aK, P, aL, Q, aM, r, aN, aO, aP, R, S, aQ int32
	var f, T, U, aR, aS, s, aT, V, aU, aV, g, W, X, Y, i, Z int32
	var d, C, aW, aa, ab, D, ac, j, ad, E, aX, ae, aY, aZ, F, af int32
	var k, l, ag, a0, ah, a1, ai, aj, ak, t, al, am, an, ao, ap, aq int32
	var h, u, v, a2, a3, w, ar, as, at, au, av, aw, G, a4, H, I int32
	var ax, n, x, ay, az, y, aA, aB, aC, o int32
	var a5 int64
	_, _, _ = aJ, aP, a3
	J = 0
	aD = m.G0
	b = aD - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	aE = m.G1
	a5 = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a5
	if l3 == J {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto a
	}
	if z == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 11422
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 98896
	aN = m.G10
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, r+98279, b)
	a = m.M
a:
	aC = m.G1
	Fn6214(m, aC+11390, 393, aC+2050)
	a = m.M
	o = 0
b:
	m.G0 = b + 80
	return o
n:
	if f != 0 {
		goto w
	}
	H = 394
	I = c
o:
	ax = m.G1
	Fn6214(m, ax+11390, H, ax+2050)
	a = m.M
	n = 0
	x = I
x:
	ay = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ay {
		goto p
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = az
	if az != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
p:
	y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if y == 0 {
		o = n
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aA {
		o = n
		goto b
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aB
	if aB != 0 {
		o = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	o = n
	goto b
y:
	aQ = m.Env.PyObject_GetAttr(m, c, P)
	a = m.M
	f = aQ
	goto n
z:
	if e == 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
c:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = O + 1
A:
	aK = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[171])))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aL)+72))
	if Q == 0 {
		goto y
	}
	aM = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, c, P)
	a = m.M
	f = aM
	goto n
l:
	if l2 != 1 {
		goto v
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < N {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = N + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	c = q
	goto c
m:
	aF = m.G1
	L = 0
	aG = Fn6335(m, l3, l1+l2<<2, b+56, b+68, l2, z, aF+11422, L)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aG < L {
		goto z
	}
	if l2 != 0 {
		c = e
		goto c
	}
	if e != 0 {
		c = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 11422
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 98896
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, p+98279, b+32)
	a = m.M
	goto a
u:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < K {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = K + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	goto m
w:
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto q
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	aR = m.G5
	aS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int32)(unsafe.Add(a, uint32(aS)+72))
	if f == aR {
		goto D
	}
	aT = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[171])))
	if s == 0 {
		goto E
	}
	aU = m.T0[s].(func(*base.Module, int32, int32) int32)(m, c, V)
	a = m.M
	g = aU
F:
	if g == 0 {
		goto d
	}
	W = 0
	Fn6248(m, g, W, W)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < X {
		goto d
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Y
	if Y != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
d:
	i = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(i)+92))
	d = *(*int32)(unsafe.Add(a, uint32(Z)))
	C = 0
	*(*int32)(unsafe.Add(a, uint32(Z))) = C
	if d == C {
		goto G
	}
	aW = m.G5
	if d != aW {
		goto H
	}
G:
	if d == 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto e
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	af = 0
	k = af
	l = af
	ag = C
I:
	Fn6345(m, i, b+56, b+76, b+72)
	a = m.M
	a0 = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ah {
		goto J
	}
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a1))) = ah + 1
J:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto r
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	ak = *(*int32)(unsafe.Add(a, uint32(i)+92))
	t = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = ag
	if t == 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < al {
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = am
	if am != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	if l == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	if k == 0 {
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ap {
		goto h
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aq
	if aq != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		goto s
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if a2 == h {
		goto s
	}
	a3 = m.Env.PyException_SetTraceback(m, v, h)
	a = m.M
s:
	w = *(*int32)(unsafe.Add(a, uint32(i)+88))
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = v
	if w == 0 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ar {
		goto i
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = as
	if as != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	if u == 0 {
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < at {
		goto j
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = au
	if au != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	if h == 0 {
		goto k
	}
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < av {
		goto k
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aw
	if aw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	a4 = m.G5
	H = 396
	I = a4
	goto o
D:
	aX = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[172])))
	if s == 0 {
		goto K
	}
	aY = m.T0[s].(func(*base.Module, int32, int32) int32)(m, c, ae)
	a = m.M
	F = aY
L:
	if F != 0 {
		n = F
		x = c
		goto x
	}
	H = 401
	I = c
	goto o
E:
	aV = m.Env.PyObject_GetAttr(m, c, V)
	a = m.M
	g = aV
	goto F
H:
	D = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ac {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ac + 1
M:
	j = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if j != 0 {
		goto N
	}
	E = 0
t:
	k = E
	l = D
	ag = d
	goto I
N:
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ad {
		E = j
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ad + 1
	E = j
	goto t
K:
	aZ = m.Env.PyObject_GetAttr(m, c, ae)
	a = m.M
	F = aZ
	goto L
}
func Fn6615(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var az, b, G, aA, p, H, x, I, y, J, aB, aC, z, K, A, L int32
	var q, aD, aE, aF, aG, aH, N, B, C, O, aI, P, Q, D, h, i int32
	var aJ, aK, aL, aM, R, aN, S, E, c, aO, T, aP, aQ, U, V, W int32
	var l, aR, aS, d, aT, X, aU, Y, aV, aW, e, r, Z, aX, aa, aY int32
	var ab, aZ, a0, ac, s, ad, a1, ae, a2, af, a3, a4, a5, a6, ag, ah int32
	var ai, aj, ak, al, f, am, an, ao, ap, F, j, k, aq, ar, g, t int32
	var as, at, n, u, a7, a8, a9, v, au, av, w, aw, ax, ay, o int32
	var ba int64
	_, _ = aF, a9
	az = m.G0
	b = az - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	G = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aA
	ba = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ba
	if l3 == 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto c
	}
	if p == 0 {
		goto j
	}
	H = l1 + l2<<2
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
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 24710
	aD = m.G10
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, q+98279, b)
	a = m.M
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aw {
		goto g
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ax
	if ax != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	ay = m.G1
	Fn6573(m, ay+78530, 15, ay+1816)
	a = m.M
	o = 0
e:
	m.G0 = b + 80
	return o
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < au {
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = av
	if av != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 24710
	a7 = m.G10
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, u+98279, b+32)
	a = m.M
	goto c
s:
	n = h + 2
	goto b
t:
	n = h + 3
	goto b
f:
	aN = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[175])))
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aO)+76))
	if T == 0 {
		goto u
	}
	aP = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, c, S, E)
	a = m.M
	U = aP
v:
	V = 0
	if V <= U {
		goto w
	}
	f = 16
a:
	am = m.G1
	Fn6573(m, am+78530, f, am+1816)
	a = m.M
	j = V
	k = c
h:
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aq {
		g = j
		goto i
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ar
	if ar != 0 {
		g = j
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	g = j
i:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		o = g
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < as {
		o = g
		goto e
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = at
	if at != 0 {
		o = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	o = g
	goto e
l:
	N = (2 - l2) & 3
	if N == 0 {
		D = l2
		goto x
	}
	B = l2
	C = b + 72 + l2<<2
	O = N
y:
	aI = *(*int32)(unsafe.Add(a, uint32(C)))
	if aI == 0 {
		n = B
		goto b
	}
	P = B + 1
	Q = O + -1
	if Q != 0 {
		B = P
		C = C + 4
		O = Q
		goto y
	}
	D = P
x:
	if uint32(l2+1) < 3 {
		goto f
	}
	h = D
	i = b + 72 + D<<2
z:
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if aJ == 0 {
		n = h
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aK != 0 {
		goto A
	}
	n = h + 1
	goto b
p:
	aG = m.G1
	aH = Fn6616(m, l3, H, b+56, b+72, l2, p, aG+81865)
	a = m.M
	if aH < 0 {
		goto c
	}
	goto l
j:
	if l2 != 2 {
		goto r
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto f
k:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	aB = m.G1
	aC = Fn6616(m, l3, H, b+56, b+72, l2, p, aB+81865)
	a = m.M
	if aC < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto l
q:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto k
A:
	aL = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aL == 0 {
		goto s
	}
	aM = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aM == 0 {
		goto t
	}
	R = h + 4
	if R != 2 {
		h = R
		i = i + 16
		goto z
	}
	goto f
u:
	aQ = m.Env.PyObject_SetAttr(m, c, S, E)
	a = m.M
	U = aQ
	goto v
m:
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	ao = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn6573(m, ao+78530, 17, ao+1816)
	a = m.M
	F = 0
	if ap == F {
		g = F
		goto i
	}
	j = F
	k = ap
	goto h
w:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = W
	l = 17
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[176])))
	d = Fn6569(m, aS, b+60, -2147483647)
	a = m.M
	if d == W {
		f = l
		goto a
	}
	aT = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[177])))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aU)+72))
	if Y == 0 {
		goto F
	}
	aV = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, d, X)
	a = m.M
	e = aV
G:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto H
	}
	if 1073741823 < r {
		goto n
	}
	Z = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	aX = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[178])))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aY)+76))
	if ab == 0 {
		goto I
	}
	aZ = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, c, aa, e)
	a = m.M
	ac = aZ
J:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if ac < 0 {
		goto K
	}
	if 1073741823 < s {
		goto o
	}
	ad = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	a1 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[179])))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(a2)+76))
	if af == 0 {
		goto L
	}
	a3 = m.G5
	a4 = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, c, ae, a3)
	a = m.M
	ag = a4
M:
	if 0 <= ag {
		goto N
	}
	f = 18
	goto a
F:
	aW = m.Env.PyObject_GetAttr(m, d, X)
	a = m.M
	e = aW
	goto G
K:
	if 1073741823 < s {
		f = l
		goto a
	}
	al = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al == 0 {
		an = e
		goto m
	}
	f = l
	goto a
H:
	if 1073741823 < r {
		f = l
		goto a
	}
	ak = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		f = l
		goto a
	}
	an = d
	goto m
I:
	a0 = m.Env.PyObject_SetAttr(m, c, aa, e)
	a = m.M
	ac = a0
	goto J
L:
	a5 = m.G5
	a6 = m.Env.PyObject_SetAttr(m, c, ae, a5)
	a = m.M
	ag = a6
	goto M
N:
	ah = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ai {
		j = ah
		k = c
		goto h
	}
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai + 1
	j = aj
	k = c
	goto h
}
func Fn7162(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, aC, b, I, v, w, J, x, K, y, L, z, aD, aE, N, aF int32
	var O, aG, P, i, aH, A, aI, j, Q, B, C, R, D, S, aJ, T int32
	var aK, U, g, aL, V, W, aM, aN, aO, e, aP, X, E, F, aQ, Y int32
	var aR, aS, c, G, Z, d, aa, ab, aT, aU, ac, k, ad, aV, aW, aX int32
	var aY, l, H, ae, af, ag, ah, ai, aj, ak, al, am, an, f, n, ao int32
	var ap, o, aq, ar, p, as, at, au, q, aZ, a0, a1, r, av, aw, s int32
	var ax, ay, t, az, aA, aB, h int32
	var a2, a3 int64
	_, _, _ = aL, aO, a1
	u = 0
	aC = m.G0
	b = aC - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	I = m.G1
	a2 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a3
	if l3 == u {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto e
	}
	if v == 0 {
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
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 49772
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 24710
	aL = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto x
	}
	V = g + 5792
y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	if l2 < 2 {
		goto z
	}
	W = 3
A:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	aM = m.G10
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, g+98279, b)
	a = m.M
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+84))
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
	t = *(*int32)(unsafe.Add(a, uint32(b)+88))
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
	aB = m.G1
	Fn6817(m, aB+49746, 611, aB+2180)
	a = m.M
	h = 0
d:
	m.G0 = b + 96
	return h
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+80))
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
o:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 49772
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 24710
	aZ = m.G10
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, q+98279, b+32)
	a = m.M
	goto e
a:
	aP = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[182])))
	E = *(*int32)(unsafe.Add(a, uint32(b)+84))
	F = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aQ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aQ)+72))
	if Y == 0 {
		goto B
	}
	aR = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, F, X)
	a = m.M
	c = aR
C:
	G = 0
	if c == G {
		H = G
		goto h
	}
	Z = 0
	d = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if d == Z {
		H = Z
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aa + 1
D:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = e
	ab = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ab {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ab + 1
E:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = E
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = m.G20
	if aT != aU {
		goto F
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ac <= k {
		goto p
	}
	if k <= ac>>1 {
		goto p
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ad + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k + 1
	aV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(aV+k<<2))) = d
b:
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
		f = al
		goto s
	}
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(an))) = am + 1
	f = an
s:
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if n == 0 {
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ao {
		goto i
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ap
	if ap != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
i:
	o = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if o == 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aq {
		goto j
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ar
	if ar != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if p == 0 {
		h = f
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < as {
		h = f
		goto d
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = at
	if at != 0 {
		h = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	h = f
	goto d
k:
	switch l2 + -2 {
	case 0:
		B = u
		goto t
	case 1:
		goto H
	default:
		goto w
	}
l:
	z = 0
	aD = m.G1
	aE = Fn7073(m, l3, l1+l2<<2, b+64, z, b+80, l2, v, aD+49772, z)
	a = m.M
	if aE < z {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if N != 0 {
		i = N
		goto I
	}
	aF = m.G31
	O = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < O {
		goto J
	}
	aG = m.G31
	*(*int32)(unsafe.Add(a, uint32(aG))) = O + 1
J:
	P = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	i = P
I:
	if 1 < uint32(l2) {
		e = i
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if aH == 0 {
		au = l2
		goto o
	}
	A = l2 + 1
	if A == 2 {
		e = i
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b+80+A<<2)))
	if aI == 0 {
		au = A
		goto o
	}
	e = i
	goto a
m:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	goto l
n:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	goto m
v:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	goto n
t:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < S {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = S + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	if B != 0 {
		e = B
		goto a
	}
	aJ = m.G31
	T = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < T {
		goto P
	}
	aK = m.G31
	*(*int32)(unsafe.Add(a, uint32(aK))) = T + 1
P:
	U = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	e = U
	goto a
H:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = Q + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	B = j
	goto t
x:
	V = g + 6863
	goto y
z:
	W = 2
	goto A
B:
	aS = m.Env.PyObject_GetAttr(m, F, X)
	a = m.M
	c = aS
	goto C
R:
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	if ag != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
h:
	Fn6772(m, c)
	a = m.M
	Fn6772(m, H)
	a = m.M
	ae = m.G1
	Fn6817(m, ae+49746, 612, ae+2180)
	a = m.M
	f = G
	goto s
u:
	H = d
	goto h
F:
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	l = m.Env.PyObject_VectorcallMethod(m, aY, b+64, int32(-2147483646), int32(0))
	a = m.M
	if l != 0 {
		goto R
	}
	goto u
p:
	aW = m.Env.PyList_Append(m, c, d)
	a = m.M
	if aW < 0 {
		goto u
	}
	goto b
	goto b
}
func Fn7531(m *base.Module, l0 int32) {
	a := m.M
	var aG, aH, aI, aJ, aK, aL, aM, b, D, E, c, F, G, d, H, I int32
	var e, J, K, f, L, N, g, O, P, h, Q, R, i, S, T, j int32
	var U, V, k, W, X, l, Y, Z, n, aa, ab, o, ac, ad, p, ae int32
	var af, q, ag, ah, r, ai, aj, s, ak, al, t, am, an, u, ao, ap int32
	var v, aq, ar, w, as, at, x, au, av, y, aw, ax, z, ay, az, A int32
	var aA, aB, B, aC, aD, aN, aE, C, aO, aF, aP int32
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+196))
	if aH == 0 {
		goto a
	}
	aI = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if aI != 0 {
		goto a
	}
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+24))
	if aL != aJ+4245 {
		goto a
	}
	aM = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if aM != 0 {
		goto B
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < D {
		goto b
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	if E != 0 {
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
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		goto c
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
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
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		goto d
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I != 0 {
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
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto e
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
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
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		goto f
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N != 0 {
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
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		goto g
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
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
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Q {
		goto h
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	if R != 0 {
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
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto i
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	if T != 0 {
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
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if k == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < W {
		goto k
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = X
	if X != 0 {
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
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Y {
		goto l
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Z
	if Z != 0 {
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
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto m
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab != 0 {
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
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ac {
		goto n
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ad
	if ad != 0 {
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
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		goto o
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	if af != 0 {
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
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		goto p
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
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
	ai = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ai {
		goto q
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aj
	if aj != 0 {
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
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = al
	if al != 0 {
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
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		goto s
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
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
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		goto t
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap != 0 {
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
	aq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aq {
		goto u
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ar
	if ar != 0 {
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
	as = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < as {
		goto v
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = at
	if at != 0 {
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
	au = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < au {
		goto w
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = av
	if av != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
w:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if y == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 0
	aw = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aw {
		goto x
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ax
	if ax != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
x:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if z == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 0
	ay = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ay {
		goto y
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = az
	if az != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
y:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if A == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	aA = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aA {
		goto z
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aB
	if aB != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
z:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if B == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = 0
	aC = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aC {
		goto A
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aD
	if aD != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
A:
	aN = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[184])))
	if 7 < C {
		goto C
	}
	aO = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	if aO != 120 {
		goto C
	}
	aF = m.G1
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[184]))) = C + 1
	*(*int32)(unsafe.Add(a, uint32(aF+831140+C<<2+3088))) = l0
	return
B:
	return
C:
	aP = *(*int32)(unsafe.Add(a, uint32(aE)+160))
	m.T0[aP].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto B
}
func Fn8610(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aE, b, K, aF, n, L, x, N, y, O, z, aG, aH, A, P, B int32
	var Q, o, aI, aJ, aK, C, aL, aM, R, D, E, S, aN, T, U, F int32
	var h, i, aO, aP, aQ, aR, V, aS, W, G, H, aT, X, aU, aV, e int32
	var p, aW, Y, aX, Z, aY, aZ, c, I, a0, aa, a1, a2, a3, a4, q int32
	var ab, ac, J, a5, r, ad, ae, af, d, a6, ag, a7, ah, a8, a9, ai int32
	var ba, aj, bb, bc, ak, al, am, an, ao, ap, aq, ar, as, at, bd, f int32
	var g, au, j, s, av, aw, t, ax, ay, k, u, be, bf, bg, v, az int32
	var aA, w, aB, aC, aD, l int32
	var bh int64
	_, _ = aK, bg
	aE = m.G0
	b = aE - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	K = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aF
	bh = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[186])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bh
	if l3 == 0 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto d
	}
	if n == 0 {
		goto j
	}
	L = l1 + l2<<2
	switch l2 {
	case 0:
		goto r
	case 1:
		goto k
	case 2:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 90739
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 24710
	aI = m.G10
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, o+98279, b)
	a = m.M
e:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		goto h
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	if aC != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	aD = m.G1
	Fn8517(m, aD+90709, 94, aD+2022)
	a = m.M
	l = 0
f:
	m.G0 = b + 80
	return l
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto e
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 90739
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 24710
	be = m.G10
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, u+98279, b+32)
	a = m.M
	goto d
u:
	k = h + 2
	goto b
v:
	k = h + 3
	goto b
g:
	aS = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[187])))
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aT = *(*int32)(unsafe.Add(a, uint32(H)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if X == 0 {
		goto w
	}
	aU = m.T0[X].(func(*base.Module, int32, int32) int32)(m, H, W)
	a = m.M
	e = aU
x:
	p = 0
	if e == p {
		f = p
		g = p
		goto a
	}
	aW = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[188])))
	aX = *(*int32)(unsafe.Add(a, uint32(G)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if Z == 0 {
		goto y
	}
	aY = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, G, Y)
	a = m.M
	c = aY
z:
	I = 0
	if c == I {
		f = I
		g = I
		goto a
	}
	a0 = m.G1
	aa = m.G5
	a1 = m.G10
	if c != aa {
		goto A
	}
	aq = 0
	ar = aa
	as = a0 + 63402
	at = a1
B:
	bd = *(*int32)(unsafe.Add(a, uint32(at)))
	m.Env.PyErr_SetString(m, bd, as)
	a = m.M
	f = aq
	g = ar
a:
	Fn8499(m, e)
	a = m.M
	Fn8499(m, f)
	a = m.M
	Fn8499(m, g)
	a = m.M
	au = m.G1
	Fn8517(m, au+90709, 100, au+2022)
	a = m.M
	j = p
C:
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
		l = j
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		l = j
		goto f
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		l = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	l = j
	goto f
l:
	R = (2 - l2) & 3
	if R == 0 {
		F = l2
		goto D
	}
	D = l2
	E = b + 72 + l2<<2
	S = R
E:
	aN = *(*int32)(unsafe.Add(a, uint32(E)))
	if aN == 0 {
		k = D
		goto b
	}
	T = D + 1
	U = S + -1
	if U != 0 {
		D = T
		E = E + 4
		S = U
		goto E
	}
	F = T
D:
	if uint32(l2+1) < 3 {
		goto g
	}
	h = F
	i = b + 72 + F<<2
F:
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if aO == 0 {
		k = h
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aP != 0 {
		goto G
	}
	k = h + 1
	goto b
r:
	C = 0
	aL = m.G1
	aM = Fn8592(m, l3, L, b+56, C, b+72, l2, n, aL+90739, C)
	a = m.M
	if aM < C {
		goto d
	}
	goto l
j:
	if l2 != 2 {
		goto t
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < P {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = P + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto g
k:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < O {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = O + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = 0
	aG = m.G1
	aH = Fn8592(m, l3, L, b+56, z, b+72, l2, n, aG+90739, z)
	a = m.M
	if aH < z {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto l
s:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < N {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = N + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto k
G:
	aQ = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aQ == 0 {
		goto u
	}
	aR = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aR == 0 {
		goto v
	}
	V = h + 4
	if V != 2 {
		h = V
		i = i + 16
		goto F
	}
	goto g
w:
	aV = m.Env.PyObject_GetAttr(m, H, W)
	a = m.M
	e = aV
	goto x
y:
	aZ = m.Env.PyObject_GetAttr(m, G, Y)
	a = m.M
	c = aZ
	goto z
A:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = m.G9
	if a2 != a3 {
		goto L
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a4 != 1 {
		goto M
	}
	d = c
c:
	a6 = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[189])))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(a7)+64))
	if ah == 0 {
		goto N
	}
	a8 = m.G1
	a9 = m.Env.Py_EnterRecursiveCall(m, a8+15237)
	a = m.M
	if a9 == 0 {
		goto O
	}
	f = d
	g = 0
	goto a
m:
	f = 0
	g = c
	goto a
n:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = af
	goto c
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = J
	a5 = m.G9
	r = Fn8511(m, a5, b+60, -2147483647, J)
	a = m.M
	if r == J {
		goto m
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		d = r
		goto c
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		d = r
		goto c
	}
	af = r
	goto n
M:
	q = m.Env.PyDict_Copy(m, c)
	a = m.M
	if q == 0 {
		goto m
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		d = q
		goto c
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac == 0 {
		af = q
		goto n
	}
	d = q
	goto c
o:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto p
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		goto q
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	j = al
	goto C
N:
	ak = m.Env.PyObject_Call(m, e, ag, d)
	a = m.M
	if ak != 0 {
		al = ak
		goto o
	}
	f = d
	g = 0
	goto a
O:
	ai = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, e, ag, d)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ai != 0 {
		al = ai
		goto o
	}
	ba = m.G1
	aj = 0
	bb = m.G12
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc != 0 {
		f = d
		g = aj
		goto a
	}
	aq = d
	ar = aj
	as = ba + 46857
	at = bb
	goto B
}
func Fn8617(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, az, b, I, n, J, v, K, w, L, x, N, y, aA, aB, z int32
	var O, A, P, B, Q, o, aC, aD, aE, C, aF, aG, R, S, D, E int32
	var aH, F, G, e, f, aI, aJ, aK, aL, T, aM, U, g, j, d, aN int32
	var V, aO, aP, c, p, aQ, aR, aS, aT, W, X, Y, Z, aa, ab, aU int32
	var aV, q, ac, ad, ae, af, ag, ah, ai, aj, ak, h, al, i, am, an int32
	var ao, ap, aq, ar, k, r, aW, aX, aY, s, as, at, t, au, av, u int32
	var aw, ax, ay, l int32
	var aZ, a0 int64
	_, _ = aE, aY
	H = 0
	az = m.G0
	b = az - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	I = m.G1
	aZ = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[190])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a0
	if l3 == H {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto c
	}
	if n == 0 {
		goto j
	}
	J = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 15538
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 24710
	aC = m.G10
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, o+98279, b)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if t == 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < au {
		goto g
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = av
	if av != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if u == 0 {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aw {
		goto h
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ax
	if ax != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	ay = m.G1
	Fn8517(m, ay+15513, 186, ay+2022)
	a = m.M
	l = 0
e:
	m.G0 = b + 96
	return l
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if s == 0 {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < as {
		goto d
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = at
	if at != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 15538
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 24710
	aW = m.G10
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, r+98279, b+32)
	a = m.M
	goto c
w:
	k = f + 2
	goto a
x:
	k = f + 3
	goto a
y:
	k = l2 + E
	goto a
f:
	aM = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[192])))
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	d = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aN)+72))
	if V == 0 {
		goto z
	}
	aO = m.T0[V].(func(*base.Module, int32, int32) int32)(m, d, U)
	a = m.M
	c = aO
A:
	p = 201
	if c == 0 {
		h = p
		goto b
	}
	aQ = m.G31
	if c == aQ {
		goto m
	}
	aR = m.G30
	if c == aR {
		goto m
	}
	aS = m.G5
	if c != aS {
		goto B
	}
m:
	aT = m.G31
	X = base.B2i32(c == aT)
C:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto n
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if X == 0 {
		goto D
	}
	aa = 0
	Fn8549(m, g, aa, aa)
	a = m.M
	h = 202
b:
	al = m.G1
	Fn8517(m, al+15513, h, al+2022)
	a = m.M
	i = 0
o:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto p
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	if j == 0 {
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ao {
		goto i
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ap
	if ap != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	if g == 0 {
		l = i
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		l = i
		goto e
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	if ar != 0 {
		l = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	l = i
	goto e
q:
	R = 3
	S = l2 & R
	if S == R {
		G = l2
		goto E
	}
	D = b + 80 + l2<<2
	E = 0
F:
	aH = *(*int32)(unsafe.Add(a, uint32(D)))
	if aH == 0 {
		goto y
	}
	F = E + 1
	if S^F != 3 {
		D = D + 4
		E = F
		goto F
	}
	G = l2 + F
E:
	if uint32(l2) < 3 {
		goto f
	}
	e = b + 80 + G<<2
	f = G
G:
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if aI == 0 {
		k = f
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aJ != 0 {
		goto H
	}
	k = f + 1
	goto a
t:
	C = 0
	aF = m.G1
	aG = Fn8592(m, l3, J, b+64, C, b+80, l2, n, aF+15538, C)
	a = m.M
	if aG < C {
		goto c
	}
	goto q
j:
	if l2 != 3 {
		goto v
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < O {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = O + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < P {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = P + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	goto f
k:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < N {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = N + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	y = 0
	aA = m.G1
	aB = Fn8592(m, l3, J, b+64, y, b+80, l2, n, aA+15538, y)
	a = m.M
	if aB < y {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto q
l:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < L {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = L + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	goto k
u:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < K {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = K + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	goto l
H:
	aK = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if aK == 0 {
		goto w
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aL == 0 {
		goto x
	}
	T = f + 4
	if T != 3 {
		e = e + 16
		f = T
		goto G
	}
	goto f
z:
	aP = m.Env.PyObject_GetAttr(m, d, U)
	a = m.M
	c = aP
	goto A
O:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		h = p
		goto b
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		h = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = p
	goto b
B:
	W = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if W < 0 {
		goto O
	}
	X = W
	goto C
D:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ab + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	q = m.Env.PyObject_VectorcallMethod(m, aV, b+64, int32(-2147483645), int32(0))
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto r
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	if q == 0 {
		h = 203
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto s
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	ag = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ah {
		i = ag
		goto o
	}
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah + 1
	i = ai
	goto o
}
func Fn8785(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aB, b, I, aC, r, J, y, K, z, L, aD, aE, A, N, B, O int32
	var s, aF, aG, aH, aI, aJ, P, C, D, Q, aK, R, S, E, l, n int32
	var aL, aM, aN, aO, T, U, V, c, aP, F, aQ, o, W, X, aR, aS int32
	var aT, Y, e, Z, aa, ab, aU, ac, aV, ad, aW, aX, d, aY, ae, aZ int32
	var af, G, a0, a1, ag, a2, a3, a4, a5, ah, t, ai, aj, ak, a6, a7 int32
	var al, am, an, f, g, ao, ap, h, aq, H, ar, i, j, as, at, k int32
	var u, au, av, p, v, a8, a9, ba, w, aw, ax, x, ay, az, aA, q int32
	var bb int64
	_, _ = aH, ba
	aB = m.G0
	b = aB - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	I = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aC
	bb = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[195])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bb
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
	J = l1 + l2<<2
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
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 68492
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 24710
	aF = m.G10
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, s+98279, b)
	a = m.M
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ay {
		goto i
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = az
	if az != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	aA = m.G1
	Fn8725(m, aA+68478, 188, aA+801)
	a = m.M
	q = 0
e:
	m.G0 = b + 80
	return q
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aw {
		goto d
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ax
	if ax != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 68492
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 24710
	a8 = m.G10
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, v+98279, b+32)
	a = m.M
	goto c
v:
	p = l + 2
	goto b
w:
	p = l + 3
	goto b
f:
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aP = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[196])))
	F = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[197])))
	aQ = *(*int32)(unsafe.Add(a, uint32(F)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, aP, F, aQ)
	a = m.M
	if o == 0 {
		goto x
	}
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < W {
		e = o
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = W + 1
	e = o
m:
	Z = Fn8773(m, V, e)
	a = m.M
	if 0 <= Z {
		goto y
	}
	f = e
	g = 189
g:
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		h = g
		goto a
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	if ap != 0 {
		h = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = g
a:
	aq = m.G1
	Fn8725(m, aq+68478, h, aq+801)
	a = m.M
	H = 0
	ar = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ar == H {
		k = H
		goto j
	}
	i = ar
	j = H
h:
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < as {
		k = j
		goto j
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = at
	if at != 0 {
		k = j
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	k = j
j:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		q = k
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < au {
		q = k
		goto e
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = av
	if av != 0 {
		q = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	q = k
	goto e
n:
	P = (2 - l2) & 3
	if P == 0 {
		E = l2
		goto z
	}
	C = l2
	D = b + 72 + l2<<2
	Q = P
A:
	aK = *(*int32)(unsafe.Add(a, uint32(D)))
	if aK == 0 {
		p = C
		goto b
	}
	R = C + 1
	S = Q + -1
	if S != 0 {
		C = R
		D = D + 4
		Q = S
		goto A
	}
	E = R
z:
	if uint32(l2+1) < 3 {
		goto f
	}
	l = E
	n = b + 72 + E<<2
B:
	aL = *(*int32)(unsafe.Add(a, uint32(n)))
	if aL == 0 {
		p = l
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if aM != 0 {
		goto C
	}
	p = l + 1
	goto b
s:
	aI = m.G1
	aJ = Fn8772(m, l3, J, b+56, b+72, l2, r, aI+68492)
	a = m.M
	if aJ < 0 {
		goto c
	}
	goto n
k:
	if l2 != 2 {
		goto u
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto f
l:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	aD = m.G1
	aE = Fn8772(m, l3, J, b+56, b+72, l2, r, aD+68492)
	a = m.M
	if aE < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto n
t:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto l
C:
	aN = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if aN == 0 {
		goto v
	}
	aO = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if aO == 0 {
		goto w
	}
	T = l + 4
	if T != 2 {
		l = T
		n = n + 16
		goto B
	}
	goto f
x:
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto o
	}
	aR = m.G11
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_GivenExceptionMatches(m, X, aS)
	a = m.M
	if aT != 0 {
		goto H
	}
	h = 189
	goto a
o:
	Y = Fn8727(m, F)
	a = m.M
	if Y != 0 {
		e = Y
		goto m
	}
	h = 189
	goto a
H:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
y:
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto p
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	if Z == 0 {
		goto I
	}
	aU = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[198])))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(aV)+72))
	if ad == 0 {
		goto J
	}
	aW = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, c, ac)
	a = m.M
	d = aW
K:
	if d != 0 {
		goto L
	}
	h = 190
	goto a
I:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ak + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	al = m.Env.PyObject_VectorcallMethod(m, a7, b+56, int32(-2147483646), int32(0))
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto q
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if al != 0 {
		i = c
		j = al
		goto h
	}
	h = 192
	goto a
J:
	aX = m.Env.PyObject_GetAttr(m, c, ac)
	a = m.M
	d = aX
	goto K
L:
	aY = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[199])))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	af = *(*int32)(unsafe.Add(a, uint32(aZ)+64))
	if af == 0 {
		goto N
	}
	G = 190
	a0 = m.G1
	a1 = m.Env.Py_EnterRecursiveCall(m, a0+15237)
	a = m.M
	if a1 != 0 {
		f = d
		g = G
		goto g
	}
	ag = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, d, ae, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ag != 0 {
		t = ag
		goto r
	}
	a2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a2 != 0 {
		f = d
		g = G
		goto g
	}
	a3 = m.G1
	a4 = m.G12
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	m.Env.PyErr_SetString(m, a5, a3+46857)
	a = m.M
	f = d
	g = G
	goto g
r:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		i = c
		j = t
		goto h
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		i = c
		j = t
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = c
	j = t
	goto h
N:
	ah = m.Env.PyObject_Call(m, d, ae, int32(0))
	a = m.M
	if ah != 0 {
		t = ah
		goto r
	}
	f = d
	g = 190
	goto g
}
func Fn8799(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ay, b, I, az, p, J, x, K, y, L, aA, aB, z, N, A, O int32
	var q, aC, aD, aE, aF, aG, P, B, C, Q, aH, R, S, D, g, h int32
	var aI, aJ, aK, aL, T, i, j, aM, aN, U, V, c, aO, aP, W, X int32
	var Y, E, aQ, r, F, e, G, aR, aS, d, Z, H, aa, ab, ac, ad int32
	var aT, aU, ae, aV, aW, aX, aY, k, af, ag, ah, ai, aj, aZ, a0, a1 int32
	var a2, a3, a4, a5, a6, ak, a7, l, al, am, an, ao, f, s, ap, aq int32
	var t, ar, as, n, u, a8, a9, ba, v, at, au, w, av, aw, ax, o int32
	var bb int64
	_, _, _ = aE, aY, ba
	ay = m.G0
	b = ay - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	I = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = az
	bb = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[201])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bb
	if l3 == 0 {
		goto l
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto b
	}
	if p == 0 {
		goto l
	}
	J = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto m
	case 2:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q + 87864
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q + 24710
	aC = m.G10
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, q+98279, b+16)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if w == 0 {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < av {
		goto g
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aw
	if aw != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	ax = m.G1
	Fn8725(m, ax+87630, 286, ax+801)
	a = m.M
	o = 0
d:
	m.G0 = b + 96
	return o
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if v == 0 {
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < at {
		goto c
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = au
	if au != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u + 87864
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u + 24710
	a8 = m.G10
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, u+98279, b+48)
	a = m.M
	goto b
x:
	n = g + 2
	goto a
y:
	n = g + 3
	goto a
e:
	i = *(*int32)(unsafe.Add(a, uint32(b)+92))
	j = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aM = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aN = m.G17
	if aM != aN {
		goto z
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		c = j
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = U + 1
	c = j
n:
	aO = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aP = m.G17
	if aO != aP {
		goto A
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		e = i
		goto o
	}
	X = W + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	r = i
	F = X
B:
	if 1073741823 < F {
		e = r
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = F + 1
	e = r
o:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	d = m.Env.PyObject_VectorcallMethod(m, aS, b+72, int32(-2147483647), G)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto h
	}
	H = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	if H != 0 {
		ab = H
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto h
	}
	ab = aa
C:
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	if ac != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	if d == 0 {
		k = G
		goto p
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aT = m.G17
	if ad == aT {
		goto q
	}
	aU = m.G5
	if d == aU {
		goto q
	}
	ae = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = ae + 24846
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aV
	aW = m.G10
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, ae+24481, b)
	a = m.M
	k = d
p:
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
	if k == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ah {
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ai
	if ai != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
f:
	aj = m.G1
	Fn8725(m, aj+87630, 287, aj+801)
	a = m.M
	f = 0
i:
	s = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if s == 0 {
		goto j
	}
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ap {
		goto j
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aq
	if aq != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
j:
	t = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if t == 0 {
		o = f
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		o = f
		goto d
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = as
	if as != 0 {
		o = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	o = f
	goto d
s:
	P = (2 - l2) & 3
	if P == 0 {
		D = l2
		goto D
	}
	B = l2
	C = b + 88 + l2<<2
	Q = P
E:
	aH = *(*int32)(unsafe.Add(a, uint32(C)))
	if aH == 0 {
		n = B
		goto a
	}
	R = B + 1
	S = Q + -1
	if S != 0 {
		B = R
		C = C + 4
		Q = S
		goto E
	}
	D = R
D:
	if uint32(l2+1) < 3 {
		goto e
	}
	g = D
	h = b + 88 + D<<2
F:
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	if aI == 0 {
		n = g
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aJ != 0 {
		goto G
	}
	n = g + 1
	goto a
u:
	aF = m.G1
	aG = Fn8772(m, l3, J, b+72, b+88, l2, p, aF+87864)
	a = m.M
	if aG < 0 {
		goto b
	}
	goto s
l:
	if l2 != 2 {
		goto w
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = A
	goto e
m:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	aA = m.G1
	aB = Fn8772(m, l3, J, b+72, b+88, l2, p, aA+87864)
	a = m.M
	if aB < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto s
v:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = x
	goto m
G:
	aK = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aK == 0 {
		goto x
	}
	aL = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aL == 0 {
		goto y
	}
	T = g + 4
	if T != 2 {
		g = T
		h = h + 16
		goto F
	}
	goto e
q:
	aZ = m.G5
	if c != aZ {
		goto L
	}
	a0 = m.G5
	a1 = m.G31
	if d == a0 {
		l = a1
		goto k
	}
M:
	a7 = m.G30
	l = a7
k:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto t
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		f = l
		goto i
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		f = l
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = l
	goto i
z:
	V = m.Env.PyObject_Str(m, j)
	a = m.M
	if V == 0 {
		goto f
	}
	c = V
	goto n
A:
	Y = 0
	E = m.Env.PyObject_Str(m, i)
	a = m.M
	if E == Y {
		k = Y
		goto p
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(E)))
	r = E
	F = aQ
	goto B
L:
	a2 = m.G5
	if d == a2 {
		goto M
	}
	a3 = m.G31
	if c == d {
		l = a3
		goto k
	}
	a4 = m.G30
	a5 = m.G31
	a6 = m.Env.PyUnicode_Equal(m, c, d)
	a = m.M
	if a6 != 0 {
		goto N
	}
	ak = a4
O:
	l = ak
	goto k
N:
	ak = a5
	goto O
}
func Fn8996(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, ay, b, az, x, y, C, aA, aB, f, p, aC, aD, aE, q, D int32
	var r, E, aF, z, aG, k, F, s, aH, aI, aJ, G, H, I, aK, aL int32
	var aM, J, d, aN, aO, t, g, K, L, N, O, aP, aQ, P, aR, A int32
	var aS, Q, h, l, n, R, S, T, i, U, V, W, X, Y, Z, aT int32
	var aa, aU, ab, aV, aW, c, aX, ac, aY, ad, aZ, a0, ae, a1, a2, a3 int32
	var a4, af, ag, u, ah, ai, aj, ak, v, al, am, an, ao, ap, aq, ar int32
	var as, j, at, au, e, w, av, aw, ax, o int32
	var a5 int64
	_, _ = aE, aJ
	B = 0
	ay = m.G0
	b = ay - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	az = m.G1
	a5 = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a5
	if l3 == B {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto a
	}
	if x == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 68339
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 98896
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, s+98279, b)
	a = m.M
a:
	ax = m.G1
	Fn8957(m, ax+68324, 19, ax+1199)
	a = m.M
	o = 0
c:
	m.G0 = b + 80
	return o
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		o = e
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < av {
		o = e
		goto c
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aw
	if aw != 0 {
		o = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	o = e
	goto c
d:
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < at {
		e = j
		goto b
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = au
	if au != 0 {
		e = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	e = j
	goto b
l:
	j = 0
	goto d
e:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto m
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	as = m.G1
	Fn8957(m, as+68324, 22, as+1199)
	a = m.M
	goto l
w:
	ap = m.G1
	Fn8957(m, ap+68324, 22, ap+1199)
	a = m.M
	goto l
n:
	ao = m.G1
	Fn8957(m, ao+68324, 20, ao+1199)
	a = m.M
	e = 0
	goto b
g:
	aN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aO = m.G43
	if aN != aO {
		goto x
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < K {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = K + 1
y:
	L = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < L {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = L + 1
z:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		goto o
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if O != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	aP = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	aQ = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[206])))
	if P == 0 {
		goto A
	}
	h = P
	l = t
	n = g
	R = b + 64
	S = 2
B:
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < T {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = T + 1
C:
	i = m.Env.PyObject_Vectorcall(m, l, R, S, h)
	a = m.M
	if n == 0 {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < U {
		goto h
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = V
	if V != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
h:
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < W {
		goto p
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = X
	if X != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Y {
		goto q
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Z
	if Z != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	if i == 0 {
		goto f
	}
	aT = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[207])))
	aU = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aU)+72))
	if ab == 0 {
		goto D
	}
	aV = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, i, aa)
	a = m.M
	c = aV
E:
	if c == 0 {
		goto w
	}
	aX = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[208])))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(aY)+64))
	if ad == 0 {
		goto F
	}
	aZ = m.G1
	a0 = m.Env.Py_EnterRecursiveCall(m, aZ+15237)
	a = m.M
	if a0 != 0 {
		goto e
	}
	ae = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, c, ac, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ae != 0 {
		u = ae
		goto r
	}
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 != 0 {
		goto e
	}
	a2 = m.G1
	a3 = m.G12
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	m.Env.PyErr_SetString(m, a4, a2+46857)
	a = m.M
	goto e
G:
	I = m.Env.PyErr_Occurred(m)
	a = m.M
	if I == 0 {
		goto H
	}
	aK = m.G11
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_GivenExceptionMatches(m, I, aL)
	a = m.M
	if aM == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
H:
	J = Fn8998(m, z)
	a = m.M
	if J == 0 {
		goto n
	}
	d = J
	goto g
I:
	if f == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < G {
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	if H != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
i:
	E = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[204])))
	z = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[205])))
	aG = *(*int32)(unsafe.Add(a, uint32(z)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aF, z, aG)
	a = m.M
	if k == 0 {
		goto G
	}
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < F {
		d = k
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = F + 1
	d = k
	goto g
j:
	if l2 != 1 {
		goto v
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < D {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = D + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	r = q
	goto i
k:
	aA = m.G1
	aB = Fn8997(m, l3, l1+l2<<2, b+64, b+60, l2, x, aA+68339)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aB < 0 {
		goto I
	}
	if l2 != 0 {
		r = f
		goto i
	}
	if f != 0 {
		r = f
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 68339
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 98896
	aC = m.G10
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, p+98279, b+32)
	a = m.M
	goto a
u:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < C {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = C + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto k
f:
	an = m.G1
	Fn8957(m, an+68324, 20, an+1199)
	a = m.M
	e = 0
	goto b
s:
	al = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < al {
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = am
	if am != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto f
A:
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aj {
		goto t
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	if ak != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	v = t
	goto s
x:
	aR = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	aS = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[206])))
	if Q == A {
		v = d
		goto s
	}
	h = Q
	l = d
	n = A
	R = b + 68
	S = -2147483647
	goto B
D:
	aW = m.Env.PyObject_GetAttr(m, i, aa)
	a = m.M
	c = aW
	goto E
r:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		j = u
		goto d
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		j = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = u
	goto d
F:
	af = 0
	ag = m.Env.PyObject_Call(m, c, ac, af)
	a = m.M
	if ag == af {
		goto e
	}
	u = ag
	goto r
}
func Fn9418(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, az, b, aA, y, z, E, aB, aC, e, r, aD, aE, aF, s, F int32
	var i, G, aG, A, aH, j, H, t, aI, aJ, aK, I, J, K, aL, aM int32
	var aN, L, d, aO, N, aP, O, aQ, aR, c, u, P, Q, v, R, aS int32
	var S, T, f, aT, aU, U, V, W, X, Y, g, Z, aV, k, aW, aX int32
	var aY, aZ, a0, l, aa, ab, a1, a2, n, ac, ad, ae, af, ag, B, C int32
	var ah, ai, aj, ak, al, o, h, am, an, ao, ap, aq, ar, as, at, au int32
	var av, p, w, aw, ax, ay, q int32
	var a3, x int64
	_, _, _ = aF, aK, aT
	D = 0
	az = m.G0
	b = az - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	aA = m.G1
	a3 = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a3
	if l3 == D {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto b
	}
	if y == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 84124
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 98896
	aI = m.G10
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, t+98279, b)
	a = m.M
b:
	ay = m.G1
	Fn9254(m, ay+83732, 568, ay+1766)
	a = m.M
	q = 0
c:
	m.G0 = b + 64
	return q
j:
	w = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if w == 0 {
		q = p
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aw {
		q = p
		goto c
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ax
	if ax != 0 {
		q = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	q = p
	goto c
a:
	av = m.G1
	Fn9254(m, av+83732, 569, av+1766)
	a = m.M
	p = 0
	goto j
d:
	aO = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[212])))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aP)+72))
	if O == 0 {
		goto u
	}
	aQ = m.T0[O].(func(*base.Module, int32, int32) int32)(m, d, N)
	a = m.M
	c = aQ
v:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto w
	}
	if 1073741823 < u {
		goto k
	}
	P = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	Q = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[213])))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[214])))
	if R < 1 {
		goto l
	}
	aS = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if aS != 32 {
		goto l
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[214]))) = T
	f = *(*int32)(unsafe.Add(a, uint32(S+848532+T<<2)+1456))
	x = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = x
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(f))) = x
	aT = m.Env.PyObject_Init(m, f, v)
	a = m.M
	m.Env.PyObject_GC_Track(m, f)
	a = m.M
	g = f
x:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = i
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Z {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Z + 1
y:
	aV = m.G2
	k = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[215])))
	aX = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[216])))
	aY = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[217])))
	aZ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[218])))
	a0 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[219])))
	l = Fn9407(m, aW, aV+5243, aX, g, aY, aZ, a0)
	a = m.M
	if l == 0 {
		n = g
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		goto m
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = m.G43
	if a1 == a2 {
		goto z
	}
	al = b + 60
	o = c
	h = 0
	am = -2147483647
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	an = Fn9246(m, o, al, am)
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
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aq {
		goto n
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ar
	if ar != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	as = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < as {
		goto o
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = at
	if at != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	if an == 0 {
		goto a
	}
	p = an
	goto j
B:
	K = m.Env.PyErr_Occurred(m)
	a = m.M
	if K == 0 {
		goto C
	}
	aL = m.G11
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_GivenExceptionMatches(m, K, aM)
	a = m.M
	if aN == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
C:
	L = Fn9257(m, A)
	a = m.M
	if L == 0 {
		goto a
	}
	d = L
	goto d
D:
	if e == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < I {
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
g:
	G = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[210])))
	A = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[211])))
	aH = *(*int32)(unsafe.Add(a, uint32(A)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aG, A, aH)
	a = m.M
	if j == 0 {
		goto B
	}
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < H {
		d = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = H + 1
	d = j
	goto d
h:
	if l2 != 1 {
		goto t
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	i = s
	goto g
i:
	aB = m.G1
	aC = Fn9343(m, l3, l1+l2<<2, b+56, b+52, l2, y, aB+84124)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aC < 0 {
		goto D
	}
	if l2 != 0 {
		i = e
		goto g
	}
	if e != 0 {
		i = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 84124
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 98896
	aD = m.G10
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, r+98279, b+32)
	a = m.M
	goto b
s:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < E {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = E + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	goto i
u:
	aR = m.Env.PyObject_GetAttr(m, d, N)
	a = m.M
	c = aR
	goto v
p:
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	goto a
z:
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ah {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ah + 1
G:
	ai = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ai {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ai + 1
H:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto q
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	al = b + 56
	o = B
	h = C
	am = 2
	goto A
e:
	ac = m.G1
	Fn9254(m, ac+29044, 569, ac+1766)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ad {
		goto r
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ae
	if ae != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag == 0 {
		au = c
		goto p
	}
	goto a
w:
	if 1073741823 < u {
		goto a
	}
	Y = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		goto a
	}
	au = d
	goto p
l:
	aU = *(*int32)(unsafe.Add(a, uint32(v)+152))
	U = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, v, 0)
	a = m.M
	if U != 0 {
		g = U
		goto x
	}
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		n = V
		goto e
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	n = X
	goto e
}
func Fn9554(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, aD, b, aE, x, y, E, z, aF, aG, h, u, aH, aI, aJ, v int32
	var F, c, aK, d, G, aL, H, aM, I, aN, w, aO, aP, aQ, J, K int32
	var aR, e, A, aS, L, aT, N, aU, aV, f, O, P, aW, Q, aX, R int32
	var aY, aZ, g, B, a0, S, a1, T, a2, a3, i, a4, U, a5, V, a6 int32
	var a7, q, a8, a9, j, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag int32
	var ah, ba, ai, aj, bb, bc, bd, be, ak, al, am, an, k, l, n, o int32
	var ao, ap, aq, ar, as, at, au, av, aw, ax, p, ay, C, az, r, s int32
	var aA, aB, aC, t int32
	var bf int64
	_, _, _ = aJ, aQ, be
	D = 0
	aD = m.G0
	b = aD - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	aE = m.G1
	bf = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bf
	if l3 == D {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto a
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
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w + 85637
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w + 98896
	aO = m.G10
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, w+98279, b+16)
	a = m.M
a:
	aC = m.G1
	Fn9448(m, aC+84583, 80, aC+741)
	a = m.M
	t = 0
c:
	m.G0 = b + 112
	return t
j:
	A = 0
	if e != 0 {
		goto u
	}
	an = 0
v:
	k = 0
	l = an
	n = A
	o = 82
d:
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		goto k
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if l == 0 {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aq {
		goto e
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ar
	if ar != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	if k == 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < as {
		goto f
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = at
	if at != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
f:
	if n == 0 {
		p = o
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < au {
		p = o
		goto b
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = av
	if av != 0 {
		p = o
		goto b
	}
	aw = n
	ax = o
w:
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	p = ax
b:
	ay = m.G1
	Fn9448(m, ay+84583, p, ay+741)
	a = m.M
	C = 0
	az = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if az == C {
		t = C
		goto c
	}
	r = C
	s = az
l:
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aA {
		t = r
		goto c
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aB
	if aB != 0 {
		t = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	t = r
	goto c
x:
	aR = m.Env.PyObject_GetAttr(m, c, H)
	a = m.M
	e = aR
	goto j
y:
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
g:
	aK = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[221])))
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < G {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = G + 1
z:
	aL = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[222])))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aM)+72))
	if I == 0 {
		goto x
	}
	aN = m.T0[I].(func(*base.Module, int32, int32) int32)(m, c, H)
	a = m.M
	e = aN
	goto j
h:
	if l2 != 1 {
		goto t
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	c = v
	goto g
i:
	z = 0
	aF = m.G1
	aG = Fn9537(m, l3, l1+l2<<2, b+80, z, b+76, l2, x, aF+85637, z)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aG < z {
		goto y
	}
	if l2 != 0 {
		c = h
		goto g
	}
	if h != 0 {
		c = h
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u + 85637
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u + 98896
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, u+98279, b+48)
	a = m.M
	goto a
s:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < E {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = E + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto i
u:
	aS = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[223])))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if N == 0 {
		goto C
	}
	aU = m.T0[N].(func(*base.Module, int32, int32) int32)(m, e, L)
	a = m.M
	f = aU
D:
	if f == 0 {
		an = e
		goto v
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		goto m
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	aW = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[224])))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if R == 0 {
		goto E
	}
	aY = m.T0[R].(func(*base.Module, int32, int32) int32)(m, c, Q)
	a = m.M
	g = aY
F:
	B = 83
	if g != 0 {
		goto G
	}
	k = f
	l = 0
	n = A
	o = B
	goto d
C:
	aV = m.Env.PyObject_GetAttr(m, e, L)
	a = m.M
	f = aV
	goto D
E:
	aZ = m.Env.PyObject_GetAttr(m, c, Q)
	a = m.M
	g = aZ
	goto F
G:
	a0 = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[225])))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if T == 0 {
		goto H
	}
	a2 = m.T0[T].(func(*base.Module, int32, int32) int32)(m, c, S)
	a = m.M
	i = a2
I:
	if i == 0 {
		k = f
		l = g
		n = A
		o = B
		goto d
	}
	a4 = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[226])))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	V = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if V == 0 {
		goto J
	}
	a6 = m.T0[V].(func(*base.Module, int32, int32) int32)(m, c, U)
	a = m.M
	q = a6
K:
	if q != 0 {
		goto L
	}
	k = f
	l = g
	n = i
	o = B
	goto d
H:
	a3 = m.Env.PyObject_GetAttr(m, c, S)
	a = m.M
	i = a3
	goto I
J:
	a7 = m.Env.PyObject_GetAttr(m, c, U)
	a = m.M
	q = a7
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	j = m.Env.PyObject_VectorcallMethod(m, a9, b+80, int32(-2147483643), int32(0))
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Y {
		goto o
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if Z != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		goto p
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		goto q
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto r
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
r:
	ag = 81
	if j == 0 {
		p = ag
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ba = m.G17
	if ah == ba {
		r = j
		s = c
		goto l
	}
	ai = m.G5
	if j == ai {
		r = ai
		s = c
		goto l
	}
	aj = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = aj + 24846
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bb
	bc = m.G10
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, aj+24481, b)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ak {
		p = ag
		goto b
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = al
	am = 81
	if al != 0 {
		p = am
		goto b
	}
	aw = j
	ax = am
	goto w
}
func Fn9577(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, aE, b, aF, B, C, J, D, aG, aH, k, u, aI, aJ, aK, v int32
	var K, c, L, aL, E, aM, q, N, w, aN, aO, aP, O, P, Q, aQ int32
	var aR, aS, R, S, l, aT, T, aU, U, aV, aW, d, V, x, aX, W int32
	var aY, X, aZ, a0, n, Y, Z, aa, ab, a1, ac, a2, ad, a3, a4, e int32
	var a5, ae, a6, af, a7, a8, r, ag, ah, ai, a9, ba, aj, ak, y, o int32
	var al, F, bb, bc, G, am, an, s, ao, ap, f, g, h, i, j, aq int32
	var ar, as, at, au, av, aw, ax, ay, az, p, aA, H, aB, z, A, aC int32
	var aD, t int32
	var bd int64
	_, _ = aK, aP
	I = 0
	aE = m.G0
	b = aE - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I
	aF = m.G1
	bd = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bd
	if l3 == I {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto a
	}
	if B == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 90386
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 98896
	aN = m.G10
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, w+98279, b)
	a = m.M
a:
	S = m.G1
	Fn9448(m, S+90275, 211, S+741)
	a = m.M
	t = 0
c:
	m.G0 = b + 64
	return t
l:
	aC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aC {
		t = A
		goto c
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aD
	if aD != 0 {
		t = A
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	t = A
	goto c
u:
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = l
	z = c
	A = s
	goto l
b:
	aA = m.G1
	Fn9448(m, aA+90275, p, aA+741)
	a = m.M
	H = 0
	aB = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aB == H {
		t = H
		goto c
	}
	z = aB
	A = H
	goto l
e:
	aT = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[222])))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aU)+72))
	if U == 0 {
		goto v
	}
	aV = m.T0[U].(func(*base.Module, int32, int32) int32)(m, c, T)
	a = m.M
	d = aV
w:
	V = 215
	x = 0
	if d != 0 {
		goto x
	}
	Y = 0
y:
	Z = 0
	f = Y
	g = Z
	h = Z
	i = V
	j = x
d:
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aq {
		goto m
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ar
	if ar != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	if f == 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < as {
		goto f
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = at
	if at != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	if g == 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < au {
		goto g
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = av
	if av != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	if h == 0 {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aw {
		goto h
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ax
	if ax != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	if j == 0 {
		p = i
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ay {
		p = i
		goto b
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = az
	if az != 0 {
		p = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	p = i
	goto b
z:
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q == 0 {
		goto n
	}
	aQ = m.G11
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_GivenExceptionMatches(m, Q, aR)
	a = m.M
	if aS != 0 {
		goto A
	}
	p = 213
	goto b
B:
	if k == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < O {
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = P
	if P != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
i:
	L = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[228])))
	E = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[229])))
	aM = *(*int32)(unsafe.Add(a, uint32(E)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, aL, E, aM)
	a = m.M
	if q == 0 {
		goto z
	}
	N = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < N {
		l = q
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = N + 1
	l = q
	goto e
j:
	if l2 != 1 {
		goto t
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < K {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = K + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	c = v
	goto i
k:
	D = 0
	aG = m.G1
	aH = Fn9537(m, l3, l1+l2<<2, b+56, D, b+52, l2, B, aG+90386, D)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aH < D {
		goto B
	}
	if l2 != 0 {
		c = k
		goto i
	}
	if k != 0 {
		c = k
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 90386
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 98896
	aI = m.G10
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, u+98279, b+32)
	a = m.M
	goto a
s:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < J {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = J + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	goto k
n:
	R = Fn9455(m, E)
	a = m.M
	if R != 0 {
		l = R
		goto e
	}
	p = 213
	goto b
A:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
v:
	aW = m.Env.PyObject_GetAttr(m, c, T)
	a = m.M
	d = aW
	goto w
E:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto o
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	a1 = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[222])))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(a2)+72))
	if ad == 0 {
		goto F
	}
	a3 = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, c, ac)
	a = m.M
	e = a3
G:
	if e != 0 {
		goto H
	}
	ag = 0
I:
	f = ag
	g = n
	h = 0
	i = 216
	j = x
	goto d
x:
	aX = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[223])))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aY)+72))
	if X == 0 {
		goto J
	}
	aZ = m.T0[X].(func(*base.Module, int32, int32) int32)(m, d, W)
	a = m.M
	n = aZ
K:
	if n != 0 {
		goto E
	}
	Y = d
	goto y
J:
	a0 = m.Env.PyObject_GetAttr(m, d, W)
	a = m.M
	n = a0
	goto K
F:
	a4 = m.Env.PyObject_GetAttr(m, c, ac)
	a = m.M
	e = a4
	goto G
L:
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		goto p
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ba = m.G17
	if a9 != ba {
		goto M
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		y = c
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
	y = c
q:
	o = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if o == 0 {
		f = y
		g = n
		h = r
		i = V
		j = x
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = n
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = al + 1
N:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	G = m.Env.PyObject_VectorcallMethod(m, bc, b+56, int32(-2147483647), F)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto r
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if G != 0 {
		goto O
	}
	ao = 0
	ap = 219
P:
	f = ao
	g = F
	h = 0
	i = ap
	j = o
	goto d
H:
	a5 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[230])))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	af = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if af == 0 {
		goto Q
	}
	a7 = m.T0[af].(func(*base.Module, int32, int32) int32)(m, e, ae)
	a = m.M
	r = a7
R:
	if r != 0 {
		goto L
	}
	ag = e
	goto I
Q:
	a8 = m.Env.PyObject_GetAttr(m, e, ae)
	a = m.M
	r = a8
	goto R
M:
	ak = m.Env.PyObject_Str(m, c)
	a = m.M
	if ak != 0 {
		y = ak
		goto q
	}
	f = 0
	g = n
	h = r
	i = 217
	j = x
	goto d
O:
	s = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if s != 0 {
		goto u
	}
	ao = G
	ap = 213
	goto P
}
func Fn9590(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, aA, b, aB, z, A, G, B, aC, aD, i, s, aE, aF, aG, t int32
	var H, c, aH, I, aI, J, aJ, u, aK, aL, aM, K, L, aN, k, N int32
	var O, aO, aP, P, aQ, Q, aR, aS, e, l, R, v, S, aT, T, U int32
	var f, aU, aV, V, W, X, Y, j, Z, aW, n, aX, aY, aZ, a0, a1 int32
	var d, aa, ab, ac, ad, a2, a3, ae, o, af, ag, ah, ai, aj, C, D int32
	var w, ak, g, a4, al, a5, am, a6, a7, an, x, ao, ap, aq, ar, a8 int32
	var as, a9, at, ba, bb, E, au, av, h, aw, p, y, ax, ay, az, q int32
	var bc, r int64
	_, _, _ = aG, aM, aU
	F = 0
	aA = m.G0
	b = aA - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	aB = m.G1
	bc = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bc
	if l3 == F {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto b
	}
	if z == 0 {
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
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 23184
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 98896
	aK = m.G10
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, u+98279, b)
	a = m.M
b:
	az = m.G1
	Fn9448(m, az+23112, 372, az+741)
	a = m.M
	q = 0
c:
	m.G0 = b + 80
	return q
j:
	if k != 0 {
		goto t
	}
	h = 374
a:
	aw = m.G1
	Fn9448(m, aw+23112, h, aw+741)
	a = m.M
	p = 0
u:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		q = p
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ax {
		q = p
		goto c
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ay
	if ay != 0 {
		q = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	q = p
	goto c
v:
	aN = m.Env.PyObject_GetAttr(m, c, I)
	a = m.M
	k = aN
	goto j
w:
	if i == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < K {
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = L
	if L != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
e:
	aH = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[232])))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	J = *(*int32)(unsafe.Add(a, uint32(aI)+72))
	if J == 0 {
		goto v
	}
	aJ = m.T0[J].(func(*base.Module, int32, int32) int32)(m, c, I)
	a = m.M
	k = aJ
	goto j
h:
	if l2 != 1 {
		goto s
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < H {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = H + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	c = t
	goto e
i:
	B = 0
	aC = m.G1
	aD = Fn9537(m, l3, l1+l2<<2, b+64, B, b+76, l2, z, aC+23184, B)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aD < B {
		goto w
	}
	if l2 != 0 {
		c = i
		goto e
	}
	if i != 0 {
		c = i
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 23184
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 98896
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, s+98279, b+32)
	a = m.M
	goto b
r:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < G {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = G + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto i
t:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < N {
		goto k
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = O
	if O != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	aO = m.G5
	if k != aO {
		goto d
	}
	aP = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[233])))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aQ)+72))
	if Q == 0 {
		goto z
	}
	aR = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, c, P)
	a = m.M
	e = aR
A:
	l = 375
	if e == 0 {
		h = l
		goto a
	}
	R = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[234])))
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[235])))
	if S < 1 {
		goto l
	}
	aT = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if aT != 44 {
		goto l
	}
	T = m.G1
	U = S + -1
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[235]))) = U
	f = *(*int32)(unsafe.Add(a, uint32(T+850100+U<<2)+1704))
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = 0
	r = 0
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(f))) = r
	aU = m.Env.PyObject_Init(m, f, v)
	a = m.M
	m.Env.PyObject_GC_Track(m, f)
	a = m.M
	j = f
B:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = e
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = Z + 1
C:
	aW = m.G2
	n = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[236])))
	aY = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[237])))
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[238])))
	a0 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[239])))
	a1 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[240])))
	d = Fn9568(m, aX, aW+5336, aY, j, aZ, a0, a1)
	a = m.M
	if d == 0 {
		o = j
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		goto m
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	if ab != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ac {
		goto n
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a3 = m.G21
	if a2 != a3 {
		goto D
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if ae <= 1073741823 {
		goto E
	}
	g = d
g:
	a4 = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[232])))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = *(*int32)(unsafe.Add(a, uint32(a5)+76))
	if am == 0 {
		goto F
	}
	a6 = m.T0[am].(func(*base.Module, int32, int32, int32) int32)(m, c, al, g)
	a = m.M
	an = a6
G:
	if 0 <= an {
		goto H
	}
	x = g
I:
	ao = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ao {
		h = l
		goto a
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ap
	if ap == 0 {
		av = x
		goto o
	}
	h = l
	goto a
o:
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	h = l
	goto a
J:
	if 1073741823 < C {
		h = l
		goto a
	}
	au = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		h = l
		goto a
	}
	av = d
	goto o
d:
	a8 = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[232])))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = *(*int32)(unsafe.Add(a, uint32(a9)+72))
	if at == 0 {
		goto K
	}
	ba = m.T0[at].(func(*base.Module, int32, int32) int32)(m, c, as)
	a = m.M
	E = ba
L:
	if E != 0 {
		p = E
		goto u
	}
	h = 377
	goto a
z:
	aS = m.Env.PyObject_GetAttr(m, c, P)
	a = m.M
	e = aS
	goto A
H:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto d
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	if ar != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto d
p:
	if 1073741823 < D {
		g = w
		goto g
	}
	ak = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		g = w
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = w
	goto g
D:
	aj = m.Env.PySequence_Tuple(m, d)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if aj == 0 {
		goto J
	}
	D = C
	w = aj
	goto p
E:
	ai = ae + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	D = ai
	w = d
	goto p
f:
	af = m.G1
	Fn9448(m, af+28173, 375, af+741)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ag {
		goto q
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ah
	if ah != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	x = e
	goto I
l:
	aV = *(*int32)(unsafe.Add(a, uint32(v)+152))
	V = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, v, 0)
	a = m.M
	if V != 0 {
		j = V
		goto B
	}
	W = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
		o = W
		goto f
	}
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(Y))) = X + 1
	o = Y
	goto f
F:
	a7 = m.Env.PyObject_SetAttr(m, c, al, g)
	a = m.M
	an = a7
	goto G
K:
	bb = m.Env.PyObject_GetAttr(m, c, as)
	a = m.M
	E = bb
	goto L
}
func Fn9613(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, ax, b, G, n, H, t, I, u, J, v, K, w, ay, az, x int32
	var L, y, N, z, O, o, aA, aB, aC, A, aD, aE, P, Q, B, C int32
	var aF, D, E, f, g, aG, aH, aI, aJ, R, aK, S, j, c, h, aL int32
	var T, aM, aN, d, U, V, aO, aP, e, W, X, aQ, Y, Z, aa, ab int32
	var ac, ad, ae, af, ag, ah, ai, aj, i, ak, al, am, an, ao, ap, k int32
	var p, aR, aS, aT, q, aq, ar, r, as, at, s, au, av, aw, l int32
	var aU, aV int64
	_, _ = aC, aT
	F = 0
	ax = m.G0
	b = ax - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	G = m.G1
	aU = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[241])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[242])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aV
	if l3 == F {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto c
	}
	if n == 0 {
		goto j
	}
	H = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 63030
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 24710
	aA = m.G10
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, o+98279, b)
	a = m.M
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if r == 0 {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < as {
		goto g
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = at
	if at != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if s == 0 {
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < au {
		goto h
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = av
	if av != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	aw = m.G1
	Fn9448(m, aw+62994, 596, aw+741)
	a = m.M
	l = 0
e:
	m.G0 = b + 96
	return l
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if q == 0 {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aq {
		goto d
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ar
	if ar != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 63030
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 24710
	aR = m.G10
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, p+98279, b+32)
	a = m.M
	goto c
x:
	k = g + 2
	goto a
y:
	k = g + 3
	goto a
z:
	k = l2 + C
	goto a
f:
	aK = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[243])))
	j = *(*int32)(unsafe.Add(a, uint32(b)+88))
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	h = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aL)+72))
	if T == 0 {
		goto A
	}
	aM = m.T0[T].(func(*base.Module, int32, int32) int32)(m, h, S)
	a = m.M
	d = aM
B:
	if d == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = U + 1
C:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V
	aO = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	e = m.Env.PyObject_VectorcallMethod(m, aP, b+64, int32(-2147483647), V)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto m
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if e == 0 {
		goto n
	}
	aQ = m.Env.PyObject_SetItem(m, d, e, j)
	a = m.M
	if aQ < 0 {
		goto n
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto o
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto p
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	ac = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ad {
		i = ac
		goto q
	}
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad + 1
	i = ae
q:
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	if c == 0 {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto i
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if j == 0 {
		l = i
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ao {
		l = i
		goto e
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ap
	if ap != 0 {
		l = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = i
	goto e
s:
	P = 3
	Q = l2 & P
	if Q == P {
		E = l2
		goto D
	}
	B = b + 80 + l2<<2
	C = 0
E:
	aF = *(*int32)(unsafe.Add(a, uint32(B)))
	if aF == 0 {
		goto z
	}
	D = C + 1
	if Q^D != 3 {
		B = B + 4
		C = D
		goto E
	}
	E = l2 + D
D:
	if uint32(l2) < 3 {
		goto f
	}
	f = b + 80 + E<<2
	g = E
F:
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if aG == 0 {
		k = g
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aH != 0 {
		goto G
	}
	k = g + 1
	goto a
u:
	A = 0
	aD = m.G1
	aE = Fn9537(m, l3, H, b+64, A, b+80, l2, n, aD+63030, A)
	a = m.M
	if aE < A {
		goto c
	}
	goto s
j:
	if l2 != 3 {
		goto w
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < O {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = O + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	goto f
k:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < K {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = K + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v
	w = 0
	ay = m.G1
	az = Fn9537(m, l3, H, b+64, w, b+80, l2, n, ay+63030, w)
	a = m.M
	if az < w {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto s
l:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < J {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = J + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	goto k
v:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < I {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = I + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	goto l
G:
	aI = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aI == 0 {
		goto x
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aJ == 0 {
		goto y
	}
	R = g + 4
	if R != 3 {
		f = f + 16
		g = R
		goto F
	}
	goto f
A:
	aN = m.Env.PyObject_GetAttr(m, h, S)
	a = m.M
	d = aN
	goto B
b:
	aj = m.G1
	Fn9448(m, aj+62994, 600, aj+741)
	a = m.M
	i = 0
	goto q
n:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto t
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	if e == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
}
func Fn9725(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var K, aR, b, d, aS, aT, L, aU, aV, aW, B, N, aX, O, u, P int32
	var Q, l, R, S, aY, aZ, f, T, U, a0, a1, a2, a3, V, W, X int32
	var Y, a4, a5, Z, aa, ab, n, ac, ad, a6, a7, e, ae, af, ag, a8 int32
	var a9, ah, ai, aj, ak, v, ba, al, bb, w, x, y, C, am, p, c int32
	var j, k, bc, bd, an, be, D, ao, E, ap, aq, F, G, ar, as, bf int32
	var bg, bh, at, au, H, av, z, aw, ax, o, ay, az, bi, bj, q, aA int32
	var aB, aC, aD, aE, aF, I, aG, aH, A, aI, aJ, aK, aL, bk, r, s int32
	var t, aM, aN, g, h, aO, aP, i, bl, aQ, bm, J int32
	K = 0
	aR = m.G0
	b = aR - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aS {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	default:
		J = K
	}
k:
	m.G0 = b + 16
	return J
l:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+12))
	J = bm
	goto k
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn9645(m, l0)
	a = m.M
	goto l
a:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bl == 0 {
		goto d
	}
	aQ = m.G1
	Fn9732(m)
	a = m.M
	Fn9635(m, aQ+48883, i, aQ+1124)
	a = m.M
	goto d
b:
	if g == 0 {
		i = h
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aO {
		i = h
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aP
	if aP != 0 {
		i = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = h
	goto a
g:
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aM {
		g = r
		h = s
		goto b
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aN
	if aN != 0 {
		g = r
		h = s
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	g = r
	h = s
	goto b
e:
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < aL {
		goto d
	}
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(bk))) = aL + 1
	goto d
c:
	k = p
B:
	if j != 0 {
		goto C
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bd = m.G20
	an = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bc != bd {
		goto D
	}
	if an <= k {
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = *(*int32)(unsafe.Add(a, uint32(be+k<<2)))
	ao = *(*int32)(unsafe.Add(a, uint32(D)))
	if ao < 1073741824 {
		aq = ao
		F = D
		goto m
	}
	G = D
n:
	H = k + 1
	av = G
E:
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = av
	if z == 0 {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aw {
		goto h
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ax
	if ax != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	o = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ay {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ay + 1
F:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = az
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	q = m.Env.PyObject_VectorcallMethod(m, bj, b+4, int32(-2147483647), az)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aA {
		goto o
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aB
	if aB != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	aC = 28
	if q == 0 {
		g = c
		h = aC
		goto b
	}
	aD = Fn9731(m, l0, q, b+12)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aE {
		goto p
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aF
	if aF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	if aD == 1 {
		goto q
	}
	if aD != 0 {
		g = c
		h = aC
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aG {
		goto r
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aH
	if aH != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	k = H
	goto B
s:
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
	if Z == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ac {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ac + 1
G:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ad
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	e = m.Env.PyObject_VectorcallMethod(m, a7, b+4, int32(-2147483647), ad)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ae {
		goto u
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = af
	if af != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
u:
	if e != 0 {
		goto H
	}
	i = 27
	goto a
A:
	X = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = Y
	if l2 == Y {
		goto I
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	p = a5
	c = X
	j = a4
	goto c
z:
	if l2 != 0 {
		goto J
	}
	i = 25
	goto a
y:
	aT = m.G5
	if l2 == aT {
		goto K
	}
	L = 19
	if l2 == 0 {
		i = L
		goto a
	}
	aU = m.G1
	aV = m.G10
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	m.Env.PyErr_SetString(m, aW, aU+30419)
	a = m.M
	i = L
	goto a
K:
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		O = B
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
	aX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	O = aX
L:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if u == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	P = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < P {
		goto i
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = Q
	if Q != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	J = O
	goto k
J:
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < R {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = R + 1
M:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = S
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	f = m.Env.PyObject_VectorcallMethod(m, aZ, b+4, int32(-2147483647), S)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto v
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	if f == 0 {
		i = 26
		goto a
	}
	a0 = m.G31
	if f == a0 {
		goto w
	}
	a1 = m.G30
	if f == a1 {
		goto w
	}
	a2 = m.G5
	if f != a2 {
		goto N
	}
w:
	a3 = m.G31
	Z = base.B2i32(f == a3)
	goto s
N:
	V = 0
	W = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if V <= W {
		Z = W
		goto s
	}
	r = V
	s = 26
	t = f
	goto g
I:
	g = X
	h = 28
	goto b
H:
	ag = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a8 = m.G20
	if ag == a8 {
		goto O
	}
	a9 = m.G21
	if ag != a9 {
		goto P
	}
O:
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if ah <= 1073741823 {
		goto Q
	}
	p = 0
	c = e
	j = 0
	goto c
x:
	if 1073741823 < C {
		p = w
		c = x
		j = y
		goto c
	}
	am = C + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	if am != 0 {
		p = w
		c = x
		j = y
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	p = w
	c = x
	j = y
	goto c
P:
	ak = 27
	v = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if v != 0 {
		goto R
	}
	r = 0
	s = ak
	t = e
	goto g
Q:
	ai = ah + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	aj = 0
	w = aj
	x = e
	y = aj
	C = ai
	goto x
R:
	ba = *(*int32)(unsafe.Add(a, uint32(v)+4))
	al = *(*int32)(unsafe.Add(a, uint32(ba)+112))
	if al == 0 {
		r = v
		s = ak
		t = e
		goto g
	}
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	w = -1
	x = v
	y = al
	C = bb
	goto x
q:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = H
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if A == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aI {
		goto j
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aJ
	if aJ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto l
f:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto e
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
C:
	ar = m.T0[j].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if ar != 0 {
		H = k
		av = ar
		goto E
	}
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto f
	}
	bf = m.G22
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = Fn9659(m, as, bg)
	a = m.M
	if bh != 0 {
		goto S
	}
	g = c
	h = 27
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(F))) = aq + 1
	G = F
	goto n
D:
	if an <= k {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+16+k<<2)))
	ap = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ap {
		G = E
		goto n
	}
	aq = ap
	F = E
	goto m
S:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
	goto q
}
func Fn9993(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, aG, b, c, w, x, i, y, z, aH, t, u, A, B, C, aI int32
	var aJ, h, D, E, F, G, H, I, J, K, L, N, p, O, q, aK int32
	var aL, aM, f, aN, P, aO, Q, aP, aQ, d, R, aR, aS, g, S, e int32
	var T, U, aT, aU, aV, v, aW, aX, aY, aZ, a0, a1, V, W, a2, X int32
	var a3, a4, Y, a5, a6, a7, a8, Z, r, aa, ab, ac, ad, ae, af, ag int32
	var ah, ai, aj, ak, k, l, al, am, an, ao, ap, aq, ar, as, at, o int32
	var au, av, aw, ax, ay, az, aA, s, a9, ba, bb, aB, aC, aD, aE, aF int32
	var n int32
	var bc int64
	_, _ = aM, bb
	j = 0
	aG = m.G0
	b = aG - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == j {
		n = j
		goto b
	}
	w = 1
	if w < l2 {
		goto x
	}
	x = w
y:
	i = m.Env.PyTuple_FromArray(m, l1+4, x+-1)
	a = m.M
	if i != 0 {
		goto z
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		n = j
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z == 0 {
		aA = j
		goto i
	}
	n = j
b:
	m.G0 = b + 80
	return n
a:
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aB {
		goto j
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aC
	if aC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto k
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	aF = m.G1
	Fn9771(m, aF+72742, 1193, aF+2156)
	a = m.M
	n = j
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 72765
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 98896
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, s+98279, b+32)
	a = m.M
	goto a
i:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	n = aA
	goto b
z:
	aH = m.G1
	bc = *(*int64)(unsafe.Add(a, uint32(aH)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bc
	if l3 == 0 {
		goto m
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto a
	}
	if t == 0 {
		goto m
	}
	if l2 == 0 {
		goto A
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < A {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = A + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
A:
	B = 1
	if l2 < B {
		goto C
	}
	C = B
D:
	aI = m.G1
	aJ = Fn9873(m, l3, l1+l2<<2, b+64, c, b+76, C, t, aI+72765, 1)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aJ < 0 {
		goto E
	}
	if 0 < l2 {
		f = h
		goto c
	}
	D = (1 - l2) & 7
	if D == 0 {
		I = l2
		goto F
	}
	E = l2
	F = D
G:
	if h == 0 {
		goto l
	}
	G = E + 1
	H = F + -1
	if H != 0 {
		E = G
		F = H
		goto G
	}
	I = G
F:
	if uint32(l2+6) < 7 {
		f = h
		goto c
	}
	J = I + -1
H:
	if h == 0 {
		goto l
	}
	K = J + 8
	if K != 0 {
		J = K
		goto H
	}
	f = h
c:
	aN = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[249])))
	aO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aO)+72))
	if Q == 0 {
		goto I
	}
	aP = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, f, P)
	a = m.M
	d = aP
J:
	if d == 0 {
		goto d
	}
	R = 0
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[250])))
	g = m.Env.PyNumber_Add(m, aS, i)
	a = m.M
	if g != 0 {
		goto K
	}
	k = R
	l = 0
f:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto n
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if g == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	if k == 0 {
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ap {
		goto h
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aq
	if aq != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	if l == 0 {
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ar {
		goto d
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = as
	if as != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
d:
	at = m.G1
	Fn9771(m, at+72742, 1194, at+2156)
	a = m.M
	o = 0
o:
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < au {
		goto p
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = av
	if av != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		goto q
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	if ax != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		n = o
		goto b
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		n = o
		goto b
	}
	aA = o
	goto i
x:
	x = l2
	goto y
m:
	if l2 < 1 {
		goto L
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < O {
		f = p
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = O + 1
	f = p
	goto c
C:
	C = l2
	goto D
E:
	if h == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < L {
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = N
	if N != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 72765
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 98896
	aK = m.G10
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, q+98279, b)
	a = m.M
	goto a
I:
	aQ = m.Env.PyObject_GetAttr(m, f, P)
	a = m.M
	d = aQ
	goto J
K:
	S = 0
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == S {
		k = R
		l = S
		goto f
	}
	T = 0
	U = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[251])))
	aU = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[252])))
	aV = m.Env.PyDict_SetItem(m, e, aT, aU)
	a = m.M
	if !(T <= aV) {
		k = T
		l = e
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(v)+84))
	aX = m.G28
	if v == aX {
		goto r
	}
	if aW&536870912 != 0 {
		goto r
	}
	aY = m.G28
	aZ = m.Env.PyType_IsSubtype(m, v, aY)
	a = m.M
	if aZ == 0 {
		goto M
	}
r:
	a0 = Fn9994(m, e, c)
	a = m.M
	V = a0
N:
	W = 0
	if V < W {
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	X = *(*int32)(unsafe.Add(a, uint32(a2)+64))
	if X == 0 {
		goto O
	}
	a3 = m.G1
	a4 = m.Env.Py_EnterRecursiveCall(m, a3+15237)
	a = m.M
	if a4 != 0 {
		goto e
	}
	Y = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, d, g, e)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if Y != 0 {
		r = Y
		goto s
	}
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 != 0 {
		goto e
	}
	a6 = m.G1
	a7 = m.G12
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	m.Env.PyErr_SetString(m, a8, a6+46857)
	a = m.M
e:
	k = e
	l = W
	goto f
M:
	a1 = Fn9995(m, e, c)
	a = m.M
	V = a1
	goto N
s:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto t
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		goto u
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	if ad != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		goto v
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	if af != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		goto w
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ah
	if ah != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
w:
	ai = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aj {
		o = ai
		goto o
	}
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(ak))) = aj + 1
	o = ak
	goto o
O:
	Z = m.Env.PyObject_Call(m, d, g, e)
	a = m.M
	if Z == 0 {
		goto e
	}
	r = Z
	goto s
}
func Fn9997(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, aG, b, c, w, x, i, y, z, aH, t, u, A, B, C, aI int32
	var aJ, h, D, E, F, G, H, I, J, K, L, N, p, O, q, aK int32
	var aL, aM, f, aN, P, aO, Q, aP, aQ, d, R, aR, aS, g, S, e int32
	var T, U, aT, aU, aV, v, aW, aX, aY, aZ, a0, a1, V, W, a2, X int32
	var a3, a4, Y, a5, a6, a7, a8, Z, r, aa, ab, ac, ad, ae, af, ag int32
	var ah, ai, aj, ak, k, l, al, am, an, ao, ap, aq, ar, as, at, o int32
	var au, av, aw, ax, ay, az, aA, s, a9, ba, bb, aB, aC, aD, aE, aF int32
	var n int32
	var bc int64
	_, _ = aM, bb
	j = 0
	aG = m.G0
	b = aG - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == j {
		n = j
		goto b
	}
	w = 1
	if w < l2 {
		goto x
	}
	x = w
y:
	i = m.Env.PyTuple_FromArray(m, l1+4, x+-1)
	a = m.M
	if i != 0 {
		goto z
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		n = j
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z == 0 {
		aA = j
		goto i
	}
	n = j
b:
	m.G0 = b + 80
	return n
a:
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aB {
		goto j
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aC
	if aC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto k
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	aF = m.G1
	Fn9771(m, aF+11249, 1199, aF+2156)
	a = m.M
	n = j
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 11272
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 98896
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, s+98279, b+32)
	a = m.M
	goto a
i:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	n = aA
	goto b
z:
	aH = m.G1
	bc = *(*int64)(unsafe.Add(a, uint32(aH)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bc
	if l3 == 0 {
		goto m
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto a
	}
	if t == 0 {
		goto m
	}
	if l2 == 0 {
		goto A
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < A {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = A + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
A:
	B = 1
	if l2 < B {
		goto C
	}
	C = B
D:
	aI = m.G1
	aJ = Fn9873(m, l3, l1+l2<<2, b+64, c, b+76, C, t, aI+11272, 1)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aJ < 0 {
		goto E
	}
	if 0 < l2 {
		f = h
		goto c
	}
	D = (1 - l2) & 7
	if D == 0 {
		I = l2
		goto F
	}
	E = l2
	F = D
G:
	if h == 0 {
		goto l
	}
	G = E + 1
	H = F + -1
	if H != 0 {
		E = G
		F = H
		goto G
	}
	I = G
F:
	if uint32(l2+6) < 7 {
		f = h
		goto c
	}
	J = I + -1
H:
	if h == 0 {
		goto l
	}
	K = J + 8
	if K != 0 {
		J = K
		goto H
	}
	f = h
c:
	aN = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[249])))
	aO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aO)+72))
	if Q == 0 {
		goto I
	}
	aP = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, f, P)
	a = m.M
	d = aP
J:
	if d == 0 {
		goto d
	}
	R = 0
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[253])))
	g = m.Env.PyNumber_Add(m, aS, i)
	a = m.M
	if g != 0 {
		goto K
	}
	k = R
	l = 0
f:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto n
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if g == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	if k == 0 {
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ap {
		goto h
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aq
	if aq != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	if l == 0 {
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ar {
		goto d
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = as
	if as != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
d:
	at = m.G1
	Fn9771(m, at+11249, 1200, at+2156)
	a = m.M
	o = 0
o:
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < au {
		goto p
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = av
	if av != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		goto q
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	if ax != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		n = o
		goto b
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		n = o
		goto b
	}
	aA = o
	goto i
x:
	x = l2
	goto y
m:
	if l2 < 1 {
		goto L
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < O {
		f = p
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = O + 1
	f = p
	goto c
C:
	C = l2
	goto D
E:
	if h == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < L {
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = N
	if N != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 11272
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 98896
	aK = m.G10
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, q+98279, b)
	a = m.M
	goto a
I:
	aQ = m.Env.PyObject_GetAttr(m, f, P)
	a = m.M
	d = aQ
	goto J
K:
	S = 0
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == S {
		k = R
		l = S
		goto f
	}
	T = 0
	U = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[251])))
	aU = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[254])))
	aV = m.Env.PyDict_SetItem(m, e, aT, aU)
	a = m.M
	if !(T <= aV) {
		k = T
		l = e
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(v)+84))
	aX = m.G28
	if v == aX {
		goto r
	}
	if aW&536870912 != 0 {
		goto r
	}
	aY = m.G28
	aZ = m.Env.PyType_IsSubtype(m, v, aY)
	a = m.M
	if aZ == 0 {
		goto M
	}
r:
	a0 = Fn9994(m, e, c)
	a = m.M
	V = a0
N:
	W = 0
	if V < W {
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	X = *(*int32)(unsafe.Add(a, uint32(a2)+64))
	if X == 0 {
		goto O
	}
	a3 = m.G1
	a4 = m.Env.Py_EnterRecursiveCall(m, a3+15237)
	a = m.M
	if a4 != 0 {
		goto e
	}
	Y = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, d, g, e)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if Y != 0 {
		r = Y
		goto s
	}
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 != 0 {
		goto e
	}
	a6 = m.G1
	a7 = m.G12
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	m.Env.PyErr_SetString(m, a8, a6+46857)
	a = m.M
e:
	k = e
	l = W
	goto f
M:
	a1 = Fn9995(m, e, c)
	a = m.M
	V = a1
	goto N
s:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto t
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		goto u
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	if ad != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		goto v
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	if af != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		goto w
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ah
	if ah != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
w:
	ai = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aj {
		o = ai
		goto o
	}
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(ak))) = aj + 1
	o = ak
	goto o
O:
	Z = m.Env.PyObject_Call(m, d, g, e)
	a = m.M
	if Z == 0 {
		goto e
	}
	r = Z
	goto s
}
