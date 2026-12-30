//go:build !arm64 && !amd64

package p130

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p129"
	"unsafe"
)

func Fn612(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, b, z, ai, k, A, r, B, s, C, aj, ak, t, D, u, E int32
	var l, al, am, an, ao, ap, F, v, w, G, aq, H, I, x, d, e int32
	var ar, as, at, au, J, av, K, h, f, aw, L, ax, ay, c, N, az int32
	var aA, n, O, y, P, Q, R, S, T, U, V, W, X, g, Y, Z int32
	var aa, ab, i, o, aB, aC, aD, p, ac, ad, q, ae, af, ag, j int32
	var aE int64
	_, _ = an, aD
	ah = m.G0
	b = ah - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	z = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	aE = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aE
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
	A = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 54206
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 27185
	al = m.G10
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+122245, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	ag = m.G1
	Fn564(m, ag+54085, 34, ag+1142)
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
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ad
	if ad != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 54206
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 27185
	aB = m.G10
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, o+122245, b+32)
	a = m.M
	goto b
r:
	i = d + 2
	goto a
s:
	i = d + 3
	goto a
e:
	av = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[2])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	L = *(*int32)(unsafe.Add(a, uint32(aw)+72))
	if L == 0 {
		goto t
	}
	ax = m.T0[L].(func(*base.Module, int32, int32) int32)(m, f, K)
	a = m.M
	c = ax
u:
	if c == 0 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = N + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	n = m.Env.PyObject_VectorcallMethod(m, aA, b+56, int32(-2147483646), int32(0))
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto g
	}
	y = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		Q = y
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto g
	}
	Q = P
w:
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if n == 0 {
		goto j
	}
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
	U = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < V {
		g = U
		goto l
	}
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(W))) = V + 1
	g = W
