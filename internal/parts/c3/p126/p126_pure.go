//go:build !arm64 && !amd64

package p126

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p125"
	"unsafe"
)

func Fn355(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var S, b, e, c, s, t, u, f, g, h, T, j, U, v, V, w int32
	var W, k, x, y, z, l, n, X, A, B, d, C, D, i, o, E int32
	var Y, Z, aa, F, G, H, I, J, ab, ac, ad, ae, K, L, N, O int32
	var p, q, P, Q, R, af, r int32
	_ = af
	S = m.G0
	b = S - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	c = m.Env.PyMem_Malloc(m, (e+l3)<<2)
	a = m.M
	if c == 0 {
		goto f
	}
	if l3 == 0 {
		goto b
	}
	s = l3 & 3
	if uint32(l3) < 4 {
		x = 0
		goto g
	}
	t = 0
	u = t
	f = t
h:
	g = c + f
	h = l2 + f
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	j = 4
	U = *(*int32)(unsafe.Add(a, uint32(h+j)))
	*(*int32)(unsafe.Add(a, uint32(g+j))) = U
	v = 8
	V = *(*int32)(unsafe.Add(a, uint32(h+v)))
	*(*int32)(unsafe.Add(a, uint32(g+v))) = V
	w = 12
	W = *(*int32)(unsafe.Add(a, uint32(h+w)))
	*(*int32)(unsafe.Add(a, uint32(g+w))) = W
	k = u + j
	if l3&-4 != k {
		u = k
		f = f + 16
		goto h
	}
	if s == 0 {
		goto b
	}
	x = k
g:
	y = x << 2
	z = s
	l = l2 + y
	n = c + y
i:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	A = 4
	B = z + -1
	if B != 0 {
		z = B
		l = l + A
		n = n + A
		goto i
	}
b:
	d = m.Env.PyTuple_New(m, e)
	a = m.M
	if d != 0 {
		goto j
	}
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = 0
c:
	m.G0 = b + 16
	return r
f:
	af = m.Env.PyErr_NoMemory(m)
	a = m.M
	r = 0
	goto c
j:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	D = c + l3<<2
	i = C
	o = 268435456
k:
	E = m.Env.PyDict_Next(m, l4, b+12, b+8, b+4)
	a = m.M
	if E == 1 {
		goto l
	}
	if E != 0 {
		goto a
	}
	if o != 0 {
		goto m
	}
	Y = m.G1
	Z = m.G15
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+17004)
	a = m.M
	K = 0
n:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	if e < 1 {
		goto o
	}
	O = e
	p = D
p:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Q
	if Q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	R = O + -1
	if R != 0 {
		O = R
		p = p + 4
		goto p
	}
o:
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = K
	goto c
m:
	ae = m.T0[l1].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, l3, d)
	a = m.M
	K = ae
	goto n
a:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d+i+16))) = J
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(D+i))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+84))
	i = i + 4
	o = ad & o
	goto k
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = G + 1
q:
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < I {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = I + 1
	goto a
}
func Fn441(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, ak, b, al, t, u, C, v, am, an, g, q, ao, ap, aq, r int32
	var D, e, f, E, ar, as, F, at, au, s, av, aw, ax, G, H, ay int32
	var c, I, az, n, aA, aB, w, aC, aD, aE, d, aF, aG, aH, aI, aJ int32
	var x, J, K, L, aK, o, N, O, P, y, Q, R, z, S, T, U int32
	var V, aL, h, W, aM, aN, aO, X, Y, i, j, Z, aa, ab, ac, ad int32
	var ae, af, A, ag, k, l, ah, ai, aj, p int32
	var aP int64
	_, _ = aq, ax
	B = 0
	ak = m.G0
	b = ak - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	al = m.G1
	aP = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aP
	if l3 == B {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto a
	}
	if t == 0 {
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
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 11808
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 100125
	av = m.G15
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, s+99579, b)
	a = m.M
a:
	aj = m.G1
	Fn265(m, aj+11779, 411, aj+1573)
	a = m.M
	p = 0
c:
	m.G0 = b + 80
	return p
d:
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ah {
		p = l
		goto c
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ai
	if ai != 0 {
		p = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	p = l
	goto c
b:
	af = m.G1
	Fn265(m, af+11779, 413, af+1573)
	a = m.M
	A = 0
	ag = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ag == A {
		p = A
		goto c
	}
	k = ag
	l = A
	goto d
l:
	I = 0
	if c != 0 {
		goto t
	}
	i = I
	j = 0
g:
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		goto m
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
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
	if j == 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ad {
		goto b
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ae
	if ae != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
u:
	ay = m.Env.PyObject_GetItem(m, e, F)
	a = m.M
	c = ay
	goto l
v:
	if g == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < G {
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	if H != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
i:
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ar = m.G11
	as = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[1])))
	if E == ar {
		goto w
	}
	at = m.G33
	if E != at {
		goto u
	}
w:
	au = Fn431(m, e, F)
	a = m.M
	c = au
	goto l
j:
	if l2 != 1 {
		goto s
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < D {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = D + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	e = r
	goto i
k:
	v = 0
	am = m.G1
	an = Fn393(m, l3, l1+l2<<2, b+64, v, b+76, l2, t, am+11808, v)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if an < v {
		goto v
	}
	if l2 != 0 {
		e = g
		goto i
	}
	if g != 0 {
		e = g
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 11808
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 100125
	ao = m.G15
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, q+99579, b+32)
	a = m.M
	goto a
r:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < C {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = C + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto k
t:
	az = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[2])))
	aA = m.G5
	if n != aA {
		goto z
	}
	aB = m.G5
	if c != aB {
		goto e
	}
	o = 1
f:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto n
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if o == 0 {
		goto A
	}
	P = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[3])))
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741824 <= Q {
		h = y
		goto o
	}
	T = y
	U = Q
	V = P + 834980
B:
	*(*int32)(unsafe.Add(a, uint32(T))) = U + 1
	aL = *(*int32)(unsafe.Add(a, uint32(V)))
	h = aL
o:
	W = 0
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[4])))
	aO = m.Env.PyDict_SetItem(m, f, aN, h)
	a = m.M
	if aO < W {
		i = h
		j = W
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < X {
		k = e
		l = f
		goto d
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Y
	if Y != 0 {
		k = e
		l = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	k = e
	l = f
	goto d
C:
	aK = m.Env.PyUnicode_Equal(m, c, n)
	a = m.M
	o = base.B2i32(aK != 0)
	goto f
e:
	d = m.Env.PyObject_RichCompare(m, c, n, int32(2))
	a = m.M
	if d == 0 {
		i = I
		j = c
		goto g
	}
	aF = m.G9
	if d == aF {
		goto p
	}
	aG = m.G10
	if d == aG {
		goto p
	}
	aH = m.G5
	if d != aH {
		goto D
	}
p:
	aI = m.G9
	x = base.B2i32(d == aI)
E:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		goto q
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	L = 0
	if x < L {
		i = L
		j = c
		goto g
	}
	o = x
	goto f
z:
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aC = m.G34
	if w == aC {
		goto e
	}
	aD = m.G12
	if w != aD {
		goto F
	}
	if c != n {
		goto e
	}
	o = 1
	goto f
F:
	aE = m.G14
	if w != aE {
		goto e
	}
	if c != n {
		goto C
	}
	o = 1
	goto f
D:
	aJ = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	x = aJ
	goto E
A:
	R = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[5])))
	S = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < S {
		h = z
		goto o
	}
	T = z
	U = S
	V = R + 834972
	goto B
}
func Fn452(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, D, am, i, E, r, F, s, G, t, an, ao, u, H, v int32
	var I, j, ap, aq, ar, w, as, at, J, x, y, K, au, L, N, z int32
	var e, f, av, aw, ax, ay, O, c, A, P, B, C, az, aA, d, Q int32
	var aB, aC, k, R, S, T, U, V, W, X, Y, Z, aa, ab, g, l int32
	var ac, ad, ae, af, h, n, aD, aE, aF, o, ag, ah, p, ai, aj, ak int32
	var q int32
	var aG int64
	_, _ = ar, aF
	al = m.G0
	b = al - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	D = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	aG = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
	if l3 == 0 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto b
	}
	if i == 0 {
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
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 91776
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 20997
	ap = m.G15
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, j+99579, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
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
	ak = m.G1
	Fn265(m, ak+91160, 584, ak+1573)
	a = m.M
	q = 0
g:
	m.G0 = b + 80
	return q
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+56))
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 91776
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 20997
	aD = m.G15
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, n+99579, b+32)
	a = m.M
	goto b
s:
	h = e + 2
	goto a
t:
	h = e + 3
	goto a
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		B = A
		goto u
	}
	P = A + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	B = P
u:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	C = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aA
	d = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[10])))
	if d == 0 {
		goto v
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Q + 1
w:
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[11])))
	k = m.Env.PyObject_VectorcallMethod(m, aC, b+64, int32(-2147483647), d)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	if k == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < V {
		goto m
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = W
	if W != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	X = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		g = X
		goto n
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
	g = Z
n:
	l = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if l == 0 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		goto h
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ad
	if ad != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		q = g
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		q = g
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = g
	goto g
o:
	J = (2 - l2) & 3
	if J == 0 {
		z = l2
		goto x
	}
	x = l2
	y = b + 56 + l2<<2
	K = J
y:
	au = *(*int32)(unsafe.Add(a, uint32(y)))
	if au == 0 {
		h = x
		goto a
	}
	L = x + 1
	N = K + -1
	if N != 0 {
		x = L
		y = y + 4
		K = N
		goto y
	}
	z = L
x:
	if uint32(l2+1) < 3 {
		goto d
	}
	e = z
	f = b + 56 + z<<2
z:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if av == 0 {
		h = e
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aw != 0 {
		goto A
	}
	h = e + 1
	goto a
p:
	w = 0
	as = m.G1
	at = Fn393(m, l3, E, b+64, w, b+56, l2, i, as+91776, w)
	a = m.M
	if at < w {
		goto b
	}
	goto o
i:
	if l2 != 2 {
		goto r
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	goto d
j:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	t = 0
	an = m.G1
	ao = Fn393(m, l3, E, b+64, t, b+56, l2, i, an+91776, t)
	a = m.M
	if ao < t {
		goto b
	}
	if 1 < uint32(l2) {
		goto d
	}
	goto o
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < F {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = F + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	goto j
A:
	ax = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if ax == 0 {
		goto s
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if ay == 0 {
		goto t
	}
	O = e + 4
	if O != 2 {
		e = O
		f = f + 16
		goto z
	}
	goto d
e:
	ab = m.G1
	Fn265(m, ab+91160, 586, ab+1573)
	a = m.M
	g = 0
	goto n
v:
	if 1073741823 < B {
		goto e
	}
	aa = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
}
func Fn458(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, D, am, i, E, r, F, s, G, t, an, ao, u, H, v int32
	var I, j, ap, aq, ar, w, as, at, J, x, y, K, au, L, N, z int32
	var e, f, av, aw, ax, ay, O, c, A, P, B, C, az, aA, d, Q int32
	var aB, aC, k, R, S, T, U, V, W, X, Y, Z, aa, ab, g, l int32
	var ac, ad, ae, af, h, n, aD, aE, aF, o, ag, ah, p, ai, aj, ak int32
	var q int32
	var aG int64
	_, _ = ar, aF
	al = m.G0
	b = al - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	D = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	aG = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
	if l3 == 0 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto b
	}
	if i == 0 {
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
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 91776
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 20997
	ap = m.G15
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, j+99579, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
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
	ak = m.G1
	Fn265(m, ak+91393, 611, ak+1573)
	a = m.M
	q = 0
g:
	m.G0 = b + 80
	return q
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+56))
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 91776
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 20997
	aD = m.G15
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, n+99579, b+32)
	a = m.M
	goto b
s:
	h = e + 2
	goto a
t:
	h = e + 3
	goto a
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		B = A
		goto u
	}
	P = A + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	B = P
u:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	C = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aA
	d = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[10])))
	if d == 0 {
		goto v
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Q + 1
w:
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[11])))
	k = m.Env.PyObject_VectorcallMethod(m, aC, b+64, int32(-2147483647), d)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	if k == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < V {
		goto m
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = W
	if W != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	X = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		g = X
		goto n
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
	g = Z
n:
	l = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if l == 0 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		goto h
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ad
	if ad != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		q = g
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		q = g
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = g
	goto g
o:
	J = (2 - l2) & 3
	if J == 0 {
		z = l2
		goto x
	}
	x = l2
	y = b + 56 + l2<<2
	K = J
y:
	au = *(*int32)(unsafe.Add(a, uint32(y)))
	if au == 0 {
		h = x
		goto a
	}
	L = x + 1
	N = K + -1
	if N != 0 {
		x = L
		y = y + 4
		K = N
		goto y
	}
	z = L
x:
	if uint32(l2+1) < 3 {
		goto d
	}
	e = z
	f = b + 56 + z<<2
z:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if av == 0 {
		h = e
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aw != 0 {
		goto A
	}
	h = e + 1
	goto a
p:
	w = 0
	as = m.G1
	at = Fn393(m, l3, E, b+64, w, b+56, l2, i, as+91776, w)
	a = m.M
	if at < w {
		goto b
	}
	goto o
i:
	if l2 != 2 {
		goto r
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	goto d
j:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	t = 0
	an = m.G1
	ao = Fn393(m, l3, E, b+64, t, b+56, l2, i, an+91776, t)
	a = m.M
	if ao < t {
		goto b
	}
	if 1 < uint32(l2) {
		goto d
	}
	goto o
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < F {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = F + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	goto j
A:
	ax = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if ax == 0 {
		goto s
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if ay == 0 {
		goto t
	}
	O = e + 4
	if O != 2 {
		e = O
		f = f + 16
		goto z
	}
	goto d
e:
	ab = m.G1
	Fn265(m, ab+91393, 613, ab+1573)
	a = m.M
	g = 0
	goto n
v:
	if 1073741823 < B {
		goto e
	}
	aa = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
}
func Fn463(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, D, am, i, E, r, F, s, G, t, an, ao, u, H, v int32
	var I, j, ap, aq, ar, w, as, at, J, x, y, K, au, L, N, z int32
	var e, f, av, aw, ax, ay, O, c, A, P, B, C, az, aA, d, Q int32
	var aB, aC, k, R, S, T, U, V, W, X, Y, Z, aa, ab, g, l int32
	var ac, ad, ae, af, h, n, aD, aE, aF, o, ag, ah, p, ai, aj, ak int32
	var q int32
	var aG int64
	_, _ = ar, aF
	al = m.G0
	b = al - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	D = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	aG = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
	if l3 == 0 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto b
	}
	if i == 0 {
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
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 91776
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 20997
	ap = m.G15
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, j+99579, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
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
	ak = m.G1
	Fn265(m, ak+90960, 635, ak+1573)
	a = m.M
	q = 0
g:
	m.G0 = b + 80
	return q
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+56))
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 91776
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 20997
	aD = m.G15
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, n+99579, b+32)
	a = m.M
	goto b
s:
	h = e + 2
	goto a
t:
	h = e + 3
	goto a
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		B = A
		goto u
	}
	P = A + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	B = P
u:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	C = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aA
	d = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[10])))
	if d == 0 {
		goto v
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Q + 1
w:
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[11])))
	k = m.Env.PyObject_VectorcallMethod(m, aC, b+64, int32(-2147483647), d)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	if k == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < V {
		goto m
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = W
	if W != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	X = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		g = X
		goto n
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
	g = Z
n:
	l = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if l == 0 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		goto h
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ad
	if ad != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		q = g
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		q = g
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = g
	goto g
o:
	J = (2 - l2) & 3
	if J == 0 {
		z = l2
		goto x
	}
	x = l2
	y = b + 56 + l2<<2
	K = J
y:
	au = *(*int32)(unsafe.Add(a, uint32(y)))
	if au == 0 {
		h = x
		goto a
	}
	L = x + 1
	N = K + -1
	if N != 0 {
		x = L
		y = y + 4
		K = N
		goto y
	}
	z = L
x:
	if uint32(l2+1) < 3 {
		goto d
	}
	e = z
	f = b + 56 + z<<2
z:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if av == 0 {
		h = e
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aw != 0 {
		goto A
	}
	h = e + 1
	goto a
p:
	w = 0
	as = m.G1
	at = Fn393(m, l3, E, b+64, w, b+56, l2, i, as+91776, w)
	a = m.M
	if at < w {
		goto b
	}
	goto o
i:
	if l2 != 2 {
		goto r
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	goto d
j:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	t = 0
	an = m.G1
	ao = Fn393(m, l3, E, b+64, t, b+56, l2, i, an+91776, t)
	a = m.M
	if ao < t {
		goto b
	}
	if 1 < uint32(l2) {
		goto d
	}
	goto o
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < F {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = F + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	goto j
A:
	ax = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if ax == 0 {
		goto s
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if ay == 0 {
		goto t
	}
	O = e + 4
	if O != 2 {
		e = O
		f = f + 16
		goto z
	}
	goto d
e:
	ab = m.G1
	Fn265(m, ab+90960, 637, ab+1573)
	a = m.M
	g = 0
	goto n
v:
	if 1073741823 < B {
		goto e
	}
	aa = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
}
func Fn467(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, D, am, i, E, r, F, s, G, t, an, ao, u, H, v int32
	var I, j, ap, aq, ar, w, as, at, J, x, y, K, au, L, N, z int32
	var e, f, av, aw, ax, ay, O, c, A, P, B, C, az, aA, d, Q int32
	var aB, aC, k, R, S, T, U, V, W, X, Y, Z, aa, ab, g, l int32
	var ac, ad, ae, af, h, n, aD, aE, aF, o, ag, ah, p, ai, aj, ak int32
	var q int32
	var aG int64
	_, _ = ar, aF
	al = m.G0
	b = al - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	D = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	aG = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
	if l3 == 0 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto b
	}
	if i == 0 {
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
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 91776
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 20997
	ap = m.G15
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, j+99579, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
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
	ak = m.G1
	Fn265(m, ak+91697, 659, ak+1573)
	a = m.M
	q = 0
g:
	m.G0 = b + 80
	return q
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+56))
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 91776
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 20997
	aD = m.G15
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, n+99579, b+32)
	a = m.M
	goto b
s:
	h = e + 2
	goto a
t:
	h = e + 3
	goto a
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		B = A
		goto u
	}
	P = A + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	B = P
u:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	C = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aA
	d = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[10])))
	if d == 0 {
		goto v
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Q + 1
w:
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[11])))
	k = m.Env.PyObject_VectorcallMethod(m, aC, b+64, int32(-2147483647), d)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	if k == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < V {
		goto m
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = W
	if W != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	X = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		g = X
		goto n
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
	g = Z
n:
	l = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if l == 0 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		goto h
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ad
	if ad != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		q = g
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		q = g
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = g
	goto g
o:
	J = (2 - l2) & 3
	if J == 0 {
		z = l2
		goto x
	}
	x = l2
	y = b + 56 + l2<<2
	K = J
y:
	au = *(*int32)(unsafe.Add(a, uint32(y)))
	if au == 0 {
		h = x
		goto a
	}
	L = x + 1
	N = K + -1
	if N != 0 {
		x = L
		y = y + 4
		K = N
		goto y
	}
	z = L
x:
	if uint32(l2+1) < 3 {
		goto d
	}
	e = z
	f = b + 56 + z<<2
z:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if av == 0 {
		h = e
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aw != 0 {
		goto A
	}
	h = e + 1
	goto a
p:
	w = 0
	as = m.G1
	at = Fn393(m, l3, E, b+64, w, b+56, l2, i, as+91776, w)
	a = m.M
	if at < w {
		goto b
	}
	goto o
i:
	if l2 != 2 {
		goto r
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	goto d
j:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	t = 0
	an = m.G1
	ao = Fn393(m, l3, E, b+64, t, b+56, l2, i, an+91776, t)
	a = m.M
	if ao < t {
		goto b
	}
	if 1 < uint32(l2) {
		goto d
	}
	goto o
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < F {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = F + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	goto j
A:
	ax = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if ax == 0 {
		goto s
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if ay == 0 {
		goto t
	}
	O = e + 4
	if O != 2 {
		e = O
		f = f + 16
		goto z
	}
	goto d
e:
	ab = m.G1
	Fn265(m, ab+91697, 661, ab+1573)
	a = m.M
	g = 0
	goto n
v:
	if 1073741823 < B {
		goto e
	}
	aa = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
}
func Fn471(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, D, am, i, E, r, F, s, G, t, an, ao, u, H, v int32
	var I, j, ap, aq, ar, w, as, at, J, x, y, K, au, L, N, z int32
	var e, f, av, aw, ax, ay, O, c, A, P, B, C, az, aA, d, Q int32
	var aB, aC, k, R, S, T, U, V, W, X, Y, Z, aa, ab, g, l int32
	var ac, ad, ae, af, h, n, aD, aE, aF, o, ag, ah, p, ai, aj, ak int32
	var q int32
	var aG int64
	_, _ = ar, aF
	al = m.G0
	b = al - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	D = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	aG = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
	if l3 == 0 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto b
	}
	if i == 0 {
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
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 91776
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 20997
	ap = m.G15
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, j+99579, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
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
	ak = m.G1
	Fn265(m, ak+91497, 681, ak+1573)
	a = m.M
	q = 0
g:
	m.G0 = b + 80
	return q
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+56))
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 91776
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 20997
	aD = m.G15
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, n+99579, b+32)
	a = m.M
	goto b
s:
	h = e + 2
	goto a
t:
	h = e + 3
	goto a
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		B = A
		goto u
	}
	P = A + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	B = P
u:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	C = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aA
	d = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[10])))
	if d == 0 {
		goto v
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Q + 1
w:
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[11])))
	k = m.Env.PyObject_VectorcallMethod(m, aC, b+64, int32(-2147483647), d)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	if k == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < V {
		goto m
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = W
	if W != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	X = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		g = X
		goto n
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
	g = Z
n:
	l = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if l == 0 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		goto h
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ad
	if ad != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		q = g
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		q = g
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = g
	goto g
o:
	J = (2 - l2) & 3
	if J == 0 {
		z = l2
		goto x
	}
	x = l2
	y = b + 56 + l2<<2
	K = J
y:
	au = *(*int32)(unsafe.Add(a, uint32(y)))
	if au == 0 {
		h = x
		goto a
	}
	L = x + 1
	N = K + -1
	if N != 0 {
		x = L
		y = y + 4
		K = N
		goto y
	}
	z = L
x:
	if uint32(l2+1) < 3 {
		goto d
	}
	e = z
	f = b + 56 + z<<2
z:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if av == 0 {
		h = e
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aw != 0 {
		goto A
	}
	h = e + 1
	goto a
p:
	w = 0
	as = m.G1
	at = Fn393(m, l3, E, b+64, w, b+56, l2, i, as+91776, w)
	a = m.M
	if at < w {
		goto b
	}
	goto o
i:
	if l2 != 2 {
		goto r
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	goto d
j:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	t = 0
	an = m.G1
	ao = Fn393(m, l3, E, b+64, t, b+56, l2, i, an+91776, t)
	a = m.M
	if ao < t {
		goto b
	}
	if 1 < uint32(l2) {
		goto d
	}
	goto o
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < F {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = F + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	goto j
A:
	ax = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if ax == 0 {
		goto s
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if ay == 0 {
		goto t
	}
	O = e + 4
	if O != 2 {
		e = O
		f = f + 16
		goto z
	}
	goto d
e:
	ab = m.G1
	Fn265(m, ab+91497, 683, ab+1573)
	a = m.M
	g = 0
	goto n
v:
	if 1073741823 < B {
		goto e
	}
	aa = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
}
func Fn898(m *base.Module) int32 {
	a := m.M
	var ag, b, l, ah, n, c, ai, aj, ak, al, am, o, h, an, ao, p int32
	var f, ap, aq, ar, q, r, as, s, i, at, au, t, u, av, v, g int32
	var aw, ax, ay, w, x, az, y, z, aA, A, B, aB, C, D, E, aC int32
	var F, G, aD, H, I, aE, J, j, aF, aG, K, L, aH, N, O, aI int32
	var P, d, aJ, aK, aL, aM, aN, Q, R, aO, S, T, U, aP, V, W int32
	var k, aQ, aR, X, Y, aS, Z, aa, ab, aT, ac, e, aU, aV, aW, aX int32
	var ad, aY, aZ, ae, af int32
	ag = m.G0
	b = ag - 32
	m.G0 = b
	l = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	n = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[17]))) = n
	if n == 0 {
		goto a
	}
	c = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al
	am = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = am
	o = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[23]))) = o
	if o == 0 {
		goto a
	}
	h = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	ao = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ao
	p = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[26]))) = p
	if p == 0 {
		goto a
	}
	f = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ar
	q = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[28]))) = q
	if q == 0 {
		goto a
	}
	r = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b))) = as
	s = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[29]))) = s
	if s == 0 {
		goto a
	}
	i = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	au = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = au
	t = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[32]))) = t
	if t == 0 {
		goto a
	}
	u = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b))) = av
	v = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[34]))) = v
	if v == 0 {
		goto a
	}
	g = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ay
	w = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[36]))) = w
	if w == 0 {
		goto a
	}
	x = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b))) = az
	y = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[38]))) = y
	if y == 0 {
		goto a
	}
	z = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aA
	A = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[40]))) = A
	if A == 0 {
		goto a
	}
	B = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[41])))
	C = m.G5
	D = m.Env.PySlice_New(m, aB, C, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[42]))) = D
	if D == 0 {
		goto a
	}
	E = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aC
	F = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[44]))) = F
	if F == 0 {
		goto a
	}
	G = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aD
	H = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[46]))) = H
	if H == 0 {
		goto a
	}
	I = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aE
	J = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[48]))) = J
	if J == 0 {
		goto a
	}
	j = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aG
	K = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[50]))) = K
	if K == 0 {
		goto a
	}
	L = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aH
	N = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[51]))) = N
	if N == 0 {
		goto a
	}
	O = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aI
	P = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[53]))) = P
	if P == 0 {
		goto a
	}
	d = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aN
	Q = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[55]))) = Q
	if Q == 0 {
		goto a
	}
	R = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[56])))
	S = m.G5
	T = m.Env.PySlice_New(m, S, aO, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[57]))) = T
	if T == 0 {
		goto a
	}
	U = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[58])))
	V = m.G5
	W = m.Env.PySlice_New(m, aP, V, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[59]))) = W
	if W == 0 {
		goto a
	}
	k = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aR
	X = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[62]))) = X
	if X == 0 {
		goto a
	}
	Y = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[63])))
	Z = m.G5
	aa = m.Env.PySlice_New(m, Z, aS, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[64]))) = aa
	if aa == 0 {
		goto a
	}
	ab = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aT
	ac = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[66]))) = ac
	if ac == 0 {
		goto a
	}
	e = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aX
	ad = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[67]))) = ad
	if ad == 0 {
		goto a
	}
	aY = m.G10
	*(*int32)(unsafe.Add(a, uint32(b))) = aY
	aZ = m.G1
	ae = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[68]))) = ae
	if ae != 0 {
		af = 0
		goto b
	}