l:
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Y {
		goto m
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	if h == 0 {
		j = g
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aa {
		j = g
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	if ab != 0 {
		j = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = g
	goto d
n:
	F = (2 - l2) & 3
	if F == 0 {
		x = l2
		goto x
	}
	v = l2
	w = b + 72 + l2<<2
	G = F
y:
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if aq == 0 {
		i = v
		goto a
	}
	H = v + 1
	I = G + -1
	if I != 0 {
		v = H
		w = w + 4
		G = I
		goto y
	}
	x = H
x:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = x
	e = b + 72 + x<<2
z:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if ar == 0 {
		i = d
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if as != 0 {
		goto A
	}
	i = d + 1
	goto a
o:
	ao = m.G1
	ap = Fn605(m, l3, A, b+56, b+72, l2, k, ao+54206)
	a = m.M
	if ap < 0 {
		goto b
	}
	goto n
h:
	if l2 != 2 {
		goto q
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	aj = m.G1
	ak = Fn605(m, l3, A, b+56, b+72, l2, k, aj+54206)
	a = m.M
	if ak < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto i
A:
	at = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if at == 0 {
		goto r
	}
	au = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if au == 0 {
		goto s
	}
	J = d + 4
	if J != 2 {
		d = J
		e = e + 16
		goto z
	}
	goto e
t:
	ay = m.Env.PyObject_GetAttr(m, f, K)
	a = m.M
	c = ay
	goto u
j:
	X = m.G1
	Fn564(m, X+54085, 40, X+1142)
	a = m.M
	g = 0
	goto l
}
func Fn699(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, b, D, ai, g, o, E, p, F, aj, ak, q, G, r, s, t int32
	var H, I, u, J, v, al, K, L, am, an, w, N, x, O, ao, P int32
	var ap, aq, Q, y, z, R, ar, S, T, A, c, d, as, at, au, av int32
	var U, B, V, C, W, h, aw, ax, ay, az, X, aA, i, Y, Z, aB int32
	var j, aa, aC, ab, aD, aE, e, k, aF, aG, aH, l, ac, ad, n, ae int32
	var af, ag, f int32
	var aI int64
	_, _ = ay, aH
	ah = m.G0
	b = ah - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	D = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	aI = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aI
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
	switch l2 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 10321
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 27185
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, h+122245, b)
	a = m.M
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if n == 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ae {
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = af
	if af != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	ag = m.G1
	Fn646(m, ag+10285, 175, ag+3939)
	a = m.M
	f = 0
e:
	m.G0 = b + 96
	return f
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if l == 0 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		goto d
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ad
	if ad != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 10321
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 27185
	aF = m.G10
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, k+122245, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	az = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < X {
		goto p
	}
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(aA))) = X + 1
p:
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if i == 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		goto g
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Z
	if Z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	aB = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if j == 0 {
		f = aB
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	aC = m.G5
	if 1073741823 < aa {
		f = aC
		goto e
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	aD = m.G5
	if ab != 0 {
		f = aD
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	aE = m.G5
	f = aE
	goto e
h:
	if l2 != 2 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < V {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = V + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < W {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = W + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	goto b
i:
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+87)))
	if ak&4 == 0 {
		goto s
	}
	q = l2 << 2
	G = l1 + q
	r = b + 64 + q
	s = 0
t:
	t = s << 2
	H = *(*int32)(unsafe.Add(a, uint32(l3+16+t)))
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if I == 0 {
		goto u
	}
	u = r + 4
	J = I
	v = b + 80 + q
v:
	al = *(*int32)(unsafe.Add(a, uint32(J)))
	if al == H {
		goto w
	}
	K = 4
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	if L != 0 {
		u = u + K
		J = L
		v = v + K
		goto v
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	am = m.G1
	an = Fn693(m, H, b+64, r, b+92, am+10321)
	a = m.M
	switch an + 1 {
	case 0:
		goto c
	default:
	case 2:
		goto x
	}
k:
	P = s + 1
	if P != g {
		s = P
		goto t
	}
y:
	if 1 < l2 {
		goto b
	}
	Q = (2 - l2) & 3
	if Q == 0 {
		A = l2
		goto z
	}
	y = l2
	z = b + 80 + l2<<2
	R = Q
A:
	ar = *(*int32)(unsafe.Add(a, uint32(z)))
	if ar == 0 {
		e = y
		goto a
	}
	S = y + 1
	T = R + -1
	if T != 0 {
		y = S
		z = z + 4
		R = T
		goto A
	}
	A = S
z:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = A
	d = b + 80 + A<<2
B:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if as == 0 {
		e = c
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if at != 0 {
		goto C
	}
	e = c + 1
	goto a
j:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	goto i
l:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	goto j
s:
	ap = m.G1
	aq = Fn694(m, l3, b+64, b+80, l2, g, ap+10321, 1)
	a = m.M
	if aq < 0 {
		goto c
	}
	goto y
x:
	x = *(*int32)(unsafe.Add(a, uint32(G+t)))
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < O {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = O + 1
F:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b+80+ao<<2))) = x
	goto k
w:
	w = *(*int32)(unsafe.Add(a, uint32(G+t)))
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < N {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = N + 1
G:
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	goto k
C:
	au = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if au == 0 {
		goto n
	}
	av = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if av == 0 {
		goto o
	}
	U = c + 4
	if U != 2 {
		c = U
		d = d + 16
		goto B
	}
	goto b
	goto b
}
func Fn703(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, b, D, ai, g, o, E, p, F, aj, ak, q, G, r, s, t int32
	var H, I, u, J, v, al, K, L, am, an, w, N, x, O, ao, P int32
	var ap, aq, Q, y, z, R, ar, S, T, A, c, d, as, at, au, av int32
	var U, B, V, C, W, h, aw, ax, ay, az, X, aA, i, Y, Z, aB int32
	var j, aa, aC, ab, aD, aE, e, k, aF, aG, aH, l, ac, ad, n, ae int32
	var af, ag, f int32
	var aI int64
	_, _ = ay, aH
	ah = m.G0
	b = ah - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	D = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	aI = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aI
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
	switch l2 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 10321
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 27185
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, h+122245, b)
	a = m.M
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if n == 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ae {
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = af
	if af != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	ag = m.G1
	Fn646(m, ag+10240, 241, ag+3939)
	a = m.M
	f = 0
e:
	m.G0 = b + 96
	return f
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if l == 0 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		goto d
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ad
	if ad != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 10321
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 27185
	aF = m.G10
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, k+122245, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	az = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < X {
		goto p
	}
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(aA))) = X + 1
p:
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if i == 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		goto g
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Z
	if Z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	aB = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if j == 0 {
		f = aB
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	aC = m.G5
	if 1073741823 < aa {
		f = aC
		goto e
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	aD = m.G5
	if ab != 0 {
		f = aD
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	aE = m.G5
	f = aE
	goto e
h:
	if l2 != 2 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < V {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = V + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < W {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = W + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	goto b
i:
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+87)))
	if ak&4 == 0 {
		goto s
	}
	q = l2 << 2
	G = l1 + q
	r = b + 64 + q
	s = 0
t:
	t = s << 2
	H = *(*int32)(unsafe.Add(a, uint32(l3+16+t)))
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if I == 0 {
		goto u
	}
	u = r + 4
	J = I
	v = b + 80 + q
v:
	al = *(*int32)(unsafe.Add(a, uint32(J)))
	if al == H {
		goto w
	}
	K = 4
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	if L != 0 {
		u = u + K
		J = L
		v = v + K
		goto v
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	am = m.G1
	an = Fn693(m, H, b+64, r, b+92, am+10321)
	a = m.M
	switch an + 1 {
	case 0:
		goto c
	default:
	case 2:
		goto x
	}
k:
	P = s + 1
	if P != g {
		s = P
		goto t
	}
y:
	if 1 < l2 {
		goto b
	}
	Q = (2 - l2) & 3
	if Q == 0 {
		A = l2
		goto z
	}
	y = l2
	z = b + 80 + l2<<2
	R = Q
A:
	ar = *(*int32)(unsafe.Add(a, uint32(z)))
	if ar == 0 {
		e = y
		goto a
	}
	S = y + 1
	T = R + -1
	if T != 0 {
		y = S
		z = z + 4
		R = T
		goto A
	}
	A = S
z:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = A
	d = b + 80 + A<<2
B:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if as == 0 {
		e = c
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if at != 0 {
		goto C
	}
	e = c + 1
	goto a
j:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	goto i
l:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	goto j
s:
	ap = m.G1
	aq = Fn694(m, l3, b+64, b+80, l2, g, ap+10321, 1)
	a = m.M
	if aq < 0 {
		goto c
	}
	goto y
x:
	x = *(*int32)(unsafe.Add(a, uint32(G+t)))
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < O {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = O + 1
F:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b+80+ao<<2))) = x
	goto k
w:
	w = *(*int32)(unsafe.Add(a, uint32(G+t)))
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < N {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = N + 1
G:
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	goto k
C:
	au = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if au == 0 {
		goto n
	}
	av = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if av == 0 {
		goto o
	}
	U = c + 4
	if U != 2 {
		c = U
		d = d + 16
		goto B
	}
	goto b
	goto b
}
func Fn709(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, b, D, ai, g, o, E, p, F, aj, ak, q, G, r, s, t int32
	var H, I, u, J, v, al, K, L, am, an, w, N, x, O, ao, P int32
	var ap, aq, Q, y, z, R, ar, S, T, A, c, d, as, at, au, av int32
	var U, B, V, C, W, h, aw, ax, ay, az, X, aA, i, Y, Z, aB int32
	var j, aa, aC, ab, aD, aE, e, k, aF, aG, aH, l, ac, ad, n, ae int32
	var af, ag, f int32
	var aI int64
	_, _ = ay, aH
	ah = m.G0
	b = ah - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	D = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	aI = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aI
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
	switch l2 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 10321
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 27185
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, h+122245, b)
	a = m.M
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if n == 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ae {
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = af
	if af != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	ag = m.G1
	Fn646(m, ag+10194, 322, ag+3939)
	a = m.M
	f = 0
e:
	m.G0 = b + 96
	return f
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if l == 0 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		goto d
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ad
	if ad != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 10321
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 27185
	aF = m.G10
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, k+122245, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	az = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < X {
		goto p
	}
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(aA))) = X + 1
p:
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if i == 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		goto g
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Z
	if Z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	aB = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if j == 0 {
		f = aB
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	aC = m.G5
	if 1073741823 < aa {
		f = aC
		goto e
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	aD = m.G5
	if ab != 0 {
		f = aD
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	aE = m.G5
	f = aE
	goto e
h:
	if l2 != 2 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < V {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = V + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < W {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = W + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	goto b
i:
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+87)))
	if ak&4 == 0 {
		goto s
	}
	q = l2 << 2
	G = l1 + q
	r = b + 64 + q
	s = 0
t:
	t = s << 2
	H = *(*int32)(unsafe.Add(a, uint32(l3+16+t)))
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if I == 0 {
		goto u
	}
	u = r + 4
	J = I
	v = b + 80 + q
v:
	al = *(*int32)(unsafe.Add(a, uint32(J)))
	if al == H {
		goto w
	}
	K = 4
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	if L != 0 {
		u = u + K
		J = L
		v = v + K
		goto v
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	am = m.G1
	an = Fn693(m, H, b+64, r, b+92, am+10321)
	a = m.M
	switch an + 1 {
	case 0:
		goto c
	default:
	case 2:
		goto x
	}
k:
	P = s + 1
	if P != g {
		s = P
		goto t
	}
y:
	if 1 < l2 {
		goto b
	}
	Q = (2 - l2) & 3
	if Q == 0 {
		A = l2
		goto z
	}
	y = l2
	z = b + 80 + l2<<2
	R = Q
A:
	ar = *(*int32)(unsafe.Add(a, uint32(z)))
	if ar == 0 {
		e = y
		goto a
	}
	S = y + 1
	T = R + -1
	if T != 0 {
		y = S
		z = z + 4
		R = T
		goto A
	}
	A = S
z:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = A
	d = b + 80 + A<<2
B:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if as == 0 {
		e = c
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if at != 0 {
		goto C
	}
	e = c + 1
	goto a
j:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	goto i
l:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	goto j
s:
	ap = m.G1
	aq = Fn694(m, l3, b+64, b+80, l2, g, ap+10321, 1)
	a = m.M
	if aq < 0 {
		goto c
	}
	goto y
x:
	x = *(*int32)(unsafe.Add(a, uint32(G+t)))
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < O {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = O + 1
F:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b+80+ao<<2))) = x
	goto k
w:
	w = *(*int32)(unsafe.Add(a, uint32(G+t)))
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < N {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = N + 1
G:
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	goto k
C:
	au = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if au == 0 {
		goto n
	}
	av = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if av == 0 {
		goto o
	}
	U = c + 4
	if U != 2 {
		c = U
		d = d + 16
		goto B
	}
	goto b
	goto b
}
func Fn718(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, al, b, am, u, v, z, an, A, ao, d, l, ap, aq, ar, n int32
	var B, o, C, as, w, at, h, D, p, au, av, aw, E, F, G, ax int32
	var ay, az, H, c, aA, aB, q, e, I, J, K, L, aC, aD, N, aE int32
	var x, aF, O, i, f, j, P, Q, R, r, S, T, U, V, W, X int32
	var Y, Z, aa, ab, ac, ad, ae, s, af, ag, ah, g, t, ai, aj, ak int32
	var k int32
	var aG int64
	_, _ = ar, aw
	y = 0
	al = m.G0
	b = al - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	am = m.G1
	aG = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
	if l3 == y {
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
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 43725
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 122704
	au = m.G10
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, p+122245, b)
	a = m.M
a:
	ak = m.G1
	Fn646(m, ak+43696, 488, ak+3939)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if t == 0 {
		k = g
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ai {
		k = g
		goto c
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aj
	if aj != 0 {
		k = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = g
	goto c
b:
	ah = m.G1
	Fn646(m, ah+43696, 494, ah+3939)
	a = m.M
	g = 0
	goto d
e:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aB = m.G27
	if aA != aB {
		goto r
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < I {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = I + 1
s:
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < J {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = J + 1
t:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto j
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	aC = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	aD = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[9])))
	if N == 0 {
		goto u
	}
	i = q
	f = N
	j = e
	P = b + 64
	Q = 2
v:
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = R + 1
w:
	r = m.Env.PyObject_Vectorcall(m, i, P, Q, f)
	a = m.M
	if j == 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		goto f
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
f:
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < U {
		goto k
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = V
	if V != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		goto l
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	if r == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Y {
		goto m
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		g = aa
		goto d
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	g = ac
	goto d
x:
	G = m.Env.PyErr_Occurred(m)
	a = m.M
	if G == 0 {
		goto y
	}
	ax = m.G13
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_GivenExceptionMatches(m, G, ay)
	a = m.M
	if az == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
y:
	H = Fn648(m, w)
	a = m.M
	if H == 0 {
		goto b
	}
	c = H
	goto e
z:
	if d == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
g:
	C = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[7])))
	w = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[8])))
	at = *(*int32)(unsafe.Add(a, uint32(w)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, as, w, at)
	a = m.M
	if h == 0 {
		goto x
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < D {
		c = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = D + 1
	c = h
	goto e
h:
	if l2 != 1 {
		goto q
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < B {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = B + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	o = n
	goto g
i:
	an = m.G1
	A = 0
	ao = Fn692(m, l3, l1+l2<<2, b+64, b+60, l2, u, an+43725, A)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ao < A {
		goto z
	}
	if l2 != 0 {
		o = d
		goto g
	}
	if d != 0 {
		o = d
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 43725
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 122704
	ap = m.G10
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, l+122245, b+32)
	a = m.M
	goto a
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < z {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = z + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	goto i
n:
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < af {
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ag
	if ag != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto b
u:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto o
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	s = q
	goto n
r:
	aE = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	aF = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[9])))
	if O == x {
		s = c
		goto n
	}
	i = c
	f = O
	j = x
	P = b + 68
	Q = -2147483647
	goto v
}
func Fn848(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, al, b, am, u, v, z, an, A, ao, d, l, ap, aq, ar, n int32
	var B, o, C, as, w, at, h, D, p, au, av, aw, E, F, G, ax int32
	var ay, az, H, c, aA, aB, q, e, I, J, K, L, aC, aD, N, aE int32
	var x, aF, O, i, f, j, P, Q, R, r, S, T, U, V, W, X int32
	var Y, Z, aa, ab, ac, ad, ae, s, af, ag, ah, g, t, ai, aj, ak int32
	var k int32
	var aG int64
	_, _ = ar, aw
	y = 0
	al = m.G0
	b = al - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	am = m.G1
	aG = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
	if l3 == y {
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
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 43506
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 122704
	au = m.G10
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, p+122245, b)
	a = m.M
a:
	ak = m.G1
	Fn750(m, ak+43474, 1016, ak+3987)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if t == 0 {
		k = g
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ai {
		k = g
		goto c
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aj
	if aj != 0 {
		k = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = g
	goto c
b:
	ah = m.G1
	Fn750(m, ah+43474, 1022, ah+3987)
	a = m.M
	g = 0
	goto d
e:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aB = m.G27
	if aA != aB {
		goto r
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < I {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = I + 1
s:
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < J {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = J + 1
t:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto j
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	aC = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	aD = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[13])))
	if N == 0 {
		goto u
	}
	i = q
	f = N
	j = e
	P = b + 64
	Q = 2
v:
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = R + 1
w:
	r = m.Env.PyObject_Vectorcall(m, i, P, Q, f)
	a = m.M
	if j == 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		goto f
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
f:
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < U {
		goto k
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = V
	if V != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		goto l
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	if r == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Y {
		goto m
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		g = aa
		goto d
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	g = ac
	goto d
x:
	G = m.Env.PyErr_Occurred(m)
	a = m.M
	if G == 0 {
		goto y
	}
	ax = m.G13
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_GivenExceptionMatches(m, G, ay)
	a = m.M
	if az == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
y:
	H = Fn752(m, w)
	a = m.M
	if H == 0 {
		goto b
	}
	c = H
	goto e
z:
	if d == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
g:
	C = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[11])))
	w = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[12])))
	at = *(*int32)(unsafe.Add(a, uint32(w)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, as, w, at)
	a = m.M
	if h == 0 {
		goto x
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < D {
		c = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = D + 1
	c = h
	goto e
h:
	if l2 != 1 {
		goto q
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < B {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = B + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	o = n
	goto g
i:
	an = m.G1
	A = 0
	ao = Fn799(m, l3, l1+l2<<2, b+64, b+60, l2, u, an+43506, A)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ao < A {
		goto z
	}
	if l2 != 0 {
		o = d
		goto g
	}
	if d != 0 {
		o = d
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 43506
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 122704
	ap = m.G10
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, l+122245, b+32)
	a = m.M
	goto a
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < z {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = z + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	goto i
n:
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < af {
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ag
	if ag != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto b
u:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto o
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	s = q
	goto n
r:
	aE = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	aF = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[13])))
	if O == x {
		s = c
		goto n
	}
	i = c
	f = O
	j = x
	P = b + 68
	Q = -2147483647
	goto v
}
func Fn979(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, b, y, ag, k, z, r, A, s, B, ah, ai, t, C, u, D int32
	var l, aj, ak, al, am, an, E, v, w, F, ao, G, H, x, e, f int32
	var ap, aq, ar, as, I, h, c, J, at, au, d, K, L, av, N, aw int32
	var O, ax, ay, P, n, Q, R, S, T, U, V, g, W, X, Y, Z int32
	var i, o, az, aA, aB, p, aa, ab, q, ac, ad, ae, j int32
	var aC int64
	_, _ = al, aB
	af = m.G0
	b = af - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	aC = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aC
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
	z = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 10768
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 27185
	aj = m.G10
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, l+122245, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto g
	}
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
g:
	ae = m.G1
	Fn874(m, ae+10708, 180, ae+1234)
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
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aa {
		goto c
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ab
	if ab != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 10768
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 27185
	az = m.G10
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, o+122245, b+32)
	a = m.M
	goto b
r:
	i = e + 2
	goto a
s:
	i = e + 3
	goto a
e:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = J + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	at = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	d = m.Env.PyObject_VectorcallMethod(m, au, b+56, int32(-2147483646), int32(0))
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto j
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if d == 0 {
		goto f
	}
	av = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[17])))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aw)+76))
	if O == 0 {
		goto u
	}
	ax = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, c, N, d)
	a = m.M
	P = ax
v:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if P < 0 {
		goto w
	}
	if 1073741823 < n {
		goto k
	}
	Q = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	R = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < S {
		g = R
		goto l
	}
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(T))) = S + 1
	g = T
l:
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
	if h == 0 {
		j = g
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Y {
		j = g
		goto d
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Z
	if Z != 0 {
		j = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = g
	goto d
n:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto x
	}
	v = l2
	w = b + 72 + l2<<2
	F = E
y:
	ao = *(*int32)(unsafe.Add(a, uint32(w)))
	if ao == 0 {
		i = v
		goto a
	}
	G = v + 1
	H = F + -1
	if H != 0 {
		v = G
		w = w + 4
		F = H
		goto y
	}
	x = G
x:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = x
	f = b + 72 + x<<2
z:
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	if ap == 0 {
		i = e
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aq != 0 {
		goto A
	}
	i = e + 1
	goto a
o:
	am = m.G1
	an = Fn959(m, l3, z, b+56, b+72, l2, k, am+10768)
	a = m.M
	if an < 0 {
		goto b
	}
	goto n
h:
	if l2 != 2 {
		goto q
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	ah = m.G1
	ai = Fn959(m, l3, z, b+56, b+72, l2, k, ah+10768)
	a = m.M
	if ai < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto i
A:
	ar = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if ar == 0 {
		goto r
	}
	as = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if as == 0 {
		goto s
	}
	I = e + 4
	if I != 2 {
		e = I
		f = f + 16
		goto z
	}
	goto e
f:
	V = m.G1
	Fn874(m, V+10708, 186, V+1234)
	a = m.M
	g = 0
	goto l
u:
	ay = m.Env.PyObject_SetAttr(m, c, N, d)
	a = m.M
	P = ay
	goto v
w:
	if 1073741823 < n {
		goto f
	}
	U = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto f
}
func Fn1315(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, b, A, ag, i, B, r, C, s, D, ah, ai, t, E, u, F int32
	var j, aj, ak, al, am, an, G, v, w, H, ao, I, J, x, f, g int32
	var ap, aq, ar, as, K, d, L, N, at, au, c, O, P, av, aw, ax int32
	var Q, R, S, y, z, k, T, U, V, e, l, W, X, Y, Z, h int32
	var n, ay, az, aA, o, aa, ab, p, ac, ad, ae, q int32
	var aB int64
	_, _ = al, aA
	af = m.G0
	b = af - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	A = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	aB = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	if l3 == 0 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto b
	}
	if i == 0 {
		goto j
	}
	B = l1 + l2<<2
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
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 13849
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 27185
	aj = m.G10
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, j+122245, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		goto g
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ad
	if ad != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	ae = m.G1
	Fn1256(m, ae+13714, 80, ae+2682)
	a = m.M
	q = 0
h:
	m.G0 = b + 80
	return q
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aa {
		goto c
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	if ab != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 13849
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 27185
	ay = m.G10
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, n+122245, b+32)
	a = m.M
	goto b
s:
	h = f + 2
	goto a
t:
	h = f + 3
	goto a
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = L + 1
u:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	at = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	c = m.Env.PyObject_VectorcallMethod(m, au, b+56, int32(-2147483647), N)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto l
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	if c == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = m.G28
	if av != aw {
		goto m
	}
	ax = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, c)
	a = m.M
	if ax == 0 {
		goto m
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if Q <= 1073741823 {
		goto v
	}
	e = c
f:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < W {
		goto i
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	if X != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		q = e
		goto h
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		q = e
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	q = e
	goto h
n:
	G = (2 - l2) & 3
	if G == 0 {
		x = l2
		goto w
	}
	v = l2
	w = b + 72 + l2<<2
	H = G
x:
	ao = *(*int32)(unsafe.Add(a, uint32(w)))
	if ao == 0 {
		h = v
		goto a
	}
	I = v + 1
	J = H + -1
	if J != 0 {
		v = I
		w = w + 4
		H = J
		goto x
	}
	x = I
w:
	if uint32(l2+1) < 3 {
		goto d
	}
	f = x
	g = b + 72 + x<<2
y:
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if ap == 0 {
		h = f
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aq != 0 {
		goto z
	}
	h = f + 1
	goto a
p:
	am = m.G1
	an = Fn1307(m, l3, B, b+56, b+72, l2, i, am+13849)
	a = m.M
	if an < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < E {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = E + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto d
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < D {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = D + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	ah = m.G1
	ai = Fn1307(m, l3, B, b+56, b+72, l2, i, ah+13849)
	a = m.M
	if ai < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto d
	}
	goto n
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto k
z:
	ar = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if ar == 0 {
		goto s
	}
	as = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if as == 0 {
		goto t
	}
	K = f + 4
	if K != 2 {
		f = K
		g = g + 16
		goto y
	}
	goto d
e:
	V = m.G1
	Fn1256(m, V+13714, 82, V+2682)
	a = m.M
	e = 0
	goto f
E:
	if 1073741823 < y {
		goto e
	}
	U = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
o:
	if 1073741823 < z {
		e = k
		goto f
	}
	T = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		e = k
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = k
	goto f
m:
	S = m.Env.PySequence_List(m, c)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if S == 0 {
		goto E
	}
	z = y
	k = S
	goto o
v:
	R = Q + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	z = R
	k = c
	goto o
}
func Fn1487(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, al, b, am, u, v, A, w, an, ao, d, l, ap, aq, ar, n int32
	var B, o, C, as, x, at, h, D, p, au, av, aw, E, F, G, ax int32
	var ay, az, H, c, aA, aB, q, e, I, J, K, L, aC, aD, N, aE int32
	var y, aF, O, i, f, j, P, Q, R, r, S, T, U, V, W, X int32
	var Y, Z, aa, ab, ac, ad, ae, s, af, ag, ah, g, t, ai, aj, ak int32
	var k int32
	var aG int64
	_, _ = ar, aw
	z = 0
	al = m.G0
	b = al - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	am = m.G1
	aG = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
	if l3 == z {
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
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 43917
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 122704
	au = m.G10
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, p+122245, b)
	a = m.M
a:
	ak = m.G1
	Fn1351(m, ak+43897, 587, ak+4081)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if t == 0 {
		k = g
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ai {
		k = g
		goto c
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aj
	if aj != 0 {
		k = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = g
	goto c
b:
	ah = m.G1
	Fn1351(m, ah+43897, 593, ah+4081)
	a = m.M
	g = 0
	goto d
e:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aB = m.G27
	if aA != aB {
		goto r
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < I {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = I + 1
s:
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < J {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = J + 1
t:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto j
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	aC = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	aD = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[24])))
	if N == 0 {
		goto u
	}
	i = q
	f = N
	j = e
	P = b + 64
	Q = 2
v:
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = R + 1
w:
	r = m.Env.PyObject_Vectorcall(m, i, P, Q, f)
	a = m.M
	if j == 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		goto f
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
f:
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < U {
		goto k
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = V
	if V != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		goto l
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	if r == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Y {
		goto m
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		g = aa
		goto d
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	g = ac
	goto d
x:
	G = m.Env.PyErr_Occurred(m)
	a = m.M
	if G == 0 {
		goto y
	}
	ax = m.G13
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_GivenExceptionMatches(m, G, ay)
	a = m.M
	if az == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
y:
	H = Fn1354(m, x)
	a = m.M
	if H == 0 {
		goto b
	}
	c = H
	goto e
z:
	if d == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
g:
	C = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[22])))
	x = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[23])))
	at = *(*int32)(unsafe.Add(a, uint32(x)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, as, x, at)
	a = m.M
	if h == 0 {
		goto x
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < D {
		c = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = D + 1
	c = h
	goto e
h:
	if l2 != 1 {
		goto q
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < B {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = B + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	o = n
	goto g
i:
	w = 0
	an = m.G1
	ao = Fn1453(m, l3, l1+l2<<2, b+64, w, b+60, l2, u, an+43917, w)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ao < w {
		goto z
	}
	if l2 != 0 {
		o = d
		goto g
	}
	if d != 0 {
		o = d
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 43917
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 122704
	ap = m.G10
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, l+122245, b+32)
	a = m.M
	goto a
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < A {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = A + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	goto i
n:
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < af {
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ag
	if ag != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto b
u:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto o
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	s = q
	goto n
r:
	aE = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	aF = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[24])))
	if O == y {
		s = c
		goto n
	}
	i = c
	f = O
	j = y
	P = b + 68
	Q = -2147483647
	goto v
}
func Fn2338(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, ai, b, aj, t, u, z, ak, al, f, n, am, an, ao, o, A int32
	var d, B, ap, v, aq, j, C, p, ar, as, at, D, E, F, au, av int32
	var aw, G, H, c, ax, ay, w, x, I, J, K, L, h, k, N, O int32
	var P, e, Q, R, S, T, q, az, U, aA, V, aB, aC, W, r, X int32
	var aD, Y, aE, Z, aF, aG, aH, aI, aa, ab, ac, ad, ae, g, af, i int32
	var s, ag, ah, l int32
	var aJ int64
	_, _ = ao, at
	y = 0
	ai = m.G0
	b = ai - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	aj = m.G1
	aJ = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aJ
	if l3 == y {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 122704
	ar = m.G10
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, p+122245, b)
	a = m.M
b:
	H = m.G1
	Fn2299(m, H+91787, 14, H+3318)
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
	ag = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ag {
		l = i
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ah
	if ah != 0 {
		l = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	l = i
	goto c
a:
	af = m.G1
	Fn2299(m, af+91787, g, af+3318)
	a = m.M
	i = 0
	goto d
e:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = m.G27
	if ax == ay {
		goto p
	}
	h = 0
	k = c
	N = b + 60
	O = -2147483648
q:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	e = Fn2319(m, k, N, O)
	a = m.M
	if h == P {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Q {
		goto f
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	if R != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
f:
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < S {
		goto j
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	if T != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	q = 15
	if e == 0 {
		g = q
		goto a
	}
	az = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[28])))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aA)+76))
	if V == 0 {
		goto r
	}
	aB = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, d, U, e)
	a = m.M
	W = aB
s:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if W < 0 {
		goto t
	}
	if 1073741823 < r {
		goto k
	}
	X = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	aD = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[29])))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(aE)+76))
	if Z == 0 {
		goto u
	}
	aF = m.G21
	aG = m.T0[Z].(func(*base.Module, int32, int32, int32) int32)(m, d, Y, aF)
	a = m.M
	aa = aG
v:
	if 0 <= aa {
		goto w
	}
	g = 16
	goto a
x:
	F = m.Env.PyErr_Occurred(m)
	a = m.M
	if F == 0 {
		goto l
	}
	au = m.G13
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_GivenExceptionMatches(m, F, av)
	a = m.M
	if aw != 0 {
		goto y
	}
	g = 15
	goto a
z:
	if f == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < D {
		goto b
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
g:
	B = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[26])))
	v = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[27])))
	aq = *(*int32)(unsafe.Add(a, uint32(v)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, ap, v, aq)
	a = m.M
	if j == 0 {
		goto x
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < C {
		c = j
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = C + 1
	c = j
	goto e
h:
	if l2 != 1 {
		goto o
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < A {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = A + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	d = o
	goto g
i:
	ak = m.G1
	al = Fn2339(m, l3, l1+l2<<2, b+56, b+52, l2, t, ak+92332)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if al < 0 {
		goto z
	}
	if l2 != 0 {
		d = f
		goto g
	}
	if f != 0 {
		d = f
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 122704
	am = m.G10
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, n+122245, b+32)
	a = m.M
	goto b
n:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < z {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = z + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	goto i
l:
	G = Fn2340(m, v)
	a = m.M
	if G != 0 {
		c = G
		goto e
	}
	g = 15
	goto a
y:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
p:
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
C:
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
D:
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
	h = x
	k = w
	N = b + 56
	O = 1
	goto q
r:
	aC = m.Env.PyObject_SetAttr(m, d, U, e)
	a = m.M
	W = aC
	goto s
t:
	if 1073741823 < r {
		g = q
		goto a
	}
	ae = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		g = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = q
	goto a
u:
	aH = m.G21
	aI = m.Env.PyObject_SetAttr(m, d, Y, aH)
	a = m.M
	aa = aI
	goto v
w:
	ab = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ac {
		i = ab
		goto d
	}
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(ad))) = ac + 1
	i = ad
	goto d
}
func Fn2643(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, ah, b, E, k, F, r, G, s, H, t, I, u, ai, aj, v int32
	var J, w, K, x, L, l, ak, al, am, y, an, ao, N, O, z, A int32
	var ap, B, C, c, d, aq, ar, as, at, P, f, g, h, au, Q, R int32
	var S, T, e, U, V, W, X, Y, Z, i, n, av, aw, ax, o, aa int32
	var ab, p, ac, ad, q, ae, af, ag, j int32
	var ay, az int64
	_, _ = am, ax
	D = 0
	ah = m.G0
	b = ah - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	E = m.G1
	ay = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = az
	if l3 == D {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto j
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 50297
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 27185
	ak = m.G10
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, l+122245, b)
	a = m.M
c:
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
	Fn2452(m, ag+50288, 189, ag+2445)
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
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aa {
		goto c
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	if ab != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 50297
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 27185
	av = m.G10
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, n+122245, b+32)
	a = m.M
	goto b
r:
	i = d + 2
	goto a
s:
	i = d + 3
	goto a
t:
	i = l2 + A
	goto a
e:
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	g = *(*int32)(unsafe.Add(a, uint32(b)+84))
	h = *(*int32)(unsafe.Add(a, uint32(b)+88))
	au = m.Env.PyObject_SetItem(m, f, g, h)
	a = m.M
	if -1 < au {
		goto u
	}
	Q = m.G1
	Fn2452(m, Q+50288, 191, Q+2445)
	a = m.M
	e = 0
m:
	if f == 0 {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < U {
		goto h
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = V
	if V != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	if g == 0 {
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < W {
		goto i
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	if X != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	if h == 0 {
		j = e
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Y {
		j = e
		goto d
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Z
	if Z != 0 {
		j = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = e
	goto d
n:
	N = 3
	O = l2 & N
	if O == N {
		C = l2
		goto v
	}
	z = b + 80 + l2<<2
	A = 0
w:
	ap = *(*int32)(unsafe.Add(a, uint32(z)))
	if ap == 0 {
		goto t
	}
	B = A + 1
	if O^B != 3 {
		z = z + 4
		A = B
		goto w
	}
	C = l2 + B
v:
	if uint32(l2) < 3 {
		goto e
	}
	c = b + 80 + C<<2
	d = C
x:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if aq == 0 {
		i = d
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if ar != 0 {
		goto y
	}
	i = d + 1
	goto a
o:
	y = 0
	an = m.G1
	ao = Fn2566(m, l3, F, b+64, y, b+80, l2, k, an+50297, y)
	a = m.M
	if ao < y {
		goto b
	}
	goto n
j:
	if l2 != 3 {
		goto q
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	goto e
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < I {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = I + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	u = 0
	ai = m.G1
	aj = Fn2566(m, l3, F, b+64, u, b+80, l2, k, ai+50297, u)
	a = m.M
	if aj < u {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto n
l:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < H {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = H + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	goto k
p:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	goto l
y:
	as = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if as == 0 {
		goto r
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if at == 0 {
		goto s
	}
	P = d + 4
	if P != 3 {
		c = c + 16
		d = P
		goto x
	}
	goto e
u:
	R = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < S {
		e = R
		goto m
	}
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(T))) = S + 1
	e = T
	goto m
}
func Fn3880(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ag, b, A, ah, l, B, s, C, t, D, ai, aj, u, E, v, F int32
	var n, ak, al, am, an, ao, G, w, x, H, ap, I, J, y, g, h int32
	var aq, ar, as, at, K, d, e, c, L, au, av, N, aw, O, ax, ay int32
	var P, o, Q, R, S, T, U, V, W, z, i, X, Y, f, Z, aa int32
	var j, p, az, aA, aB, q, ab, ac, r, ad, ae, af, k int32
	var aC int64
	_, _ = am, aB
	ag = m.G0
	b = ag - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	A = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ah
	aC = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aC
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
	B = l1 + l2<<2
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 27185
	ak = m.G10
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, n+122245, b)
	a = m.M
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ad {
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ae
	if ae != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	af = m.G1
	Fn3766(m, af+90936, 238, af+3044)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ab {
		goto c
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ac
	if ac != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 27185
	az = m.G10
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, p+122245, b+32)
	a = m.M
	goto b
q:
	j = g + 2
	goto a
r:
	j = g + 3
	goto a
e:
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	c = m.Env.PyList_New(m, int32(1))
	a = m.M
	if c == 0 {
		goto s
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = L + 1
t:
	au = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(au))) = d
	av = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[34])))
	aw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aw)+76))
	if O == 0 {
		goto u
	}
	ax = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, e, N, c)
	a = m.M
	P = ax
v:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if P < 0 {
		goto w
	}
	if 1073741823 < o {
		goto k
	}
	Q = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	R = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < S {
		i = R
		goto g
	}
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(T))) = S + 1
	i = T
g:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		f = i
		goto h
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		f = i
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = i
h:
	if d == 0 {
		k = f
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		k = f
		goto d
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		k = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = f
	goto d
l:
	G = (2 - l2) & 3
	if G == 0 {
		y = l2
		goto x
	}
	w = l2
	x = b + 72 + l2<<2
	H = G
y:
	ap = *(*int32)(unsafe.Add(a, uint32(x)))
	if ap == 0 {
		j = w
		goto a
	}
	I = w + 1
	J = H + -1
	if J != 0 {
		w = I
		x = x + 4
		H = J
		goto y
	}
	y = I
x:
	if uint32(l2+1) < 3 {
		goto e
	}
	g = y
	h = b + 72 + y<<2
z:
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	if aq == 0 {
		j = g
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if ar != 0 {
		goto A
	}
	j = g + 1
	goto a
n:
	an = m.G1
	ao = Fn3849(m, l3, B, b+56, b+72, l2, l, an+92332)
	a = m.M
	if ao < 0 {
		goto b
	}
	goto l
i:
	if l2 != 2 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto e
j:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	ai = m.G1
	aj = Fn3849(m, l3, B, b+56, b+72, l2, l, ai+92332)
	a = m.M
	if aj < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto l
o:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto j
A:
	as = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if as == 0 {
		goto q
	}
	at = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if at == 0 {
		goto r
	}
	K = g + 4
	if K != 2 {
		g = K
		h = h + 16
		goto z
	}
	goto e
s:
	W = m.G1
	Fn3766(m, W+90936, 239, W+3044)
	a = m.M
	z = 0
	if e == z {
		f = z
		goto h
	}
	i = z
	goto g
u:
	ay = m.Env.PyObject_SetAttr(m, e, N, c)
	a = m.M
	P = ay
	goto v
w:
	if 1073741823 < o {
		goto m
	}
	U = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	V = m.G1
	Fn3766(m, V+90936, 239, V+3044)
	a = m.M
	i = 0
	goto g
}
func Fn4040(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, b, w, j, e, f, k, g, x, l, y, c, n, o, d, z int32
	var p, q, h, r, A, s, t, B, u, C, D, E, F, i int32
	_ = E
	v = m.G0
	b = v - 32
	m.G0 = b
	w = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if w == 0 {
		i = -1
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j == 0 {
		goto d
	}
	e = l2
	f = l1 + 4
	k = j
	g = 0
e:
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	l = m.Env.PyDict_GetItemRef(m, l0, x, b+28)
	a = m.M
	if l == 0 {
		c = g
		goto f
	}
	if l <= -1 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	c = g + 1
f:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if n == 0 {
		goto g
	}
	o = 4
	if c < l3 {
		e = e + o
		f = f + o
		k = n
		g = c
		goto e
	}
g:
	if l3 <= c {
		i = 0
		goto b
	}
d:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	z = m.Env.PyDict_Next(m, l0, b+28, b+24, d)
	a = m.M
	if z == d {
		goto a
	}
h:
	p = *(*int32)(unsafe.Add(a, uint32(b)+24))
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q == 0 {
		goto i
	}
	h = l1 + 4
	r = q
j:
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if A == p {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if s != 0 {
		h = h + 4
		r = s
		goto j
	}
i:
	t = Fn4039(m, p, l1, l1, b+20)
	a = m.M
	if t == 1 {
		goto c
	}
	if t != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 73355
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, u+122660, b)
	a = m.M
a:
	i = -1
b:
	m.G0 = b + 32
	return i
c:
	F = m.Env.PyDict_Next(m, l0, b+28, b+24, int32(0))
	a = m.M
	if F != 0 {
		goto h
	}
	goto a
	goto a
}
func Fn5153(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ai, b, B, aj, l, C, s, D, t, E, ak, al, u, F, v, G int32
	var n, am, an, ao, ap, aq, H, w, x, I, ar, J, K, y, e, f int32
	var as, at, au, av, L, aw, N, i, g, ax, O, ay, az, c, P, aA int32
	var aB, Q, z, R, S, aC, aD, o, T, A, U, V, W, h, X, Y int32
	var d, Z, aa, ab, ac, j, p, aE, aF, aG, q, ad, ae, r, af, ag int32
	var ah, k int32
	var aH int64
	_, _ = ao, aG
	ai = m.G0
	b = ai - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	B = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj
	aH = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aH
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 63425
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 27185
	am = m.G10
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, n+122245, b)
	a = m.M
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		goto f
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ag
	if ag != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	ah = m.G1
	Fn4944(m, ah+63389, 214, ah+3579)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ad {
		goto c
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ae
	if ae != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 63425
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 27185
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, p+122245, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	aw = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[37])))
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ax = *(*int32)(unsafe.Add(a, uint32(g)+4))
	O = *(*int32)(unsafe.Add(a, uint32(ax)+72))
	if O == 0 {
		goto t
	}
	ay = m.T0[O].(func(*base.Module, int32, int32) int32)(m, g, N)
	a = m.M
	c = ay
u:
	if c == 0 {
		goto v
	}
	P = 0
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[38])))
	Q = m.Env.PySequence_Contains(m, c, aB)
	a = m.M
	if Q < P {
		goto k
	}
	if Q != 1 {
		goto w
	}
	z = m.G22
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if R < 1073741824 {
		A = z
		U = R
		goto l
	}
	h = z
g:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		d = h
		goto h
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		d = h
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = h
h:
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
	if i == 0 {
		k = d
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		k = d
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	k = d
	goto d
n:
	H = (2 - l2) & 3
	if H == 0 {
		y = l2
		goto x
	}
	w = l2
	x = b + 72 + l2<<2
	I = H
y:
	ar = *(*int32)(unsafe.Add(a, uint32(x)))
	if ar == 0 {
		j = w
		goto a
	}
	J = w + 1
	K = I + -1
	if K != 0 {
		w = J
		x = x + 4
		I = K
		goto y
	}
	y = J
x:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = y
	f = b + 72 + y<<2
z:
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	if as == 0 {
		j = e
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if at != 0 {
		goto A
	}
	j = e + 1
	goto a
o:
	ap = m.G1
	aq = Fn5146(m, l3, C, b+56, b+72, l2, l, ap+63425)
	a = m.M
	if aq < 0 {
		goto b
	}
	goto n
i:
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
j:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < E {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = E + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	ak = m.G1
	al = Fn5146(m, l3, C, b+56, b+72, l2, l, ak+63425)
	a = m.M
	if al < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < D {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = D + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto j
A:
	au = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if au == 0 {
		goto r
	}
	av = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if av == 0 {
		goto s
	}
	L = e + 4
	if L != 2 {
		e = L
		f = f + 16
		goto z
	}
	goto e
t:
	az = m.Env.PyObject_GetAttr(m, g, N)
	a = m.M
	c = az
	goto u
k:
	W = m.G1
	Fn4944(m, W+63389, 228, W+3579)
	a = m.M
	h = P
	goto g
v:
	V = m.G1
	Fn4944(m, V+63389, 227, V+3579)
	a = m.M
	d = 0
	goto h
l:
	*(*int32)(unsafe.Add(a, uint32(A))) = U + 1
	h = A
	goto g
w:
	S = m.Env.PySequence_Contains(m, c, i)
	a = m.M
	if S < 0 {
		goto k
	}
	aC = m.G21
	aD = m.G22
	if S == 1 {
		goto F
	}
	o = aC
G:
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741824 <= T {
		h = o
		goto g
	}
	A = o
	U = T
	goto l
F:
	o = aD
	goto G
}
func Fn5265(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, b, E, ak, l, F, v, G, w, H, al, am, x, I, y, J int32
	var n, an, ao, ap, aq, ar, K, z, A, L, as, N, O, B, f, g int32
	var at, au, av, aw, P, c, Q, h, ax, ay, i, j, R, S, C, D int32
	var T, U, d, e, o, p, q, V, W, X, Y, Z, aa, ab, ac, ad int32
	var k, r, az, aA, aB, s, ae, af, t, ag, ah, ai, u int32
	var aC int64
	_, _ = ap, aB
	aj = m.G0
	b = aj - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	aC = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aC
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
		goto n
	case 1:
		goto k
	case 2:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 110591
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 27185
	an = m.G10
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, n+122245, b)
	a = m.M
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ag {
		goto e
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ah
	if ah != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
e:
	ai = m.G1
	Fn4944(m, ai+110524, 772, ai+3579)
	a = m.M
	u = 0
f:
	m.G0 = b + 80
	return u
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ae {
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = af
	if af != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 110591
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 27185
	az = m.G10
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, r+122245, b+32)
	a = m.M
	goto b
q:
	k = f + 2
	goto a
r:
	k = f + 3
	goto a
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Q + 1
s:
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = m.G27
	if ax == ay {
		goto t
	}
	d = 0
	e = c
	o = b + 60
	p = -2147483647
g:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	q = Fn4931(m, e, o, p)
	a = m.M
	if d == 0 {
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto h
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto l
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	if q != 0 {
		goto u
	}
	Z = m.G1
	Fn4944(m, Z+110524, 772, Z+3579)
	a = m.M
u:
	if h == 0 {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aa {
		goto i
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	if ab != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		u = q
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		u = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	u = q
	goto f
m:
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto v
	}
	z = l2
	A = b + 72 + l2<<2
	L = K
w:
	as = *(*int32)(unsafe.Add(a, uint32(A)))
	if as == 0 {
		k = z
		goto a
	}
	N = z + 1
	O = L + -1
	if O != 0 {
		z = N
		A = A + 4
		L = O
		goto w
	}
	B = N
v:
	if uint32(l2+1) < 3 {
		goto d
	}
	f = B
	g = b + 72 + B<<2
x:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if at == 0 {
		k = f
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if au != 0 {
		goto y
	}
	k = f + 1
	goto a
n:
	aq = m.G1
	ar = Fn5146(m, l3, F, b+56, b+72, l2, l, aq+110591)
	a = m.M
	if ar < 0 {
		goto b
	}
	goto m
j:
	if l2 != 2 {
		goto p
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto d
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	al = m.G1
	am = Fn5146(m, l3, F, b+56, b+72, l2, l, al+110591)
	a = m.M
	if am < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto d
	}
	goto m
o:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
y:
	av = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if av == 0 {
		goto q
	}
	aw = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aw == 0 {
		goto r
	}
	P = f + 4
	if P != 2 {
		f = P
		g = g + 16
		goto x
	}
	goto d
t:
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < R {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = R + 1
D:
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = S + 1
E:
	C = 2
	D = b + 56
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		d = j
		e = i
		o = D
		p = C
		goto g
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		d = j
		e = i
		o = D
		p = C
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = j
	e = i
	o = D
	p = C
	goto g
}
func Fn5288(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aD, d, b, aE, aF, aG, aH, aI, f, J, aJ, aK, aL, p, aM, aN int32
	var K, L, q, aO, N, r, O, P, Q, aP, g, x, e, aQ, R, aR int32
	var y, S, z, T, U, A, B, V, h, C, W, X, aS, aT, aU, i int32
	var Y, Z, aa, ab, ac, ad, l, ae, af, s, ag, ah, t, aV, aW, ai int32
	var aX, D, aY, n, aj, ak, aZ, a0, a1, al, c, a2, a3, E, F, am int32
	var an, ao, ap, aq, o, ar, j, a4, as, at, au, av, aw, ax, a5, G int32
	var u, ay, az, k, v, aA, aB, H, a6, aC, w, I int32
	_ = aL
	aD = m.G0
	d = aD - 16
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aE {
	case 0:
		goto t
	case 1:
		goto u
	default:
		I = 0
	}
j:
	m.G0 = d + 16
	return I
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4957(m, l0)
	a = m.M
	I = w
	goto j
a:
	H = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a6 == H {
		w = H
		goto c
	}
	aC = m.G1
	Fn5291(m)
	a = m.M
	Fn4944(m, aC+35496, 1123, aC+3579)
	a = m.M
	w = H
	goto c
k:
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aA {
		goto a
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aB
	if aB != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto a
b:
	if k == 0 {
		goto a
	}
	v = k
	goto k
l:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ae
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
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+87)))
	if aW&16 == 0 {
		goto v
	}
	ai = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[41])))
	D = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[42])))
	aY = *(*int32)(unsafe.Add(a, uint32(D)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aX, D, aY)
	a = m.M
	if n == 0 {
		goto w
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aj {
		c = n
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aj + 1
	c = n
m:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = m.G27
	if a2 == a3 {
		goto x
	}
	aq = d + 12
	o = c
	ar = -2147483647
	j = 0
y:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a4
	as = Fn4931(m, o, aq, ar)
	a = m.M
	if j == 0 {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < at {
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = au
	if au != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
f:
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < av {
		goto n
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aw
	if aw != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	if as != 0 {
		G = as
		goto g
	}
	k = l
	goto b
d:
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		goto o
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Z
	if Z != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		w = aa
		goto c
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	w = ac
	goto c
p:
	W = m.T0[C].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if W != 0 {
		ad = V
		l = h
		ae = W
		af = C
		goto l
	}
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		i = h
		goto d
	}
	aS = m.G18
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = Fn4968(m, X, aT)
	a = m.M
	if aU == 0 {
		k = h
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	i = h
	goto d
h:
	aQ = m.G28
	R = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if x != aQ {
		goto z
	}
	if R <= g {
		i = e
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	y = *(*int32)(unsafe.Add(a, uint32(aR+g<<2)))
	S = *(*int32)(unsafe.Add(a, uint32(y)))
	if S < 1073741824 {
		U = S
		A = y
		goto q
	}
	B = y
r:
	ad = g + 1
	l = e
	ae = B
	af = 0
	goto l
u:
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O
	if l2 == O {
		k = r
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if Q != 0 {
		V = P
		h = r
		C = Q
		goto p
	}
	aP = *(*int32)(unsafe.Add(a, uint32(r)+4))
	g = P
	x = aP
	e = r
	goto h
t:
	aF = m.G5
	if l2 == aF {
		goto A
	}
	if l2 == 0 {
		goto a
	}
	aG = m.G1
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	m.Env.PyErr_SetString(m, aI, aG+36199)
	a = m.M
	goto a
A:
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == 0 {
		J = m.G1
		*(*int32)(unsafe.Add(a, uint32(d))) = J + 115234
		aJ = m.G41
		aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
		aL = m.Env.PyErr_Format(m, aK, J+8717, d)
		a = m.M
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aM = m.G28
	if p == aM {
		goto B
	}
	aN = m.G29
	if p != aN {
		goto C
	}
B:
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		g = K
		x = p
		e = f
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = L + 1
	g = K
	x = p
	e = f
	goto h
C:
	q = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if q == 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(q)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aO)+112))
	if N == 0 {
		v = q
		goto k
	}
	V = -1
	h = q
	C = N
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(A))) = U + 1
	B = A
	goto r
z:
	if R <= g {
		i = e
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(e+g<<2+16)))
	T = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < T {
		B = z
		goto r
	}
	U = T
	A = z
	goto q
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ad
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if u == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ay {
		goto i
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = az
	if az != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	I = G
	goto j
v:
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		G = t
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ax + 1
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	G = a5
	goto g
w:
	ak = m.Env.PyErr_Occurred(m)
	a = m.M
	if ak == 0 {
		goto D
	}
	aZ = m.G13
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_GivenExceptionMatches(m, ak, a0)
	a = m.M
	if a1 == 0 {
		k = l
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
D:
	al = Fn4947(m, D)
	a = m.M
	if al == 0 {
		k = l
		goto b
	}
	c = al
	goto m
x:
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	am = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < am {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = am + 1
E:
	an = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < an {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = an + 1
F:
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
	aq = d + 8
	o = E
	ar = 2
	j = F
	goto y
}
func Fn5290(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aE, c, b, aF, aG, aH, aI, aJ, e, L, aK, aL, aM, q, aN, aO int32
	var N, O, r, aP, P, s, z, Q, R, aQ, f, A, d, aR, S, aS int32
	var B, T, C, U, V, D, E, W, k, F, X, Y, aT, aU, aV, l int32
	var Z, aa, ab, ac, ad, ae, g, af, ag, t, ah, ai, aj, aW, G, aX int32
	var n, ak, al, aY, aZ, a0, am, h, a1, an, ao, ap, a2, i, aq, a3 int32
	var a4, a5, u, ar, a6, a7, a8, as, at, au, av, H, aw, a9, I, v int32
	var ax, ay, o, p, w, x, az, aA, j, aB, aC, J, ba, aD, y, K int32
	_, _ = aM, a5
	aE = m.G0
	c = aE - 32
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aF {
	case 0:
		goto u
	case 1:
		goto v
	default:
		K = 0
	}
k:
	m.G0 = c + 32
	return K
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4957(m, l0)
	a = m.M
	K = y
	goto k
a:
	J = 0
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ba == J {
		y = J
		goto b
	}
	aD = m.G1
	Fn5291(m)
	a = m.M
	Fn4944(m, aD+35496, 1124, aD+3579)
	a = m.M
	y = J
	goto b
c:
	if j == 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aB {
		goto a
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	if aC != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
l:
	az = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < az {
		j = x
		goto c
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aA
	if aA != 0 {
		j = x
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	j = x
	goto c
d:
	if o == 0 {
		j = p
		goto c
	}
	w = o
	x = p
	goto l
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ae
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if v == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ax {
		goto h
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ay
	if ay != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	K = I
	goto k
w:
	H = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aw {
		I = H
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aw + 1
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	I = a9
	goto g
x:
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ar {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ar + 1
y:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = a6
	a7 = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = i
	as = 0
	at = m.Env.PyObject_VectorcallMethod(m, a8, c+24, int32(-2147483646), as)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < au {
		goto m
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = av
	if av != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	if at == 0 {
		o = g
		p = as
		goto d
	}
	I = at
	goto g
e:
	o = u
	p = 0
	goto d
n:
	t = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = af
	if t == 0 {
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ah {
		goto i
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ai
	if ai != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	aj = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[41])))
	G = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[42])))
	aX = *(*int32)(unsafe.Add(a, uint32(G)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aW, G, aX)
	a = m.M
	if n == 0 {
		goto z
	}
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ak {
		h = n
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ak + 1
	h = n
o:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	an = m.Env.PyObject_IsInstance(m, a1, h)
	a = m.M
	if an == -1 {
		o = g
		p = h
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ao {
		goto p
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	if an == 0 {
		goto w
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	i = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	if i != 0 {
		goto x
	}
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aq + 56383
	a3 = m.G11
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, aq+61685, c+16)
	a = m.M
	u = g
	goto e
f:
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Z {
		goto q
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aa
	if aa != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	ab = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ac {
		y = ab
		goto b
	}
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(ad))) = ac + 1
	y = ad
	goto b
r:
	X = m.T0[F].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if X != 0 {
		ae = W
		g = k
		af = X
		ag = F
		goto n
	}
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		l = k
		goto f
	}
	aT = m.G18
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = Fn4968(m, Y, aU)
	a = m.M
	if aV == 0 {
		u = k
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	l = k
	goto f
j:
	aR = m.G28
	S = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if A != aR {
		goto A
	}
	if S <= f {
		l = d
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	B = *(*int32)(unsafe.Add(a, uint32(aS+f<<2)))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if T < 1073741824 {
		V = T
		D = B
		goto s
	}
	E = B
t:
	ae = f + 1
	g = d
	af = E
	ag = 0
	goto n
v:
	s = *(*int32)(unsafe.Add(a, uint32(b)+20))
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	if l2 == z {
		o = s
		p = z
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	R = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if R != 0 {
		W = Q
		k = s
		F = R
		goto r
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	f = Q
	A = aQ
	d = s
	goto j
u:
	aG = m.G5
	if l2 == aG {
		goto B
	}
	if l2 == 0 {
		goto a
	}
	aH = m.G1
	aI = m.G10
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	m.Env.PyErr_SetString(m, aJ, aH+36199)
	a = m.M
	goto a
B:
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e == 0 {
		L = m.G1
		*(*int32)(unsafe.Add(a, uint32(c))) = L + 115234
		aK = m.G41
		aL = *(*int32)(unsafe.Add(a, uint32(aK)))
		aM = m.Env.PyErr_Format(m, aL, L+8717, c)
		a = m.M
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aN = m.G28
	if q == aN {
		goto C
	}
	aO = m.G29
	if q != aO {
		goto D
	}
C:
	N = 0
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		f = N
		A = q
		d = e
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	f = N
	A = q
	d = e
	goto j
D:
	r = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if r == 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(r)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aP)+112))
	if P != 0 {
		W = -1
		k = r
		F = P
		goto r
	}
	w = r
	x = 0
	goto l
s:
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
	E = D
	goto t
A:
	if S <= f {
		l = d
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(d+f<<2+16)))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		E = C
		goto t
	}
	V = U
	D = C
	goto s
z:
	al = m.Env.PyErr_Occurred(m)
	a = m.M
	if al == 0 {
		goto E
	}
	aY = m.G13
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_GivenExceptionMatches(m, al, aZ)
	a = m.M
	if a0 == 0 {
		u = g
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
E:
	am = Fn4947(m, G)
	a = m.M
	if am == 0 {
		u = g
		goto e
	}
	h = am
	goto o
}
func Fn5384(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, ae, b, af, o, p, w, ag, ah, f, j, ai, aj, ak, k, x int32
	var c, y, al, q, am, h, z, l, an, ao, ap, A, B, C, aq, ar int32
	var as, D, d, E, at, r, au, i, F, G, av, aw, ax, H, e, ay int32
	var az, I, J, K, L, N, O, P, Q, R, S, T, aA, aB, U, V int32
	var W, X, Y, Z, aa, ab, s, t, aC, u, n, ac, ad, g int32
	var aD int64
	_, _ = ak, ap
	v = 0
	ae = m.G0
	b = ae - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	af = m.G1
	aD = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
	if l3 == v {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto a
	}
	if o == 0 {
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 23812
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 122704
	an = m.G10
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, l+122245, b)
	a = m.M
a:
	ad = m.G1
	Fn4944(m, ad+23776, 2712, ad+3579)
	a = m.M
	g = 0
b:
	m.G0 = b + 64
	return g
j:
	if 1073741823 < u {
		g = n
		goto b
	}
	ac = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = n
	goto b
f:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	u = aC
	n = t
	goto j
c:
	ab = m.G1
	Fn4944(m, ab+23776, 2715, ab+3579)
	a = m.M
	s = 0
	if c == s {
		g = s
		goto b
	}
	t = s
	goto f
g:
	E = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[41])))
	r = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[46])))
	au = *(*int32)(unsafe.Add(a, uint32(r)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, at, r, au)
	a = m.M
	if i == 0 {
		goto s
	}
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < F {
		e = i
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = F + 1
	e = i
k:
	ay = m.Env.PyObject_IsInstance(m, c, d)
	a = m.M
	if ay != 0 {
		goto t
	}
	az = m.Env.PyObject_IsInstance(m, c, e)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < I {
		goto l
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		goto m
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	if az != 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if N <= 1073741823 {
		goto u
	}
	g = c
	goto b
v:
	C = m.Env.PyErr_Occurred(m)
	a = m.M
	if C == 0 {
		goto w
	}
	aq = m.G13
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_GivenExceptionMatches(m, C, ar)
	a = m.M
	if as == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
w:
	D = Fn4947(m, q)
	a = m.M
	if D == 0 {
		goto c
	}
	d = D
	goto g
x:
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
e:
	y = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[41])))
	q = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[45])))
	am = *(*int32)(unsafe.Add(a, uint32(q)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, al, q, am)
	a = m.M
	if h == 0 {
		goto v
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < z {
		d = h
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = z + 1
	d = h
	goto g
h:
	if l2 != 1 {
		goto r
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
	ag = m.G1
	ah = Fn5146(m, l3, l1+l2<<2, b+56, b+52, l2, o, ag+23812)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ah < 0 {
		goto x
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 23812
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 122704
	ai = m.G10
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, j+122245, b+32)
	a = m.M
	goto a
q:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < w {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = w + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	goto i
n:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto c
s:
	G = m.Env.PyErr_Occurred(m)
	a = m.M
	if G == 0 {
		goto z
	}
	av = m.G13
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_GivenExceptionMatches(m, G, aw)
	a = m.M
	if ax == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
z:
	H = Fn4947(m, r)
	a = m.M
	if H == 0 {
		goto n
	}
	e = H
	goto k
u:
	Y = N + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	u = Y
	n = c
	goto j
d:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = S + 1
A:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	U = m.Env.PyObject_VectorcallMethod(m, aB, b+56, int32(-2147483647), T)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto o
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if U != 0 {
		t = U
		goto f
	}
	X = m.G1
	Fn4944(m, X+23776, 2716, X+3579)
	a = m.M
	t = 0
	goto f
t:
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		goto p
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto d
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto d
}
func Fn5391(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, b, w, ae, i, x, t, y, af, ag, u, ah, ai, aj, ak, j int32
	var al, am, an, ao, ap, aq, k, ar, as, at, l, z, au, av, aw, ax int32
	var ay, n, A, B, o, C, D, E, F, p, v, G, az, H, I, e int32
	var aA, aB, J, K, L, N, c, O, P, aC, f, aD, aE, aF, aG, aH int32
	var q, Q, R, g, S, T, U, V, W, X, d, r, Y, Z, s, aa int32
	var ab, h int32
	var aI, ac int64
	_, _, _, _, _ = ak, an, at, ay, aA
	ad = m.G0
	b = ad - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	w = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ae
	aI = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aI
	if l3 == 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto a
	}
	if i == 0 {
		goto h
	}
	x = l1 + l2<<2
	switch l2 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j + 80506
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j + 122704
	al = m.G10
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, j+122245, b+16)
	a = m.M
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if o == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < C {
		goto e
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = D
	if D != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	E = m.G1
	Fn4944(m, E+80457, 2874, E+3579)
	a = m.M
	h = 0
c:
	m.G0 = b + 112
	return h
o:
	F = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[51])))
	v = *(*int32)(unsafe.Add(a, uint32(b)+104))
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[52])))
	if G < 1 {
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if az != 16 {
		goto i
	}
	H = m.G1
	I = G + -1
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[52]))) = I
	e = *(*int32)(unsafe.Add(a, uint32(H+940308+I<<2)+uint32(_consts[53])))
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(e))) = ac
	aA = m.Env.PyObject_Init(m, e, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
p:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < O {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = O + 1
q:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < P {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = P + 1
r:
	aC = m.G2
	f = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[54])))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[55])))
	aF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[56])))
	aG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[57])))
	aH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[58])))
	q = Fn5289(m, aD, aC+2635, aE, c, aF, aG, aH)
	a = m.M
	if q == 0 {
		g = c
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		d = q
		goto d
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R == 0 {
		W = c
		X = q
		goto j
	}
	d = q
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if r == 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Y {
		goto g
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = Z
	if Z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if s == 0 {
		h = d
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aa {
		h = d
		goto c
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ab
	if ab != 0 {
		h = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	h = d
	goto c
a:
	n = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if n == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < A {
		goto b
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = B
	if B != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
k:
	l = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if l != 0 {
		goto o
	}
	z = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(b)+92))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z + 80506
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = av
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, z+107563, b+48)
	a = m.M
	goto a
l:
	ao = m.G1
	ap = Fn5146(m, l3, x, b+88, b+104, l2, i, ao+80506)
	a = m.M
	if ap < 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aq != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k + 80506
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k + 122704
	ar = m.G10
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, k+122245, b+64)
	a = m.M
	goto a
h:
	if l2 != 1 {
		goto n
	}
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 80506
	ah = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	ai = m.G10
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, u+107563, b)
	a = m.M
	goto a
m:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < y {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = y + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	af = m.G1
	ag = Fn5146(m, l3, x, b+88, b+104, l2, i, af+80506)
	a = m.M
	if ag < 0 {
		goto a
	}
	goto k
j:
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	d = X
	goto d
f:
	S = m.G1
	Fn4944(m, S+80457, 2874, S+3579)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < T {
		d = 0
		goto d
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	V = 0
	if U != 0 {
		d = V
		goto d
	}
	W = g
	X = V
	goto j
i:
	aB = *(*int32)(unsafe.Add(a, uint32(p)+152))
	J = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if J != 0 {
		c = J
		goto p
	}
	K = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < L {
		g = K
		goto f
	}
	N = m.G5
	*(*int32)(unsafe.Add(a, uint32(N))) = L + 1
	g = N
	goto f
}
func Fn5731(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ae, b, y, af, k, z, q, A, r, B, ag, ah, s, C, t, D int32
	var l, ai, aj, ak, al, am, E, u, v, F, an, G, H, w, e, f int32
	var ao, ap, aq, ar, I, d, J, g, K, as, at, c, L, N, O, au int32
	var av, P, Q, x, R, S, T, U, h, V, W, X, Y, i, n, aw int32
	var ax, ay, o, Z, aa, p, ab, ac, ad, j int32
	var az int64
	_, _ = ak, ay
	ae = m.G0
	b = ae - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = af
	az = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
	if l3 == 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto c
	}
	if k == 0 {
		goto h
	}
	z = l1 + l2<<2
	switch l2 {
	case 0:
		goto m
	case 1:
		goto i
	case 2:
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 100298
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 27185
	ai = m.G10
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, l+122245, b)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	ad = m.G1
	Fn5641(m, ad+100183, 45, ad+2561)
	a = m.M
	j = 0
e:
	m.G0 = b + 80
	return j
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Z {
		goto d
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aa
	if aa != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 100298
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 27185
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+122245, b+32)
	a = m.M
	goto c
p:
	i = e + 2
	goto a
q:
	i = e + 3
	goto a
b:
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = J + 1
r:
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	as = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	c = m.Env.PyObject_VectorcallMethod(m, at, b+56, int32(-2147483647), K)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto j
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if c == 0 {
		goto s
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = O + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	P = m.Env.PyObject_VectorcallMethod(m, av, b+56, int32(-2147483646), int32(0))
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto g
	}
	x = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		S = x
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto g
	}
	S = R
u:
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if P != 0 {
		h = P
		goto v
	}
s:
	U = m.G1
	Fn5641(m, U+100183, 46, U+2561)
	a = m.M
	h = 0
v:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto k
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if g == 0 {
		j = h
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < X {
		j = h
		goto e
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Y
	if Y != 0 {
		j = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = h
	goto e
l:
	E = (2 - l2) & 3
	if E == 0 {
		w = l2
		goto w
	}
	u = l2
	v = b + 72 + l2<<2
	F = E
x:
	an = *(*int32)(unsafe.Add(a, uint32(v)))
	if an == 0 {
		i = u
		goto a
	}
	G = u + 1
	H = F + -1
	if H != 0 {
		u = G
		v = v + 4
		F = H
		goto x
	}
	w = G
w:
	if uint32(l2+1) < 3 {
		goto b
	}
	e = w
	f = b + 72 + w<<2
y:
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if ao == 0 {
		i = e
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if ap != 0 {
		goto z
	}
	i = e + 1
	goto a
m:
	al = m.G1
	am = Fn5725(m, l3, z, b+56, b+72, l2, k, al+100298)
	a = m.M
	if am < 0 {
		goto c
	}
	goto l
h:
	if l2 != 2 {
		goto o
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto b
i:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	ag = m.G1
	ah = Fn5725(m, l3, z, b+56, b+72, l2, k, ag+100298)
	a = m.M
	if ah < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto l
n:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < A {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = A + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto i
z:
	aq = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aq == 0 {
		goto p
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if ar == 0 {
		goto q
	}
	I = e + 4
	if I != 2 {
		e = I
		f = f + 16
		goto y
	}
	goto b
	goto b
}
func Fn5942(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, b, s, ag, j, C, t, D, u, E, v, ah, ai, w, aj, ak int32
	var al, am, k, an, ao, ap, x, aq, ar, F, G, y, z, as, H, I int32
	var A, c, d, at, au, av, aw, J, e, f, l, ax, ay, az, g, h int32
	var i, B, K, L, N, O, P, Q, R, S, T, U, aA, aB, aC, aD int32
	var aE, n, V, W, o, X, Y, p, Z, aa, q, ab, ac, ad, r int32
	var ae, aF, aG int64
	_, _, _, _ = am, ap, az, aE
	af = m.G0
	b = af - 144
	m.G0 = b
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ae
	s = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ag
	aF = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aG
	if l3 == 0 {
		goto k
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto k
	}
	C = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto l
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k + 67117
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k + 27185
	an = m.G10
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, k+122245, b+16)
	a = m.M
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if o == 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		goto d
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Y
	if Y != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if p == 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Z {
		goto e
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aa
	if aa != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+140))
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
	Fn5788(m, ad+67078, 397, ad+2753)
	a = m.M
	r = 0
g:
	m.G0 = b + 144
	return r
a:
	n = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if n == 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < V {
		goto c
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = W
	if W != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
m:
	U = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(T)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = U + 67117
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aB
	aC = m.G10
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, U+107563, b+48)
	a = m.M
	goto a
s:
	g = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if g != 0 {
		goto t
	}
	T = b + 96 | 12
	goto m
b:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l + 67117
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l + 27185
	ax = m.G10
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, l+122245, b+64)
	a = m.M
	goto a
u:
	f = d + 3
	goto b
v:
	f = d + 2
	goto b
w:
	f = d + 1
	goto b
h:
	e = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if e != 0 {
		goto s
	}
	T = b + 96 | 8
	goto m
n:
	F = (2 - l2) & 3
	if F == 0 {
		A = l2
		goto x
	}
	G = F
	y = b + 128 + l2<<2
	z = l2
y:
	as = *(*int32)(unsafe.Add(a, uint32(y)))
	if as == 0 {
		f = z
		goto b
	}
	H = z + 1
	I = G + -1
	if I != 0 {
		G = I
		y = y + 4
		z = H
		goto y
	}
	A = H
x:
	if uint32(l2+1) < 3 {
		goto h
	}
	c = b + 128 + A<<2
	d = A
z:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if at == 0 {
		f = d
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if au == 0 {
		goto w
	}
	av = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if av == 0 {
		goto v
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if aw == 0 {
		goto u
	}
	J = d + 4
	if J != 2 {
		c = c + 16
		d = J
		goto z
	}
	goto h
p:
	x = 0
	aq = m.G1
	ar = Fn5889(m, l3, C, b+96, x, b+128, l2, j, aq+67117, x)
	a = m.M
	if ar < x {
		goto a
	}
	goto n
k:
	if l2 != 2 {
		goto r
	}
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 67117
	aj = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj
	ak = m.G10
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, w+107563, b)
	a = m.M
	goto a
l:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = u
	v = 0
	ah = m.G1
	ai = Fn5889(m, l3, C, b+96, v, b+128, l2, j, ah+67117, v)
	a = m.M
	if ai < v {
		goto a
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto n
q:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = t
	goto l
t:
	h = *(*int32)(unsafe.Add(a, uint32(b)+128))
	i = *(*int32)(unsafe.Add(a, uint32(b)+132))
	B = Fn5943(m, h, i, e, g)
	a = m.M
	if h == 0 {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < K {
		goto i
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	if L != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	if i == 0 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		goto j
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	if O != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		goto o
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < R {
		r = B
		goto g
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	if S != 0 {
		r = B
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	r = B
	goto g
}
func Fn5978(m *base.Module) int32 {
	a := m.M
	var J, b, s, c, h, K, L, N, O, P, Q, t, i, R, S, T int32
	var U, V, W, u, j, X, Y, Z, aa, ab, ac, v, f, ad, ae, af int32
	var ag, ah, ai, aj, ak, w, n, al, am, an, ao, ap, x, k, aq, ar int32
	var as, at, au, av, y, l, aw, ax, ay, az, aA, aB, z, o, aC, aD int32
	var aE, aF, aG, A, e, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, B int32
	var g, aR, aS, aT, aU, aV, aW, aX, C, d, aY, aZ, a0, a1, a2, a3 int32
	var a4, a5, a6, a7, a8, D, E, F, q, G, r, H, I, p int32
	J = m.G0
	b = J - 80
	m.G0 = b
	s = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		p = s
		goto b
	}
	h = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = K
	L = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
	N = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N
	O = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[70])))
	P = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[71])))
	Q = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[72])))
	t = Fn5992(m, b+44, b+48, O, P, Q, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[73]))) = t
	if t == 0 {
		goto a
	}
	i = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = R
	S = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S
	T = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = T
	U = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[70])))
	V = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[77])))
	W = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[78])))
	u = Fn5992(m, b+40, b+48, U, V, W, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[79]))) = u
	if u == 0 {
		goto a
	}
	j = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[70])))
	ab = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[82])))
	ac = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[83])))
	v = Fn5992(m, b+36, b+48, aa, ab, ac, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[84]))) = v
	if v == 0 {
		goto a
	}
	f = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[70])))
	aj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[89])))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[90])))
	w = Fn5992(m, b+32, b+48, ai, aj, ak, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[91]))) = w
	if w == 0 {
		goto a
	}
	n = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = al
	am = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = am
	an = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[70])))
	ao = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[93])))
	ap = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[94])))
	x = Fn5992(m, b+28, b+48, an, ao, ap, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[95]))) = x
	if x == 0 {
		goto a
	}
	k = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = as
	at = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[70])))
	au = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[98])))
	av = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[99])))
	y = Fn5992(m, b+24, b+48, at, au, av, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[100]))) = y
	if y == 0 {
		goto a
	}
	l = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[70])))
	aA = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[102])))
	aB = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[103])))
	z = Fn5992(m, b+20, b+48, az, aA, aB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[104]))) = z
	if z == 0 {
		goto a
	}
	o = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[70])))
	aF = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[106])))
	aG = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[107])))
	A = Fn5992(m, b+16, b+48, aE, aF, aG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[108]))) = A
	if A == 0 {
		goto a
	}
	e = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[70])))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[115])))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[116])))
	B = Fn5992(m, b+12, b+48, aO, aP, aQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[117]))) = B
	if B == 0 {
		goto a
	}
	g = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[70])))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[82])))
	aX = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[120])))
	C = Fn5992(m, b+8, b+48, aV, aW, aX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[121]))) = C
	if C == 0 {
		goto a
	}
	d = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[70])))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[123])))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[124])))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a8
	D = Fn5992(m, b+4, b+48, a5, a6, a7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[126]))) = D
	if D == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		p = 0
		goto b
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	q = 0
	if F == q {
		I = q
		goto c
	}
	p = q