a:
	af = -1
b:
	m.G0 = b + 32
	return af
}
func Fn1161(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, b, A, ak, i, B, r, C, s, D, al, am, t, E, u, F int32
	var j, an, ao, ap, aq, ar, G, v, w, H, as, I, J, x, e, f int32
	var at, au, av, aw, K, c, y, L, z, N, ax, d, O, ay, az, k int32
	var P, Q, R, S, T, U, V, W, X, Y, Z, g, l, aa, ab, ac int32
	var ad, h, n, aA, aB, aC, o, ae, af, p, ag, ah, ai, q int32
	var aD int64
	_, _ = ap, aC
	aj = m.G0
	b = aj - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	A = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	aD = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
	if l3 == 0 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto b
	}
	if i == 0 {
		goto i
	}
	B = l1 + l2<<2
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
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 91776
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 20997
	an = m.G15
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, j+99579, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ag {
		goto f
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ah
	if ah != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	ai = m.G1
	Fn942(m, ai+91346, 180, ai+1742)
	a = m.M
	q = 0
g:
	m.G0 = b + 80
	return q
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ae {
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = af
	if af != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 91776
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 20997
	aA = m.G15
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, n+99579, b+32)
	a = m.M
	goto b
s:
	h = e + 2
	goto a
t:
	h = e + 3
	goto a
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		z = y
		goto u
	}
	L = y + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	z = L
u:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	N = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ax
	d = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[17])))
	if d == 0 {
		goto v
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = O + 1
w:
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[72])))
	k = m.Env.PyObject_VectorcallMethod(m, az, b+56, int32(-2147483647), d)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto k
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto l
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	if k == 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < T {
		goto m
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = U
	if U != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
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
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aa {
		goto h
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ab
	if ab != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		q = g
		goto g
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		q = g
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = g
	goto g
o:
	G = (2 - l2) & 3
	if G == 0 {
		x = l2
		goto x
	}
	v = l2
	w = b + 72 + l2<<2
	H = G
y:
	as = *(*int32)(unsafe.Add(a, uint32(w)))
	if as == 0 {
		h = v
		goto a
	}
	I = v + 1
	J = H + -1
	if J != 0 {
		v = I
		w = w + 4
		H = J
		goto y
	}
	x = I
x:
	if uint32(l2+1) < 3 {
		goto d
	}
	e = x
	f = b + 72 + x<<2
z:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if at == 0 {
		h = e
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if au != 0 {
		goto A
	}
	h = e + 1
	goto a
p:
	aq = m.G1
	ar = Fn1153(m, l3, B, b+56, b+72, l2, i, aq+91776)
	a = m.M
	if ar < 0 {
		goto b
	}
	goto o
i:
	if l2 != 2 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < E {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = E + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < F {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = F + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto d
j:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < D {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = D + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	al = m.G1
	am = Fn1153(m, l3, B, b+56, b+72, l2, i, al+91776)
	a = m.M
	if am < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto d
	}
	goto o
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < C {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = C + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto j
A:
	av = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if av == 0 {
		goto s
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aw == 0 {
		goto t
	}
	K = e + 4
	if K != 2 {
		e = K
		f = f + 16
		goto z
	}
	goto d
e:
	Z = m.G1
	Fn942(m, Z+91346, 182, Z+1742)
	a = m.M
	g = 0
	goto n
v:
	if 1073741823 < z {
		goto e
	}
	Y = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
}
func Fn1241(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, b, A, ak, i, B, r, C, s, D, al, am, t, E, u, F int32
	var j, an, ao, ap, aq, ar, G, v, w, H, as, I, J, x, e, f int32
	var at, au, av, aw, K, c, y, L, z, N, ax, d, O, ay, az, k int32
	var P, Q, R, S, T, U, V, W, X, Y, Z, g, l, aa, ab, ac int32
	var ad, h, n, aA, aB, aC, o, ae, af, p, ag, ah, ai, q int32
	var aD int64
	_, _ = ap, aC
	aj = m.G0
	b = aj - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	A = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	aD = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
	if l3 == 0 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto b
	}
	if i == 0 {
		goto i
	}
	B = l1 + l2<<2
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
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 91776
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 20997
	an = m.G15
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, j+99579, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ag {
		goto f
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ah
	if ah != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	ai = m.G1
	Fn942(m, ai+91600, 794, ai+1742)
	a = m.M
	q = 0
g:
	m.G0 = b + 80
	return q
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ae {
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = af
	if af != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 91776
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 20997
	aA = m.G15
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, n+99579, b+32)
	a = m.M
	goto b
s:
	h = e + 2
	goto a
t:
	h = e + 3
	goto a
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		z = y
		goto u
	}
	L = y + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	z = L
u:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	N = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ax
	d = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[51])))
	if d == 0 {
		goto v
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = O + 1
w:
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[72])))
	k = m.Env.PyObject_VectorcallMethod(m, az, b+56, int32(-2147483647), d)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto k
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto l
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	if k == 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < T {
		goto m
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = U
	if U != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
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
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aa {
		goto h
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ab
	if ab != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		q = g
		goto g
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		q = g
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = g
	goto g
o:
	G = (2 - l2) & 3
	if G == 0 {
		x = l2
		goto x
	}
	v = l2
	w = b + 72 + l2<<2
	H = G
y:
	as = *(*int32)(unsafe.Add(a, uint32(w)))
	if as == 0 {
		h = v
		goto a
	}
	I = v + 1
	J = H + -1
	if J != 0 {
		v = I
		w = w + 4
		H = J
		goto y
	}
	x = I
x:
	if uint32(l2+1) < 3 {
		goto d
	}
	e = x
	f = b + 72 + x<<2
z:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if at == 0 {
		h = e
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if au != 0 {
		goto A
	}
	h = e + 1
	goto a
p:
	aq = m.G1
	ar = Fn1153(m, l3, B, b+56, b+72, l2, i, aq+91776)
	a = m.M
	if ar < 0 {
		goto b
	}
	goto o
i:
	if l2 != 2 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < E {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = E + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < F {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = F + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto d
j:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < D {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = D + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	al = m.G1
	am = Fn1153(m, l3, B, b+56, b+72, l2, i, al+91776)
	a = m.M
	if am < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto d
	}
	goto o
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < C {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = C + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto j
A:
	av = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if av == 0 {
		goto s
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aw == 0 {
		goto t
	}
	K = e + 4
	if K != 2 {
		e = K
		f = f + 16
		goto z
	}
	goto d
e:
	Z = m.G1
	Fn942(m, Z+91600, 796, Z+1742)
	a = m.M
	g = 0
	goto n
v:
	if 1073741823 < z {
		goto e
	}
	Y = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
}
func Fn1245(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, b, A, ak, i, B, r, C, s, D, al, am, t, E, u, F int32
	var j, an, ao, ap, aq, ar, G, v, w, H, as, I, J, x, e, f int32
	var at, au, av, aw, K, c, y, L, z, N, ax, d, O, ay, az, k int32
	var P, Q, R, S, T, U, V, W, X, Y, Z, g, l, aa, ab, ac int32
	var ad, h, n, aA, aB, aC, o, ae, af, p, ag, ah, ai, q int32
	var aD int64
	_, _ = ap, aC
	aj = m.G0
	b = aj - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	A = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	aD = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
	if l3 == 0 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto b
	}
	if i == 0 {
		goto i
	}
	B = l1 + l2<<2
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
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 91776
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 20997
	an = m.G15
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, j+99579, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ag {
		goto f
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ah
	if ah != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	ai = m.G1
	Fn942(m, ai+91550, 812, ai+1742)
	a = m.M
	q = 0
g:
	m.G0 = b + 80
	return q
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ae {
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = af
	if af != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 91776
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 20997
	aA = m.G15
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, n+99579, b+32)
	a = m.M
	goto b
s:
	h = e + 2
	goto a
t:
	h = e + 3
	goto a
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		z = y
		goto u
	}
	L = y + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	z = L
u:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	N = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ax
	d = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[51])))
	if d == 0 {
		goto v
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = O + 1
w:
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[72])))
	k = m.Env.PyObject_VectorcallMethod(m, az, b+56, int32(-2147483647), d)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto k
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto l
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	if k == 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < T {
		goto m
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = U
	if U != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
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
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aa {
		goto h
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ab
	if ab != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		q = g
		goto g
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		q = g
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = g
	goto g
o:
	G = (2 - l2) & 3
	if G == 0 {
		x = l2
		goto x
	}
	v = l2
	w = b + 72 + l2<<2
	H = G
y:
	as = *(*int32)(unsafe.Add(a, uint32(w)))
	if as == 0 {
		h = v
		goto a
	}
	I = v + 1
	J = H + -1
	if J != 0 {
		v = I
		w = w + 4
		H = J
		goto y
	}
	x = I
x:
	if uint32(l2+1) < 3 {
		goto d
	}
	e = x
	f = b + 72 + x<<2
z:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if at == 0 {
		h = e
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if au != 0 {
		goto A
	}
	h = e + 1
	goto a
p:
	aq = m.G1
	ar = Fn1153(m, l3, B, b+56, b+72, l2, i, aq+91776)
	a = m.M
	if ar < 0 {
		goto b
	}
	goto o
i:
	if l2 != 2 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < E {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = E + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < F {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = F + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto d
j:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < D {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = D + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	al = m.G1
	am = Fn1153(m, l3, B, b+56, b+72, l2, i, al+91776)
	a = m.M
	if am < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto d
	}
	goto o
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < C {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = C + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto j
A:
	av = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if av == 0 {
		goto s
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aw == 0 {
		goto t
	}
	K = e + 4
	if K != 2 {
		e = K
		f = f + 16
		goto z
	}
	goto d
e:
	Z = m.G1
	Fn942(m, Z+91550, 814, Z+1742)
	a = m.M
	g = 0
	goto n
v:
	if 1073741823 < z {
		goto e
	}
	Y = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
}
func Fn1250(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, b, B, ak, i, C, r, D, s, E, al, am, t, F, u, G int32
	var j, an, ao, ap, aq, ar, H, v, w, I, as, J, K, x, e, f int32
	var at, au, av, aw, L, c, y, N, z, A, ax, ay, d, O, az, aA int32
	var k, P, Q, R, S, T, U, V, W, X, Y, Z, g, l, aa, ab int32
	var ac, ad, h, n, aB, aC, aD, o, ae, af, p, ag, ah, ai, q int32
	var aE int64
	_, _ = ap, aD
	aj = m.G0
	b = aj - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	B = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	aE = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aE
	if l3 == 0 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto b
	}
	if i == 0 {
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
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 91776
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 20997
	an = m.G15
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, j+99579, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if p == 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ag {
		goto f
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ah
	if ah != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	ai = m.G1
	Fn942(m, ai+91259, 850, ai+1742)
	a = m.M
	q = 0
g:
	m.G0 = b + 80
	return q
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if o == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ae {
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = af
	if af != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 91776
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 20997
	aB = m.G15
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, n+99579, b+32)
	a = m.M
	goto b
s:
	h = e + 2
	goto a
t:
	h = e + 3
	goto a
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		z = y
		goto u
	}
	N = y + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	z = N
u:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	A = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ay
	d = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[50])))
	if d == 0 {
		goto v
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = O + 1
w:
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[72])))
	k = m.Env.PyObject_VectorcallMethod(m, aA, b+64, int32(-2147483647), d)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto k
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto l
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	if k == 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < T {
		goto m
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = U
	if U != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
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
	l = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if l == 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aa {
		goto h
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ab
	if ab != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		q = g
		goto g
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		q = g
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = g
	goto g
o:
	H = (2 - l2) & 3
	if H == 0 {
		x = l2
		goto x
	}
	v = l2
	w = b + 56 + l2<<2
	I = H
y:
	as = *(*int32)(unsafe.Add(a, uint32(w)))
	if as == 0 {
		h = v
		goto a
	}
	J = v + 1
	K = I + -1
	if K != 0 {
		v = J
		w = w + 4
		I = K
		goto y
	}
	x = J
x:
	if uint32(l2+1) < 3 {
		goto d
	}
	e = x
	f = b + 56 + x<<2
z:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if at == 0 {
		h = e
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if au != 0 {
		goto A
	}
	h = e + 1
	goto a
p:
	aq = m.G1
	ar = Fn1153(m, l3, C, b+64, b+56, l2, i, aq+91776)
	a = m.M
	if ar < 0 {
		goto b
	}
	goto o
i:
	if l2 != 2 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = G + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	goto d
j:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < E {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = E + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	al = m.G1
	am = Fn1153(m, l3, C, b+64, b+56, l2, i, al+91776)
	a = m.M
	if am < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto d
	}
	goto o
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < D {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = D + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	goto j
A:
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
		goto z
	}
	goto d
e:
	Z = m.G1
	Fn942(m, Z+91259, 852, Z+1742)
	a = m.M
	g = 0
	goto n
v:
	if 1073741823 < z {
		goto e
	}
	Y = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
}
func Fn1438(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, af, b, C, k, D, r, E, s, F, t, G, ag, ah, u, H int32
	var v, I, w, J, l, ai, aj, ak, al, am, K, L, x, y, an, z int32
	var A, d, e, ao, ap, aq, ar, N, f, g, c, O, as, at, h, P int32
	var Q, R, S, T, U, V, W, X, i, n, au, av, aw, o, Y, Z int32
	var p, aa, ab, q, ac, ad, ae, j int32
	var ax, ay int64
	_, _ = ak, aw
	B = 0
	af = m.G0
	b = af - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	C = m.G1
	ax = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ay
	if l3 == B {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto c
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 45282
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 20997
	ai = m.G15
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, l+99579, b)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if p == 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aa {
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ab
	if ab != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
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
	Fn1341(m, ae+45263, 60, ae+2240)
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
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Y {
		goto d
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Z
	if Z != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 45282
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 20997
	au = m.G15
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, n+99579, b+32)
	a = m.M
	goto c
r:
	i = e + 2
	goto a
s:
	i = e + 3
	goto a
t:
	i = l2 + y
	goto a
b:
	f = *(*int32)(unsafe.Add(a, uint32(b)+88))
	g = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = O + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	as = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	h = m.Env.PyObject_VectorcallMethod(m, at, b+64, int32(-2147483645), int32(0))
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto l
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if h != 0 {
		goto v
	}
	R = m.G1
	Fn1341(m, R+45263, 61, R+2240)
	a = m.M
v:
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
	if g == 0 {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < U {
		goto h
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	if V != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	if f == 0 {
		j = h
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		j = h
		goto e
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		j = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = h
	goto e
n:
	K = 3
	L = l2 & K
	if L == K {
		A = l2
		goto w
	}
	x = b + 80 + l2<<2
	y = 0
x:
	an = *(*int32)(unsafe.Add(a, uint32(x)))
	if an == 0 {
		goto t
	}
	z = y + 1
	if L^z != 3 {
		x = x + 4
		y = z
		goto x
	}
	A = l2 + z
w:
	if uint32(l2) < 3 {
		goto b
	}
	d = b + 80 + A<<2
	e = A
y:
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if ao == 0 {
		i = e
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ap != 0 {
		goto z
	}
	i = e + 1
	goto a
o:
	al = m.G1
	am = Fn1439(m, l3, D, b+64, b+80, l2, k, al+45282)
	a = m.M
	if am < 0 {
		goto c
	}
	goto n
i:
	if l2 != 3 {
		goto q
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	goto b
j:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	ag = m.G1
	ah = Fn1439(m, l3, D, b+64, b+80, l2, k, ag+45282)
	a = m.M
	if ah < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto b
	}
	goto n
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	goto j
p:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < E {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	goto k
z:
	aq = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if aq == 0 {
		goto r
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ar == 0 {
		goto s
	}
	N = e + 4
	if N != 3 {
		d = d + 16
		e = N
		goto y
	}
	goto b
	goto b
}
func Fn1739(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, an, b, D, t, u, E, v, F, w, G, x, ao, ap, H, aq int32
	var I, ar, J, i, as, y, at, j, K, z, A, L, B, N, au, O int32
	var av, P, f, aw, Q, R, ax, ay, az, c, aA, S, aB, C, aC, T int32
	var aD, aE, d, aF, U, V, g, W, X, Y, e, k, Z, aa, l, ab int32
	var ac, n, ad, ae, af, o, aG, aH, aI, p, ag, ah, q, ai, aj, r int32
	var ak, al, am, h int32
	var aJ, aK int64
	_, _, _ = aw, az, aI
	s = 0
	an = m.G0
	b = an - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	D = m.G1
	aJ = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aK
	if l3 == s {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto d
	}
	if t == 0 {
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
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 9686
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f + 20997
	aw = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto t
	}
	Q = f + 4790
u:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q
	if l2 < 2 {
		goto v
	}
	R = 3
w:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = R
	ax = m.G15
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, f+99579, b)
	a = m.M
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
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
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if r == 0 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		goto f
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	am = m.G1
	Fn1535(m, am+9585, 439, am+1545)
	a = m.M
	h = 0
c:
	m.G0 = b + 96
	return h
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if p == 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ag {
		goto b
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ah
	if ah != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 9686
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 20997
	aG = m.G15
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, o+99579, b+32)
	a = m.M
	goto d
a:
	aA = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[82])))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+84))
	C = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aC = *(*int32)(unsafe.Add(a, uint32(C)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aC)+72))
	if T == 0 {
		goto x
	}
	aD = m.T0[T].(func(*base.Module, int32, int32) int32)(m, C, S)
	a = m.M
	d = aD
y:
	if d == 0 {
		goto o
	}
	aF = m.Env.PyObject_GetOptionalAttr(m, d, aB, b+64)
	a = m.M
	if aF != 0 {
		goto z
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		g = c
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = U + 1
	g = c
p:
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		e = g
		goto g
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		e = g
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = g
g:
	k = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if k == 0 {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Z {
		goto h
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aa
	if aa != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	l = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if l == 0 {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ab {
		goto i
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ac
	if ac != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	n = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if n == 0 {
		h = e
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ad {
		h = e
		goto c
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ae
	if ae != 0 {
		h = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	h = e
	goto c
j:
	switch l2 + -2 {
	case 0:
		z = s
		goto q
	case 1:
		goto A
	default:
		goto s
	}
k:
	x = 0
	ao = m.G1
	ap = Fn1673(m, l3, l1+l2<<2, b+64, x, b+80, l2, t, ao+9686, x)
	a = m.M
	if ap < x {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if H != 0 {
		i = H
		goto B
	}
	aq = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < I {
		goto C
	}
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(ar))) = I + 1
C:
	J = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	i = J
B:
	if 1 < uint32(l2) {
		c = i
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if as == 0 {
		af = l2
		goto n
	}
	y = l2 + 1
	if y == 2 {
		c = i
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(b+80+y<<2)))
	if at == 0 {
		af = y
		goto n
	}
	c = i
	goto a
l:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	goto k
m:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	goto l
r:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = u
	goto m
q:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	if z != 0 {
		c = z
		goto a
	}
	au = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < O {
		goto I
	}
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = O + 1
I:
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	c = P
	goto a
A:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < K {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = K + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	z = j
	goto q
t:
	Q = f + 5543
	goto u
v:
	R = 2
	goto w
x:
	aE = m.Env.PyObject_GetAttr(m, C, S)
	a = m.M
	d = aE
	goto y
o:
	Fn1505(m, d)
	a = m.M
	Y = m.G1
	Fn1535(m, Y+9585, 440, Y+1545)
	a = m.M
	e = 0
	goto g
z:
	V = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if V == 0 {
		goto o
	}
	g = V
	goto p
}
func Fn1752(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, ai, b, aj, w, x, D, y, ak, al, f, l, am, an, ao, n int32
	var E, i, F, ap, z, aq, j, G, o, ar, as, at, H, I, J, au int32
	var av, aw, K, e, ax, L, ay, N, az, aA, g, O, P, c, Q, R int32
	var S, T, A, aB, U, V, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL int32
	var aM, p, aN, B, q, W, d, X, aO, aP, aQ, Y, r, Z, aa, ab int32
	var ac, ad, s, t, u, ae, h, v, af, ag, ah, k int32
	var aR int64
	_, _ = ao, at
	C = 0
	ai = m.G0
	b = ai - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	aj = m.G1
	aR = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
	if l3 == C {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto a
	}
	if w == 0 {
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
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 90528
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 100125
	ar = m.G15
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, o+99579, b)
	a = m.M
a:
	ah = m.G1
	Fn1535(m, ah+90452, 479, ah+1545)
	a = m.M
	k = 0
b:
	m.G0 = b + 80
	return k
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		k = h
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < af {
		k = h
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ag
	if ag != 0 {
		k = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	k = h
	goto b
d:
	Fn1505(m, t)
	a = m.M
	Fn1505(m, u)
	a = m.M
	Fn1505(m, s)
	a = m.M
	ae = m.G1
	Fn1535(m, ae+90452, 480, ae+1545)
	a = m.M
	h = 0
	goto c
j:
	ad = 0
	s = ac
	t = ad
	u = ad
	goto d
k:
	ac = 0
	goto j
e:
	ax = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[82])))
	ay = *(*int32)(unsafe.Add(a, uint32(i)+4))
	N = *(*int32)(unsafe.Add(a, uint32(ay)+72))
	if N == 0 {
		goto r
	}
	az = m.T0[N].(func(*base.Module, int32, int32) int32)(m, i, L)
	a = m.M
	g = az
s:
	if g != 0 {
		goto t
	}
	O = 0
	s = O
	t = e
	u = O
	goto d
u:
	J = m.Env.PyErr_Occurred(m)
	a = m.M
	if J == 0 {
		goto v
	}
	au = m.G18
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_GivenExceptionMatches(m, J, av)
	a = m.M
	if aw == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
v:
	K = Fn1538(m, z)
	a = m.M
	if K == 0 {
		goto k
	}
	e = K
	goto e
w:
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
f:
	F = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[84])))
	z = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[85])))
	aq = *(*int32)(unsafe.Add(a, uint32(z)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, ap, z, aq)
	a = m.M
	if j == 0 {
		goto u
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		e = j
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = G + 1
	e = j
	goto e
h:
	if l2 != 1 {
		goto q
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < E {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = E + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	i = n
	goto f
i:
	y = 0
	ak = m.G1
	al = Fn1673(m, l3, l1+l2<<2, b+64, y, b+60, l2, w, ak+90528, y)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if al < y {
		goto w
	}
	if l2 != 0 {
		i = f
		goto f
	}
	if f != 0 {
		i = f
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 90528
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 100125
	am = m.G15
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, l+99579, b+32)
	a = m.M
	goto a
p:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < D {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = D + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	goto i
r:
	aA = m.Env.PyObject_GetAttr(m, i, L)
	a = m.M
	g = aA
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	c = Fn1528(m, e, b+68, -2147483647, P)
	a = m.M
	if c == 0 {
		s = 0
		t = e
		u = g
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		goto l
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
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
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aB = m.G14
	if A != aB {
		goto z
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if U <= 1073741823 {
		goto A
	}
	d = c
g:
	X = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = Fn1677(m, b+64, 3, aQ+12, Y<<25>>31+int32(uint32(Y)>>2)&7)
	a = m.M
	if r != 0 {
		goto B
	}
	Z = 0
	s = Z
	t = Z
	u = d
	goto d
n:
	if 1073741823 < B {
		d = q
		goto g
	}
	W = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		d = q
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = q
	goto g
z:
	aC = m.G12
	if A != aC {
		goto C
	}
	aD = m.G12
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+44))
	aF = m.T0[aE].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	p = aF
o:
	if p == 0 {
		ac = c
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	B = aN
	q = p
	goto n
A:
	V = U + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	B = V
	q = c
	goto n
C:
	aG = m.G34
	if A == aG {
		aH = m.G34
		aI = *(*int32)(unsafe.Add(a, uint32(aH)+44))
		aJ = m.T0[aI].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		p = aJ
		goto o
	}
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[86])))
	aM = m.Env.PyObject_Format(m, c, aL)
	a = m.M
	p = aM
	goto o
B:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		h = r
		goto c
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		h = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = r
	goto c
}
func Fn2244(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, af, n, ag, f, A, B, ah, ai, aj, C, c, D, ak, o, al int32
	var g, E, F, am, an, ao, G, b, h, ap, H, aq, ar, as, p, at int32
	var au, I, av, aw, J, ax, l, q, K, L, N, O, i, ay, P, r int32
	var s, t, az, aA, u, Q, aB, v, aC, aD, R, aE, aF, aG, aH, aI int32
	var aJ, aK, S, aL, aM, T, aN, w, aO, aP, aQ, aR, aS, U, aT, aU int32
	var aV, aW, aX, aY, V, aZ, a0, a1, a2, a3, a4, W, x, a5, a6, e int32
	var X, d, Y, Z, aa, ab, y, ac, ad, ae int32
	var a7, a8, j, k float64
	z = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[89])))
	n = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[90])))
	ag = *(*int32)(unsafe.Add(a, uint32(n)+12))
	f = m.Env.X_PyDict_GetItem_KnownHash(m, af, n, ag)
	a = m.M
	if f == 0 {
		goto n
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < A {
		c = f
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = A + 1
	c = f
h:
	D = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[89])))
	o = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[91])))
	al = *(*int32)(unsafe.Add(a, uint32(o)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, ak, o, al)
	a = m.M
	if g == 0 {
		goto o
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < E {
		b = g
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = E + 1
	b = g
i:
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = m.G34
	if h != ap {
		goto p
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aq = m.G34
	if H != aq {
		goto q
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+8))
	a8 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	ar = m.G9
	if base.F64_ne(a8, a7) != 0 {
		goto a
	}
	d = ar
b:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto j
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aa {
		goto k
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	if ab != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
k:
	return d
l:
	Fn2146(m, ac)
	a = m.M
	Fn2146(m, ad)
	a = m.M
	ae = m.G1
	Fn2157(m, ae+38430, 79, ae+2030)
	a = m.M
	return 0
d:
	ac = y
	ad = 0
	goto l
m:
	y = 0
	goto d
n:
	B = m.Env.PyErr_Occurred(m)
	a = m.M
	if B == 0 {
		goto r
	}
	ah = m.G18
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_GivenExceptionMatches(m, B, ai)
	a = m.M
	if aj == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
r:
	C = Fn2181(m, n)
	a = m.M
	if C == 0 {
		goto m
	}
	c = C
	goto h
o:
	F = m.Env.PyErr_Occurred(m)
	a = m.M
	if F == 0 {
		goto s
	}
	am = m.G18
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_GivenExceptionMatches(m, F, an)
	a = m.M
	if ao == 0 {
		y = c
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
s:
	G = Fn2181(m, o)
	a = m.M
	if G == 0 {
		y = c
		goto d
	}
	b = G
	goto i
e:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = X + 1
	d = e
	goto b
f:
	a6 = m.G10
	e = a6
	goto e
g:
	a5 = m.G9
	if x == 0 {
		e = a5
		goto e
	}
	goto f
c:
	W = m.Env.PyObject_RichCompare(m, c, b, int32(2))
	a = m.M
	if W == 0 {
		ac = c
		ad = b
		goto l
	}
	d = W
	goto b
t:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = a3 - a4
	goto g
u:
	aX = m.G36
	if h != aX {
		goto c
	}
	aY = m.G9
	if c == b {
		d = aY
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aZ = m.G36
	if V != aZ {
		goto v
	}
	a0 = Fn2246(m, c, b)
	a = m.M
	d = a0
	goto b
w:
	aV = m.G36
	if T != aV {
		goto c
	}
	aW = Fn2245(m, c, b)
	a = m.M
	d = aW
	goto b
a:
	aU = m.G10
	d = aU
	goto b
p:
	av = m.G12
	if h != av {
		goto x
	}
	aw = m.G9
	if c == b {
		d = aw
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ax = m.G12
	if J != ax {
		goto y
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if l != q {
		goto z
	}
	i = int32(uint32(l) >> 3)
A:
	ay = m.G9
	if i == 0 {
		e = ay
		goto e
	}
	if i == 1 {
		goto t
	}
	P = i<<2 + 8
	r = c + P
	s = i
	t = b + P
B:
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	aA = *(*int32)(unsafe.Add(a, uint32(t)))
	u = az - aA
	if uint32(s) < 2 {
		x = u
		goto g
	}
	Q = -4
	if u == 0 {
		r = r + Q
		s = s + -1
		t = t + Q
		goto B
	}
	x = u
	goto g
q:
	as = m.G12
	if H != as {
		goto c
	}
	j = *(*float64)(unsafe.Add(a, uint32(c)+8))
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(p) {
		goto C
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+12))
	au = m.G9
	if base.F64_ne(j, base.F64_convert_i32_s(at*(1-p&3))) != 0 {
		goto a
	}
	d = au
	goto b
C:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(j)<<1) {
		goto a
	}
	I = p & 3
	if base.F64_ge(j, float64(0)) == 0 {
		goto D
	}
	if 1 < uint32(I) {
		goto a
	}
	if base.F64_lt(j, float64(1.073741824e+09)) == 0 {
		goto c
	}
	goto a
D:
	if I == 0 {
		goto a
	}
	if base.F64_gt(j, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto a
x:
	aE = m.G14
	if h != aE {
		goto E
	}
	aF = m.G9
	if c == b {
		d = aF
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aH = m.G14
	if aG != aH {
		goto c
	}
	aI = m.G10
	aJ = m.G9
	aK = m.Env.PyUnicode_Equal(m, c, b)
	a = m.M
	if aK != 0 {
		goto F
	}
	S = aI
G:
	d = S
	goto b
y:
	aB = m.G34
	if J != aB {
		goto c
	}
	k = *(*float64)(unsafe.Add(a, uint32(b)+8))
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(v) {
		goto H
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aD = m.G9
	if base.F64_ne(k, base.F64_convert_i32_s(aC*(1-v&3))) != 0 {
		goto a
	}
	d = aD
	goto b
z:
	K = 3
	L = l & K
	if L != q&K {
		goto f
	}
	N = 3
	O = int32(uint32(l) >> (uint(N) % 32))
	if base.B2i32(O-int32(uint32(q)>>(uint(N)%32)) != 0)&base.B2i32(L != 1) != 0 {
		goto f
	}
	i = O
	goto A
H:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(k)<<1) {
		goto a
	}
	R = v & 3
	if base.F64_ge(k, float64(0)) == 0 {
		goto I
	}
	if 1 < uint32(R) {
		goto a
	}
	if base.F64_lt(k, float64(1.073741824e+09)) != 0 {
		goto a
	}
	goto c
I:
	if R == 0 {
		goto a
	}
	if base.F64_gt(k, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto a
E:
	aL = m.G13
	if h != aL {
		goto u
	}
	aM = m.G9
	if c == b {
		d = aM
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aN = m.G13
	if T != aN {
		goto w
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if w != aO {
		goto a
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if aP != aQ {
		goto a
	}
	aR = m.G9
	if w == 1 {
		d = aR
		goto b
	}
	aS = m.G9
	U = 16
	aT = m.Env.Memcmp(m, c+U, b+U, w)
	a = m.M
	if aT == 0 {
		d = aS
		goto b
	}
	goto a
F:
	S = aJ
	goto G
v:
	a1 = m.G13
	if V != a1 {
		goto c
	}
	a2 = Fn2247(m, c, b)
	a = m.M
	d = a2
	goto b
}
func Fn2527(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ao, b, z, ap, r, k, aq, ar, g, as, A, at, B, s, C, au int32
	var D, av, E, aw, l, ax, F, ay, t, n, az, aA, aB, G, H, o int32
	var I, J, K, u, v, L, aC, w, aD, h, N, O, aE, aF, aG, P int32
	var d, aH, aI, x, y, Q, R, S, T, e, c, U, V, W, aJ, f int32
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, i, p, ak int32
	var al, q, am, an, j int32
	var aK int64
	_ = aB
	ao = m.G0
	b = ao - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	z = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ap
	aK = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aK
	if l3 == 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r <= -1 {
		goto a
	}
	if r == 0 {
		goto h
	}
	if l2 != 0 {
		goto i
	}
	k = 0
	aq = m.G1
	ar = Fn2467(m, l3, l1+l2<<2, b+32, k, b+24, k, r, aq+68158, k)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ar < k {
		goto p
	}
	if g != 0 {
		s = g
		goto q
	}
	as = m.G5
	A = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < A {
		goto r
	}
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = A + 1
r:
	B = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	s = B
q:
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if C != 0 {
		u = s
		v = C
		goto j
	}
	au = m.G5
	D = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < D {
		goto s
	}
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = D + 1
s:
	E = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	u = s
	v = E
j:
	L = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[94])))
	w = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[95])))
	aD = *(*int32)(unsafe.Add(a, uint32(w)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, aC, w, aD)
	a = m.M
	if h == 0 {
		goto t
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		d = h
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = N + 1
	d = h
k:
	aH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aI = m.G23
	if aH == aI {
		goto u
	}
	e = d
	c = 0
	U = b + 32 | 4
	V = -2147483648
v:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = u
	W = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aJ
	f = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[97])))
	if f == 0 {
		goto w
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = X + 1
x:
	Y = m.Env.PyObject_Vectorcall(m, e, U, V, f)
	a = m.M
	if c == 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto d
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
d:
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ab {
		goto l
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	if ac != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto m
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if Y == 0 {
		goto b
	}
	i = Y
y:
	p = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if p == 0 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ak {
		goto e
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = al
	if al != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if q == 0 {
		j = i
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < am {
		j = i
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	if an != 0 {
		j = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = i
c:
	m.G0 = b + 48
	return j
a:
	o = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if o == 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < I {
		goto f
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = J
	if J != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	K = m.G1
	Fn2362(m, K+68132, 1699, K+2486)
	a = m.M
	j = 0
	goto c
p:
	if g == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < G {
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	if H != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 68158
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 20997
	az = m.G15
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, n+99579, b)
	a = m.M
	goto a
h:
	if l2 != 0 {
		goto i
	}
	aw = m.G5
	l = *(*int32)(unsafe.Add(a, uint32(aw)))
	if l < 1073741824 {
		goto z
	}
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ax
n:
	t = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	u = t
	v = t
	goto j
z:
	F = m.G5
	*(*int32)(unsafe.Add(a, uint32(F))) = l + 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	if l == 1073741823 {
		goto n
	}
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(ay))) = l + 2
	goto n
b:
	aj = m.G1
	Fn2362(m, aj+68132, 1700, aj+2486)
	a = m.M
	i = 0
	goto y
t:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto A
	}
	aE = m.G18
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_GivenExceptionMatches(m, O, aF)
	a = m.M
	if aG == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
A:
	P = Fn2378(m, w)
	a = m.M
	if P == 0 {
		goto b
	}
	d = P
	goto k
u:
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Q {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Q + 1
B:
	R = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < R {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = R + 1
C:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		goto o
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	e = x
	c = y
	U = b + 32
	V = 1
	goto v
w:
	if c == 0 {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto g
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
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
func Fn2536(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ao, b, z, ap, r, k, aq, ar, g, as, A, at, B, s, C, au int32
	var D, av, E, aw, l, ax, F, ay, t, n, az, aA, aB, G, H, o int32
	var I, J, K, u, v, L, aC, w, aD, h, N, O, aE, aF, aG, P int32
	var d, aH, aI, x, y, Q, R, S, T, e, c, U, V, W, aJ, f int32
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, i, p, ak int32
	var al, q, am, an, j int32
	var aK int64
	_ = aB
	ao = m.G0
	b = ao - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	z = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ap
	aK = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aK
	if l3 == 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r <= -1 {
		goto a
	}
	if r == 0 {
		goto h
	}
	if l2 != 0 {
		goto i
	}
	k = 0
	aq = m.G1
	ar = Fn2467(m, l3, l1+l2<<2, b+32, k, b+24, k, r, aq+66938, k)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ar < k {
		goto p
	}
	if g != 0 {
		s = g
		goto q
	}
	as = m.G5
	A = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < A {
		goto r
	}
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = A + 1
r:
	B = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	s = B
q:
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if C != 0 {
		u = s
		v = C
		goto j
	}
	au = m.G5
	D = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < D {
		goto s
	}
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = D + 1
s:
	E = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	u = s
	v = E
j:
	L = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[94])))
	w = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[95])))
	aD = *(*int32)(unsafe.Add(a, uint32(w)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, aC, w, aD)
	a = m.M
	if h == 0 {
		goto t
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		d = h
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = N + 1
	d = h
k:
	aH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aI = m.G23
	if aH == aI {
		goto u
	}
	e = d
	c = 0
	U = b + 32 | 4
	V = -2147483648
v:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = u
	W = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aJ
	f = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[97])))
	if f == 0 {
		goto w
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = X + 1
x:
	Y = m.Env.PyObject_Vectorcall(m, e, U, V, f)
	a = m.M
	if c == 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto d
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
d:
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ab {
		goto l
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	if ac != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto m
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if Y == 0 {
		goto b
	}
	i = Y
y:
	p = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if p == 0 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ak {
		goto e
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = al
	if al != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if q == 0 {
		j = i
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < am {
		j = i
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	if an != 0 {
		j = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = i
c:
	m.G0 = b + 48
	return j
a:
	o = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if o == 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < I {
		goto f
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = J
	if J != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	K = m.G1
	Fn2362(m, K+66912, 2167, K+2486)
	a = m.M
	j = 0
	goto c
p:
	if g == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < G {
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	if H != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 66938
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 20997
	az = m.G15
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, n+99579, b)
	a = m.M
	goto a
h:
	if l2 != 0 {
		goto i
	}
	aw = m.G5
	l = *(*int32)(unsafe.Add(a, uint32(aw)))
	if l < 1073741824 {
		goto z
	}
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ax
n:
	t = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	u = t
	v = t
	goto j
z:
	F = m.G5
	*(*int32)(unsafe.Add(a, uint32(F))) = l + 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	if l == 1073741823 {
		goto n
	}
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(ay))) = l + 2
	goto n
b:
	aj = m.G1
	Fn2362(m, aj+66912, 2168, aj+2486)
	a = m.M
	i = 0
	goto y
t:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto A
	}
	aE = m.G18
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_GivenExceptionMatches(m, O, aF)
	a = m.M
	if aG == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
A:
	P = Fn2378(m, w)
	a = m.M
	if P == 0 {
		goto b
	}
	d = P
	goto k
u:
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Q {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Q + 1
B:
	R = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < R {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = R + 1
C:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		goto o
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	e = x
	c = y
	U = b + 32
	V = 1
	goto v
w:
	if c == 0 {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto g
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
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
func Fn2684(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, b, C, al, l, D, t, E, u, F, am, an, v, G, w, H int32
	var n, ao, ap, aq, ar, as, I, x, y, J, at, K, L, z, f, g int32
	var au, av, aw, ax, N, h, c, ay, d, az, O, aA, P, aB, aC, Q int32
	var o, R, aD, S, aE, T, aF, aG, U, V, W, X, A, Y, p, Z int32
	var aa, B, i, ab, ac, e, ad, ae, j, q, aH, aI, aJ, r, af, ag int32
	var s, ah, ai, aj, k int32
	var aK int64
	_, _ = aq, aJ
	ak = m.G0
	b = ak - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	C = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = al
	aK = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aK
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
	D = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 20997
	ao = m.G15
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, n+99579, b)
	a = m.M
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	aj = m.G1
	Fn2633(m, aj+73319, 50, aj+1275)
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
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		goto c
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ag
	if ag != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 20997
	aH = m.G15
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, q+99579, b+32)
	a = m.M
	goto b
q:
	j = f + 2
	goto a
r:
	j = f + 3
	goto a
e:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ay = m.G36
	d = Fn2638(m, ay, b+60, -2147483648)
	a = m.M
	if d == 0 {
		goto s
	}
	az = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[101])))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aA)+76))
	if P == 0 {
		goto t
	}
	aB = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, c, O, d)
	a = m.M
	Q = aB
u:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if Q < 0 {
		goto v
	}
	if 1073741823 < o {
		goto l
	}
	R = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	aD = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[102])))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aE)+76))
	if T == 0 {
		goto w
	}
	aF = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, c, S, h)
	a = m.M
	U = aF