b:
	m.G0 = b + 80
	return p
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	p = I
	goto b
a:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		p = s
		goto b
	}
	r = -1
	H = G + r
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		p = r
		goto b
	}
	I = r
	goto c
}
func Fn6704(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, ad, b, D, g, E, q, F, r, G, s, H, t, ae, af, u int32
	var I, v, J, w, K, h, ag, ah, ai, x, aj, ak, L, N, y, z int32
	var al, A, B, c, d, am, an, ao, ap, O, aq, P, ar, i, Q, R int32
	var j, S, T, as, k, U, at, V, au, av, e, l, aw, ax, ay, n int32
	var W, X, o, Y, Z, p, aa, ab, ac, f int32
	var az, aA int64
	_, _ = ai, ay
	C = 0
	ad = m.G0
	b = ad - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	D = m.G1
	az = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
	if l3 == C {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto c
	}
	if g == 0 {
		goto j
	}
	E = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 92794
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 27185
	ag = m.G10
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, h+122245, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if o == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Y {
		goto f
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Z
	if Z != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if p == 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	ac = m.G1
	Fn6592(m, ac+92576, 416, ac+1845)
	a = m.M
	f = 0
e:
	m.G0 = b + 96
	return f
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if n == 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < W {
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	if X != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 92794
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 27185
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, l+122245, b+32)
	a = m.M
	goto c
q:
	e = d + 2
	goto a
r:
	e = d + 3
	goto a
s:
	e = l2 + z
	goto a
b:
	aq = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < P {
		goto t
	}
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(ar))) = P + 1
t:
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if i == 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Q {
		goto h
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = R
	if R != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if j == 0 {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		goto i
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	as = m.G5
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if k == 0 {
		f = as
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	at = m.G5
	if 1073741823 < U {
		f = at
		goto e
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = V
	au = m.G5
	if V != 0 {
		f = au
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	av = m.G5
	f = av
	goto e
m:
	L = 3
	N = l2 & L
	if N == L {
		B = l2
		goto u
	}
	y = b + 80 + l2<<2
	z = 0
v:
	al = *(*int32)(unsafe.Add(a, uint32(y)))
	if al == 0 {
		goto s
	}
	A = z + 1
	if N^A != 3 {
		y = y + 4
		z = A
		goto v
	}
	B = l2 + A
u:
	if uint32(l2) < 3 {
		goto b
	}
	c = b + 80 + B<<2
	d = B
w:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if am == 0 {
		e = d
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if an != 0 {
		goto x
	}
	e = d + 1
	goto a
n:
	x = 0
	aj = m.G1
	ak = Fn6643(m, l3, E, b+64, x, b+80, l2, g, aj+92794, x)
	a = m.M
	if ak < x {
		goto c
	}
	goto m
j:
	if l2 != 3 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < I {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = I + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < H {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = H + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	t = 0
	ae = m.G1
	af = Fn6643(m, l3, E, b+64, t, b+80, l2, g, ae+92794, t)
	a = m.M
	if af < t {
		goto c
	}
	if 2 < uint32(l2) {
		goto b
	}
	goto m
l:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	goto k
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < F {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = F + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	goto l
x:
	ao = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if ao == 0 {
		goto q
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if ap == 0 {
		goto r
	}
	O = d + 4
	if O != 3 {
		c = c + 16
		d = O
		goto w
	}
	goto b
	goto b
}
func Fn7552(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, h, i, j, k, l, n, o, p, q, r, s, t, u, v, w int32
	var x, y, z, A, B, C, D, E, F, G, H, I, J, K, L, N int32
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv int32
	var bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1 int32
	var b2, b3, b4, b5, b6, b7, c, b8, d, b9, ca, e, f, g int32
	b = m.Env.X_PyDict_NewPresized(m, int32(33))
	a = m.M
	if b == 0 {
		goto b
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[129])))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	l = m.Env.PyDict_SetItem(m, b, i, k)
	a = m.M
	if l < 0 {
		goto a
	}
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[130])))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	r = m.Env.PyDict_SetItem(m, b, o, q)
	a = m.M
	if r < 0 {
		goto a
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[131])))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	v = *(*int32)(unsafe.Add(a, uint32(u)+16))
	w = m.Env.PyDict_SetItem(m, b, t, v)
	a = m.M
	if w < 0 {
		goto a
	}
	x = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[132])))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	A = *(*int32)(unsafe.Add(a, uint32(z)+20))
	B = m.Env.PyDict_SetItem(m, b, y, A)
	a = m.M
	if B < 0 {
		goto a
	}
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[133])))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	F = *(*int32)(unsafe.Add(a, uint32(E)+24))
	G = m.Env.PyDict_SetItem(m, b, D, F)
	a = m.M
	if G < 0 {
		goto a
	}
	H = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[134])))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	K = *(*int32)(unsafe.Add(a, uint32(J)+28))
	L = m.Env.PyDict_SetItem(m, b, I, K)
	a = m.M
	if L < 0 {
		goto a
	}
	N = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[135])))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+32))
	R = m.Env.PyDict_SetItem(m, b, O, Q)
	a = m.M
	if R < 0 {
		goto a
	}
	S = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[136])))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	V = *(*int32)(unsafe.Add(a, uint32(U)+36))
	W = m.Env.PyDict_SetItem(m, b, T, V)
	a = m.M
	if W < 0 {
		goto a
	}
	X = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[137])))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+40))
	ab = m.Env.PyDict_SetItem(m, b, Y, aa)
	a = m.M
	if ab < 0 {
		goto a
	}
	ac = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[138])))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+44))
	ag = m.Env.PyDict_SetItem(m, b, ad, af)
	a = m.M
	if ag < 0 {
		goto a
	}
	ah = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[139])))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+48))
	al = m.Env.PyDict_SetItem(m, b, ai, ak)
	a = m.M
	if al < 0 {
		goto a
	}
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[140])))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+52))
	aq = m.Env.PyDict_SetItem(m, b, an, ap)
	a = m.M
	if aq < 0 {
		goto a
	}
	ar = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[141])))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	au = *(*int32)(unsafe.Add(a, uint32(at)+56))
	av = m.Env.PyDict_SetItem(m, b, as, au)
	a = m.M
	if av < 0 {
		goto a
	}
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[142])))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+60))
	aA = m.Env.PyDict_SetItem(m, b, ax, az)
	a = m.M
	if aA < 0 {
		goto a
	}
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[143])))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+64))
	aF = m.Env.PyDict_SetItem(m, b, aC, aE)
	a = m.M
	if aF < 0 {
		goto a
	}
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[144])))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+68))
	aK = m.Env.PyDict_SetItem(m, b, aH, aJ)
	a = m.M
	if aK < 0 {
		goto a
	}
	aL = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[145])))
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+72))
	aP = m.Env.PyDict_SetItem(m, b, aM, aO)
	a = m.M
	if aP < 0 {
		goto a
	}
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[146])))
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+76))
	aU = m.Env.PyDict_SetItem(m, b, aR, aT)
	a = m.M
	if aU < 0 {
		goto a
	}
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[147])))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+80))
	aZ = m.Env.PyDict_SetItem(m, b, aW, aY)
	a = m.M
	if aZ < 0 {
		goto a
	}
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[148])))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+84))
	a4 = m.Env.PyDict_SetItem(m, b, a1, a3)
	a = m.M
	if a4 < 0 {
		goto a
	}
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[149])))
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+88))
	a9 = m.Env.PyDict_SetItem(m, b, a6, a8)
	a = m.M
	if a9 < 0 {
		goto a
	}
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[150])))
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+92))
	be = m.Env.PyDict_SetItem(m, b, bb, bd)
	a = m.M
	if be < 0 {
		goto a
	}
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[151])))
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+96))
	bj = m.Env.PyDict_SetItem(m, b, bg, bi)
	a = m.M
	if bj < 0 {
		goto a
	}
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[152])))
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+100))
	bo = m.Env.PyDict_SetItem(m, b, bl, bn)
	a = m.M
	if bo < 0 {
		goto a
	}
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[153])))
	br = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+104))
	bt = m.Env.PyDict_SetItem(m, b, bq, bs)
	a = m.M
	if bt < 0 {
		goto a
	}
	bu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[154])))
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+108))
	by = m.Env.PyDict_SetItem(m, b, bv, bx)
	a = m.M
	if by < 0 {
		goto a
	}
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[155])))
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+112))
	bD = m.Env.PyDict_SetItem(m, b, bA, bC)
	a = m.M
	if bD < 0 {
		goto a
	}
	bE = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[156])))
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+116))
	bI = m.Env.PyDict_SetItem(m, b, bF, bH)
	a = m.M
	if bI < 0 {
		goto a
	}
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[157])))
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+120))
	bN = m.Env.PyDict_SetItem(m, b, bK, bM)
	a = m.M
	if bN < 0 {
		goto a
	}
	bO = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[158])))
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+124))
	bS = m.Env.PyDict_SetItem(m, b, bP, bR)
	a = m.M
	if bS < 0 {
		goto a
	}
	bT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[159])))
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+128))
	bX = m.Env.PyDict_SetItem(m, b, bU, bW)
	a = m.M
	if bX < 0 {
		goto a
	}
	bY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[160])))
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+132))
	b2 = m.Env.PyDict_SetItem(m, b, bZ, b1)
	a = m.M
	if b2 < 0 {
		goto a
	}
	b3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[161])))
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+136))
	b7 = m.Env.PyDict_SetItem(m, b, b4, b6)
	a = m.M
	if b7 < 0 {
		goto a
	}
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	b8 = m.G5
	d = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < d {
		goto c
	}
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b9))) = d + 1
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ca
	return c
b:
	g = m.G1
	Fn7562(m, g+93165, 1122, g+2283)
	a = m.M
	return 0
a:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
}
func Fn7554(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, h, i, j, k, l, n, o, p, q, r, s, t, u, v, w int32
	var x, y, z, A, B, C, D, E, F, G, H, I, J, K, L, N int32
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv int32
	var bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1 int32
	var b2, b3, b4, b5, b6, b7, c, b8, d, b9, ca, e, f, g int32
	b = m.Env.X_PyDict_NewPresized(m, int32(33))
	a = m.M
	if b == 0 {
		goto b
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[129])))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	l = m.Env.PyDict_SetItem(m, b, i, k)
	a = m.M
	if l < 0 {
		goto a
	}
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[130])))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	r = m.Env.PyDict_SetItem(m, b, o, q)
	a = m.M
	if r < 0 {
		goto a
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[131])))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	v = *(*int32)(unsafe.Add(a, uint32(u)+16))
	w = m.Env.PyDict_SetItem(m, b, t, v)
	a = m.M
	if w < 0 {
		goto a
	}
	x = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[132])))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	A = *(*int32)(unsafe.Add(a, uint32(z)+20))
	B = m.Env.PyDict_SetItem(m, b, y, A)
	a = m.M
	if B < 0 {
		goto a
	}
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[133])))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	F = *(*int32)(unsafe.Add(a, uint32(E)+24))
	G = m.Env.PyDict_SetItem(m, b, D, F)
	a = m.M
	if G < 0 {
		goto a
	}
	H = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[134])))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	K = *(*int32)(unsafe.Add(a, uint32(J)+28))
	L = m.Env.PyDict_SetItem(m, b, I, K)
	a = m.M
	if L < 0 {
		goto a
	}
	N = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[135])))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+32))
	R = m.Env.PyDict_SetItem(m, b, O, Q)
	a = m.M
	if R < 0 {
		goto a
	}
	S = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[136])))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	V = *(*int32)(unsafe.Add(a, uint32(U)+36))
	W = m.Env.PyDict_SetItem(m, b, T, V)
	a = m.M
	if W < 0 {
		goto a
	}
	X = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[137])))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+40))
	ab = m.Env.PyDict_SetItem(m, b, Y, aa)
	a = m.M
	if ab < 0 {
		goto a
	}
	ac = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[138])))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+44))
	ag = m.Env.PyDict_SetItem(m, b, ad, af)
	a = m.M
	if ag < 0 {
		goto a
	}
	ah = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[139])))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+48))
	al = m.Env.PyDict_SetItem(m, b, ai, ak)
	a = m.M
	if al < 0 {
		goto a
	}
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[140])))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+52))
	aq = m.Env.PyDict_SetItem(m, b, an, ap)
	a = m.M
	if aq < 0 {
		goto a
	}
	ar = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[141])))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	au = *(*int32)(unsafe.Add(a, uint32(at)+56))
	av = m.Env.PyDict_SetItem(m, b, as, au)
	a = m.M
	if av < 0 {
		goto a
	}
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[142])))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+60))
	aA = m.Env.PyDict_SetItem(m, b, ax, az)
	a = m.M
	if aA < 0 {
		goto a
	}
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[143])))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+64))
	aF = m.Env.PyDict_SetItem(m, b, aC, aE)
	a = m.M
	if aF < 0 {
		goto a
	}
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[144])))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+68))
	aK = m.Env.PyDict_SetItem(m, b, aH, aJ)
	a = m.M
	if aK < 0 {
		goto a
	}
	aL = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[145])))
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+72))
	aP = m.Env.PyDict_SetItem(m, b, aM, aO)
	a = m.M
	if aP < 0 {
		goto a
	}
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[146])))
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+76))
	aU = m.Env.PyDict_SetItem(m, b, aR, aT)
	a = m.M
	if aU < 0 {
		goto a
	}
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[147])))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+80))
	aZ = m.Env.PyDict_SetItem(m, b, aW, aY)
	a = m.M
	if aZ < 0 {
		goto a
	}
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[148])))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+84))
	a4 = m.Env.PyDict_SetItem(m, b, a1, a3)
	a = m.M
	if a4 < 0 {
		goto a
	}
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[149])))
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+88))
	a9 = m.Env.PyDict_SetItem(m, b, a6, a8)
	a = m.M
	if a9 < 0 {
		goto a
	}
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[150])))
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+92))
	be = m.Env.PyDict_SetItem(m, b, bb, bd)
	a = m.M
	if be < 0 {
		goto a
	}
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[151])))
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+96))
	bj = m.Env.PyDict_SetItem(m, b, bg, bi)
	a = m.M
	if bj < 0 {
		goto a
	}
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[152])))
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+100))
	bo = m.Env.PyDict_SetItem(m, b, bl, bn)
	a = m.M
	if bo < 0 {
		goto a
	}
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[153])))
	br = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+104))
	bt = m.Env.PyDict_SetItem(m, b, bq, bs)
	a = m.M
	if bt < 0 {
		goto a
	}
	bu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[154])))
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+108))
	by = m.Env.PyDict_SetItem(m, b, bv, bx)
	a = m.M
	if by < 0 {
		goto a
	}
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[155])))
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+112))
	bD = m.Env.PyDict_SetItem(m, b, bA, bC)
	a = m.M
	if bD < 0 {
		goto a
	}
	bE = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[156])))
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+116))
	bI = m.Env.PyDict_SetItem(m, b, bF, bH)
	a = m.M
	if bI < 0 {
		goto a
	}
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[157])))
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+120))
	bN = m.Env.PyDict_SetItem(m, b, bK, bM)
	a = m.M
	if bN < 0 {
		goto a
	}
	bO = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[158])))
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+124))
	bS = m.Env.PyDict_SetItem(m, b, bP, bR)
	a = m.M
	if bS < 0 {
		goto a
	}
	bT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[159])))
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+128))
	bX = m.Env.PyDict_SetItem(m, b, bU, bW)
	a = m.M
	if bX < 0 {
		goto a
	}
	bY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[160])))
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+132))
	b2 = m.Env.PyDict_SetItem(m, b, bZ, b1)
	a = m.M
	if b2 < 0 {
		goto a
	}
	b3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[161])))
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+136))
	b7 = m.Env.PyDict_SetItem(m, b, b4, b6)
	a = m.M
	if b7 < 0 {
		goto a
	}
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	b8 = m.G5
	d = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < d {
		goto c
	}
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b9))) = d + 1
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ca
	return c