x:
	if 0 <= U {
		goto y
	}
	p = 52
g:
	Z = m.G1
	Fn2633(m, Z+73319, p, Z+1275)
	a = m.M
	i = 0
h:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		e = i
		goto i
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		e = i
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = i
i:
	if h == 0 {
		k = e
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ad {
		k = e
		goto d
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		k = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	k = e
	goto d
m:
	I = (2 - l2) & 3
	if I == 0 {
		z = l2
		goto z
	}
	x = l2
	y = b + 72 + l2<<2
	J = I
A:
	at = *(*int32)(unsafe.Add(a, uint32(y)))
	if at == 0 {
		j = x
		goto a
	}
	K = x + 1
	L = J + -1
	if L != 0 {
		x = K
		y = y + 4
		J = L
		goto A
	}
	z = K
z:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = z
	g = b + 72 + z<<2
B:
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	if au == 0 {
		j = f
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if av != 0 {
		goto C
	}
	j = f + 1
	goto a
n:
	ar = m.G1
	as = Fn2679(m, l3, D, b+56, b+72, l2, l, ar+76841)
	a = m.M
	if as < 0 {
		goto b
	}
	goto m
j:
	if l2 != 2 {
		goto p
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto e
k:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < F {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = F + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	am = m.G1
	an = Fn2679(m, l3, D, b+56, b+72, l2, l, am+76841)
	a = m.M
	if an < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto m
o:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < E {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = E + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto k
C:
	aw = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aw == 0 {
		goto q
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if ax == 0 {
		goto r
	}
	N = f + 4
	if N != 2 {
		f = N
		g = g + 16
		goto B
	}
	goto e
s:
	aa = m.G1
	Fn2633(m, aa+73319, 51, aa+1275)
	a = m.M
	B = 0
	if c == B {
		e = B
		goto i
	}
	i = B
	goto h
t:
	aC = m.Env.PyObject_SetAttr(m, c, O, d)
	a = m.M
	Q = aC
	goto u
v:
	A = 51
	if 1073741823 < o {
		p = A
		goto g
	}
	Y = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		p = A
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	p = A
	goto g
w:
	aG = m.Env.PyObject_SetAttr(m, c, S, h)
	a = m.M
	U = aG
	goto x
y:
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
func Fn3680(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aD = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[103])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 63694
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 100125
	av = m.G15
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, r+99579, b)
	a = m.M
a:
	al = m.G1
	Fn3569(m, al+63686, 220, al+2468)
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
	ap = Fn3624(m, l3, l1+l2<<2, b+56, b+68, l2, w, ao+63694)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 63694
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 100125
	aq = m.G15
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, p+99579, b+32)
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
	Fn3552(m, j)
	a = m.M
	aA = m.G18
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = Fn3656(m, h, aB)
	a = m.M
	if aC != 0 {
		goto z
	}
	Fn3634(m, h, e, l, f)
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
	Fn3569(m, ai+63686, n, ai+2468)
	a = m.M
	d = 0
	goto b
z:
	U = m.G1
	Fn3569(m, U+63686, 225, U+2468)
	a = m.M
	Fn3633(m, h, b+56, b+76, b+72)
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
	Fn3634(m, h, e, l, f)
	a = m.M
	d = V
	goto b
A:
	Fn3634(m, h, e, l, f)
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
func Fn3837(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, an, b, ao, u, v, A, ap, aq, e, o, ar, as, at, p, B int32
	var c, f, q, au, av, aw, C, D, ax, E, ay, F, az, aA, G, H int32
	var I, J, aB, w, aC, k, K, L, aD, aE, aF, N, d, aG, aH, x int32
	var y, O, P, Q, R, l, S, i, T, U, g, V, W, X, Y, aI int32
	var Z, aJ, aa, aK, aL, ab, ac, ad, ae, af, ag, r, s, ah, ai, h int32
	var aj, j, t, ak, al, am, n int32
	var aM int64
	_, _ = at, aw
	z = 0
	an = m.G0
	b = an - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	ao = m.G1
	aM = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aM
	if l3 == z {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto b
	}
	if u == 0 {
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
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 100125
	au = m.G15
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, q+99579, b)
	a = m.M
b:
	am = m.G1
	Fn3764(m, am+74057, 213, am+1116)
	a = m.M
	n = 0
c:
	m.G0 = b + 64
	return n
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if t == 0 {
		n = j
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ak {
		n = j
		goto c
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = al
	if al != 0 {
		n = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	n = j
	goto c
a:
	aj = m.G1
	Fn3764(m, aj+74057, h, aj+1116)
	a = m.M
	j = 0
	goto d
q:
	ax = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[105])))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F = *(*int32)(unsafe.Add(a, uint32(ay)+76))
	if F == 0 {
		goto r
	}
	az = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, c, E, f)
	a = m.M
	G = az
s:
	if 0 <= G {
		goto t
	}
	r = f
	s = 215
u:
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ah {
		h = s
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ai
	if ai != 0 {
		h = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	h = s
	goto a
v:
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
e:
	f = m.Env.PyDict_New(m)
	a = m.M
	if f != 0 {
		goto q
	}
	h = 215
	goto a
g:
	if l2 != 1 {
		goto p
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < B {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = B + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	c = p
	goto e
h:
	ap = m.G1
	aq = Fn3804(m, l3, l1+l2<<2, b+56, b+52, l2, u, ap+76841)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aq < 0 {
		goto v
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
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 100125
	ar = m.G15
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, o+99579, b+32)
	a = m.M
	goto b
o:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < A {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = A + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	goto h
r:
	aA = m.Env.PyObject_SetAttr(m, c, E, f)
	a = m.M
	G = aA
	goto s
t:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		goto i
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	J = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[106])))
	w = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[107])))
	aC = *(*int32)(unsafe.Add(a, uint32(w)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aB, w, aC)
	a = m.M
	if k == 0 {
		goto y
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < K {
		d = k
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = K + 1
	d = k
j:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aH = m.G23
	if aG == aH {
		goto z
	}
	l = d
	S = b + 60
	i = 0
	T = -2147483647
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	U = 0
	g = Fn3757(m, l, S, T, U)
	a = m.M
	if i == U {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < V {
		goto f
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = W
	if W != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
f:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto k
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	if g != 0 {
		goto B
	}
	h = 217
	goto a
y:
	L = m.Env.PyErr_Occurred(m)
	a = m.M
	if L == 0 {
		goto l
	}
	aD = m.G18
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_GivenExceptionMatches(m, L, aE)
	a = m.M
	if aF != 0 {
		goto C
	}
	h = 217
	goto a
l:
	N = Fn3770(m, w)
	a = m.M
	if N != 0 {
		d = N
		goto j
	}
	h = 217
	goto a
C:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
z:
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < O {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = O + 1
D:
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < P {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = P + 1
E:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto m
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	l = x
	S = b + 56
	i = y
	T = 2
	goto A
B:
	aI = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[108])))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(aJ)+76))
	if aa == 0 {
		goto F
	}
	aK = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, c, Z, g)
	a = m.M
	ab = aK
G:
	if 0 <= ab {
		goto H
	}
	r = g
	s = 217
	goto u
F:
	aL = m.Env.PyObject_SetAttr(m, c, Z, g)
	a = m.M
	ab = aL
	goto G
H:
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		goto n
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	if ad != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	ae = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < af {
		j = ae
		goto d
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = af + 1
	j = ag
	goto d
}
func Fn4285(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var as, b, s, x, at, au, av, y, j, aw, ax, ay, az, z, A, aA int32
	var aB, aC, B, C, f, D, g, E, c, F, aD, aE, t, G, aF, aG int32
	var aH, H, aI, I, aJ, aK, h, k, u, J, aL, K, L, l, r, N int32
	var aM, aN, aO, O, aP, d, aQ, aR, v, w, P, Q, R, S, n, T int32
	var i, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, o int32
	var p, ai, aj, ak, al, am, an, ao, ap, e, aq, ar, q int32
	_, _, _ = az, aC, aO
	as = m.G0
	b = as - 64
	m.G0 = b
	if l2 == 0 {
		goto c
	}
	s = 0
	x = m.Env.PyDict_Size(m, l2)
	a = m.M
	if x < s {
		q = s
		goto a
	}
	if x == 0 {
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at)+87)))
	if au&4 != 0 {
		goto c
	}
	av = m.Env.PyArg_ValidateKeywordArguments(m, l2)
	a = m.M
	if av == 0 {
		q = s
		goto a
	}
c:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < y {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = y + 1
m:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if j == 3 {
		goto n
	}
	if j < 4 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3
	aw = m.G1
	ax = m.G26
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, aw+99663, b+16)
	a = m.M
e:
	B = m.G1
	Fn4056(m, B+65281, 847, B+2134)
	a = m.M
	e = 0
b:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aq {
		q = e
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = ar
	if ar != 0 {
		q = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
	q = e
a:
	m.G0 = b + 64
	return q
n:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < D {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = D + 1
p:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < E {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = E + 1
q:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = F + 1
r:
	aD = m.G5
	if c != aD {
		goto s
	}
	aE = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[110])))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		l = t
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[110])))
	l = aG
f:
	r = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if r != 0 {
		goto t
	}
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = N + 29054
	aM = m.G16
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, N+54049, b)
	a = m.M
u:
	ae = 852
	af = l
v:
	ag = m.G1
	Fn4056(m, ag+65281, ae, ag+2134)
	a = m.M
	ah = af
w:
	o = 0
	p = ah
x:
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto g
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ak {
		goto h
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	if al != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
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
	if p == 0 {
		e = o
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ao {
		e = o
		goto b
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ap
	if ap != 0 {
		e = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	e = o
	goto b
o:
	if j < 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	z = m.G1
	if j == 1 {
		goto y
	}
	A = 20997
z:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + A
	aA = m.G26
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, z+42843, b+32)
	a = m.M
	goto e
y:
	A = 100125
	goto z
A:
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto j
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	ad = m.G1
	Fn4056(m, ad+65281, 851, ad+2134)
	a = m.M
	ah = 0
	goto w
s:
	aH = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[109])))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aI)+72))
	if I == 0 {
		goto B
	}
	aJ = m.T0[I].(func(*base.Module, int32, int32) int32)(m, c, H)
	a = m.M
	h = aJ
C:
	if h != 0 {
		goto D
	}
	ae = 851
	af = 0
	goto v
B:
	aK = m.Env.PyObject_GetAttr(m, c, H)
	a = m.M
	h = aK
	goto C
D:
	k = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if k == 0 {
		goto A
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < J {
		K = u
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = J + 1
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	K = aL
E:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = K
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
F:
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = c
	l = k
	goto f
t:
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < O {
		d = r
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = O + 1
	aP = *(*int32)(unsafe.Add(a, uint32(C)+12))
	d = aP
G:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aR = m.G23
	if aQ == aR {
		goto H
	}
	n = d
	T = b + 48 | 4
	i = 0
	U = -2147483645
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i
	V = 0
	W = Fn4081(m, n, T, U, V)
	a = m.M
	if i == V {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < X {
		goto d
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Y
	if Y != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
d:
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Z {
		goto k
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aa
	if aa != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	if W == 0 {
		goto u
	}
	o = W
	p = l
	goto x
H:
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < P {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = P + 1
J:
	Q = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Q {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = Q + 1
K:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto l
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	n = v
	T = b + 48
	i = w
	U = 4
	goto I
}
func Fn4609(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, aj, b, ak, s, t, y, al, am, f, n, an, ao, ap, o, z int32
	var e, A, aq, u, ar, h, B, p, as, at, au, C, D, E, av, aw int32
	var ax, F, d, ay, G, az, H, aA, aB, c, q, I, J, K, aC, aD int32
	var i, L, N, aE, aF, v, w, O, P, Q, R, j, S, g, T, U int32
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, k, r, ag, ah, ai int32
	var l int32
	var aG int64
	_, _ = ap, au
	x = 0
	aj = m.G0
	b = aj - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	ak = m.G1
	aG = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aG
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 58171
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 100125
	as = m.G15
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, p+99579, b)
	a = m.M
b:
	ai = m.G1
	Fn4474(m, ai+58157, 545, ai+858)
	a = m.M
	l = 0
c:
	m.G0 = b + 64
	return l
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if r == 0 {
		l = k
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		l = k
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ah
	if ah != 0 {
		l = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	l = k
	goto c
a:
	af = m.G1
	Fn4474(m, af+58157, 546, af+858)
	a = m.M
	k = 0
	goto i
d:
	ay = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[114])))
	az = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = *(*int32)(unsafe.Add(a, uint32(az)+72))
	if H == 0 {
		goto r
	}
	aA = m.T0[H].(func(*base.Module, int32, int32) int32)(m, d, G)
	a = m.M
	c = aA
s:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto t
	}
	if 1073741823 < q {
		goto j
	}
	I = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = J + 1
u:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	aC = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	i = m.Env.PyObject_VectorcallMethod(m, aD, b+56, int32(-2147483647), K)
	a = m.M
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
	if i == 0 {
		goto v
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = m.G23
	if aE == aF {
		goto w
	}
	j = c
	S = b + 60
	g = 0
	T = -2147483647
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	U = Fn4480(m, j, S, T)
	a = m.M
	if g == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		goto e
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
e:
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < X {
		goto l
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Y
	if Y != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Z {
		goto m
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	if aa != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	if U == 0 {
		goto a
	}
	k = U
	goto i
y:
	E = m.Env.PyErr_Occurred(m)
	a = m.M
	if E == 0 {
		goto z
	}
	av = m.G18
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_GivenExceptionMatches(m, E, aw)
	a = m.M
	if ax == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
z:
	F = Fn4498(m, u)
	a = m.M
	if F == 0 {
		goto a
	}
	d = F
	goto d
A:
	if f == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < C {
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if D != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
f:
	A = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[112])))
	u = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[113])))
	ar = *(*int32)(unsafe.Add(a, uint32(u)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, aq, u, ar)
	a = m.M
	if h == 0 {
		goto y
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < B {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = B + 1
	d = h
	goto d
g:
	if l2 != 1 {
		goto q
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < z {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = z + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	e = o
	goto f
h:
	al = m.G1
	am = Fn4553(m, l3, l1+l2<<2, b+56, b+52, l2, s, al+58171)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if am < 0 {
		goto A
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 58171
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 100125
	an = m.G15
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, n+99579, b+32)
	a = m.M
	goto b
p:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < y {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = y + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	goto h
r:
	aB = m.Env.PyObject_GetAttr(m, d, G)
	a = m.M
	c = aB
	goto s
n:
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	goto a
v:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto a
	}
	ae = c
	goto n
t:
	if 1073741823 < q {
		goto a
	}
	ab = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab == 0 {
		ae = d
		goto n
	}
	goto a
w:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < O {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = O + 1
D:
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < P {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = P + 1
E:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto o
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	j = v
	S = b + 56
	g = w
	T = 2
	goto x
}
func Fn4611(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, aj, b, ak, s, t, y, al, am, f, n, an, ao, ap, o, z int32
	var e, A, aq, u, ar, h, B, p, as, at, au, C, D, E, av, aw int32
	var ax, F, d, ay, G, az, H, aA, aB, c, q, I, J, K, aC, aD int32
	var i, L, N, aE, aF, v, w, O, P, Q, R, j, S, g, T, U int32
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, k, r, ag, ah, ai int32
	var l int32
	var aG int64
	_, _ = ap, au
	x = 0
	aj = m.G0
	b = aj - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	ak = m.G1
	aG = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aG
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 58171
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 100125
	as = m.G15
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, p+99579, b)
	a = m.M
b:
	ai = m.G1
	Fn4474(m, ai+58157, 550, ai+858)
	a = m.M
	l = 0
c:
	m.G0 = b + 64
	return l
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if r == 0 {
		l = k
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		l = k
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ah
	if ah != 0 {
		l = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	l = k
	goto c
a:
	af = m.G1
	Fn4474(m, af+58157, 551, af+858)
	a = m.M
	k = 0
	goto i
d:
	ay = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[116])))
	az = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = *(*int32)(unsafe.Add(a, uint32(az)+72))
	if H == 0 {
		goto r
	}
	aA = m.T0[H].(func(*base.Module, int32, int32) int32)(m, d, G)
	a = m.M
	c = aA
s:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto t
	}
	if 1073741823 < q {
		goto j
	}
	I = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = J + 1
u:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	aC = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	i = m.Env.PyObject_VectorcallMethod(m, aD, b+56, int32(-2147483647), K)
	a = m.M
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
	if i == 0 {
		goto v
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = m.G23
	if aE == aF {
		goto w
	}
	j = c
	S = b + 60
	g = 0
	T = -2147483647
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	U = Fn4480(m, j, S, T)
	a = m.M
	if g == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		goto e
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
e:
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < X {
		goto l
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Y
	if Y != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Z {
		goto m
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	if aa != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	if U == 0 {
		goto a
	}
	k = U
	goto i
y:
	E = m.Env.PyErr_Occurred(m)
	a = m.M
	if E == 0 {
		goto z
	}
	av = m.G18
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_GivenExceptionMatches(m, E, aw)
	a = m.M
	if ax == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
z:
	F = Fn4498(m, u)
	a = m.M
	if F == 0 {
		goto a
	}
	d = F
	goto d
A:
	if f == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < C {
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if D != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
f:
	A = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[112])))
	u = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[113])))
	ar = *(*int32)(unsafe.Add(a, uint32(u)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, aq, u, ar)
	a = m.M
	if h == 0 {
		goto y
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < B {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = B + 1
	d = h
	goto d
g:
	if l2 != 1 {
		goto q
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < z {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = z + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	e = o
	goto f
h:
	al = m.G1
	am = Fn4553(m, l3, l1+l2<<2, b+56, b+52, l2, s, al+58171)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if am < 0 {
		goto A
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 58171
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 100125
	an = m.G15
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, n+99579, b+32)
	a = m.M
	goto b
p:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < y {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = y + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	goto h
r:
	aB = m.Env.PyObject_GetAttr(m, d, G)
	a = m.M
	c = aB
	goto s
n:
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	goto a
v:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto a
	}
	ae = c
	goto n
t:
	if 1073741823 < q {
		goto a
	}
	ab = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab == 0 {
		ae = d
		goto n
	}
	goto a
w:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < O {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = O + 1
D:
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < P {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = P + 1
E:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto o
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	j = v
	S = b + 56
	g = w
	T = 2
	goto x
}
func Fn5062(m *base.Module) int32 {
	a := m.M
	var I, b, r, c, g, J, K, L, N, O, P, Q, R, s, e, S int32
	var T, U, V, W, X, Y, Z, aa, t, d, ab, ac, ad, ae, af, ag int32
	var ah, ai, aj, ak, al, am, an, u, n, ao, ap, aq, ar, as, v, j int32
	var at, au, av, aw, ax, ay, az, w, h, aA, aB, aC, aD, aE, aF, aG int32
	var aH, x, k, aI, y, aJ, aK, aL, aM, aN, z, i, aO, aP, aQ, aR int32
	var aS, aT, aU, aV, A, l, aW, aX, aY, aZ, a0, a1, a2, B, f, a3 int32
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, C, D, E, p, F, q, G int32
	var H, o int32
	var bd, be int64
	I = m.G0
	b = I - 96
	m.G0 = b
	r = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		o = r
		goto b
	}
	g = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = J
	K = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	L = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	N = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	O = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O
	P = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[122])))
	Q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[123])))
	R = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[124])))
	s = Fn5073(m, b+44, b+48, P, Q, R, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[125]))) = s
	if s == 0 {
		goto a
	}
	e = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = S
	T = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = T
	U = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U
	V = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	W = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	bd = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = bd
	X = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[122])))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[132])))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[133])))
	t = Fn5073(m, b+40, b+48, Y, Z, aa, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[134]))) = t
	if t == 0 {
		goto a
	}
	d = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ab
	be = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = be
	ac = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[122])))
	am = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[142])))
	an = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[143])))
	u = Fn5073(m, b+36, b+48, al, am, an, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[144]))) = u
	if u == 0 {
		goto a
	}
	n = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[122])))
	ar = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[127])))
	as = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[146])))
	v = Fn5073(m, b+32, b+48, aq, ar, as, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[147]))) = v
	if v == 0 {
		goto a
	}
	j = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = at
	au = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = au
	av = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[122])))
	ay = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[151])))
	az = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[152])))
	w = Fn5073(m, b+28, b+48, ax, ay, az, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[153]))) = w
	if w == 0 {
		goto a
	}
	h = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[122])))
	aG = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[156])))
	aH = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[157])))
	x = Fn5073(m, b+24, b+48, aF, aG, aH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[158]))) = x
	if x == 0 {
		goto a
	}
	k = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aI
	y = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	aJ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[122])))
	aN = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[161])))
	z = Fn5073(m, b+20, b+48, aM, y, aN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[162]))) = z
	if z == 0 {
		goto a
	}
	i = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[122])))
	aU = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[165])))
	aV = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[166])))
	A = Fn5073(m, b+16, b+48, aT, aU, aV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[167]))) = A
	if A == 0 {
		goto a
	}
	l = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[122])))
	a1 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[171])))
	a2 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[172])))
	B = Fn5073(m, b+12, b+48, a0, a1, a2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[173]))) = B
	if B == 0 {
		goto a
	}
	f = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[122])))
	bb = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[178])))
	bc = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[179])))
	C = Fn5073(m, b+8, b+48, ba, bb, bc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[180]))) = C
	if C == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		o = 0
		goto b
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	p = 0
	if E == p {
		H = p
		goto c
	}
	o = p