b:
	g = m.G1
	Fn7562(m, g+93165, 1205, g+2283)
	a = m.M
	return 0
a:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
}
func Fn7923(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, b, E, ak, l, F, v, G, w, H, al, am, x, I, y, J int32
	var n, an, ao, ap, aq, ar, K, z, A, L, as, N, O, B, f, g int32
	var at, au, av, aw, P, c, Q, h, ax, ay, i, j, R, S, C, D int32
	var T, U, d, e, o, p, q, V, W, X, Y, Z, aa, ab, ac, ad int32
	var k, r, az, aA, aB, s, ae, af, t, ag, ah, ai, u int32
	var aC int64
	_, _ = ap, aB
	aj = m.G0
	b = aj - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	aC = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aC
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
		goto n
	case 1:
		goto k
	case 2:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 84641
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 27185
	an = m.G10
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, n+122245, b)
	a = m.M
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ag {
		goto e
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ah
	if ah != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
e:
	ai = m.G1
	Fn7809(m, ai+84566, 223, ai+1441)
	a = m.M
	u = 0
f:
	m.G0 = b + 80
	return u
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ae {
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = af
	if af != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 84641
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 27185
	az = m.G10
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, r+122245, b+32)
	a = m.M
	goto b
q:
	k = f + 2
	goto a
r:
	k = f + 3
	goto a
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Q + 1
s:
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = m.G27
	if ax == ay {
		goto t
	}
	d = 0
	e = c
	o = b + 60
	p = -2147483647
g:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	q = Fn7802(m, e, o, p)
	a = m.M
	if d == 0 {
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto h
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto l
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	if q != 0 {
		goto u
	}
	Z = m.G1
	Fn7809(m, Z+84566, 223, Z+1441)
	a = m.M
u:
	if h == 0 {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aa {
		goto i
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	if ab != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		u = q
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		u = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	u = q
	goto f
m:
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto v
	}
	z = l2
	A = b + 72 + l2<<2
	L = K
w:
	as = *(*int32)(unsafe.Add(a, uint32(A)))
	if as == 0 {
		k = z
		goto a
	}
	N = z + 1
	O = L + -1
	if O != 0 {
		z = N
		A = A + 4
		L = O
		goto w
	}
	B = N
v:
	if uint32(l2+1) < 3 {
		goto d
	}
	f = B
	g = b + 72 + B<<2
x:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if at == 0 {
		k = f
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if au != 0 {
		goto y
	}
	k = f + 1
	goto a
n:
	aq = m.G1
	ar = Fn7913(m, l3, F, b+56, b+72, l2, l, aq+84641)
	a = m.M
	if ar < 0 {
		goto b
	}
	goto m
j:
	if l2 != 2 {
		goto p
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto d
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	al = m.G1
	am = Fn7913(m, l3, F, b+56, b+72, l2, l, al+84641)
	a = m.M
	if am < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto d
	}
	goto m
o:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
y:
	av = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if av == 0 {
		goto q
	}
	aw = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aw == 0 {
		goto r
	}
	P = f + 4
	if P != 2 {
		f = P
		g = g + 16
		goto x
	}
	goto d
t:
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < R {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = R + 1
D:
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = S + 1
E:
	C = 2
	D = b + 56
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		d = j
		e = i
		o = D
		p = C
		goto g
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		d = j
		e = i
		o = D
		p = C
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = j
	e = i
	o = D
	p = C
	goto g
}
func Fn7958(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, b, E, ak, l, F, v, G, w, H, al, am, x, I, y, J int32
	var n, an, ao, ap, aq, ar, K, z, A, L, as, N, O, B, f, g int32
	var at, au, av, aw, P, c, Q, h, ax, ay, i, j, R, S, C, D int32
	var T, U, d, e, o, p, q, V, W, X, Y, Z, aa, ab, ac, ad int32
	var k, r, az, aA, aB, s, ae, af, t, ag, ah, ai, u int32
	var aC int64
	_, _ = ap, aB
	aj = m.G0
	b = aj - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	aC = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aC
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
		goto n
	case 1:
		goto k
	case 2:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 113259
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 27185
	an = m.G10
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, n+122245, b)
	a = m.M
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ag {
		goto e
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ah
	if ah != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
e:
	ai = m.G1
	Fn7809(m, ai+113188, 815, ai+1441)
	a = m.M
	u = 0
f:
	m.G0 = b + 80
	return u
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ae {
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = af
	if af != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 113259
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 27185
	az = m.G10
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, r+122245, b+32)
	a = m.M
	goto b
q:
	k = f + 2
	goto a
r:
	k = f + 3
	goto a
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Q + 1
s:
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = m.G27
	if ax == ay {
		goto t
	}
	d = 0
	e = c
	o = b + 60
	p = -2147483647
g:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	q = Fn7802(m, e, o, p)
	a = m.M
	if d == 0 {
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto h
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto l
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	if q != 0 {
		goto u
	}
	Z = m.G1
	Fn7809(m, Z+113188, 815, Z+1441)
	a = m.M
u:
	if h == 0 {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aa {
		goto i
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	if ab != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		u = q
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		u = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	u = q
	goto f
m:
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto v
	}
	z = l2
	A = b + 72 + l2<<2
	L = K
w:
	as = *(*int32)(unsafe.Add(a, uint32(A)))
	if as == 0 {
		k = z
		goto a
	}
	N = z + 1
	O = L + -1
	if O != 0 {
		z = N
		A = A + 4
		L = O
		goto w
	}
	B = N
v:
	if uint32(l2+1) < 3 {
		goto d
	}
	f = B
	g = b + 72 + B<<2
x:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if at == 0 {
		k = f
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if au != 0 {
		goto y
	}
	k = f + 1
	goto a
n:
	aq = m.G1
	ar = Fn7913(m, l3, F, b+56, b+72, l2, l, aq+113259)
	a = m.M
	if ar < 0 {
		goto b
	}
	goto m
j:
	if l2 != 2 {
		goto p
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto d
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	al = m.G1
	am = Fn7913(m, l3, F, b+56, b+72, l2, l, al+113259)
	a = m.M
	if am < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto d
	}
	goto m
o:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
y:
	av = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if av == 0 {
		goto q
	}
	aw = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aw == 0 {
		goto r
	}
	P = f + 4
	if P != 2 {
		f = P
		g = g + 16
		goto x
	}
	goto d
t:
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < R {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = R + 1
D:
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = S + 1
E:
	C = 2
	D = b + 56
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		d = j
		e = i
		o = D
		p = C
		goto g
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		d = j
		e = i
		o = D
		p = C
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = j
	e = i
	o = D
	p = C
	goto g
}
func Fn7962(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, b, E, ak, l, F, v, G, w, H, al, am, x, I, y, J int32
	var n, an, ao, ap, aq, ar, K, z, A, L, as, N, O, B, f, g int32
	var at, au, av, aw, P, c, Q, h, ax, ay, i, j, R, S, C, D int32
	var T, U, d, e, o, p, q, V, W, X, Y, Z, aa, ab, ac, ad int32
	var k, r, az, aA, aB, s, ae, af, t, ag, ah, ai, u int32
	var aC int64
	_, _ = ap, aB
	aj = m.G0
	b = aj - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	aC = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aC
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
		goto n
	case 1:
		goto k
	case 2:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 111362
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 27185
	an = m.G10
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, n+122245, b)
	a = m.M
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ag {
		goto e
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ah
	if ah != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
e:
	ai = m.G1
	Fn7809(m, ai+111287, 851, ai+1441)
	a = m.M
	u = 0
f:
	m.G0 = b + 80
	return u
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ae {
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = af
	if af != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 111362
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 27185
	az = m.G10
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, r+122245, b+32)
	a = m.M
	goto b
q:
	k = f + 2
	goto a
r:
	k = f + 3
	goto a
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Q + 1
s:
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = m.G27
	if ax == ay {
		goto t
	}
	d = 0
	e = c
	o = b + 60
	p = -2147483647
g:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	q = Fn7802(m, e, o, p)
	a = m.M
	if d == 0 {
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto h
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto l
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	if q != 0 {
		goto u
	}
	Z = m.G1
	Fn7809(m, Z+111287, 851, Z+1441)
	a = m.M
u:
	if h == 0 {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aa {
		goto i
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	if ab != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		u = q
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		u = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	u = q
	goto f
m:
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto v
	}
	z = l2
	A = b + 72 + l2<<2
	L = K
w:
	as = *(*int32)(unsafe.Add(a, uint32(A)))
	if as == 0 {
		k = z
		goto a
	}
	N = z + 1
	O = L + -1
	if O != 0 {
		z = N
		A = A + 4
		L = O
		goto w
	}
	B = N
v:
	if uint32(l2+1) < 3 {
		goto d
	}
	f = B
	g = b + 72 + B<<2
x:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if at == 0 {
		k = f
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if au != 0 {
		goto y
	}
	k = f + 1
	goto a
n:
	aq = m.G1
	ar = Fn7913(m, l3, F, b+56, b+72, l2, l, aq+111362)
	a = m.M
	if ar < 0 {
		goto b
	}
	goto m
j:
	if l2 != 2 {
		goto p
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto d
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	al = m.G1
	am = Fn7913(m, l3, F, b+56, b+72, l2, l, al+111362)
	a = m.M
	if am < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto d
	}
	goto m
o:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
y:
	av = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if av == 0 {
		goto q
	}
	aw = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aw == 0 {
		goto r
	}
	P = f + 4
	if P != 2 {
		f = P
		g = g + 16
		goto x
	}
	goto d
t:
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < R {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = R + 1
D:
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = S + 1
E:
	C = 2
	D = b + 56
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		d = j
		e = i
		o = D
		p = C
		goto g
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		d = j
		e = i
		o = D
		p = C
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = j
	e = i
	o = D
	p = C
	goto g
}
func Fn7965(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, b, E, ak, l, F, v, G, w, H, al, am, x, I, y, J int32
	var n, an, ao, ap, aq, ar, K, z, A, L, as, N, O, B, f, g int32
	var at, au, av, aw, P, c, Q, h, ax, ay, i, j, R, S, C, D int32
	var T, U, d, e, o, p, q, V, W, X, Y, Z, aa, ab, ac, ad int32
	var k, r, az, aA, aB, s, ae, af, t, ag, ah, ai, u int32
	var aC int64
	_, _ = ap, aB
	aj = m.G0
	b = aj - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	aC = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aC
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
		goto n
	case 1:
		goto k
	case 2:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 110393
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 27185
	an = m.G10
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, n+122245, b)
	a = m.M
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ag {
		goto e
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ah
	if ah != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
e:
	ai = m.G1
	Fn7809(m, ai+110322, 918, ai+1441)
	a = m.M
	u = 0
f:
	m.G0 = b + 80
	return u
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ae {
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = af
	if af != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 110393
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 27185
	az = m.G10
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, r+122245, b+32)
	a = m.M
	goto b
q:
	k = f + 2
	goto a
r:
	k = f + 3
	goto a
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Q + 1
s:
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = m.G27
	if ax == ay {
		goto t
	}
	d = 0
	e = c
	o = b + 60
	p = -2147483647
g:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	q = Fn7802(m, e, o, p)
	a = m.M
	if d == 0 {
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto h
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto l
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	if q != 0 {
		goto u
	}
	Z = m.G1
	Fn7809(m, Z+110322, 918, Z+1441)
	a = m.M
u:
	if h == 0 {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aa {
		goto i
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	if ab != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		u = q
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		u = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	u = q
	goto f
m:
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto v
	}
	z = l2
	A = b + 72 + l2<<2
	L = K
w:
	as = *(*int32)(unsafe.Add(a, uint32(A)))
	if as == 0 {
		k = z
		goto a
	}
	N = z + 1
	O = L + -1
	if O != 0 {
		z = N
		A = A + 4
		L = O
		goto w
	}
	B = N
v:
	if uint32(l2+1) < 3 {
		goto d
	}
	f = B
	g = b + 72 + B<<2
x:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if at == 0 {
		k = f
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if au != 0 {
		goto y
	}
	k = f + 1
	goto a
n:
	aq = m.G1
	ar = Fn7913(m, l3, F, b+56, b+72, l2, l, aq+110393)
	a = m.M
	if ar < 0 {
		goto b
	}
	goto m
j:
	if l2 != 2 {
		goto p
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto d
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	al = m.G1
	am = Fn7913(m, l3, F, b+56, b+72, l2, l, al+110393)
	a = m.M
	if am < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto d
	}
	goto m
o:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
y:
	av = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if av == 0 {
		goto q
	}
	aw = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aw == 0 {
		goto r
	}
	P = f + 4
	if P != 2 {
		f = P
		g = g + 16
		goto x
	}
	goto d
t:
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < R {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = R + 1
D:
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = S + 1
E:
	C = 2
	D = b + 56
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		d = j
		e = i
		o = D
		p = C
		goto g
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		d = j
		e = i
		o = D
		p = C
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = j
	e = i
	o = D
	p = C
	goto g
}
func Fn8154(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, b, y, ad, k, z, q, A, r, B, ae, af, s, C, t, D int32
	var l, ag, ah, ai, aj, ak, E, u, v, F, al, G, H, w, d, e int32
	var am, an, ao, ap, I, aq, J, f, g, ar, K, as, at, c, L, au int32
	var av, N, O, x, P, Q, R, S, h, T, U, V, W, i, n, aw int32
	var ax, ay, o, X, Y, p, Z, aa, ab, j int32
	var az int64
	_, _ = ai, ay
	ac = m.G0
	b = ac - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	y = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	az = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = az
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
	z = l1 + l2<<2
	switch l2 {
	case 0:
		goto l
	case 1:
		goto i
	case 2:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 56634
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 27185
	ag = m.G10
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, l+122245, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if p == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Z {
		goto f
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aa
	if aa != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	ab = m.G1
	Fn8000(m, ab+56591, 194, ab+3548)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if o == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Y
	if Y != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 56634
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 27185
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+122245, b+32)
	a = m.M
	goto b
o:
	i = d + 2
	goto a
p:
	i = d + 3
	goto a
e:
	aq = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[166])))
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	g = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ar = *(*int32)(unsafe.Add(a, uint32(g)+4))
	K = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if K == 0 {
		goto q
	}
	as = m.T0[K].(func(*base.Module, int32, int32) int32)(m, g, J)
	a = m.M
	c = as
r:
	if c == 0 {
		goto s
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	N = m.Env.PyObject_VectorcallMethod(m, av, b+64, int32(-2147483645), int32(0))
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto g
	}
	x = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		Q = x
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto g
	}
	Q = P
u:
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if N != 0 {
		h = N
		goto v
	}
s:
	S = m.G1
	Fn8000(m, S+56591, 195, S+3548)
	a = m.M
	h = 0
v:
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
	if f == 0 {
		j = h
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		j = h
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	if W != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = h
	goto d
k:
	E = (2 - l2) & 3
	if E == 0 {
		w = l2
		goto w
	}
	u = l2
	v = b + 56 + l2<<2
	F = E
x:
	al = *(*int32)(unsafe.Add(a, uint32(v)))
	if al == 0 {
		i = u
		goto a
	}
	G = u + 1
	H = F + -1
	if H != 0 {
		u = G
		v = v + 4
		F = H
		goto x
	}
	w = G
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = w
	e = b + 56 + w<<2
y:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if am == 0 {
		i = d
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if an != 0 {
		goto z
	}
	i = d + 1
	goto a
l:
	aj = m.G1
	ak = Fn8137(m, l3, z, b+64, b+56, l2, k, aj+56634)
	a = m.M
	if ak < 0 {
		goto b
	}
	goto k
h:
	if l2 != 2 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	goto e
i:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	ae = m.G1
	af = Fn8137(m, l3, z, b+64, b+56, l2, k, ae+56634)
	a = m.M
	if af < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto k
m:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < A {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = A + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	goto i
z:
	ao = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ao == 0 {
		goto o
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ap == 0 {
		goto p
	}
	I = d + 4
	if I != 2 {
		d = I
		e = e + 16
		goto y
	}
	goto e
q:
	at = m.Env.PyObject_GetAttr(m, g, J)
	a = m.M
	c = at
	goto r
}
func Fn8155(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, b, y, ad, k, z, q, A, r, B, ae, af, s, C, t, D int32
	var l, ag, ah, ai, aj, ak, E, u, v, F, al, G, H, w, d, e int32
	var am, an, ao, ap, I, aq, J, f, g, ar, K, as, at, c, L, au int32
	var av, N, O, x, P, Q, R, S, h, T, U, V, W, i, n, aw int32
	var ax, ay, o, X, Y, p, Z, aa, ab, j int32
	var az int64
	_, _ = ai, ay
	ac = m.G0
	b = ac - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	y = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	az = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = az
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
	z = l1 + l2<<2
	switch l2 {
	case 0:
		goto l
	case 1:
		goto i
	case 2:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 56692
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 27185
	ag = m.G10
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, l+122245, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if p == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Z {
		goto f
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aa
	if aa != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	ab = m.G1
	Fn8000(m, ab+56649, 197, ab+3548)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if o == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Y
	if Y != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 56692
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 27185
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+122245, b+32)
	a = m.M
	goto b
o:
	i = d + 2
	goto a
p:
	i = d + 3
	goto a
e:
	aq = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[168])))
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	g = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ar = *(*int32)(unsafe.Add(a, uint32(g)+4))
	K = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if K == 0 {
		goto q
	}
	as = m.T0[K].(func(*base.Module, int32, int32) int32)(m, g, J)
	a = m.M
	c = as
r:
	if c == 0 {
		goto s
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	N = m.Env.PyObject_VectorcallMethod(m, av, b+64, int32(-2147483645), int32(0))
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto g
	}
	x = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		Q = x
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto g
	}
	Q = P
u:
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if N != 0 {
		h = N
		goto v
	}
s:
	S = m.G1
	Fn8000(m, S+56649, 198, S+3548)
	a = m.M
	h = 0
v:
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
	if f == 0 {
		j = h
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		j = h
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	if W != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = h
	goto d
k:
	E = (2 - l2) & 3
	if E == 0 {
		w = l2
		goto w
	}
	u = l2
	v = b + 56 + l2<<2
	F = E
x:
	al = *(*int32)(unsafe.Add(a, uint32(v)))
	if al == 0 {
		i = u
		goto a
	}
	G = u + 1
	H = F + -1
	if H != 0 {
		u = G
		v = v + 4
		F = H
		goto x
	}
	w = G
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = w
	e = b + 56 + w<<2
y:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if am == 0 {
		i = d
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if an != 0 {
		goto z
	}
	i = d + 1
	goto a
l:
	aj = m.G1
	ak = Fn8137(m, l3, z, b+64, b+56, l2, k, aj+56692)
	a = m.M
	if ak < 0 {
		goto b
	}
	goto k
h:
	if l2 != 2 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	goto e
i:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	ae = m.G1
	af = Fn8137(m, l3, z, b+64, b+56, l2, k, ae+56692)
	a = m.M
	if af < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto k
m:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < A {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = A + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	goto i
z:
	ao = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ao == 0 {
		goto o
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ap == 0 {
		goto p
	}
	I = d + 4
	if I != 2 {
		d = I
		e = e + 16
		goto y
	}
	goto e
q:
	at = m.Env.PyObject_GetAttr(m, g, J)
	a = m.M
	c = at
	goto r
}
func Fn8248(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, b, x, ae, i, y, q, z, r, A, af, ag, s, B, t, C int32
	var j, ah, ai, aj, ak, al, D, u, v, E, am, F, G, w, d, e int32
	var an, ao, ap, aq, H, f, c, I, J, ar, as, K, at, au, av, g int32
	var aw, ax, L, N, O, P, Q, R, S, T, k, U, V, W, X, h int32
	var l, ay, az, aA, n, Y, Z, o, aa, ab, ac, p int32
	var aB int64
	_, _ = aj, aA
	ad = m.G0
	b = ad - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	x = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	aB = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	if l3 == 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto b
	}
	if i == 0 {
		goto h
	}
	y = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto i
	case 2:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 76967
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 27185
	ah = m.G10
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, j+122245, b)
	a = m.M
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aa {
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	if ab != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	ac = m.G1
	Fn8000(m, ac+76927, 1273, ac+3548)
	a = m.M
	p = 0
g:
	m.G0 = b + 80
	return p
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Y {
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Z
	if Z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 76967
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 27185
	ay = m.G10
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, l+122245, b+32)
	a = m.M
	goto b
q:
	h = d + 2
	goto a
r:
	h = d + 3
	goto a
d:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 1
s:
	J = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ar = m.G9
	as = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[171])))
	if J == ar {
		goto t
	}
	at = m.G33
	if J != at {
		goto u
	}
t:
	au = Fn8158(m, f, K)
	a = m.M
	g = au
v:
	if g == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	L = m.Env.PyObject_VectorcallMethod(m, ax, b+56, int32(-2147483646), int32(0))
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto j
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto k
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	if L == 0 {
		goto e
	}
	k = L
x:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto l
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		p = k
		goto g
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		p = k
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	p = k
	goto g
m:
	D = (2 - l2) & 3
	if D == 0 {
		w = l2
		goto y
	}
	u = l2
	v = b + 72 + l2<<2
	E = D
z:
	am = *(*int32)(unsafe.Add(a, uint32(v)))
	if am == 0 {
		h = u
		goto a
	}
	F = u + 1
	G = E + -1
	if G != 0 {
		u = F
		v = v + 4
		E = G
		goto z
	}
	w = F
y:
	if uint32(l2+1) < 3 {
		goto d
	}
	d = w
	e = b + 72 + w<<2
A:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if an == 0 {
		h = d
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ao != 0 {
		goto B
	}
	h = d + 1
	goto a
n:
	ak = m.G1
	al = Fn8137(m, l3, y, b+56, b+72, l2, i, ak+76967)
	a = m.M
	if al < 0 {
		goto b
	}
	goto m
h:
	if l2 != 2 {
		goto p
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto d
i:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	af = m.G1
	ag = Fn8137(m, l3, y, b+56, b+72, l2, i, af+76967)
	a = m.M
	if ag < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto d
	}
	goto m
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto i
B:
	ap = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ap == 0 {
		goto q
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aq == 0 {
		goto r
	}
	H = d + 4
	if H != 2 {
		d = H
		e = e + 16
		goto A
	}
	goto d
u:
	av = m.Env.PyObject_GetItem(m, f, K)
	a = m.M
	g = av
	goto v
e:
	T = m.G1
	Fn8000(m, T+76927, 1282, T+3548)
	a = m.M
	k = 0
	goto x
w:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
}
func Fn8266(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, b, x, ae, i, y, q, z, r, A, af, ag, s, B, t, C int32
	var j, ah, ai, aj, ak, al, D, u, v, E, am, F, G, w, d, e int32
	var an, ao, ap, aq, H, f, c, I, J, ar, as, K, at, au, av, g int32
	var aw, ax, L, N, O, P, Q, R, S, T, k, U, V, W, X, h int32
	var l, ay, az, aA, n, Y, Z, o, aa, ab, ac, p int32
	var aB int64
	_, _ = aj, aA
	ad = m.G0
	b = ad - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	x = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	aB = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	if l3 == 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto b
	}
	if i == 0 {
		goto h
	}
	y = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto i
	case 2:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 78891
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 27185
	ah = m.G10
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, j+122245, b)
	a = m.M
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aa {
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	if ab != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	ac = m.G1
	Fn8000(m, ac+78851, 1589, ac+3548)
	a = m.M
	p = 0
g:
	m.G0 = b + 80
	return p
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Y {
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Z
	if Z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 78891
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 27185
	ay = m.G10
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, l+122245, b+32)
	a = m.M
	goto b
q:
	h = d + 2
	goto a
r:
	h = d + 3
	goto a
d:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 1
s:
	J = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ar = m.G9
	as = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[173])))
	if J == ar {
		goto t
	}
	at = m.G33
	if J != at {
		goto u
	}
t:
	au = Fn8158(m, f, K)
	a = m.M
	g = au
v:
	if g == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	L = m.Env.PyObject_VectorcallMethod(m, ax, b+56, int32(-2147483646), int32(0))
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto j
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto k
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	if L == 0 {
		goto e
	}
	k = L
x:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto l
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		p = k
		goto g
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		p = k
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	p = k
	goto g
m:
	D = (2 - l2) & 3
	if D == 0 {
		w = l2
		goto y
	}
	u = l2
	v = b + 72 + l2<<2
	E = D
z:
	am = *(*int32)(unsafe.Add(a, uint32(v)))
	if am == 0 {
		h = u
		goto a
	}
	F = u + 1
	G = E + -1
	if G != 0 {
		u = F
		v = v + 4
		E = G
		goto z
	}
	w = F
y:
	if uint32(l2+1) < 3 {
		goto d
	}
	d = w
	e = b + 72 + w<<2
A:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if an == 0 {
		h = d
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ao != 0 {
		goto B
	}
	h = d + 1
	goto a
n:
	ak = m.G1
	al = Fn8137(m, l3, y, b+56, b+72, l2, i, ak+78891)
	a = m.M
	if al < 0 {
		goto b
	}
	goto m
h:
	if l2 != 2 {
		goto p
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto d
i:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	af = m.G1
	ag = Fn8137(m, l3, y, b+56, b+72, l2, i, af+78891)
	a = m.M
	if ag < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto d
	}
	goto m
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto i
B:
	ap = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ap == 0 {
		goto q
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aq == 0 {
		goto r
	}
	H = d + 4
	if H != 2 {
		d = H
		e = e + 16
		goto A
	}
	goto d
u:
	av = m.Env.PyObject_GetItem(m, f, K)
	a = m.M
	g = av
	goto v
e:
	T = m.G1
	Fn8000(m, T+78851, 1602, T+3548)
	a = m.M
	k = 0
	goto x
w:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
}
func Fn8272(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, b, x, ae, i, y, q, z, r, A, af, ag, s, B, t, C int32
	var j, ah, ai, aj, ak, al, D, u, v, E, am, F, G, w, d, e int32
	var an, ao, ap, aq, H, f, c, I, J, ar, as, K, at, au, av, g int32
	var aw, ax, L, N, O, P, Q, R, S, T, k, U, V, W, X, h int32
	var l, ay, az, aA, n, Y, Z, o, aa, ab, ac, p int32
	var aB int64
	_, _ = aj, aA
	ad = m.G0
	b = ad - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	x = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	aB = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	if l3 == 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto b
	}
	if i == 0 {
		goto h
	}
	y = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto i
	case 2:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 83001
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 27185
	ah = m.G10
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, j+122245, b)
	a = m.M
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aa {
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	if ab != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	ac = m.G1
	Fn8000(m, ac+82961, 1710, ac+3548)
	a = m.M
	p = 0
g:
	m.G0 = b + 80
	return p
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Y {
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Z
	if Z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 83001
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 27185
	ay = m.G10
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, l+122245, b+32)
	a = m.M
	goto b
q:
	h = d + 2
	goto a
r:
	h = d + 3
	goto a
d:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 1
s:
	J = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ar = m.G9
	as = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[171])))
	if J == ar {
		goto t
	}
	at = m.G33
	if J != at {
		goto u
	}
t:
	au = Fn8158(m, f, K)
	a = m.M
	g = au
v:
	if g == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	L = m.Env.PyObject_VectorcallMethod(m, ax, b+56, int32(-2147483646), int32(0))
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto j
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto k
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	if L == 0 {
		goto e
	}
	k = L
x:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto l
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		p = k
		goto g
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		p = k
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	p = k
	goto g
m:
	D = (2 - l2) & 3
	if D == 0 {
		w = l2
		goto y
	}
	u = l2
	v = b + 72 + l2<<2
	E = D
z:
	am = *(*int32)(unsafe.Add(a, uint32(v)))
	if am == 0 {
		h = u
		goto a
	}
	F = u + 1
	G = E + -1
	if G != 0 {
		u = F
		v = v + 4
		E = G
		goto z
	}
	w = F
y:
	if uint32(l2+1) < 3 {
		goto d
	}
	d = w
	e = b + 72 + w<<2
A:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if an == 0 {
		h = d
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ao != 0 {
		goto B
	}
	h = d + 1
	goto a
n:
	ak = m.G1
	al = Fn8137(m, l3, y, b+56, b+72, l2, i, ak+83001)
	a = m.M
	if al < 0 {
		goto b
	}
	goto m
h:
	if l2 != 2 {
		goto p
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto d
i:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	af = m.G1
	ag = Fn8137(m, l3, y, b+56, b+72, l2, i, af+83001)
	a = m.M
	if ag < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto d
	}
	goto m
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto i
B:
	ap = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ap == 0 {
		goto q
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aq == 0 {
		goto r
	}
	H = d + 4
	if H != 2 {
		d = H
		e = e + 16
		goto A
	}
	goto d
u:
	av = m.Env.PyObject_GetItem(m, f, K)
	a = m.M
	g = av
	goto v
e:
	T = m.G1
	Fn8000(m, T+82961, 1719, T+3548)
	a = m.M
	k = 0
	goto x
w:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
}
func Fn8273(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, b, x, ae, i, y, q, z, r, A, af, ag, s, B, t, C int32
	var j, ah, ai, aj, ak, al, D, u, v, E, am, F, G, w, d, e int32
	var an, ao, ap, aq, H, f, c, I, J, ar, as, K, at, au, av, g int32
	var aw, ax, L, N, O, P, Q, R, S, T, k, U, V, W, X, h int32
	var l, ay, az, aA, n, Y, Z, o, aa, ab, ac, p int32
	var aB int64
	_, _ = aj, aA
	ad = m.G0
	b = ad - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	x = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	aB = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	if l3 == 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto b
	}
	if i == 0 {
		goto h
	}
	y = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto i
	case 2:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 83065
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 27185
	ah = m.G10
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, j+122245, b)
	a = m.M
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aa {
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	if ab != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	ac = m.G1
	Fn8000(m, ac+83025, 1721, ac+3548)
	a = m.M
	p = 0
g:
	m.G0 = b + 80
	return p
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Y {
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Z
	if Z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 83065
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 27185
	ay = m.G10
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, l+122245, b+32)
	a = m.M
	goto b
q:
	h = d + 2
	goto a
r:
	h = d + 3
	goto a
d:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 1
s:
	J = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ar = m.G9
	as = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[171])))
	if J == ar {
		goto t
	}
	at = m.G33
	if J != at {
		goto u
	}
t:
	au = Fn8158(m, f, K)
	a = m.M
	g = au
v:
	if g == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	L = m.Env.PyObject_VectorcallMethod(m, ax, b+56, int32(-2147483646), int32(0))
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto j
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto k
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	if L == 0 {
		goto e
	}
	k = L
x:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto l
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		p = k
		goto g
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		p = k
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	p = k
	goto g
m:
	D = (2 - l2) & 3
	if D == 0 {
		w = l2
		goto y
	}
	u = l2
	v = b + 72 + l2<<2
	E = D
z:
	am = *(*int32)(unsafe.Add(a, uint32(v)))
	if am == 0 {
		h = u
		goto a
	}
	F = u + 1
	G = E + -1
	if G != 0 {
		u = F
		v = v + 4
		E = G
		goto z
	}
	w = F
y:
	if uint32(l2+1) < 3 {
		goto d
	}
	d = w
	e = b + 72 + w<<2
A:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if an == 0 {
		h = d
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ao != 0 {
		goto B
	}
	h = d + 1
	goto a
n:
	ak = m.G1
	al = Fn8137(m, l3, y, b+56, b+72, l2, i, ak+83065)
	a = m.M
	if al < 0 {
		goto b
	}
	goto m
h:
	if l2 != 2 {
		goto p
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto d
i:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	af = m.G1
	ag = Fn8137(m, l3, y, b+56, b+72, l2, i, af+83065)
	a = m.M
	if ag < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto d
	}
	goto m
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto i
B:
	ap = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ap == 0 {
		goto q
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aq == 0 {
		goto r
	}
	H = d + 4
	if H != 2 {
		d = H
		e = e + 16
		goto A
	}
	goto d
u:
	av = m.Env.PyObject_GetItem(m, f, K)
	a = m.M
	g = av
	goto v
e:
	T = m.G1
	Fn8000(m, T+83025, 1730, T+3548)
	a = m.M
	k = 0
	goto x
w:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
}
func Fn8274(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, b, x, ae, i, y, q, z, r, A, af, ag, s, B, t, C int32
	var j, ah, ai, aj, ak, al, D, u, v, E, am, F, G, w, d, e int32
	var an, ao, ap, aq, H, f, c, I, J, ar, as, K, at, au, av, g int32
	var aw, ax, L, N, O, P, Q, R, S, T, k, U, V, W, X, h int32
	var l, ay, az, aA, n, Y, Z, o, aa, ab, ac, p int32
	var aB int64
	_, _ = aj, aA
	ad = m.G0
	b = ad - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	x = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	aB = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	if l3 == 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto b
	}
	if i == 0 {
		goto h
	}
	y = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto i
	case 2:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 83278
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 27185
	ah = m.G10
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, j+122245, b)
	a = m.M
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aa {
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	if ab != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	ac = m.G1
	Fn8000(m, ac+83238, 1732, ac+3548)
	a = m.M
	p = 0
g:
	m.G0 = b + 80
	return p
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Y {
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Z
	if Z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 83278
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 27185
	ay = m.G10
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, l+122245, b+32)
	a = m.M
	goto b
q:
	h = d + 2
	goto a
r:
	h = d + 3
	goto a
d:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 1
s:
	J = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ar = m.G9
	as = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[171])))
	if J == ar {
		goto t
	}
	at = m.G33
	if J != at {
		goto u
	}
t:
	au = Fn8158(m, f, K)
	a = m.M
	g = au
v:
	if g == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	L = m.Env.PyObject_VectorcallMethod(m, ax, b+56, int32(-2147483646), int32(0))
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto j
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto k
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	if L == 0 {
		goto e
	}
	k = L
x:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto l
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		p = k
		goto g
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		p = k
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	p = k
	goto g
m:
	D = (2 - l2) & 3
	if D == 0 {
		w = l2
		goto y
	}
	u = l2
	v = b + 72 + l2<<2
	E = D
z:
	am = *(*int32)(unsafe.Add(a, uint32(v)))
	if am == 0 {
		h = u
		goto a
	}
	F = u + 1
	G = E + -1
	if G != 0 {
		u = F
		v = v + 4
		E = G
		goto z
	}
	w = F
y:
	if uint32(l2+1) < 3 {
		goto d
	}
	d = w
	e = b + 72 + w<<2
A:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if an == 0 {
		h = d
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ao != 0 {
		goto B
	}
	h = d + 1
	goto a
n:
	ak = m.G1
	al = Fn8137(m, l3, y, b+56, b+72, l2, i, ak+83278)
	a = m.M
	if al < 0 {
		goto b
	}
	goto m
h:
	if l2 != 2 {
		goto p
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto d
i:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	af = m.G1
	ag = Fn8137(m, l3, y, b+56, b+72, l2, i, af+83278)
	a = m.M
	if ag < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto d
	}
	goto m
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto i
B:
	ap = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ap == 0 {
		goto q
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aq == 0 {
		goto r
	}
	H = d + 4
	if H != 2 {
		d = H
		e = e + 16
		goto A
	}
	goto d
u:
	av = m.Env.PyObject_GetItem(m, f, K)
	a = m.M
	g = av
	goto v
e:
	T = m.G1
	Fn8000(m, T+83238, 1741, T+3548)
	a = m.M
	k = 0
	goto x
w:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
}
func Fn8275(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, b, x, ae, i, y, q, z, r, A, af, ag, s, B, t, C int32
	var j, ah, ai, aj, ak, al, D, u, v, E, am, F, G, w, d, e int32
	var an, ao, ap, aq, H, f, c, I, J, ar, as, K, at, au, av, g int32
	var aw, ax, L, N, O, P, Q, R, S, T, k, U, V, W, X, h int32
	var l, ay, az, aA, n, Y, Z, o, aa, ab, ac, p int32
	var aB int64
	_, _ = aj, aA
	ad = m.G0
	b = ad - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	x = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	aB = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	if l3 == 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto b
	}
	if i == 0 {
		goto h
	}
	y = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto i
	case 2:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 83715
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 27185
	ah = m.G10
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, j+122245, b)
	a = m.M
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aa {
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	if ab != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	ac = m.G1
	Fn8000(m, ac+83675, 1743, ac+3548)
	a = m.M
	p = 0
g:
	m.G0 = b + 80
	return p
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Y {
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Z
	if Z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 83715
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 27185
	ay = m.G10
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, l+122245, b+32)
	a = m.M
	goto b
q:
	h = d + 2
	goto a
r:
	h = d + 3
	goto a
d:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 1
s:
	J = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ar = m.G9
	as = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[174])))
	if J == ar {
		goto t
	}
	at = m.G33
	if J != at {
		goto u
	}
t:
	au = Fn8158(m, f, K)
	a = m.M
	g = au
v:
	if g == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	L = m.Env.PyObject_VectorcallMethod(m, ax, b+56, int32(-2147483646), int32(0))
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto j
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto k
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	if L == 0 {
		goto e
	}
	k = L
x:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto l
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		p = k
		goto g
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		p = k
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	p = k
	goto g
m:
	D = (2 - l2) & 3
	if D == 0 {
		w = l2
		goto y
	}
	u = l2
	v = b + 72 + l2<<2
	E = D
z:
	am = *(*int32)(unsafe.Add(a, uint32(v)))
	if am == 0 {
		h = u
		goto a
	}
	F = u + 1
	G = E + -1
	if G != 0 {
		u = F
		v = v + 4
		E = G
		goto z
	}
	w = F
y:
	if uint32(l2+1) < 3 {
		goto d
	}
	d = w
	e = b + 72 + w<<2
A:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if an == 0 {
		h = d
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ao != 0 {
		goto B
	}
	h = d + 1
	goto a
n:
	ak = m.G1
	al = Fn8137(m, l3, y, b+56, b+72, l2, i, ak+83715)
	a = m.M
	if al < 0 {
		goto b
	}
	goto m
h:
	if l2 != 2 {
		goto p
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto d
i:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	af = m.G1
	ag = Fn8137(m, l3, y, b+56, b+72, l2, i, af+83715)
	a = m.M
	if ag < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto d
	}
	goto m
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto i
B:
	ap = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ap == 0 {
		goto q
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aq == 0 {
		goto r
	}
	H = d + 4
	if H != 2 {
		d = H
		e = e + 16
		goto A
	}
	goto d
u:
	av = m.Env.PyObject_GetItem(m, f, K)
	a = m.M
	g = av
	goto v
e:
	T = m.G1
	Fn8000(m, T+83675, 1752, T+3548)
	a = m.M
	k = 0
	goto x
w:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
}
func Fn8284(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, b, x, ae, i, y, q, z, r, A, af, ag, s, B, t, C int32
	var j, ah, ai, aj, ak, al, D, u, v, E, am, F, G, w, d, e int32
	var an, ao, ap, aq, H, f, c, I, J, ar, as, K, at, au, av, g int32
	var aw, ax, L, N, O, P, Q, R, S, T, k, U, V, W, X, h int32
	var l, ay, az, aA, n, Y, Z, o, aa, ab, ac, p int32
	var aB int64
	_, _ = aj, aA
	ad = m.G0
	b = ad - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	x = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	aB = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	if l3 == 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto b
	}
	if i == 0 {
		goto h
	}
	y = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto i
	case 2:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 83422
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 27185
	ah = m.G10
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, j+122245, b)
	a = m.M
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aa {
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	if ab != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	ac = m.G1
	Fn8000(m, ac+83382, 1993, ac+3548)
	a = m.M
	p = 0
g:
	m.G0 = b + 80
	return p
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Y {
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Z
	if Z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 83422
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 27185
	ay = m.G10
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, l+122245, b+32)
	a = m.M
	goto b
q:
	h = d + 2
	goto a
r:
	h = d + 3
	goto a
d:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 1
s:
	J = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ar = m.G9
	as = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[171])))
	if J == ar {
		goto t
	}
	at = m.G33
	if J != at {
		goto u
	}
t:
	au = Fn8158(m, f, K)
	a = m.M
	g = au
v:
	if g == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	L = m.Env.PyObject_VectorcallMethod(m, ax, b+56, int32(-2147483646), int32(0))
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto j
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto k
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	if L == 0 {
		goto e
	}
	k = L
x:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto l
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		p = k
		goto g
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		p = k
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	p = k
	goto g
m:
	D = (2 - l2) & 3
	if D == 0 {
		w = l2
		goto y
	}
	u = l2
	v = b + 72 + l2<<2
	E = D
z:
	am = *(*int32)(unsafe.Add(a, uint32(v)))
	if am == 0 {
		h = u
		goto a
	}
	F = u + 1
	G = E + -1
	if G != 0 {
		u = F
		v = v + 4
		E = G
		goto z
	}
	w = F
y:
	if uint32(l2+1) < 3 {
		goto d
	}
	d = w
	e = b + 72 + w<<2
A:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if an == 0 {
		h = d
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ao != 0 {
		goto B
	}
	h = d + 1
	goto a
n:
	ak = m.G1
	al = Fn8137(m, l3, y, b+56, b+72, l2, i, ak+83422)
	a = m.M
	if al < 0 {
		goto b
	}
	goto m
h:
	if l2 != 2 {
		goto p
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto d
i:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	af = m.G1
	ag = Fn8137(m, l3, y, b+56, b+72, l2, i, af+83422)
	a = m.M
	if ag < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto d
	}
	goto m
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto i
B:
	ap = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ap == 0 {
		goto q
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aq == 0 {
		goto r
	}
	H = d + 4
	if H != 2 {
		d = H
		e = e + 16
		goto A
	}
	goto d
u:
	av = m.Env.PyObject_GetItem(m, f, K)
	a = m.M
	g = av
	goto v
e:
	T = m.G1
	Fn8000(m, T+83382, 2002, T+3548)
	a = m.M
	k = 0
	goto x
w:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
}
func Fn8291(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, b, x, ae, i, y, q, z, r, A, af, ag, s, B, t, C int32
	var j, ah, ai, aj, ak, al, D, u, v, E, am, F, G, w, d, e int32
	var an, ao, ap, aq, H, f, c, I, J, ar, as, K, at, au, av, g int32
	var aw, ax, L, N, O, P, Q, R, S, T, k, U, V, W, X, h int32
	var l, ay, az, aA, n, Y, Z, o, aa, ab, ac, p int32
	var aB int64
	_, _ = aj, aA
	ad = m.G0
	b = ad - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	x = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	aB = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	if l3 == 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto b
	}
	if i == 0 {
		goto h
	}
	y = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto i
	case 2:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 79547
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 27185
	ah = m.G10
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, j+122245, b)
	a = m.M
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aa {
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	if ab != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	ac = m.G1
	Fn8000(m, ac+79507, 2216, ac+3548)
	a = m.M
	p = 0
g:
	m.G0 = b + 80
	return p
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Y {
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Z
	if Z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 79547
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 27185
	ay = m.G10
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, l+122245, b+32)
	a = m.M
	goto b
q:
	h = d + 2
	goto a
r:
	h = d + 3
	goto a
d:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 1
s:
	J = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ar = m.G9
	as = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[175])))
	if J == ar {
		goto t
	}
	at = m.G33
	if J != at {
		goto u
	}
t:
	au = Fn8158(m, f, K)
	a = m.M
	g = au
v:
	if g == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	L = m.Env.PyObject_VectorcallMethod(m, ax, b+56, int32(-2147483646), int32(0))
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto j
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto k
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	if L == 0 {
		goto e
	}
	k = L
x:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto l
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		p = k
		goto g
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		p = k
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	p = k
	goto g
m:
	D = (2 - l2) & 3
	if D == 0 {
		w = l2
		goto y
	}
	u = l2
	v = b + 72 + l2<<2
	E = D
z:
	am = *(*int32)(unsafe.Add(a, uint32(v)))
	if am == 0 {
		h = u
		goto a
	}
	F = u + 1
	G = E + -1
	if G != 0 {
		u = F
		v = v + 4
		E = G
		goto z
	}
	w = F
y:
	if uint32(l2+1) < 3 {
		goto d
	}
	d = w
	e = b + 72 + w<<2
A:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if an == 0 {
		h = d
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ao != 0 {
		goto B
	}
	h = d + 1
	goto a
n:
	ak = m.G1
	al = Fn8137(m, l3, y, b+56, b+72, l2, i, ak+79547)
	a = m.M
	if al < 0 {
		goto b
	}
	goto m
h:
	if l2 != 2 {
		goto p
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto d
i:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	af = m.G1
	ag = Fn8137(m, l3, y, b+56, b+72, l2, i, af+79547)
	a = m.M
	if ag < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto d
	}
	goto m
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto i
B:
	ap = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ap == 0 {
		goto q
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aq == 0 {
		goto r
	}
	H = d + 4
	if H != 2 {
		d = H
		e = e + 16
		goto A
	}
	goto d
u:
	av = m.Env.PyObject_GetItem(m, f, K)
	a = m.M
	g = av
	goto v
e:
	T = m.G1
	Fn8000(m, T+79507, 2225, T+3548)
	a = m.M
	k = 0
	goto x
w:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
}
func Fn8292(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, b, x, ae, i, y, q, z, r, A, af, ag, s, B, t, C int32
	var j, ah, ai, aj, ak, al, D, u, v, E, am, F, G, w, d, e int32
	var an, ao, ap, aq, H, f, c, I, J, ar, as, K, at, au, av, g int32
	var aw, ax, L, N, O, P, Q, R, S, T, k, U, V, W, X, h int32
	var l, ay, az, aA, n, Y, Z, o, aa, ab, ac, p int32
	var aB int64
	_, _ = aj, aA
	ad = m.G0
	b = ad - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	x = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	aB = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	if l3 == 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto b
	}
	if i == 0 {
		goto h
	}
	y = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto i
	case 2:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 76785
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 27185
	ah = m.G10
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, j+122245, b)
	a = m.M
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aa {
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	if ab != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	ac = m.G1
	Fn8000(m, ac+76745, 2227, ac+3548)
	a = m.M
	p = 0
g:
	m.G0 = b + 80
	return p
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Y {
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Z
	if Z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 76785
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 27185
	ay = m.G10
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, l+122245, b+32)
	a = m.M
	goto b
q:
	h = d + 2
	goto a
r:
	h = d + 3
	goto a
d:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 1
s:
	J = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ar = m.G9
	as = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[171])))
	if J == ar {
		goto t
	}
	at = m.G33
	if J != at {
		goto u
	}
t:
	au = Fn8158(m, f, K)
	a = m.M
	g = au
v:
	if g == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	L = m.Env.PyObject_VectorcallMethod(m, ax, b+56, int32(-2147483646), int32(0))
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto j
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto k
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	if L == 0 {
		goto e
	}
	k = L
x:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto l
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		p = k
		goto g
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		p = k
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	p = k
	goto g
m:
	D = (2 - l2) & 3
	if D == 0 {
		w = l2
		goto y
	}
	u = l2
	v = b + 72 + l2<<2
	E = D
z:
	am = *(*int32)(unsafe.Add(a, uint32(v)))
	if am == 0 {
		h = u
		goto a
	}
	F = u + 1
	G = E + -1
	if G != 0 {
		u = F
		v = v + 4
		E = G
		goto z
	}
	w = F
y:
	if uint32(l2+1) < 3 {
		goto d
	}
	d = w
	e = b + 72 + w<<2
A:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if an == 0 {
		h = d
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ao != 0 {
		goto B
	}
	h = d + 1
	goto a
n:
	ak = m.G1
	al = Fn8137(m, l3, y, b+56, b+72, l2, i, ak+76785)
	a = m.M
	if al < 0 {
		goto b
	}
	goto m
h:
	if l2 != 2 {
		goto p
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto d
i:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	af = m.G1
	ag = Fn8137(m, l3, y, b+56, b+72, l2, i, af+76785)
	a = m.M
	if ag < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto d
	}
	goto m
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto i
B:
	ap = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ap == 0 {
		goto q
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aq == 0 {
		goto r
	}
	H = d + 4
	if H != 2 {
		d = H
		e = e + 16
		goto A
	}
	goto d
u:
	av = m.Env.PyObject_GetItem(m, f, K)
	a = m.M
	g = av
	goto v
e:
	T = m.G1
	Fn8000(m, T+76745, 2236, T+3548)
	a = m.M
	k = 0
	goto x
w:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
}
func Fn8478(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, b, x, ae, j, y, q, z, r, A, af, ag, s, B, t, C int32
	var k, ah, ai, aj, ak, al, D, u, v, E, am, F, G, w, d, e int32
	var an, ao, ap, aq, H, c, I, ar, J, as, K, at, au, f, av, aw int32
	var L, N, O, P, Q, R, S, T, g, U, V, l, W, X, h, n int32
	var ax, ay, az, o, Y, Z, p, aa, ab, ac, i int32
	var aA int64
	_, _ = aj, az
	ad = m.G0
	b = ad - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	x = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	aA = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aA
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
	y = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto i
	case 2:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 85054
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 27185
	ah = m.G10
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, k+122245, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	ac = m.G1
	Fn8389(m, ac+84981, 269, ac+1881)
	a = m.M
	i = 0
d:
	m.G0 = b + 80
	return i
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Y {
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Z
	if Z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 85054
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 27185
	ax = m.G10
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, n+122245, b+32)
	a = m.M
	goto b
q:
	h = d + 2
	goto a
r:
	h = d + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 1
s:
	ar = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[178])))
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	K = *(*int32)(unsafe.Add(a, uint32(as)+72))
	if K == 0 {
		goto t
	}
	at = m.T0[K].(func(*base.Module, int32, int32) int32)(m, c, J)
	a = m.M
	f = at