b:
	m.G0 = b + 96
	return o
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = H
	goto b
a:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		o = r
		goto b
	}
	q = -1
	G = F + q
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		o = q
		goto b
	}
	H = q
	goto c
}
func Fn5540(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, ar, b, c, G, u, v, H, w, I, x, J, as, at, K, au int32
	var g, L, y, N, av, O, aw, P, z, ax, h, ay, az, aA, i, Q int32
	var R, A, j, S, T, k, U, B, C, D, V, aB, l, W, E, aC int32
	var X, aD, Y, n, o, aE, F, p, Z, aa, q, ab, ac, r, ad, ae int32
	var af, ag, d, aF, ah, ai, aj, aG, aH, aI, s, ak, al, t, am, an int32
	var ao, ap, aq, e int32
	var aJ, aK int64
	_, _, _ = aA, aF, aI
	f = 0
	ar = m.G0
	b = ar - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == f {
		e = f
		goto a
	}
	G = m.G1
	aJ = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aK
	if l3 == 0 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto d
	}
	if u == 0 {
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
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 76841
	aF = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto s
	}
	ah = d + 4790
t:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	if l2 < 1 {
		goto u
	}
	ai = 3
v:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ai
	if l2 < 1 {
		goto w
	}
	aj = d + 20997
x:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aj
	aG = m.G15
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, d+99579, b)
	a = m.M
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if s == 0 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ak {
		goto e
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = al
	if al != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if t == 0 {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= ao {
		goto n
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aq = m.G1
	Fn5423(m, aq+76418, 28, aq+1681)
	a = m.M
	e = f
a:
	m.G0 = b + 96
	return e
c:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+80))
	F = Fn5542(m, aE, n, o, c)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if p == 0 {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Z {
		goto g
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aa
	if aa != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if q == 0 {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ab {
		goto h
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ac
	if ac != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if r == 0 {
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ad {
		goto i
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ae
	if ae != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
i:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= af {
		e = F
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		e = F
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = F
	goto a
j:
	A = 0
	switch l2 + -1 {
	case 0:
		B = A
		C = A
		goto o
	case 1:
		T = A
		goto p
	case 2:
		goto y
	default:
		goto r
	}
d:
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if i == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Q {
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = R
	if R != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
k:
	as = m.G1
	at = Fn5541(m, l3, l1+l2<<2, b+64, c, b+80, l2, u, as+76841, 1)
	a = m.M
	if at < 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if K != 0 {
		y = K
		goto z
	}
	au = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[183])))
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < L {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = L + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	y = g
z:
	N = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if N != 0 {
		z = N
		goto B
	}
	av = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < O {
		goto C
	}
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(aw))) = O + 1
C:
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	z = P
B:
	if l2 != 0 {
		n = y
		o = z
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ax != 0 {
		n = y
		o = z
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 100125
	ay = m.G15
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, h+99579, b+32)
	a = m.M
	goto d
l:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	goto k
m:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	goto l
q:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	goto m
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	if B != 0 {
		E = B
		goto H
	}
	aB = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[183])))
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < W {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = W + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l
	E = l
H:
	if C != 0 {
		n = E
		o = C
		goto c
	}
	aC = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < X {
		goto J
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = X + 1
J:
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Y
	n = E
	o = Y
	goto c
p:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < U {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = U + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	B = k
	C = T
	goto o
y:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = S + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	T = j
	goto p
s:
	ah = d + 5543
	goto t
u:
	ai = 1
	goto v
w:
	aj = d + 100125
	goto x
}
func Fn5585(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var an, b, E, ao, p, F, v, G, w, H, x, ap, aq, y, I, z int32
	var J, q, ar, as, at, A, au, av, K, B, C, L, aw, N, O, D int32
	var g, h, ax, ay, az, aA, P, i, c, aB, aC, Q, R, S, d, aD int32
	var aE, T, U, V, W, X, Y, e, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var Z, aN, j, aa, ab, ac, ad, k, l, ae, af, f, r, ag, ah, n int32
	var s, aO, aP, aQ, t, ai, aj, u, ak, al, am, o int32
	var aR int64
	_, _ = at, aQ
	an = m.G0
	b = an - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ao
	aR = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aR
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
		goto q
	case 1:
		goto k
	case 2:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 86133
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 20997
	ar = m.G15
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, q+99579, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ak {
		goto f
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = al
	if al != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	am = m.G1
	Fn5423(m, am+86087, 182, am+1681)
	a = m.M
	o = 0
d:
	m.G0 = b + 80
	return o
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ai {
		goto c
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aj
	if aj != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 86133
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 20997
	aO = m.G15
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, s+99579, b+32)
	a = m.M
	goto b
t:
	n = g + 2
	goto a
u:
	n = g + 3
	goto a
e:
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aC = m.G14
	if aB != aC {
		goto v
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		d = c
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Q + 1
	d = c
l:
	aD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aE = m.G14
	if aD != aE {
		goto w
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		e = i
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = T + 1
	e = i
m:
	aF = m.G5
	if d != aF {
		goto x
	}
	aG = m.G5
	aH = m.G9
	if e == aG {
		j = aH
		goto g
	}
y:
	aN = m.G10
	j = aN
g:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto n
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ac {
		k = j
		l = c
		goto h
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		k = j
		l = c
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	k = j
	l = c
h:
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ae {
		f = k
		goto i
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = af
	if af != 0 {
		f = k
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	f = k
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		o = f
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		o = f
		goto d
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ah
	if ah != 0 {
		o = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	o = f
	goto d
o:
	K = (2 - l2) & 3
	if K == 0 {
		D = l2
		goto z
	}
	B = l2
	C = b + 72 + l2<<2
	L = K
A:
	aw = *(*int32)(unsafe.Add(a, uint32(C)))
	if aw == 0 {
		n = B
		goto a
	}
	N = B + 1
	O = L + -1
	if O != 0 {
		B = N
		C = C + 4
		L = O
		goto A
	}
	D = N
z:
	if uint32(l2+1) < 3 {
		goto e
	}
	g = D
	h = b + 72 + D<<2
B:
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	if ax == 0 {
		n = g
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if ay != 0 {
		goto C
	}
	n = g + 1
	goto a
q:
	A = 0
	au = m.G1
	av = Fn5541(m, l3, F, b+56, A, b+72, l2, p, au+86133, A)
	a = m.M
	if av < A {
		goto b
	}
	goto o
j:
	if l2 != 2 {
		goto s
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < I {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = I + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < J {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = J + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	x = 0
	ap = m.G1
	aq = Fn5541(m, l3, F, b+56, x, b+72, l2, p, ap+86133, x)
	a = m.M
	if aq < x {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto o
r:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
C:
	az = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if az == 0 {
		goto t
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aA == 0 {
		goto u
	}
	P = g + 4
	if P != 2 {
		g = P
		h = h + 16
		goto B
	}
	goto e
p:
	Fn5398(m, V)
	a = m.M
	W = m.G1
	Fn5423(m, W+86087, 183, W+1681)
	a = m.M
	X = 0
	Y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Y != 0 {
		k = X
		l = Y
		goto h
	}
	f = X
	goto i
v:
	R = 0
	S = m.Env.PyObject_Str(m, c)
	a = m.M
	if S == R {
		V = R
		goto p
	}
	d = S
	goto l
w:
	U = m.Env.PyObject_Str(m, i)
	a = m.M
	if U != 0 {
		e = U
		goto m
	}
	V = d
	goto p
x:
	aI = m.G5
	if e == aI {
		goto y
	}
	aJ = m.G9
	if d == e {
		j = aJ
		goto g
	}
	aK = m.G10
	aL = m.G9
	aM = m.Env.PyUnicode_Equal(m, d, e)
	a = m.M
	if aM != 0 {
		goto H
	}
	Z = aK
I:
	j = Z
	goto g
H:
	Z = aL
	goto I
}
func Fn5656(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ar, b, D, as, v, w, E, x, F, y, at, au, G, av, k, H int32
	var z, aw, l, ax, ay, az, n, I, J, o, K, A, B, L, aA, p int32
	var N, e, O, q, C, P, aB, Q, R, g, aC, f, aD, S, T, U int32
	var aE, aF, aG, r, V, W, X, aH, Y, Z, aa, ab, c, ac, ad, aI int32
	var h, aJ, aK, aL, aM, aN, s, ae, af, i, ag, ah, ai, aj, ak, al int32
	var d, t, am, an, u, ao, ap, j int32
	var aO, aq int64
	_, _, _, _ = az, aC, aD, aG
	ar = m.G0
	b = ar - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	D = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	aO = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	if l3 == 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto e
	}
	if v == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 65149
	aD = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto r
	}
	S = f + 4790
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
	U = f + 20997
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U
	aE = m.G15
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, f+99579, b)
	a = m.M
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < V {
		goto f
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = W
	if W != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	X = m.G1
	Fn5423(m, X+65068, 485, X+1681)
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
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		goto g
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		j = d
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		j = d
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap != 0 {
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	j = d
	goto c
l:
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	d = al
	goto a
h:
	ag = m.G1
	Fn5423(m, ag+65068, 485, ag+1681)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		d = 0
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	aj = 0
	if ai != 0 {
		d = aj
		goto a
	}
	ak = i
	al = aj
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	ac = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ac {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ac + 1
x:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ad + 1
y:
	aI = m.G2
	h = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[191])))
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[192])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[193])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[194])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[195])))
	s = Fn5604(m, aJ, aI+2910, aK, c, aL, aM, aN)
	a = m.M
	if s == 0 {
		i = c
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		d = s
		goto a
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af == 0 {
		ak = c
		al = s
		goto l
	}
	d = s
	goto a
n:
	aH = *(*int32)(unsafe.Add(a, uint32(q)+152))
	Y = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, q, 0)
	a = m.M
	if Y != 0 {
		c = Y
		goto m
	}
	Z = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aa {
		i = Z
		goto h
	}
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa + 1
	i = ab
	goto h
d:
	O = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[189])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[190])))
	if P < 1 {
		goto n
	}
	aB = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if aB != 16 {
		goto n
	}
	Q = m.G1
	R = P + -1
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[190]))) = R
	g = *(*int32)(unsafe.Add(a, uint32(Q+883476+R<<2)+2796))
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aq
	*(*int64)(unsafe.Add(a, uint32(g))) = aq
	aC = m.Env.PyObject_Init(m, g, q)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
	goto m
i:
	switch l2 + -1 {
	case 0:
		A = 0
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
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < I {
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = J
	if J != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
j:
	y = 0
	at = m.G1
	au = Fn5541(m, l3, l1+l2<<2, b+56, y, b+72, l2, v, at+65149, y)
	a = m.M
	if au < y {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G != 0 {
		z = G
		goto A
	}
	av = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[188])))
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < H {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = H + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	z = k
A:
	if l2 != 0 {
		e = z
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aw != 0 {
		e = z
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 65149
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 100125
	ax = m.G15
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, l+99579, b+32)
	a = m.M
	goto e
k:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < F {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = F + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	goto j
p:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < E {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = E + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto k
o:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < L {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = L + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	if A != 0 {
		e = A
		goto d
	}
	aA = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[188])))
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < N {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = N + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	e = p
	goto d
z:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	A = o
	goto o
r:
	S = f + 5543
	goto s
t:
	T = 1
	goto u
v:
	U = f + 100125
	goto w
}
func Fn7310(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, aj, b, ak, r, s, y, t, al, am, e, n, an, ao, ap, o int32
	var z, h, A, aq, u, ar, i, B, p, as, at, au, C, D, E, av int32
	var aw, ax, F, c, ay, G, az, H, aA, aB, d, I, aC, aD, J, aE int32
	var aF, aG, f, K, L, aH, aI, v, w, N, O, P, Q, g, j, R int32
	var S, aJ, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, k int32
	var q, ag, ah, ai, l int32
	var aK int64
	_, _ = ap, au
	x = 0
	aj = m.G0
	b = aj - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	ak = m.G1
	aK = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aK
	if l3 == x {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto b
	}
	if r == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 61028
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 100125
	as = m.G15
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, p+99579, b)
	a = m.M
b:
	ai = m.G1
	Fn7086(m, ai+61001, 227, ai+964)
	a = m.M
	l = 0
c:
	m.G0 = b + 80
	return l
i:
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if q == 0 {
		l = k
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		l = k
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
		l = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	l = k
	goto c
a:
	af = m.G1
	Fn7086(m, af+61001, 229, af+964)
	a = m.M
	k = 0
	goto i
d:
	ay = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[199])))
	az = *(*int32)(unsafe.Add(a, uint32(h)+4))
	H = *(*int32)(unsafe.Add(a, uint32(az)+72))
	if H == 0 {
		goto r
	}
	aA = m.T0[H].(func(*base.Module, int32, int32) int32)(m, h, G)
	a = m.M
	d = aA
s:
	if d == 0 {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aC = m.G11
	aD = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[200])))
	if I == aC {
		goto t
	}
	aE = m.G33
	if I != aE {
		goto u
	}
t:
	aF = Fn7283(m, d, J)
	a = m.M
	f = aF
v:
	if f == 0 {
		goto j
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		goto k
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aI = m.G23
	if aH == aI {
		goto w
	}
	g = 0
	j = c
	R = b + 68
	S = -2147483646
x:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	aJ = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	T = 0
	U = Fn7097(m, j, R, S, T)
	a = m.M
	if g == T {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		goto e
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
e:
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto l
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Y
	if Y != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Z {
		goto m
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	if aa != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	if U == 0 {
		goto a
	}
	k = U
	goto i
y:
	E = m.Env.PyErr_Occurred(m)
	a = m.M
	if E == 0 {
		goto z
	}
	av = m.G18
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_GivenExceptionMatches(m, E, aw)
	a = m.M
	if ax == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
z:
	F = Fn7102(m, u)
	a = m.M
	if F == 0 {
		goto a
	}
	c = F
	goto d
A:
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
f:
	A = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[197])))
	u = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[198])))
	ar = *(*int32)(unsafe.Add(a, uint32(u)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aq, u, ar)
	a = m.M
	if i == 0 {
		goto y
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < B {
		c = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = B + 1
	c = i
	goto d
g:
	if l2 != 1 {
		goto q
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < z {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = z + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	h = o
	goto f
h:
	t = 0
	al = m.G1
	am = Fn7271(m, l3, l1+l2<<2, b+64, t, b+60, l2, r, al+61028, t)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if am < t {
		goto A
	}
	if l2 != 0 {
		h = e
		goto f
	}
	if e != 0 {
		h = e
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 61028
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 100125
	an = m.G15
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, n+99579, b+32)
	a = m.M
	goto b
p:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < y {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = y + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	goto h
r:
	aB = m.Env.PyObject_GetAttr(m, h, G)
	a = m.M
	d = aB
	goto s
j:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto n
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if d == 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto a
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
u:
	aG = m.Env.PyObject_GetItem(m, d, J)
	a = m.M
	f = aG
	goto v
w:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < N {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = N + 1
D:
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < O {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = O + 1
E:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto o
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	g = w
	j = v
	R = b + 64
	S = 3
	goto x
}
func Fn8583(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aq, b, D, ar, v, w, E, x, F, as, at, G, au, k, H, y int32
	var av, l, aw, ax, ay, n, I, J, o, K, z, A, L, az, p, N int32
	var e, O, q, B, P, aA, Q, R, f, aB, g, aC, S, T, U, aD int32
	var aE, aF, r, V, W, X, aG, Y, Z, aa, ab, c, ac, ad, aH, h int32
	var aI, aJ, aK, aL, aM, s, ae, af, i, ag, ah, ai, aj, ak, al, d int32
	var t, am, an, u, ao, ap, j int32
	var aN, C int64
	_, _, _, _ = ay, aB, aC, aF
	aq = m.G0
	b = aq - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	D = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar
	aN = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[202])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aN
	if l3 == 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto e
	}
	if v == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 35450
	aC = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto r
	}
	S = g + 4790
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
	U = g + 20997
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U
	aD = m.G15
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, g+99579, b)
	a = m.M
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < V {
		goto f
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = W
	if W != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	X = m.G1
	Fn8351(m, X+35419, 136, X+1011)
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
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		goto g
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		j = d
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		j = d
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap != 0 {
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	j = d
	goto c
l:
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	d = al
	goto a
h:
	ag = m.G1
	Fn8351(m, ag+35419, 136, ag+1011)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		d = 0
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	aj = 0
	if ai != 0 {
		d = aj
		goto a
	}
	ak = i
	al = aj
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = B
	ac = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ac {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ac + 1
x:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ad + 1
y:
	aH = m.G2
	h = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[206])))
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[207])))
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[208])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[209])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[210])))
	s = Fn8555(m, aI, aH+4648, aJ, c, aK, aL, aM)
	a = m.M
	if s == 0 {
		i = c
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		d = s
		goto a
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af == 0 {
		ak = c
		al = s
		goto l
	}
	d = s
	goto a
n:
	aG = *(*int32)(unsafe.Add(a, uint32(q)+152))
	Y = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, q, 0)
	a = m.M
	if Y != 0 {
		c = Y
		goto m
	}
	Z = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aa {
		i = Z
		goto h
	}
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa + 1
	i = ab
	goto h
d:
	O = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[204])))
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[205])))
	if P < 1 {
		goto n
	}
	aA = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if aA != 24 {
		goto n
	}
	Q = m.G1
	R = P + -1
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[205]))) = R
	f = *(*int32)(unsafe.Add(a, uint32(Q+906820+R<<2)+1228))
	C = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = C
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(f))) = C
	aB = m.Env.PyObject_Init(m, f, q)
	a = m.M
	m.Env.PyObject_GC_Track(m, f)
	a = m.M
	c = f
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
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < I {
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = J
	if J != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
j:
	as = m.G1
	at = Fn8542(m, l3, l1+l2<<2, b+56, b+72, l2, v, as+35450)
	a = m.M
	if at < 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G != 0 {
		y = G
		goto A
	}
	au = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[203])))
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < H {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = H + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	y = k
A:
	if l2 != 0 {
		e = y
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if av != 0 {
		e = y
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 35450
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 100125
	aw = m.G15
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, l+99579, b+32)
	a = m.M
	goto e
k:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < F {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = F + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	goto j
p:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < E {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = E + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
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
		e = z
		goto d
	}
	az = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[203])))
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < N {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = N + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	e = p
	goto d
z:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	z = o
	goto o
r:
	S = g + 5543
	goto s
t:
	T = 1
	goto u
v:
	U = g + 100125
	goto w
}
func Fn8697(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, ak, b, B, s, t, C, u, D, v, E, w, al, am, F, an int32
	var G, ao, H, g, ap, x, aq, h, I, y, z, J, A, K, ar, L int32
	var as, at, e, au, N, O, av, aw, ax, c, ay, i, P, Q, R, az int32
	var aA, S, T, U, V, d, j, W, X, k, Y, Z, l, aa, ab, ac int32
	var n, aB, aC, aD, o, ad, ae, p, af, ag, q, ah, ai, aj, f int32
	var aE, aF int64
	_, _, _ = au, ax, aD
	r = 0
	ak = m.G0
	b = ak - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	B = m.G1
	aE = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aF
	if l3 == r {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto e
	}
	if s == 0 {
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
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 77068
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e + 20997
	au = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto t
	}
	N = e + 4790
u:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N
	if l2 < 2 {
		goto v
	}
	O = 3
w:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	av = m.G15
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, e+99579, b)
	a = m.M
a:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if p == 0 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < af {
		goto f
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ag
	if ag != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if q == 0 {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ah {
		goto g
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ai
	if ai != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	aj = m.G1
	Fn8629(m, aj+76967, 57, aj+2648)
	a = m.M
	f = 0
b:
	m.G0 = b + 96
	return f
e:
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if o == 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ad {
		goto a
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ae
	if ae != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 77068
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 20997
	aB = m.G15
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, n+99579, b+32)
	a = m.M
	goto e
c:
	j = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if j == 0 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		goto h
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = X
	if X != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	k = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if k == 0 {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Y {
		goto i
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Z
	if Z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	l = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if l == 0 {
		f = d
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aa {
		f = d
		goto b
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ab
	if ab != 0 {
		f = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	f = d
	goto b
x:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Q + 1
y:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	S = m.Env.PyObject_VectorcallMethod(m, aA, b+64, int32(-2147483647), R)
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
	if S != 0 {
		d = S
		goto c
	}
	V = m.G1
	Fn8629(m, V+76967, 60, V+2648)
	a = m.M
	d = 0
	goto c
p:
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		d = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = P + 1
	d = i
	goto c
d:
	ay = m.G5
	if c != ay {
		goto x
	}
	goto p
j:
	switch l2 + -2 {
	case 0:
		y = r
		goto q
	case 1:
		goto z
	default:
		goto s
	}
k:
	w = 0
	al = m.G1
	am = Fn8691(m, l3, l1+l2<<2, b+64, w, b+80, l2, s, al+77068, w)
	a = m.M
	if am < w {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if F != 0 {
		g = F
		goto A
	}
	an = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < G {
		goto B
	}
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(ao))) = G + 1
B:
	H = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	g = H
A:
	if 1 < uint32(l2) {
		c = g
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if ap == 0 {
		ac = l2
		goto n
	}
	x = l2 + 1
	if x == 2 {
		c = g
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b+80+x<<2)))
	if aq == 0 {
		ac = x
		goto n
	}
	c = g
	goto d
l:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v
	goto k
m:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	goto l
r:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	goto m
q:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < J {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = J + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	if y != 0 {
		c = y
		goto d
	}
	ar = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < L {
		goto H
	}
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(as))) = L + 1
H:
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = at
	goto p
z:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < I {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = I + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	y = h
	goto q
t:
	N = e + 5543
	goto u
v:
	O = 2
	goto w
}
func Fn8821(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var au, j, s, y, av, z, A, aw, t, ax, k, B, C, ay, az, aA int32
	var D, d, aB, E, aC, F, aD, aE, b, G, H, I, J, aF, u, aG int32
	var l, K, L, aH, aI, aJ, N, e, aK, O, aL, P, aM, aN, f, Q int32
	var R, aO, S, aP, T, aQ, aR, c, U, V, aS, W, aT, aU, v, X int32
	var aV, aW, aX, aY, w, Y, n, Z, aa, aZ, a0, ab, ac, ad, ae, af int32
	var ag, ah, ai, g, h, aj, ak, p, x, al, am, q, an, ao, i, ap int32
	var aq, ar, r, as, at, o int32
	au = m.G0
	j = au - 16
	m.G0 = j
	if l2 == 0 {
		goto e
	}
	s = 0
	y = m.Env.PyDict_Size(m, l2)
	a = m.M
	if y < s {
		o = s
		goto c
	}
	if y == 0 {
		goto e
	}
	av = m.G1
	Fn8822(m, av+30664, l2)
	a = m.M
	o = s
c:
	m.G0 = j + 16
	return o
e:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < z {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = z + 1
s:
	A = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[214])))
	t = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[215])))
	ax = *(*int32)(unsafe.Add(a, uint32(t)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aw, t, ax)
	a = m.M
	if k == 0 {
		goto t
	}
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < B {
		d = k
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = B + 1
	d = k
f:
	aB = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[216])))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	F = *(*int32)(unsafe.Add(a, uint32(aC)+72))
	if F == 0 {
		goto u
	}
	aD = m.T0[F].(func(*base.Module, int32, int32) int32)(m, d, E)
	a = m.M
	b = aD
v:
	if b != 0 {
		goto w
	}
	p = d
	x = 0
x:
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < al {
		goto g
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = am
	if am != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	if b == 0 {
		i = x
		goto d
	}
	q = x
y:
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < an {
		i = q
		goto d
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	if ao != 0 {
		i = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	i = q
d:
	if i == 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ap {
		goto a
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aq
	if aq != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a:
	ar = m.G1
	Fn8768(m, ar+30641, 126, ar+2674)
	a = m.M
	r = 0
z:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < as {
		o = r
		goto c
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = at
	if at != 0 {
		o = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
	o = r
	goto c
t:
	C = m.Env.PyErr_Occurred(m)
	a = m.M
	if C == 0 {
		goto A
	}
	ay = m.G18
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_GivenExceptionMatches(m, C, az)
	a = m.M
	if aA == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
A:
	D = Fn8770(m, t)
	a = m.M
	if D == 0 {
		goto a
	}
	d = D
	goto f
u:
	aE = m.Env.PyObject_GetAttr(m, d, E)
	a = m.M
	b = aE
	goto v
w:
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < G {
		goto h
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < I {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 1
B:
	J = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[214])))
	u = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[215])))
	aG = *(*int32)(unsafe.Add(a, uint32(u)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aF, u, aG)
	a = m.M
	if l == 0 {
		goto C
	}
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < K {
		e = l
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = K + 1
	e = l
i:
	aK = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[216])))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aL)+72))
	if P == 0 {
		goto D
	}
	aM = m.T0[P].(func(*base.Module, int32, int32) int32)(m, e, O)
	a = m.M
	f = aM
E:
	if f != 0 {
		goto F
	}
	g = e
	h = 0
b:
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aj {
		goto j
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ak
	if ak != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
j:
	if g == 0 {
		q = h
		goto y
	}
	p = g
	x = h
	goto x
k:
	ai = 0
	g = ai
	h = ai
	goto b
C:
	L = m.Env.PyErr_Occurred(m)
	a = m.M
	if L == 0 {
		goto G
	}
	aH = m.G18
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_GivenExceptionMatches(m, L, aI)
	a = m.M
	if aJ == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
G:
	N = Fn8770(m, u)
	a = m.M
	if N == 0 {
		goto k
	}
	e = N
	goto i
D:
	aN = m.Env.PyObject_GetAttr(m, e, O)
	a = m.M
	f = aN
	goto E
F:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		goto l
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	aO = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[217])))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aP)+72))
	if T == 0 {
		goto H
	}
	aQ = m.T0[T].(func(*base.Module, int32, int32) int32)(m, f, S)
	a = m.M
	c = aQ
I:
	if c != 0 {
		goto J
	}
	g = 0
	h = f
	goto b
H:
	aR = m.Env.PyObject_GetAttr(m, f, S)
	a = m.M
	c = aR
	goto I
J:
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < U {
		goto m
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = V
	if V != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aS)+64))
	if W == 0 {
		goto K
	}
	aT = m.G1
	aU = m.Env.Py_EnterRecursiveCall(m, aT+10430)
	a = m.M
	if aU == 0 {
		goto L
	}
	g = c
	h = 0
	goto b
n:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto o
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = n
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b
	ab = m.Env.PyObject_VectorcallMethod(m, a0, j+8, int32(-2147483646), int32(0))
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ac {
		goto p
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	if ad != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
p:
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ae {
		goto q
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = af
	if af != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ag {
		goto r
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	if ah != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
r:
	if ab != 0 {
		r = ab
		goto z
	}
	goto a
K:
	w = 0
	Y = m.Env.PyObject_Call(m, c, l1, w)
	a = m.M
	if Y == w {
		g = c
		h = w
		goto b
	}
	n = Y
	goto n
L:
	v = 0
	X = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, c, l1, v)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if X != 0 {
		n = X
		goto n
	}
	aV = m.Env.PyErr_Occurred(m)
	a = m.M
	if aV != 0 {
		g = c
		h = v
		goto b
	}
	aW = m.G1
	aX = m.G19
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	m.Env.PyErr_SetString(m, aY, aW+41256)
	a = m.M
	g = c
	h = v
	goto b
}
func Fn9161(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, ai, b, aj, s, t, w, ak, al, f, p, am, an, ao, q, x int32
	var c, ap, d, y, aq, z, ar, A, as, r, at, au, av, B, C, aw int32
	var e, D, ax, E, ay, F, az, aA, g, G, H, aB, I, aC, J, aD int32
	var aE, i, aF, aG, h, K, L, N, O, P, Q, R, aH, S, T, aI int32
	var aJ, aK, aL, U, V, j, k, W, X, Y, Z, aa, ab, ac, ad, u int32
	var ae, l, n, af, ag, ah, o int32
	var aM int64
	_, _, _ = ao, av, aL
	v = 0
	ai = m.G0
	b = ai - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	aj = m.G1
	aM = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aM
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
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r + 84038
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r + 100125
	at = m.G15
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, r+99579, b+16)
	a = m.M
a:
	ah = m.G1
	Fn8917(m, ah+82152, 1043, ah+2374)
	a = m.M
	o = 0
c:
	m.G0 = b + 96
	return o
h:
	D = 0
	if e != 0 {
		goto r
	}
	j = 0
	k = D
i:
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		goto j
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if j == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Y {
		goto d
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Z
	if Z != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
d:
	if k == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aa {
		goto b
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ab
	if ab != 0 {
		goto b
	}
	ac = k
s:
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
b:
	ad = m.G1
	Fn8917(m, ad+82152, 1044, ad+2374)
	a = m.M
	u = 0
	ae = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ae == u {
		o = u
		goto c
	}
	l = u
	n = ae
k:
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		o = l
		goto c
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ag
	if ag != 0 {
		o = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	o = l
	goto c
t:
	aw = m.Env.PyObject_GetAttr(m, c, z)
	a = m.M
	e = aw
	goto h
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
e:
	ap = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[220])))
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = y + 1
v:
	aq = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[221])))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if A == 0 {
		goto t
	}
	as = m.T0[A].(func(*base.Module, int32, int32) int32)(m, c, z)
	a = m.M
	e = as
	goto h
f:
	if l2 != 1 {
		goto q
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < x {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = x + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	c = q
	goto e
g:
	ak = m.G1
	al = Fn9042(m, l3, l1+l2<<2, b+80, b+76, l2, s, ak+84038)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if al < 0 {
		goto u
	}
	if l2 != 0 {
		c = f
		goto e
	}
	if f != 0 {
		c = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = p + 84038
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p + 100125
	am = m.G15
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, p+99579, b+48)
	a = m.M
	goto a
p:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < w {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = w + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto g
r:
	ax = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[222])))
	ay = *(*int32)(unsafe.Add(a, uint32(e)+4))
	F = *(*int32)(unsafe.Add(a, uint32(ay)+72))
	if F == 0 {
		goto y
	}
	az = m.T0[F].(func(*base.Module, int32, int32) int32)(m, e, E)
	a = m.M
	g = az
z:
	if g == 0 {
		j = e
		k = D
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < G {
		goto l
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	if H != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	aB = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[223])))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	J = *(*int32)(unsafe.Add(a, uint32(aC)+72))
	if J == 0 {
		goto A
	}
	aD = m.T0[J].(func(*base.Module, int32, int32) int32)(m, c, I)
	a = m.M
	i = aD
B:
	if i != 0 {
		goto C
	}
	j = 0
	k = g
	goto i
y:
	aA = m.Env.PyObject_GetAttr(m, e, E)
	a = m.M
	g = aA
	goto z
A:
	aE = m.Env.PyObject_GetAttr(m, c, I)
	a = m.M
	i = aE
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	h = m.Env.PyObject_VectorcallMethod(m, aG, b+80, int32(-2147483645), int32(0))
	a = m.M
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
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		goto n
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	if O != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		goto o
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	if h == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aH = m.G14
	if R == aH {
		l = h
		n = c
		goto k
	}
	S = m.G5
	if h == S {
		l = S
		n = c
		goto k
	}
	T = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(R)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 21140
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aI
	aJ = m.G15
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, T+20768, b)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		goto b
	}
	ac = h
	goto s
}
func Fn9315(m *base.Module, l0 int32, l1 int32) int32 {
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
	aw = m.G33
	ax = m.G11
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
	m.Env.PyErr_SetString(m, aJ, aH+37622)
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
	Fn9167(m, f)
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
	aF = m.G11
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
	w = Fn9314(m, l0, o)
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
	L = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[225])))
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
	az = m.G32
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
	aA = m.G31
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aq + 37380
	aX = m.G15
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, aq+100030, b+16)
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
	aN = m.G32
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
	aS = Fn9316(m)
	a = m.M
	r = j
	p = aS
	goto g
p:
	*(*int32)(unsafe.Add(a, uint32(E))) = ac + 1
	e = E
	goto e
B:
	aP = m.G31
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
	aV = Fn9318(m, e, b+36, b+32)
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
	Fn9317(m, e)
	a = m.M
	f = c
	goto a
	goto l
}
func Fn9493(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, b, B, al, j, C, r, D, s, E, t, am, an, u, F, v int32
	var G, k, ao, ap, aq, w, ar, as, H, x, y, I, at, J, K, z int32
	var d, e, au, av, aw, ax, L, ay, N, f, az, O, aA, aB, c, P int32
	var Q, aC, aD, l, R, A, S, T, U, V, W, X, Y, Z, aa, g int32
	var ab, ac, n, ad, ae, h, o, aE, aF, aG, p, af, ag, q, ah, ai int32
	var aj, i int32
	var aH int64
	_, _ = aq, aG
	ak = m.G0
	b = ak - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	B = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = al
	aH = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[227])))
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
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 52844
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 20997
	ao = m.G15
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, k+99579, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	aj = m.G1
	Fn9343(m, aj+52790, 319, aj+2269)
	a = m.M
	i = 0
d:
	m.G0 = b + 80
	return i
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 52844
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 20997
	aE = m.G15
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, o+99579, b+32)
	a = m.M
	goto b
r:
	h = d + 2
	goto a
s:
	h = d + 3
	goto a
e:
	ay = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[228])))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	az = *(*int32)(unsafe.Add(a, uint32(f)+4))
	O = *(*int32)(unsafe.Add(a, uint32(az)+72))
	if O == 0 {
		goto t
	}
	aA = m.T0[O].(func(*base.Module, int32, int32) int32)(m, f, N)
	a = m.M
	c = aA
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
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	aC = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	l = m.Env.PyObject_VectorcallMethod(m, aD, b+56, int32(-2147483647), Q)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto g
	}
	A = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		T = A
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto g
	}
	T = S
w:
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if l == 0 {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < V {
		goto k
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = W
	if W != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	X = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		g = X
		goto l
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
	g = Z
l:
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ab {
		goto m
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	if ac != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n == 0 {
		i = g
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ad {
		i = g
		goto d
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ae
	if ae != 0 {
		i = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	i = g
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
	at = *(*int32)(unsafe.Add(a, uint32(y)))
	if at == 0 {
		h = x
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
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if au == 0 {
		h = d
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if av != 0 {
		goto A
	}
	h = d + 1
	goto a
o:
	w = 0
	ar = m.G1
	as = Fn9435(m, l3, C, b+56, w, b+72, l2, j, ar+52844, w)
	a = m.M
	if as < w {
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
	am = m.G1
	an = Fn9435(m, l3, C, b+56, t, b+72, l2, j, am+52844, t)
	a = m.M
	if an < t {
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
	aw = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if aw == 0 {
		goto r
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ax == 0 {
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
	aB = m.Env.PyObject_GetAttr(m, f, N)
	a = m.M
	c = aB
	goto u
j:
	aa = m.G1
	Fn9343(m, aa+52790, 320, aa+2269)
	a = m.M
	g = 0
	goto l
}
func Fn9494(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, aj, b, ak, q, r, w, s, al, am, g, k, an, ao, ap, l int32
	var x, c, aq, y, ar, z, as, n, at, au, av, A, B, aw, e, j int32
	var C, ax, ay, az, d, D, t, E, F, G, aA, aB, aC, aD, H, I int32
	var J, K, aE, L, aF, N, aG, aH, f, O, P, Q, aI, aJ, o, R int32
	var u, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, h, af int32
	var i, ag, ah, ai, p int32
	var aK int64
	_, _ = ap, av
	v = 0
	aj = m.G0
	b = aj - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	ak = m.G1
	aK = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[230])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aK
	if l3 == v {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto b
	}
	if q == 0 {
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 64316
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 100125
	at = m.G15
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, n+99579, b)
	a = m.M
b:
	ai = m.G1
	Fn9343(m, ai+64269, 322, ai+2269)
	a = m.M
	p = 0
e:
	m.G0 = b + 64
	return p
j:
	j = 325
	if e == 0 {
		h = j
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < C {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = C + 1
p:
	ax = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ax
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	d = m.Env.PyObject_VectorcallMethod(m, az, b+56, int32(-2147483646), int32(0))
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		goto f
	}
	t = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	if t != 0 {
		F = t
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto f
	}
	F = E
q:
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if d == 0 {
		h = j
		goto a
	}
	aA = m.G9
	if d == aA {
		goto k
	}
	aB = m.G10
	if d == aB {
		goto k
	}
	aC = m.G5
	if d != aC {
		goto r
	}
k:
	aD = m.G9
	I = base.B2i32(d == aD)
s:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		goto l
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	if I == 0 {
		goto t
	}
	aE = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[228])))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aF)+72))
	if N == 0 {
		goto u
	}
	aG = m.T0[N].(func(*base.Module, int32, int32) int32)(m, c, L)
	a = m.M
	f = aG
v:
	O = 326
	if f == 0 {
		h = O
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = P + 1
w:
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	o = m.Env.PyObject_VectorcallMethod(m, aJ, b+56, int32(-2147483647), Q)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		goto g
	}
	u = R + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	if u != 0 {
		T = u
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < S {
		goto g
	}
	T = S
x:
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	if o == 0 {
		h = O
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < V {
		goto m
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = W
	if W != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	X = m.G10
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		i = X
		goto c
	}
	Z = m.G10
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
	i = Z
c:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		p = i
		goto e
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		p = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	p = i
	goto e
y:
	aw = m.Env.PyObject_GetAttr(m, c, y)
	a = m.M
	e = aw
	goto j
z:
	if g == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < A {
		goto b
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	if B != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	aq = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[228])))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if z == 0 {
		goto y
	}
	as = m.T0[z].(func(*base.Module, int32, int32) int32)(m, c, y)
	a = m.M
	e = as
	goto j
h:
	if l2 != 1 {
		goto o
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < x {
		c = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = x + 1
	c = l
	goto d
i:
	s = 0
	al = m.G1
	am = Fn9435(m, l3, l1+l2<<2, b+56, s, b+52, l2, q, al+64316, s)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if am < s {
		goto z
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
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 64316
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 100125
	an = m.G15
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, k+99579, b+32)
	a = m.M
	goto b
n:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < w {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = w + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	goto i
a:
	af = m.G1
	Fn9343(m, af+64269, h, af+2269)
	a = m.M
	i = 0
	goto c
B:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		h = j
		goto a
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		h = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = j
	goto a
r:
	H = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if H < 0 {
		goto B
	}
	I = H
	goto s
t:
	aa = m.G9
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		i = aa
		goto c
	}
	ac = m.G9
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	i = ac
	goto c
u:
	aH = m.Env.PyObject_GetAttr(m, c, L)
	a = m.M
	f = aH
	goto v
}
func Fn9811(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var au, d, av, y, aw, z, ax, ay, c, A, az, r, aA, j, B, C int32
	var aB, aC, aD, D, e, aE, E, aF, F, aG, aH, f, p, G, aI, aJ int32
	var s, t, H, I, J, K, L, k, h, N, b, O, P, Q, R, aK int32
	var aL, aM, aN, S, T, U, V, W, aO, u, aP, l, X, Y, aQ, aR int32
	var aS, Z, g, aT, aU, v, w, aa, ab, ac, ad, ae, n, i, af, ag int32
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, aV, q, x, as, at int32
	var o int32
	au = m.G0
	d = au - 16
	m.G0 = d
	av = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[232])))
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(aw)+72))
	if z == 0 {
		goto n
	}
	ax = m.T0[z].(func(*base.Module, int32, int32) int32)(m, l1, y)
	a = m.M
	c = ax
o:
	if c == 0 {
		goto p
	}
	A = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[233])))
	r = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[234])))
	aA = *(*int32)(unsafe.Add(a, uint32(r)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, az, r, aA)
	a = m.M
	if j == 0 {
		goto q
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < B {
		e = j
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = B + 1
	e = j
e:
	aE = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[235])))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	F = *(*int32)(unsafe.Add(a, uint32(aF)+72))
	if F == 0 {
		goto r
	}
	aG = m.T0[F].(func(*base.Module, int32, int32) int32)(m, e, E)
	a = m.M
	f = aG
s:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto t
	}
	if 1073741823 < p {
		goto f
	}
	G = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	aI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aJ = m.G23
	if aI == aJ {
		goto u
	}
	L = d + 12
	k = f
	h = 0
	N = -2147483647
v:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	b = Fn9706(m, k, L, N)
	a = m.M
	if h == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < O {
		goto c
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	if P != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
c:
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Q {
		goto g
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = R
	if R != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if b == 0 {
		goto a
	}
	aK = m.G9
	if b == aK {
		goto h
	}
	aL = m.G10
	if b == aL {
		goto h
	}
	aM = m.G5
	if b != aM {
		goto w
	}
h:
	aN = m.G9
	T = base.B2i32(b == aN)
x:
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < U {
		goto i
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	if V != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
i:
	if T == 0 {
		goto y
	}
	W = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[233])))
	u = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[236])))
	aP = *(*int32)(unsafe.Add(a, uint32(u)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aO, u, aP)
	a = m.M
	if l == 0 {
		goto z
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		g = l
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = X + 1
	g = l
j:
	aT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aU = m.G23
	if aT == aU {
		goto A
	}
	ae = d + 12
	n = g
	i = 0
	af = -2147483647
B:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	ag = Fn9706(m, n, ae, af)
	a = m.M
	if i == 0 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		goto d
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	if ai != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
d:
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aj {
		goto k
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ak
	if ak != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	if ag == 0 {
		goto a
	}
	ar = ag
C:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	q = ar
	x = aV
D:
	if 1073741823 < x {
		o = q
		goto b
	}
	as = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		o = q
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = q
b:
	m.G0 = d + 16
	return o
n:
	ay = m.Env.PyObject_GetAttr(m, l1, y)
	a = m.M
	c = ay
	goto o
p:
	at = m.G1
	Fn9711(m, at+39231, 104, at+1923)
	a = m.M
	o = 0
	goto b
a:
	aq = m.G1
	Fn9711(m, aq+39231, 105, aq+1923)
	a = m.M
	ar = 0
	goto C
q:
	C = m.Env.PyErr_Occurred(m)
	a = m.M
	if C == 0 {
		goto E
	}
	aB = m.G18
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_GivenExceptionMatches(m, C, aC)
	a = m.M
	if aD == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
E:
	D = Fn9714(m, r)
	a = m.M
	if D == 0 {
		goto a
	}
	e = D
	goto e
r:
	aH = m.Env.PyObject_GetAttr(m, e, E)
	a = m.M
	f = aH
	goto s
t:
	if 1073741823 < p {
		goto a
	}
	ap = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
u:
	s = *(*int32)(unsafe.Add(a, uint32(f)+8))
	t = *(*int32)(unsafe.Add(a, uint32(f)+12))
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < H {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = H + 1
F:
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < I {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = I + 1
G:
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		goto l
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	L = d + 8
	k = s
	h = t
	N = 2
	goto v
H:
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < an {
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	if ao != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
w:
	S = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	if S < 0 {
		goto H
	}
	T = S
	goto x
y:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if al <= 1073741823 {
		goto I
	}
	o = c
	goto b
z:
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		goto J
	}
	aQ = m.G18
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_GivenExceptionMatches(m, Y, aR)
	a = m.M
	if aS == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
J:
	Z = Fn9714(m, u)
	a = m.M
	if Z == 0 {
		goto a
	}
	g = Z
	goto j
A:
	v = *(*int32)(unsafe.Add(a, uint32(g)+8))
	w = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aa {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aa + 1
K:
	ab = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ab {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ab + 1
L:
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		goto m
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	if ad != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	ae = d + 8
	n = v
	i = w
	af = 2
	goto B
I:
	am = al + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	q = c
	x = am
	goto D
}
func Fn9812(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, av, b, C, aw, w, x, D, E, ax, ay, F, az, G, aA, H int32
	var y, I, aB, i, J, z, K, aC, L, aD, aE, aF, j, N, aG, k int32
	var aH, aI, aJ, l, O, P, n, Q, R, o, S, T, U, e, f, V int32
	var p, A, W, aK, X, Y, q, aL, aM, Z, aa, ab, ac, c, ad, ae int32
	var af, aN, r, aO, aP, ag, aQ, s, ah, ai, g, aj, ak, al, am, an int32
	var ao, d, t, ap, aq, u, ar, as, v, at, au, h int32
	var aR int64
	_, _ = aJ, aL
	B = 0
	av = m.G0
	b = av - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	C = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aw
	aR = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[238])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aR
	if l3 == B {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w <= -1 {
		goto a
	}
	if w == 0 {
		goto i
	}
	if l2 != 1 {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < D {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = D + 1
n:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = x
	E = 0
	ax = m.G1
	ay = Fn9813(m, l3, l1+l2<<2, b+32, b+48|4, E, w, ax+17643)
	a = m.M
	if ay < E {
		goto o
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if F != 0 {
		y = F
		goto p
	}
	az = m.G10
	G = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < G {
		goto q
	}
	aA = m.G10
	*(*int32)(unsafe.Add(a, uint32(aA))) = G + 1
q:
	H = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	y = H
p:
	I = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if I != 0 {
		e = I
		f = y
		goto k
	}
	aB = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[239])))
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < J {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = J + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	e = i
	f = y
k:
	V = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[240])))
	A = *(*int32)(unsafe.Add(a, uint32(b)+48))
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[241])))
	if W < 1 {
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aK != 80 {
		goto l
	}
	X = m.G1
	Y = W + -1
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[241]))) = Y
	q = *(*int32)(unsafe.Add(a, uint32(X+920356+Y<<2)+936))
	base.MemoryFill(m, q, int32(0), int32(80))
	aL = m.Env.PyObject_Init(m, q, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, q)
	a = m.M
	c = q
s:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = A
	ad = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ad {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ad + 1
t:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = f
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ae + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = e
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = af + 1
v:
	aN = m.G2
	r = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[242])))
	aP = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[243])))
	ag = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[244])))
	aQ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[245])))
	s = Fn9815(m, aO, aN+5413, aP, c, ag, ag, aQ)
	a = m.M
	if s == 0 {
		g = c
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		d = s
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai == 0 {
		an = s
		ao = c
		goto m
	}
	d = s
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if t == 0 {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ap {
		goto e
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aq
	if aq != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if u == 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ar {
		goto f
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = as
	if as != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if v == 0 {
		h = d
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < at {
		h = d
		goto c
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = au
	if au != 0 {
		h = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	h = d
c:
	m.G0 = b + 64
	return h
a:
	n = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if n == 0 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		goto g
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	if R != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	o = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if o == 0 {
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < S {
		goto h
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = T
	if T != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	U = m.G1
	Fn9711(m, U+17611, 108, U+1923)
	a = m.M
	h = 0
	goto c
o:
	l = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if l == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < O {
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	if P != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 17643
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 100125
	aH = m.G15
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, k+99579, b)
	a = m.M
	goto a
i:
	if l2 != 1 {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z
	aC = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < L {
		goto x
	}
	aD = m.G10
	*(*int32)(unsafe.Add(a, uint32(aD))) = L + 1
x:
	aE = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aE
	aF = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[239])))
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = N + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	aG = m.G10
	e = j
	f = aG
	goto k
m:
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	d = an
	goto b
d:
	aj = m.G1
	Fn9711(m, aj+17611, 108, aj+1923)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ak {
		d = 0
		goto b
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	am = 0
	if al != 0 {
		d = am
		goto b
	}
	an = am
	ao = g
	goto m
l:
	aM = *(*int32)(unsafe.Add(a, uint32(p)+152))
	Z = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if Z != 0 {
		c = Z
		goto s
	}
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
}
func Fn10101(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aw, c, B, ax, s, ay, j, C, D, az, aA, aB, E, d, aC, F int32
	var aD, G, aE, aF, f, o, H, aG, aH, t, u, I, J, K, L, h int32
	var k, N, O, P, p, Q, R, S, T, U, V, W, aI, v, aJ, l int32
	var X, Y, aK, aL, aM, Z, w, aa, e, aN, ab, aO, ac, aP, aQ, g int32
	var q, ad, aR, aS, x, y, ae, af, ag, ah, i, n, ai, aj, ak, r int32
	var al, am, an, ao, ap, aq, ar, as, at, z, au, b, av, A int32
	aw = m.G0
	c = aw - 16
	m.G0 = c
	B = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[246])))
	s = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[247])))
	ay = *(*int32)(unsafe.Add(a, uint32(s)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, ax, s, ay)
	a = m.M
	if j == 0 {
		goto q
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < C {
		d = j
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = C + 1
	d = j
e:
	aC = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[248])))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	G = *(*int32)(unsafe.Add(a, uint32(aD)+72))
	if G == 0 {
		goto r
	}
	aE = m.T0[G].(func(*base.Module, int32, int32) int32)(m, d, F)
	a = m.M
	f = aE
s:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto t
	}
	if 1073741823 < o {
		goto f
	}
	H = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	aG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aH = m.G23
	if aG == aH {
		goto u
	}
	h = 0
	k = f
	N = c + 12
	O = -2147483648
v:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	p = Fn9963(m, k, N, O)
	a = m.M
	if h == P {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Q {
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	if R != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
b:
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < S {
		goto g
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	if T != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if p != 0 {
		goto w
	}
	b = 96
a:
	av = m.G1
	Fn9973(m, av+58716, b, av+2323)
	a = m.M
	A = 0
h:
	m.G0 = c + 16
	return A
q:
	D = m.Env.PyErr_Occurred(m)
	a = m.M
	if D == 0 {
		goto i
	}
	az = m.G18
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_GivenExceptionMatches(m, D, aA)
	a = m.M
	if aB != 0 {
		goto x
	}
	b = 96
	goto a
i:
	E = Fn9980(m, s)
	a = m.M
	if E != 0 {
		d = E
		goto e
	}
	b = 96
	goto a
x:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
r:
	aF = m.Env.PyObject_GetAttr(m, d, F)
	a = m.M
	f = aF
	goto s
c:
	aN = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[248])))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(aO)+72))
	if ac == 0 {
		goto y
	}
	aP = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, e, ab)
	a = m.M
	g = aP
z:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if g == 0 {
		goto A
	}
	if 1073741823 < q {
		goto j
	}
	ad = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	aR = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aS = m.G23
	if aR == aS {
		goto B
	}
	i = 0
	n = g
	ai = c + 12
	aj = -2147483648
C:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	r = Fn9963(m, n, ai, aj)
	a = m.M
	if i == ak {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < al {
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = am
	if am != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
d:
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < an {
		goto k
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ao
	if ao != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	if r != 0 {
		goto D
	}
	b = 97
	goto a
t:
	w = 96
	if 1073741823 < o {
		b = w
		goto a
	}
	aa = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		b = w
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = w
	goto a
u:
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	u = *(*int32)(unsafe.Add(a, uint32(f)+12))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < I {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = I + 1
E:
	J = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < J {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = J + 1
F:
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		goto l
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	h = u
	k = t
	N = c + 8
	O = 1
	goto v
w:
	U = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < U {
		goto m
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = V
	if V != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
m:
	W = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[246])))
	v = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[249])))
	aJ = *(*int32)(unsafe.Add(a, uint32(v)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aI, v, aJ)
	a = m.M
	if l == 0 {
		goto G
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		e = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = X + 1
	e = l
	goto c
G:
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		goto n
	}
	aK = m.G18
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_GivenExceptionMatches(m, Y, aL)
	a = m.M
	if aM != 0 {
		goto H
	}
	b = 97
	goto a
n:
	Z = Fn9980(m, v)
	a = m.M
	if Z != 0 {
		e = Z
		goto c
	}
	b = 97
	goto a
H:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
y:
	aQ = m.Env.PyObject_GetAttr(m, e, ab)
	a = m.M
	g = aQ
	goto z
A:
	z = 97
	if 1073741823 < q {
		b = z
		goto a
	}
	au = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	if au != 0 {
		b = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = z
	goto a
B:
	x = *(*int32)(unsafe.Add(a, uint32(g)+8))
	y = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ae {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ae + 1
I:
	af = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < af {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = af + 1
J:
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ag {
		goto o
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ah
	if ah != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	i = y
	n = x
	ai = c + 8
	aj = 1
	goto C
D:
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ap {
		goto p
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aq
	if aq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	ar = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < as {
		A = ar
		goto h
	}
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = as + 1
	A = at
	goto h
}
func Fn10109(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, aq, b, H, i, w, x, I, y, J, z, K, A, ar, as, L int32
	var j, N, B, O, k, P, C, at, l, au, av, aw, n, Q, R, o int32
	var S, T, p, U, D, E, F, V, q, W, G, r, X, d, s, c int32
	var Y, ax, ay, f, Z, aa, ab, ac, ad, ae, af, t, ag, ah, e, az int32
	var ai, aj, ak, aA, aB, aC, u, al, am, v, an, ao, ap, g int32
	var aD, aE int64
	_, _, _ = aw, az, aC
	h = 0
	aq = m.G0
	b = aq - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	H = m.G1
	aD = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[250])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[251])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aE
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == h {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto d
	}
	if w == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 7550
	az = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto r
	}
	ai = e + 4790
s:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
	if l2 < 1 {
		goto t
	}
	aj = 3
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aj
	if l2 < 1 {
		goto v
	}
	ak = e + 20997
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ak
	aA = m.G15
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, e+99579, b)
	a = m.M
a:
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u == 0 {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < al {
		goto e
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = am
	if am != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if v == 0 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < an {
		goto f
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ao
	if ao != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	ap = m.G1
	Fn9973(m, ap+7537, 109, ap+2323)
	a = m.M
	g = 0
b:
	m.G0 = b + 96
	return g
c:
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Y + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	ax = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	f = m.Env.PyObject_VectorcallMethod(m, ay, b+64, int32(-2147483645), int32(0))
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto k
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if f != 0 {
		goto y
	}
	ab = m.G1
	Fn9973(m, ab+7537, 111, ab+2323)
	a = m.M
y:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto l
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto m
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	t = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if t == 0 {
		g = f
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ag {
		g = f
		goto b
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ah
	if ah != 0 {
		g = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	g = f
	goto b
g:
	switch l2 + -1 {
	case 0:
		D = 0
		E = h
		goto n
	case 1:
		T = h
		goto o
	case 2:
		goto z
	default:
		goto q
	}
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if n == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	if R != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto a
h:
	A = 0
	ar = m.G1
	as = Fn10103(m, l3, l1+l2<<2, b+64, A, b+80, l2, w, ar+7550, A)
	a = m.M
	if as < A {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if L != 0 {
		B = L
		goto A
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = N + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	B = j
A:
	O = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if O != 0 {
		C = O
		goto C
	}
	k = *(*int32)(unsafe.Add(a, uint32(i)+12))
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < P {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = P + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	C = k
C:
	if l2 != 0 {
		d = B
		s = C
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if at != 0 {
		d = B
		s = C
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 7550
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 100125
	au = m.G15
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, l+99579, b+32)
	a = m.M
	goto d
i:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	goto h
j:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	goto i
p:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	goto j
n:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	if D != 0 {
		G = D
		goto I
	}
	q = *(*int32)(unsafe.Add(a, uint32(i)+8))
	W = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < W {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = W + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	G = q
I:
	if E != 0 {
		d = G
		s = E
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(i)+12))
	X = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < X {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = X + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	d = G
	s = r
	goto c
o:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < U {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = U + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p
	D = p
	E = T
	goto n
z:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < S {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = S + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	T = o
	goto o
r:
	ai = e + 5543
	goto s
t:
	aj = 1
	goto u
v:
	ak = e + 100125
	goto w
}
func Fn10111(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aL, c, b, aM, aN, P, aO, aP, aQ, g, Q, aR, aS, aT, q, aU int32
	var aV, R, S, r, aW, T, s, z, U, V, aX, h, A, d, aY, W int32
	var aZ, B, X, C, Y, Z, D, E, aa, F, k, ab, ac, a0, a1, a2 int32
	var l, ad, ae, af, ag, ah, ai, aj, n, ak, t, al, am, o, a3, a4 int32
	var a5, a6, an, ao, ap, e, aq, a7, ar, as, a8, at, a9, ba, au, av int32
	var aw, bb, bc, G, ax, bd, be, ay, az, aA, p, u, aB, aC, aD, bf int32
	var bg, bh, bi, H, I, aE, aF, J, K, L, v, w, x, aG, aH, i int32
	var j, aI, aJ, f, N, bj, aK, y, O int32
	_, _ = aT, bi
	aL = m.G0
	c = aL - 32
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aM {
	case 0:
		goto u
	case 1:
		goto v
	default:
		O = 0
	}
j:
	m.G0 = c + 32
	return O
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn9984(m, l0)
	a = m.M
	O = y
	goto j
a:
	N = 0
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bj == N {
		y = N
		goto c
	}
	aK = m.G1
	Fn10113(m)
	a = m.M
	Fn9973(m, aK+25400, f, aK+2323)
	a = m.M
	y = N
	goto c
d:
	if j == 0 {
		f = i
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aI {
		f = i
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ
	if aJ != 0 {
		f = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = i
	goto a
k:
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aG {
		i = v
		j = x
		goto d
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aH
	if aH != 0 {
		i = v
		j = x
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	i = v
	j = x
	goto d
l:
	if K == 0 {
		i = J
		j = L
		goto d
	}
	v = J
	w = K
	x = L
	goto k
m:
	J = aE
	K = aF
	L = 0
	goto l
f:
	J = 115
	K = H
	L = I
	goto l
n:
	t = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ak
	if t == 0 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < al {
		goto g
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = am
	if am != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	o = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a3 = m.G9
	if o == a3 {
		goto o
	}
	a4 = m.G10
	if o == a4 {
		goto o
	}
	a5 = m.G5
	if o != a5 {
		goto w
	}
o:
	a6 = m.G9
	ap = base.B2i32(o == a6)
x:
	e = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ap == 0 {
		goto y
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aq + 1
z:
	a7 = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	if as != 0 {
		goto A
	}
	aD = a7 + 44879
B:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aD
	bf = m.G1
	bg = m.G16
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, bf+54049, c+16)
	a = m.M
	H = n
	I = e
	goto f
e:
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ad {
		goto p
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ae
	if ae != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	af = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ag {
		y = af
		goto c
	}
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag + 1
	y = ah
	goto c
q:
	ab = m.T0[F].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if ab != 0 {
		ai = aa
		aj = F
		n = k
		ak = ab
		goto n
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		l = k
		goto e
	}
	a0 = m.G27
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = Fn9995(m, ac, a1)
	a = m.M
	if a2 != 0 {
		goto C
	}
	aE = 118
	aF = k
	goto m
h:
	aY = m.G31
	W = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if A != aY {
		goto D
	}
	if W <= h {
		l = d
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	B = *(*int32)(unsafe.Add(a, uint32(aZ+h<<2)))
	X = *(*int32)(unsafe.Add(a, uint32(B)))
	if X < 1073741824 {
		Z = X
		D = B
		goto r
	}
	E = B
s:
	ai = h + 1
	aj = 0
	n = d
	ak = E
	goto n
v:
	s = *(*int32)(unsafe.Add(a, uint32(b)+20))
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	if l2 == z {
		H = s
		I = z
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+24))
	V = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if V != 0 {
		aa = U
		F = V
		k = s
		goto q
	}
	aX = *(*int32)(unsafe.Add(a, uint32(s)+4))
	h = U
	A = aX
	d = s
	goto h
u:
	aN = m.G5
	if l2 == aN {
		goto E
	}
	P = 115
	if l2 == 0 {
		f = P
		goto a
	}
	aO = m.G1
	aP = m.G15
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	m.Env.PyErr_SetString(m, aQ, aO+25810)
	a = m.M
	f = P
	goto a
E:
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g == 0 {
		Q = m.G1
		*(*int32)(unsafe.Add(a, uint32(c))) = Q + 93017
		aR = m.G39
		aS = *(*int32)(unsafe.Add(a, uint32(aR)))
		aT = m.Env.PyErr_Format(m, aS, Q+7102, c)
		a = m.M
		f = 118
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aU = m.G31
	if q == aU {
		goto F
	}
	aV = m.G32
	if q != aV {
		goto G
	}
F:
	R = 0
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		h = R
		A = q
		d = g
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = S + 1
	h = R
	A = q
	d = g
	goto h
G:
	r = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if r == 0 {
		f = 118
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(r)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aW)+112))
	if T != 0 {
		aa = -1
		F = T
		k = r
		goto q
	}
	v = 118
	w = r
	x = 0
	goto k
r:
	*(*int32)(unsafe.Add(a, uint32(D))) = Z + 1
	E = D
	goto s
D:
	if W <= h {
		l = d
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(d+h<<2+16)))
	Y = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Y {
		E = C
		goto s
	}
	Z = Y
	D = C
	goto r
C:
	m.Env.PyErr_Clear(m)
	a = m.M
	l = k
	goto e
w:
	an = 0
	ao = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if ao < an {
		H = n
		I = an
		goto f
	}
	ap = ao
	goto x
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ai
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if u == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aB {
		goto i
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aC
	if aC != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	O = p
	goto j
y:
	bb = m.G5
	if e == bb {
		goto H
	}
	bc = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[253])))
	ax = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ax {
		p = G
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ax + 1
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[253])))
	p = be
	goto b
A:
	a8 = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	if at == 0 {
		aD = a8 + 13957
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = at
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = as
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	au = m.Env.PyObject_VectorcallMethod(m, ba, c+20, int32(-2147483645), int32(0))
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto t
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	if au != 0 {
		p = au
		goto b
	}
	aE = 115
	aF = n
	goto m
H:
	ay = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < az {
		p = ay
		goto b
	}
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(aA))) = az + 1
	p = aA
	goto b
}
func Fn10213(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, ag, b, ah, r, s, z, t, ai, aj, g, l, ak, al, am, n int32
	var A, u, B, o, an, v, ao, i, C, p, ap, aq, ar, D, E, F int32
	var as, at, au, G, c, av, H, aw, ax, ay, az, I, aA, aB, aC, aD int32
	var aE, w, x, J, K, L, N, O, d, e, P, aF, aG, aH, h, Q int32
	var R, S, T, U, V, W, X, Y, Z, f, aa, ab, ac, j, q, ad int32
	var ae, af, k int32
	var aI int64
	_, _, _, _ = am, ar, ay, aC
	y = 0
	ag = m.G0
	b = ag - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = y
	ah = m.G1
	aI = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[255])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aI
	if l3 == y {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto a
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 47657
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 100125
	ap = m.G15
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, p+99579, b+32)
	a = m.M
a:
	af = m.G1
	Fn9973(m, af+47634, 937, af+2323)
	a = m.M
	k = 0
d:
	m.G0 = b + 112
	return k
j:
	q = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if q == 0 {
		k = j
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ad {
		k = j
		goto d
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ae
	if ae != 0 {
		k = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	k = j
	goto d
b:
	ac = m.G1
	Fn9973(m, ac+47634, 938, ac+2323)
	a = m.M
	j = 0
	goto j
e:
	av = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if av != 0 {
		goto p
	}
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 44879
	aw = m.G16
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, H+54049, b)
	a = m.M
	f = c
c:
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aa {
		goto b
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
q:
	F = m.Env.PyErr_Occurred(m)
	a = m.M
	if F == 0 {
		goto r
	}
	as = m.G18
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_GivenExceptionMatches(m, F, at)
	a = m.M
	if au == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
r:
	G = Fn9980(m, v)
	a = m.M
	if G == 0 {
		goto b
	}
	c = G
	goto e
s:
	if g == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < D {
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = E
	if E != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
f:
	B = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	an = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[246])))
	v = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[256])))
	ao = *(*int32)(unsafe.Add(a, uint32(v)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, an, v, ao)
	a = m.M
	if i == 0 {
		goto q
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < C {
		c = i
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = C + 1
	c = i
	goto e
h:
	if l2 != 1 {
		goto o
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < A {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = A + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	u = n
	goto f
i:
	t = 0
	ai = m.G1
	aj = Fn10103(m, l3, l1+l2<<2, b+96, t, b+92, l2, r, ai+47657, t)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aj < t {
		goto s
	}
	if l2 != 0 {
		u = g
		goto f
	}
	if g != 0 {
		u = g
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l + 47657
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l + 100125
	ak = m.G15
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, l+99579, b+64)
	a = m.M
	goto a
n:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = z + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s
	goto i
p:
	az = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if az == 0 {
		I = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = I + 13957
		aA = m.G16
		aB = *(*int32)(unsafe.Add(a, uint32(aA)))
		aC = m.Env.PyErr_Format(m, aB, I+54049, b+16)
		a = m.M
		f = c
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = m.G23
	if aD == aE {
		goto v
	}
	O = b + 96 | 4
	d = 0
	e = c
	P = -2147483647
w:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	aF = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aF
	aH = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[257])))
	if h == 0 {
		goto x
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Q {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = Q + 1
y:
	R = m.Env.PyObject_Vectorcall(m, e, O, P, h)
	a = m.M
	if d == 0 {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		goto g
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		goto k
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto l
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	if R == 0 {
		goto b
	}
	j = R
	goto j
v:
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
z:
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
A:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto m
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	O = b + 96
	d = x
	e = w
	P = 2
	goto w
x:
	if d == 0 {
		f = e
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		f = e
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		f = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = e
	goto c
}
func Fn10448(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, al, b, am, w, x, A, an, ao, g, q, ap, aq, ar, r, B int32
	var c, as, C, at, D, au, s, av, aw, ax, E, F, ay, d, j, az int32
	var G, aA, H, aB, aC, h, I, J, K, aD, t, aE, aF, aG, L, e int32
	var N, O, aH, aI, P, Q, i, aJ, u, aK, aL, aM, R, f, S, T int32
	var U, aN, aO, V, aP, aQ, y, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var af, ag, k, l, n, ah, o, v, ai, aj, ak, p int32
	var aR int64
	_, _ = ar, ax
	z = 0
	al = m.G0
	b = al - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	am = m.G1
	aR = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[258])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
	if l3 == z {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto a
	}
	if w == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 84038
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 100125
	av = m.G15
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, s+99579, b)
	a = m.M
a:
	ak = m.G1
	Fn10278(m, ak+84028, 325, ak+2424)
	a = m.M
	p = 0
b:
	m.G0 = b + 80
	return p
g:
	j = 0
	if d == j {
		k = j
		l = j
		n = j
		goto c
	}
	az = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[260])))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aA)+72))
	if H == 0 {
		goto r
	}
	aB = m.T0[H].(func(*base.Module, int32, int32) int32)(m, d, G)
	a = m.M
	h = aB
s:
	if h != 0 {
		goto t
	}
	I = 0
	k = I
	l = d
	n = I
c:
	Fn10253(m, l)
	a = m.M
	Fn10253(m, n)
	a = m.M
	Fn10253(m, k)
	a = m.M
	ah = m.G1
	Fn10278(m, ah+84028, 326, ah+2424)
	a = m.M
	o = j
u:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		p = o
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ai {
		p = o
		goto b
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aj
	if aj != 0 {
		p = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	p = o
	goto b
v:
	ay = m.Env.PyObject_GetAttr(m, c, C)
	a = m.M
	d = ay
	goto g
w:
	if g == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < E {
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	if F != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
d:
	as = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[259])))
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = *(*int32)(unsafe.Add(a, uint32(at)+72))
	if D == 0 {
		goto v
	}
	au = m.T0[D].(func(*base.Module, int32, int32) int32)(m, c, C)
	a = m.M
	d = au
	goto g
e:
	if l2 != 1 {
		goto q
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	c = r
	goto d
f:
	an = m.G1
	ao = Fn10378(m, l3, l1+l2<<2, b+64, b+60, l2, w, an+84038)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ao < 0 {
		goto w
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
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 84038
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 100125
	ap = m.G15
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, q+99579, b+32)
	a = m.M
	goto a
p:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < A {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = A + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	goto f
r:
	aC = m.Env.PyObject_GetAttr(m, d, G)
	a = m.M
	h = aC
	goto s
t:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		goto h
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	aD = m.G1
	t = m.Env.PyObject_Str(m, h)
	a = m.M
	if t == 0 {
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[261])))
	aF = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aG = m.G14
	if aF == aG {
		e = t
		goto z
	}
	L = Fn10449(m, t, aE)
	a = m.M
	if L == 0 {
		goto i
	}
	e = L
z:
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		goto j
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	if O != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aI = m.G14
	if aH != aI {
		goto A
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		i = c
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = P + 1
	i = c
k:
	aJ = m.G1
	u = m.Env.PyObject_Repr(m, i)
	a = m.M
	if u == 0 {
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[261])))
	aL = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aM = m.G14
	if aL == aM {
		f = u
		goto B
	}
	R = Fn10449(m, u, aK)
	a = m.M
	if R == 0 {
		goto l
	}
	f = R
B:
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto m
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	if T != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	U = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	V = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	aP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	y = 2
	W = *(*int32)(unsafe.Add(a, uint32(f)+16))
	X = 25
	Y = 31
	Z = 7
	aa = Fn10450(m, b+64, 4, aP+aQ+y, W<<(uint(X)%32)>>(uint(Y)%32)+int32(uint32(W)>>(uint(y)%32))&Z|(V<<(uint(X)%32)>>(uint(Y)%32)+int32(uint32(V)>>(uint(y)%32))&Z))
	a = m.M
	if aa != 0 {
		goto C
	}
	ab = f
D:
	k = ab
	l = e
	n = 0
	goto c
i:
	ag = 0
	k = ag
	l = ag
	n = h
	goto c
l:
	k = 0
	l = e
	n = i
	goto c
C:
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
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto o
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if af != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	o = aa
	goto u
A:
	Q = m.Env.PyObject_Str(m, c)
	a = m.M
	if Q != 0 {
		i = Q
		goto k
	}
	ab = 0
	goto D
}
func Fn11239(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ao, b, t, ap, k, F, u, G, v, H, w, I, x, J, aq, ar int32
	var y, K, z, L, A, N, B, O, l, as, at, au, av, aw, P, Q int32
	var C, R, D, ax, S, T, E, c, d, ay, az, aA, aB, U, V, e int32
	var f, g, h, n, W, X, Y, Z, aa, ab, ac, ad, i, o, aC, aD int32
	var aE, p, ae, af, q, ag, ah, r, ai, aj, s, ak, al, am, j int32
	var an, aF, aG int64
	_, _ = au, aE
	ao = m.G0
	b = ao - 112
	m.G0 = b
	an = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = an
	t = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ap
	aF = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[265])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[266])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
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
	F = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 32228
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 20997
	as = m.G15
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, l+99579, b)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+100))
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
	r = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if r == 0 {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ai {
		goto g
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aj
	if aj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if s == 0 {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ak {
		goto h
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = al
	if al != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	am = m.G1
	Fn10885(m, am+32212, 1918, am+2805)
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
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		goto d
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	if af != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 32228
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 20997
	aC = m.G15
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, o+99579, b+32)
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
	n = Fn11240(m, e, f, g, h)
	a = m.M
	if e == 0 {
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto i
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	if f == 0 {
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Y {
		goto j
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if Z != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if g == 0 {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		goto k
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	if h == 0 {
		j = n
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		j = n
		goto e
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad != 0 {
		j = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = n
	goto e
p:
	P = 0
	Q = (P - l2) & 3
	if Q == P {
		E = l2
		goto v
	}
	C = b + 96 + l2<<2
	R = Q
	D = l2
w:
	ax = *(*int32)(unsafe.Add(a, uint32(C)))
	if ax == 0 {
		i = D
		goto a
	}
	S = D + 1
	T = R + -1
	if T != 0 {
		C = C + 4
		R = T
		D = S
		goto w
	}
	E = S
v:
	if uint32(l2+-1) < 3 {
		goto b
	}
	c = b + 96 + E<<2
	d = E
x:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if ay == 0 {
		i = d
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if az != 0 {
		goto y
	}
	i = d + 1
	goto a
q:
	av = m.G1
	aw = Fn11038(m, l3, F, b+64, b+96, l2, k, av+32228)
	a = m.M
	if aw < 0 {
		goto c
	}
	goto p
l:
	if l2 != 4 {
		goto s
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	goto b
m:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = x
	aq = m.G1
	ar = Fn11038(m, l3, F, b+64, b+96, l2, k, aq+32228)
	a = m.M
	if ar < 0 {
		goto c
	}
	if 3 < uint32(l2) {
		goto b
	}
	goto p
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = w
	goto m
o:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
	goto n
r:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < G {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = G + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	goto o
y:
	aA = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if aA == 0 {
		goto t
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if aB == 0 {
		goto u
	}
	U = 4
	V = d + U
	if V != U {
		c = c + 16
		d = V
		goto x
	}
	goto b
	goto b
}
func Fn11833(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ab, b, j, p, v, ac, ad, ae, af, ag, ah, ai, w, x, h, y int32
	var aj, ak, al, z, A, am, an, c, B, C, q, D, ao, ap, aq, E int32
	var r, ar, i, as, k, at, f, F, G, H, I, au, av, g, J, s int32
	var K, L, N, t, O, aw, ax, ay, az, aA, aB, aC, aD, P, Q, l int32
	var u, R, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, n, aO, aP, S int32
	var T, aQ, aR, U, aS, aT, aU, aV, aW, V, W, d, e, X, o, Y int32
	var Z, aa int32
	_, _, _, _, _, _ = ae, al, aq, ay, aG, aW
	ab = m.G0
	b = ab - 112
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	p = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if p != 0 {
		goto k
	}
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 16443
	ac = m.G16
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, v+54049, b)
	a = m.M
l:
	d = 0
	e = 106
a:
	X = m.G1
	Fn11713(m, X+32244, e, X+1896)
	a = m.M
	o = d
	Y = 0
m:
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
d:
	m.G0 = b + 112
	return Y
n:
	w = 0
	x = m.Env.PyDict_Contains(m, p, l1)
	a = m.M
	if w <= x {
		goto o
	}
	d = w
	e = 106
	goto a
k:
	af = m.G5
	if p != af {
		goto n
	}
	ag = m.G1
	ah = m.G15
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	m.Env.PyErr_SetString(m, ai, ag+58224)
	a = m.M
	goto l
o:
	if x != 0 {
		l = 0
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if h != 0 {
		goto p
	}
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y + 14571
	aj = m.G16
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, y+54049, b+16)
	a = m.M
	d = 0
	e = 107
	goto a
e:
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		d = c
		e = i
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		d = c
		e = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d = c
	e = i
	goto a
g:
	aS = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aS
	aT = m.G1
	aU = m.G15
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, aT+58385, b+48)
	a = m.M
	d = c
	e = 108
	goto a
c:
	u = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if u != 0 {
		goto q
	}
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = R + 16443
	aE = m.G16
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, R+54049, b+80)
	a = m.M
h:
	d = l
	e = 110
	goto a
p:
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < z {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = z + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l1
	A = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = am
	an = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h
	c = m.Env.PyObject_VectorcallMethod(m, an, b+100, int32(-2147483645), int32(0))
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < B {
		goto i
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = C
	if C != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	if c == 0 {
		d = 0
		e = 107
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if q == 0 {
		D = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 14571
		ao = m.G16
		ap = *(*int32)(unsafe.Add(a, uint32(ao)))
		aq = m.Env.PyErr_Format(m, ap, D+54049, b+32)
		a = m.M
		d = c
		e = 108
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r = *(*int32)(unsafe.Add(a, uint32(E)+56))
	if r == 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if ar == 0 {
		goto g
	}
	i = 108
	as = m.G5
	k = m.Env.PySlice_New(m, l1, c, as)
	a = m.M
	if k == 0 {
		d = c
		e = i
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(r)+4))
	f = m.T0[at].(func(*base.Module, int32, int32) int32)(m, q, k)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < F {
		goto j
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = G
	if G != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	if f == 0 {
		d = c
		e = i
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = H + 1
s:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = I
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	g = m.Env.PyObject_VectorcallMethod(m, av, b+100, int32(-2147483647), I)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		goto f
	}
	s = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if s != 0 {
		L = s
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		goto f
	}
	L = K
t:
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	if g == 0 {
		d = c
		e = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if t == 0 {
		O = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = O + 16443
		aw = m.G16
		ax = *(*int32)(unsafe.Add(a, uint32(aw)))
		ay = m.Env.PyErr_Format(m, ax, O+54049, b+64)
		a = m.M
		goto e
	}
	az = m.G5
	if t == az {
		aA = m.G1
		aB = m.G15
		aC = *(*int32)(unsafe.Add(a, uint32(aB)))
		m.Env.PyErr_SetString(m, aC, aA+57993)
		a = m.M
		goto e
	}
	aD = m.Env.PyDict_SetItem(m, t, l1, g)
	a = m.M
	if aD < 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		l = c
		goto c
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		l = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	l = c
	goto c
q:
	aH = m.G5
	if u == aH {
		aI = m.G1
		aJ = m.G15
		aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
		m.Env.PyErr_SetString(m, aK, aI+57993)
		a = m.M
		goto h
	}
	aL = m.Env.PyDict_GetItemRef(m, u, l1, b+100)
	a = m.M
	if aL != 0 {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+87)))
	if aN&4 == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l1
	n = m.Env.PyTuple_Pack(m, int32(1), b+96)
	a = m.M
	if n == 0 {
		goto b
	}
	aO = m.G38
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	m.Env.PyErr_SetObject(m, aP, n)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < S {
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = T
	if T != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
b:
	U = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if U != 0 {
		o = l
		Y = U
		goto m
	}
	goto h
u:
	aQ = m.G38
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	m.Env.PyErr_SetObject(m, aR, l1)
	a = m.M
	goto b
}
func Fn11959(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, aw, b, ax, F, G, N, ay, az, c, t, aA, aB, aC, u, O int32
	var l, P, v, Q, aD, R, S, d, aE, w, aF, aG, aH, T, U, aI int32
	var V, W, X, Y, Z, e, aa, aJ, n, aK, aL, aM, aN, aO, j, ab int32
	var ac, aP, H, ad, aQ, aR, f, ae, af, k, o, ag, ah, ai, aj, x int32
	var ak, al, aS, aT, am, I, p, q, r, y, z, an, J, A, B, C int32
	var D, ao, ap, g, h, i, aq, ar, as, at, E, au, av, s int32
	var aU, K int64
	_, _, _ = aC, aE, aH
	L = 0
	aw = m.G0
	b = aw - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	ax = m.G1
	aU = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[270])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aU
	if l3 == L {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto a
	}
	if F == 0 {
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
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 59062
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 100125
	aF = m.G15
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, w+99579, b)
	a = m.M
a:
	Z = m.G1
	Fn11857(m, Z+59045, 66, Z+2185)
	a = m.M
	s = 0
b:
	m.G0 = b + 80
	return s
c:
	if h == 0 {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aq {
		goto e
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ar
	if ar != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
e:
	if g == 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < as {
		goto f
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = at
	if at != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E == 0 {
		s = i
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < au {
		s = i
		goto b
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = av
	if av != 0 {
		s = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	s = i
	goto b
l:
	ao = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ao {
		g = A
		h = C
		i = D
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ap
	if ap != 0 {
		g = A
		h = C
		i = D
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	g = A
	h = C
	i = D
	goto c
d:
	Fn11838(m, z)
	a = m.M
	an = m.G1
	Fn11857(m, an+59045, y, an+2185)
	a = m.M
	J = 0
	if q == J {
		g = p
		h = r
		i = J
		goto c
	}
	A = p
	B = q
	C = r
	D = J
	goto l
g:
	I = 0
	p = 0
	q = I
	r = I
	y = ag
	z = I
	goto d
s:
	x = m.Env.PyUnicode_Concat(m, f, k)
	a = m.M
	if x != 0 {
		goto t
	}
	p = 0
	q = j
	r = f
	y = ae
	z = k
	goto d
h:
	ag = 67
	ah = m.G1
	Fn11857(m, ah+24732, ag, ah+2185)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ai {
		goto g
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aj
	if aj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto g
m:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aa {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aa + 1
u:
	aJ = m.G2
	n = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[273])))
	aL = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[274])))
	aM = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[275])))
	aN = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[276])))
	aO = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[277])))
	j = Fn11950(m, aK, aJ+6604, aL, e, aM, aN, aO)
	a = m.M
	if j == 0 {
		o = e
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ab {
		goto n
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	if ac != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	aP = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[278])))
	ad = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ad {
		f = H
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ad + 1
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[278])))
	f = aR
v:
	ae = 70
	af = 0
	k = m.Env.PyUnicode_Join(m, f, j)
	a = m.M
	if k != 0 {
		goto s
	}
	p = 0
	q = j
	r = f
	y = ae
	z = af
	goto d
o:
	aI = *(*int32)(unsafe.Add(a, uint32(v)+152))
	V = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, v, 0)
	a = m.M
	if V != 0 {
		e = V
		goto m
	}
	W = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
		o = W
		goto h
	}
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(Y))) = X + 1
	o = Y
	goto h
w:
	if c == 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
i:
	P = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[271])))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[272])))
	if Q < 1 {
		goto o
	}
	aD = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if aD != 28 {
		goto o
	}
	R = m.G1
	S = Q + -1
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[272]))) = S
	d = *(*int32)(unsafe.Add(a, uint32(R+940628+S<<2)+812))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	K = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = K
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(d))) = K
	aE = m.Env.PyObject_Init(m, d, v)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	e = d
	goto m
j:
	if l2 != 1 {
		goto r
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < O {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = O + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	l = u
	goto i
k:
	ay = m.G1
	az = Fn11947(m, l3, l1+l2<<2, b+64, b+76, l2, F, ay+59062)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if az < 0 {
		goto w
	}
	if l2 != 0 {
		l = c
		goto i
	}
	if c != 0 {
		l = c
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 59062
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 100125
	aA = m.G15
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, t+99579, b+32)
	a = m.M
	goto a
q:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < N {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = N + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	goto k
t:
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ak {
		goto p
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = al
	if al != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	aS = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[279])))
	am = m.Env.PyUnicode_Concat(m, aT, x)
	a = m.M
	if am != 0 {
		A = x
		B = j
		C = f
		D = am
		goto l
	}
	p = x
	q = j
	r = f
	y = 74
	z = af
	goto d
}