u:
	if f == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	av = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	L = m.Env.PyObject_VectorcallMethod(m, aw, b+56, int32(-2147483646), int32(0))
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto j
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto k
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	if L == 0 {
		goto f
	}
	g = L
w:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto l
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l == 0 {
		i = g
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < W {
		i = g
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	if X != 0 {
		i = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	i = g
	goto d
m:
	D = (2 - l2) & 3
	if D == 0 {
		w = l2
		goto x
	}
	u = l2
	v = b + 72 + l2<<2
	E = D
y:
	am = *(*int32)(unsafe.Add(a, uint32(v)))
	if am == 0 {
		h = u
		goto a
	}
	F = u + 1
	G = E + -1
	if G != 0 {
		u = F
		v = v + 4
		E = G
		goto y
	}
	w = F
x:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = w
	e = b + 72 + w<<2
z:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if an == 0 {
		h = d
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ao != 0 {
		goto A
	}
	h = d + 1
	goto a
n:
	ak = m.G1
	al = Fn8446(m, l3, y, b+56, b+72, l2, j, ak+85054)
	a = m.M
	if al < 0 {
		goto b
	}
	goto m
h:
	if l2 != 2 {
		goto p
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto e
i:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	af = m.G1
	ag = Fn8446(m, l3, y, b+56, b+72, l2, j, af+85054)
	a = m.M
	if ag < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto m
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto i
A:
	ap = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ap == 0 {
		goto q
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aq == 0 {
		goto r
	}
	H = d + 4
	if H != 2 {
		d = H
		e = e + 16
		goto z
	}
	goto e
t:
	au = m.Env.PyObject_GetAttr(m, c, J)
	a = m.M
	f = au
	goto u
f:
	T = m.G1
	Fn8389(m, T+84981, 270, T+1881)
	a = m.M
	g = 0
	goto w
v:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto f
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
}
func Fn8523(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, b, x, ae, j, y, q, z, r, A, af, ag, s, B, t, C int32
	var k, ah, ai, aj, ak, al, D, u, v, E, am, F, G, w, d, e int32
	var an, ao, ap, aq, H, c, I, ar, J, as, K, at, au, f, av, aw int32
	var L, N, O, P, Q, R, S, T, g, U, V, l, W, X, h, n int32
	var ax, ay, az, o, Y, Z, p, aa, ab, ac, i int32
	var aA int64
	_, _ = aj, az
	ad = m.G0
	b = ad - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	x = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	aA = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aA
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
	y = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto i
	case 2:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 85054
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 27185
	ah = m.G10
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, k+122245, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	ac = m.G1
	Fn8389(m, ac+84932, 471, ac+1881)
	a = m.M
	i = 0
d:
	m.G0 = b + 80
	return i
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Y {
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Z
	if Z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 85054
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 27185
	ax = m.G10
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, n+122245, b+32)
	a = m.M
	goto b
q:
	h = d + 2
	goto a
r:
	h = d + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 1
s:
	ar = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[178])))
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	K = *(*int32)(unsafe.Add(a, uint32(as)+72))
	if K == 0 {
		goto t
	}
	at = m.T0[K].(func(*base.Module, int32, int32) int32)(m, c, J)
	a = m.M
	f = at
u:
	if f == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	av = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	L = m.Env.PyObject_VectorcallMethod(m, aw, b+56, int32(-2147483646), int32(0))
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto j
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto k
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	if L == 0 {
		goto f
	}
	g = L
w:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto l
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l == 0 {
		i = g
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < W {
		i = g
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	if X != 0 {
		i = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	i = g
	goto d
m:
	D = (2 - l2) & 3
	if D == 0 {
		w = l2
		goto x
	}
	u = l2
	v = b + 72 + l2<<2
	E = D
y:
	am = *(*int32)(unsafe.Add(a, uint32(v)))
	if am == 0 {
		h = u
		goto a
	}
	F = u + 1
	G = E + -1
	if G != 0 {
		u = F
		v = v + 4
		E = G
		goto y
	}
	w = F
x:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = w
	e = b + 72 + w<<2
z:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if an == 0 {
		h = d
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ao != 0 {
		goto A
	}
	h = d + 1
	goto a
n:
	ak = m.G1
	al = Fn8446(m, l3, y, b+56, b+72, l2, j, ak+85054)
	a = m.M
	if al < 0 {
		goto b
	}
	goto m
h:
	if l2 != 2 {
		goto p
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto e
i:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	af = m.G1
	ag = Fn8446(m, l3, y, b+56, b+72, l2, j, af+85054)
	a = m.M
	if ag < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto m
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto i
A:
	ap = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ap == 0 {
		goto q
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aq == 0 {
		goto r
	}
	H = d + 4
	if H != 2 {
		d = H
		e = e + 16
		goto z
	}
	goto e
t:
	au = m.Env.PyObject_GetAttr(m, c, J)
	a = m.M
	f = au
	goto u
f:
	T = m.G1
	Fn8389(m, T+84932, 472, T+1881)
	a = m.M
	g = 0
	goto w
v:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto f
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
}
func Fn8527(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, b, c, I, i, j, o, J, K, L, N, p, O, P, Q, R int32
	var q, S, T, U, V, r, W, X, Y, Z, s, aa, ab, ac, ad, t int32
	var ae, af, ag, ah, u, ai, aj, ak, al, v, am, an, ao, ap, aq, k int32
	var ar, as, at, au, e, av, aw, ax, ay, w, az, l, f, x, y, aA int32
	var z, g, aB, aC, aD, A, B, aE, aF, aG, aH, aI, n, h, C, D int32
	var E, F, G int32
	var d, aJ, aK, aL, aM, aN int64
	_, _, _, _ = au, ax, aD, aI
	H = m.G0
	b = H - 192
	m.G0 = b
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	c = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = I
	aJ = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aN
	if l3 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto a
	}
	if i == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e + 68643
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e + 122704
	av = m.G10
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, e+122245, b+16)
	a = m.M
a:
	n = 0
i:
	h = *(*int32)(unsafe.Add(a, uint32(b+144+n)))
	if h == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < C {
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	if D != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
b:
	E = n + 4
	if E != 40 {
		n = E
		goto i
	}
	F = m.G1
	Fn8389(m, F+68574, 485, F+1881)
	a = m.M
	G = 0
j:
	m.G0 = b + 192
	return G
f:
	B = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(A)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B + 68643
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aF
	aG = m.G10
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, B+107563, b+80)
	a = m.M
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g + 68643
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g + 122704
	aB = m.G10
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, g+122245, b+48)
	a = m.M
	goto a
l:
	ay = m.G5
	w = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741824 <= w {
		goto m
	}
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(az))) = w + 1
m:
	l = 0
n:
	f = *(*int32)(unsafe.Add(a, uint32(b+144+l)))
	if f == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < x {
		goto c
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	if y != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	aA = m.G5
	z = l + 4
	if z != 40 {
		l = z
		goto n
	}
	G = aA
	goto j
d:
	if l2 != 1 {
		goto h
	}
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 68643
	ar = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar
	as = m.G10
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, k+107563, b)
	a = m.M
	goto a
e:
	J = m.G1
	K = Fn8446(m, l3, l1+l2<<2, b+96, b+144, l2, i, J+68643)
	a = m.M
	if K < 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if L != 0 {
		goto o
	}
	N = m.G5
	p = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < p {
		goto p
	}
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(O))) = p + 1
p:
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = P
o:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if Q != 0 {
		goto q
	}
	R = m.G5
	q = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < q {
		goto r
	}
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(S))) = q + 1
r:
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = T
q:
	U = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if U != 0 {
		goto s
	}
	V = m.G5
	r = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < r {
		goto t
	}
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(W))) = r + 1
t:
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = X
s:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if Y != 0 {
		goto u
	}
	Z = m.G5
	s = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < s {
		goto v
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = s + 1
v:
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ab
u:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if ac != 0 {
		goto w
	}
	ad = m.G5
	t = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < t {
		goto x
	}
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae))) = t + 1
x:
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = af
w:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if ag != 0 {
		goto y
	}
	ah = m.G5
	u = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < u {
		goto z
	}
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(ai))) = u + 1
z:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aj
y:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if ak != 0 {
		goto A
	}
	al = m.G5
	v = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < v {
		goto B
	}
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(am))) = v + 1
B:
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = an
A:
	if l2 != 0 {
		goto C
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ao == 0 {
		goto k
	}
C:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if ap != 0 {
		goto D
	}
	A = b + 96 | 4
	goto f
g:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < o {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = o + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = j
	goto e
D:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aq != 0 {
		goto l
	}
	A = b + 96 | 8
	goto f
}
func Fn8528(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, b, c, I, i, j, o, J, K, L, N, p, O, P, Q, R int32
	var q, S, T, U, V, r, W, X, Y, Z, s, aa, ab, ac, ad, t int32
	var ae, af, ag, ah, u, ai, aj, ak, al, v, am, an, ao, ap, aq, k int32
	var ar, as, at, au, e, av, aw, ax, ay, w, az, l, f, x, y, aA int32
	var z, g, aB, aC, aD, A, B, aE, aF, aG, aH, aI, n, h, C, D int32
	var E, F, G int32
	var d, aJ, aK, aL, aM, aN int64
	_, _, _, _ = au, ax, aD, aI
	H = m.G0
	b = H - 192
	m.G0 = b
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	c = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = I
	aJ = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[188])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[189])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[190])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aN
	if l3 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto a
	}
	if i == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e + 68643
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e + 122704
	av = m.G10
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, e+122245, b+16)
	a = m.M
a:
	n = 0
i:
	h = *(*int32)(unsafe.Add(a, uint32(b+144+n)))
	if h == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < C {
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	if D != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
b:
	E = n + 4
	if E != 40 {
		n = E
		goto i
	}
	F = m.G1
	Fn8389(m, F+68574, 500, F+1881)
	a = m.M
	G = 0
j:
	m.G0 = b + 192
	return G
f:
	B = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(A)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B + 68643
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aF
	aG = m.G10
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, B+107563, b+80)
	a = m.M
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g + 68643
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g + 122704
	aB = m.G10
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, g+122245, b+48)
	a = m.M
	goto a
l:
	ay = m.G5
	w = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741824 <= w {
		goto m
	}
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(az))) = w + 1
m:
	l = 0
n:
	f = *(*int32)(unsafe.Add(a, uint32(b+144+l)))
	if f == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < x {
		goto c
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	if y != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	aA = m.G5
	z = l + 4
	if z != 40 {
		l = z
		goto n
	}
	G = aA
	goto j
d:
	if l2 != 1 {
		goto h
	}
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 68643
	ar = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar
	as = m.G10
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, k+107563, b)
	a = m.M
	goto a
e:
	J = m.G1
	K = Fn8446(m, l3, l1+l2<<2, b+96, b+144, l2, i, J+68643)
	a = m.M
	if K < 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if L != 0 {
		goto o
	}
	N = m.G5
	p = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < p {
		goto p
	}
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(O))) = p + 1
p:
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = P
o:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if Q != 0 {
		goto q
	}
	R = m.G5
	q = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < q {
		goto r
	}
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(S))) = q + 1
r:
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = T
q:
	U = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if U != 0 {
		goto s
	}
	V = m.G5
	r = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < r {
		goto t
	}
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(W))) = r + 1
t:
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = X
s:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if Y != 0 {
		goto u
	}
	Z = m.G5
	s = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < s {
		goto v
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = s + 1
v:
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ab
u:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if ac != 0 {
		goto w
	}
	ad = m.G5
	t = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < t {
		goto x
	}
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae))) = t + 1
x:
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = af
w:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if ag != 0 {
		goto y
	}
	ah = m.G5
	u = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < u {
		goto z
	}
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(ai))) = u + 1
z:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aj
y:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if ak != 0 {
		goto A
	}
	al = m.G5
	v = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < v {
		goto B
	}
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(am))) = v + 1
B:
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = an
A:
	if l2 != 0 {
		goto C
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ao == 0 {
		goto k
	}
C:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if ap != 0 {
		goto D
	}
	A = b + 96 | 4
	goto f
g:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < o {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = o + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = j
	goto e
D:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aq != 0 {
		goto l
	}
	A = b + 96 | 8
	goto f
}
func Fn9067(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, ai, b, aj, r, s, y, ak, al, e, n, am, an, ao, o, z int32
	var h, A, ap, t, aq, i, B, p, ar, as, at, C, D, E, au, av int32
	var aw, F, c, ax, G, ay, H, az, aA, f, aB, aC, u, v, I, J int32
	var K, L, N, j, g, O, d, P, Q, R, S, T, U, V, W, aD int32
	var aE, X, Y, w, Z, aa, ab, ac, ad, ae, k, q, af, ag, ah, l int32
	var aF int64
	_, _ = ao, at
	x = 0
	ai = m.G0
	b = ai - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	aj = m.G1
	aF = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aF
	if l3 == x {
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
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 4900
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 122704
	ar = m.G10
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, p+122245, b)
	a = m.M
b:
	ah = m.G1
	Fn8890(m, ah+4803, 1942, ah+2197)
	a = m.M
	l = 0
c:
	m.G0 = b + 64
	return l
j:
	q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if q == 0 {
		l = k
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < af {
		l = k
		goto c
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ag
	if ag != 0 {
		l = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	l = k
	goto c
a:
	ae = m.G1
	Fn8890(m, ae+4803, 1943, ae+2197)
	a = m.M
	k = 0
	goto j
d:
	ax = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[196])))
	ay = *(*int32)(unsafe.Add(a, uint32(h)+4))
	H = *(*int32)(unsafe.Add(a, uint32(ay)+72))
	if H == 0 {
		goto p
	}
	az = m.T0[H].(func(*base.Module, int32, int32) int32)(m, h, G)
	a = m.M
	f = az
q:
	if f == 0 {
		goto r
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aC = m.G27
	if aB == aC {
		goto s
	}
	N = b + 60
	j = c
	g = 0
	O = -2147483647
t:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	d = Fn8876(m, j, N, O)
	a = m.M
	if g == 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
e:
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	if d == 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = V + 1
u:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	aD = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	X = m.Env.PyObject_VectorcallMethod(m, aE, b+56, int32(-2147483647), W)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto f
	}
	w = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		aa = w
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto f
	}
	aa = Z
v:
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	if X == 0 {
		goto a
	}
	k = X
	goto j
w:
	E = m.Env.PyErr_Occurred(m)
	a = m.M
	if E == 0 {
		goto x
	}
	au = m.G13
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_GivenExceptionMatches(m, E, av)
	a = m.M
	if aw == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
x:
	F = Fn8893(m, t)
	a = m.M
	if F == 0 {
		goto a
	}
	c = F
	goto d
y:
	if e == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < C {
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	if D != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
g:
	A = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[194])))
	t = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[195])))
	aq = *(*int32)(unsafe.Add(a, uint32(t)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, ap, t, aq)
	a = m.M
	if i == 0 {
		goto w
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < B {
		c = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = B + 1
	c = i
	goto d
h:
	if l2 != 1 {
		goto o
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < z {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = z + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	h = o
	goto g
i:
	ak = m.G1
	al = Fn8994(m, l3, l1+l2<<2, b+56, b+52, l2, r, ak+4900)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if al < 0 {
		goto y
	}
	if l2 != 0 {
		h = e
		goto g
	}
	if e != 0 {
		h = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 4900
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 122704
	am = m.G10
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, n+122245, b+32)
	a = m.M
	goto b
n:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < y {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = y + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	goto i
p:
	aA = m.Env.PyObject_GetAttr(m, h, G)
	a = m.M
	f = aA
	goto q
r:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
s:
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
B:
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < J {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = J + 1
C:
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
	N = b + 56
	j = u
	g = v
	O = 2
	goto t
}
func Fn9966(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, b, A, ag, k, B, r, C, s, D, t, ah, ai, u, E, v int32
	var F, l, aj, ak, al, w, am, an, G, x, y, H, ao, I, J, z int32
	var c, d, ap, aq, ar, as, K, at, g, h, e, L, N, au, av, n int32
	var O, P, Q, R, S, T, U, V, f, W, X, Y, Z, i, o, aw int32
	var ax, ay, p, aa, ab, q, ac, ad, ae, j int32
	var az int64
	_, _ = al, ay
	af = m.G0
	b = af - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	A = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	az = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[199])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = az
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
	B = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto i
	case 2:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 27185
	aj = m.G10
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, l+122245, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if q == 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ac {
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ad
	if ad != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	ae = m.G1
	Fn9830(m, ae+86143, 255, ae+2063)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if p == 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aa {
		goto c
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ab
	if ab != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 27185
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, o+122245, b+32)
	a = m.M
	goto b
q:
	i = c + 2
	goto a
r:
	i = c + 3
	goto a
e:
	at = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	h = *(*int32)(unsafe.Add(a, uint32(b)+56))
	e = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[200])))
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < L {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = L + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	N = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = au
	av = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	n = m.Env.PyObject_VectorcallMethod(m, av, b+64, int32(-2147483644), int32(0))
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		goto j
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	if n == 0 {
		goto t
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		goto k
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	if R != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	S = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < T {
		f = S
		goto l
	}
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(U))) = T + 1
	f = U
l:
	if h == 0 {
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < W {
		goto g
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = X
	if X != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	if g == 0 {
		j = f
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Y {
		j = f
		goto d
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	if Z != 0 {
		j = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = f
	goto d
m:
	G = (2 - l2) & 3
	if G == 0 {
		z = l2
		goto u
	}
	x = l2
	y = b + 56 + l2<<2
	H = G
v:
	ao = *(*int32)(unsafe.Add(a, uint32(y)))
	if ao == 0 {
		i = x
		goto a
	}
	I = x + 1
	J = H + -1
	if J != 0 {
		x = I
		y = y + 4
		H = J
		goto v
	}
	z = I
u:
	if uint32(l2+1) < 3 {
		goto e
	}
	c = z
	d = b + 56 + z<<2
w:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if ap == 0 {
		i = c
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aq != 0 {
		goto x
	}
	i = c + 1
	goto a
n:
	w = 0
	am = m.G1
	an = Fn9948(m, l3, B, b+64, w, b+56, l2, k, am+92332, w)
	a = m.M
	if an < w {
		goto b
	}
	goto m
h:
	if l2 != 2 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < D {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = D + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	t = 0
	ah = m.G1
	ai = Fn9948(m, l3, B, b+64, t, b+56, l2, k, ah+92332, t)
	a = m.M
	if ai < t {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto m
o:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < C {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = C + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	goto i
x:
	ar = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ar == 0 {
		goto q
	}
	as = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if as == 0 {
		goto r
	}
	K = c + 4
	if K != 2 {
		c = K
		d = d + 16
		goto w
	}
	goto e
t:
	V = m.G1
	Fn9830(m, V+86143, 256, V+2063)
	a = m.M
	f = 0
	goto l
}
func Fn10974(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, ag, b, q, r, s, C, t, D, u, E, v, ah, ai, F, aj int32
	var G, ak, H, c, al, w, am, x, an, y, ao, ap, aq, ar, h, as int32
	var at, au, z, i, av, aw, ax, d, I, ay, az, aA, aB, aC, j, J int32
	var K, k, L, N, l, O, P, n, Q, R, o, S, T, U, e, f int32
	var g, A, V, W, X, Y, Z, aa, ab, ac, ad, ae, p int32
	var af, aD, aE, aF int64
	_, _, _, _ = ar, au, ax, aC
	B = 0
	ag = m.G0
	b = ag - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = B
	af = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = af
	q = m.G1
	aD = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[204])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[205])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aF
	if l3 == B {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto a
	}
	if r == 0 {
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
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h + 60077
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h + 27185
	as = m.G10
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, h+122245, b+16)
	a = m.M
b:
	k = *(*int32)(unsafe.Add(a, uint32(b)+132))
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
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+136))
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
	n = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if n == 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		goto f
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	if R != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	o = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if o == 0 {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < S {
		goto g
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = T
	if T != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
g:
	U = m.G1
	Fn10771(m, U+60047, 850, U+2309)
	a = m.M
	p = 0
h:
	m.G0 = b + 160
	return p
t:
	e = *(*int32)(unsafe.Add(a, uint32(b)+128))
	f = *(*int32)(unsafe.Add(a, uint32(b)+132))
	g = *(*int32)(unsafe.Add(a, uint32(b)+136))
	A = Fn10975(m, e, f, g, d, c)
	a = m.M
	if e == 0 {
		goto i
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < V {
		goto i
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	if W != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	if f == 0 {
		goto j
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto j
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Y
	if Y != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if g == 0 {
		goto k
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Z {
		goto k
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	if aa != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto q
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		p = A
		goto h
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		p = A
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	p = A
	goto h
a:
	j = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if j == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < J {
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = K
	if K != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
c:
	d = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if d != 0 {
		goto t
	}
	I = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(b)+108))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I + 60077
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = az
	aA = m.G10
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, I+107563, b+48)
	a = m.M
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 3
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i + 60077
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i + 27185
	av = m.G10
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, i+122245, b+64)
	a = m.M
	goto a
m:
	if l2 != 3 {
		goto s
	}
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 60077
	ao = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ao
	ap = m.G10
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, y+107563, b)
	a = m.M
	goto a
n:
	v = 0
	ah = m.G1
	ai = Fn10889(m, l3, l1+l2<<2, b+96, v, b+128, l2, r, ah+60077, v)
	a = m.M
	if ai < v {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if F != 0 {
		c = F
		goto u
	}
	aj = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < G {
		goto v
	}
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(ak))) = G + 1
v:
	H = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = H
	c = H
u:
	if 3 <= uint32(l2) {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(b+128+l2<<2)))
	if al != 0 {
		goto w
	}
	z = l2
	goto l
o:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = u
	goto n
p:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = t
	goto o
r:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = s
	goto p
w:
	w = l2 + 1
	if w == 3 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(b+128+w<<2)))
	if am == 0 {
		z = w
		goto l
	}
	x = l2 + 2
	if x == 3 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(b+128+x<<2)))
	if an != 0 {
		goto c
	}
	z = x
	goto l
}
func Fn11316(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aK, e, b, aL, aM, B, aN, aO, aP, g, U, aQ, aR, aS, n, aT int32
	var aU, V, W, C, o, D, aV, X, p, Y, Z, aa, aW, h, E, f int32
	var aX, ab, aY, F, ac, G, ad, ae, H, I, af, j, J, ag, ah, aZ int32
	var a0, a1, ai, aj, i, ak, q, al, am, a2, c, an, a3, a4, a5, ao int32
	var ap, a6, K, a7, l, aq, ar, a8, a9, ba, as, d, bb, bc, at, au int32
	var k, av, aw, ax, ay, az, L, aA, aB, aC, aD, r, aE, N, aF, bd int32
	var aG, s, aH, aI, t, u, O, P, Q, v, R, w, x, y, z, S int32
	var be, aJ, A, T int32
	_, _ = aS, a5
	aK = m.G0
	e = aK - 32
	m.G0 = e
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aL {
	case 0:
		goto t
	case 1:
		goto u
	default:
		T = 0
	}
j:
	m.G0 = e + 32
	return T
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn11132(m, l0)
	a = m.M
	T = A
	goto j
b:
	Fn11087(m, y)
	a = m.M
	Fn11087(m, x)
	a = m.M
	Fn11087(m, w)
	a = m.M
	Fn11087(m, z)
	a = m.M
	S = 0
	be = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if be == S {
		A = S
		goto a
	}
	aJ = m.G1
	Fn11292(m)
	a = m.M
	Fn11121(m, aJ+35496, 431, aJ+2982)
	a = m.M
	A = S
	goto a
c:
	R = 0
	w = R
	x = v
	y = R
	z = R
	goto b
f:
	w = O
	x = P
	y = Q
	z = 0
	goto b
d:
	O = 0
	P = t
	Q = u
	goto f
k:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto l
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto m
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	r = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if r != 0 {
		goto v
	}
	aE = 0
	w = aE
	x = aE
	y = i
	z = L
	goto b
e:
	av = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < av {
		goto n
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aw
	if aw != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	ax = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ay {
		A = ax
		goto a
	}
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(az))) = ay + 1
	A = az
	goto a
w:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = j
	goto e
o:
	q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aj
	if q == 0 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < al {
		goto g
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = am
	if am != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	if c != 0 {
		goto x
	}
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = an + 56383
	a3 = m.G11
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, an+61685, e+16)
	a = m.M
	t = 0
	u = i
	goto d
p:
	ag = m.T0[J].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if ag != 0 {
		ai = af
		aj = ag
		i = j
		ak = J
		goto o
	}
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		k = j
		goto e
	}
	aZ = m.G18
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = Fn11145(m, ah, a0)
	a = m.M
	if a1 != 0 {
		goto w
	}
	t = 0
	u = j
	goto d
h:
	aX = m.G28
	ab = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if E != aX {
		goto y
	}
	if ab <= h {
		k = f
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(f)+12))
	F = *(*int32)(unsafe.Add(a, uint32(aY+h<<2)))
	ac = *(*int32)(unsafe.Add(a, uint32(F)))
	if ac < 1073741824 {
		ae = ac
		H = F
		goto q
	}
	I = F
r:
	ai = h + 1
	aj = I
	i = f
	ak = 0
	goto o
u:
	p = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Y
	if l2 != 0 {
		goto z
	}
	O = Y
	P = 0
	Q = p
	goto f
t:
	aM = m.G5
	if l2 == aM {
		goto A
	}
	B = 0
	if l2 == B {
		v = B
		goto c
	}
	aN = m.G1
	aO = m.G10
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	m.Env.PyErr_SetString(m, aP, aN+36199)
	a = m.M
	v = B
	goto c
A:
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g == 0 {
		U = m.G1
		*(*int32)(unsafe.Add(a, uint32(e))) = U + 115234
		aQ = m.G41
		aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
		aS = m.Env.PyErr_Format(m, aR, U+8717, e)
		a = m.M
		v = 0
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aT = m.G28
	if n == aT {
		goto B
	}
	aU = m.G29
	if n != aU {
		goto C
	}
B:
	V = 0
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < W {
		h = V
		E = n
		f = g
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = W + 1
	h = V
	E = n
	f = g
	goto h
C:
	C = 0
	o = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if o == C {
		v = C
		goto c
	}
	D = 0
	aV = *(*int32)(unsafe.Add(a, uint32(o)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aV)+112))
	if X == D {
		w = D
		x = C
		y = o
		z = D
		goto b
	}
	af = -1
	j = o
	J = X
	goto p
z:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aa != 0 {
		af = Z
		j = p
		J = aa
		goto p
	}
	aW = *(*int32)(unsafe.Add(a, uint32(p)+4))
	h = Z
	E = aW
	f = p
	goto h
q:
	*(*int32)(unsafe.Add(a, uint32(H))) = ae + 1
	I = H
	goto r
y:
	if ab <= h {
		k = f
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(f+h<<2+16)))
	ad = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ad {
		I = G
		goto r
	}
	ae = ad
	H = G
	goto q
x:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ao + 1
D:
	ap = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[207])))
	K = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[208])))
	a7 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, a6, K, a7)
	a = m.M
	if l == 0 {
		goto E
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aq {
		d = l
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aq + 1
	d = l
s:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bc = m.Env.PyObject_GetOptionalAttr(m, c, bb, e+28)
	a = m.M
	if bc != 0 {
		goto F
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = at + 1
G:
	L = d
	goto k
E:
	ar = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar == 0 {
		goto H
	}
	a8 = m.G13
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_GivenExceptionMatches(m, ar, a9)
	a = m.M
	if ba == 0 {
		t = c
		u = i
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
H:
	as = Fn11124(m, K)
	a = m.M
	if as == 0 {
		t = c
		u = i
		goto d
	}
	d = as
	goto s
F:
	au = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if au == 0 {
		O = d
		P = c
		Q = i
		goto f
	}
	L = au
	goto k
v:
	N = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aF {
		aG = N
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aF + 1
	bd = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aG = bd
I:
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ai
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if s == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aH {
		goto i
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aI
	if aI != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	T = r
	goto j
}
