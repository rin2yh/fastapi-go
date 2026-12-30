//go:build !arm64 && !amd64

package p125

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p124"
	"unsafe"
)

func Fn586(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, ay, b, c, w, x, f, y, z, az, t, u, A, B, C, aA int32
	var aB, g, D, E, F, G, H, I, J, K, L, N, p, O, q, aC int32
	var aD, aE, h, P, aF, aG, j, aH, aI, d, o, Q, R, i, aJ, S int32
	var aK, aL, T, aM, aN, aO, aP, U, e, V, W, X, aQ, aR, Y, Z int32
	var v, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, r, ak, al, n, am int32
	var an, ao, ap, aq, ar, as, s, aS, aT, aU, at, au, av, aw, ax, l int32
	var aV int64
	_, _ = aE, aU
	k = 0
	ay = m.G0
	b = ay - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == k {
		l = k
		goto b
	}
	w = 1
	if w < l2 {
		goto u
	}
	x = w
v:
	f = m.Env.PyTuple_FromArray(m, l1+4, x+-1)
	a = m.M
	if f != 0 {
		goto w
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		l = k
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z == 0 {
		as = k
		goto j
	}
	l = k
b:
	m.G0 = b + 64
	return l
a:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto k
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = au
	if au != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto l
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	ax = m.G1
	Fn548(m, ax+58166, 31, ax+3302)
	a = m.M
	l = k
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 58172
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 106664
	aS = m.G16
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, s+106044, b+32)
	a = m.M
	goto a
j:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = as
	goto b
w:
	az = m.G1
	aV = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aV
	if l3 == 0 {
		goto n
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto a
	}
	if t == 0 {
		goto n
	}
	if l2 == 0 {
		goto x
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < A {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = A + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
x:
	B = 1
	if l2 < B {
		goto z
	}
	C = B
A:
	aA = m.G1
	aB = Fn587(m, l3, l1+l2<<2, b+56, c, b+52, C, t, aA+58172)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aB < 0 {
		goto B
	}
	if 0 < l2 {
		h = g
		goto c
	}
	D = (1 - l2) & 7
	if D == 0 {
		I = l2
		goto C
	}
	E = l2
	F = D
D:
	if g == 0 {
		goto m
	}
	G = E + 1
	H = F + -1
	if H != 0 {
		E = G
		F = H
		goto D
	}
	I = G
C:
	if uint32(l2+6) < 7 {
		h = g
		goto c
	}
	J = I + -1
E:
	if g == 0 {
		goto m
	}
	K = J + 8
	if K != 0 {
		J = K
		goto E
	}
	h = g
c:
	P = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[2])))
	j = Fn588(m, aG, b+56)
	a = m.M
	if j == 0 {
		goto F
	}
	aH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[1])))
	d = Fn589(m, j, aI)
	a = m.M
	if d == 0 {
		goto G
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o + 1
	if o == 1073741823 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto o
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	i = m.Env.PyDict_Copy(m, c)
	a = m.M
	if i == 0 {
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aJ)+64))
	if S == 0 {
		goto H
	}
	aK = m.G1
	aL = m.Env.Py_EnterRecursiveCall(m, aK+14034)
	a = m.M
	if aL != 0 {
		goto f
	}
	T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, d, f, i)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if T != 0 {
		e = T
		goto p
	}
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM != 0 {
		goto f
	}
	aN = m.G1
	aO = m.G24
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	m.Env.PyErr_SetString(m, aP, aN+52899)
	a = m.M
f:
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
	aj = m.G1
	Fn548(m, aj+58166, 37, aj+3302)
	a = m.M
	r = 0
I:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		n = r
		goto g
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		n = r
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	n = r
g:
	if h == 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < am {
		goto h
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	if an != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		goto q
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	if ap != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		l = n
		goto b
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		l = n
		goto b
	}
	as = n
	goto j
u:
	x = l2
	goto v
n:
	if l2 < 1 {
		goto J
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < O {
		h = p
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = O + 1
	h = p
	goto c
z:
	C = l2
	goto A
B:
	if g == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < L {
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	if N != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 58172
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 106664
	aC = m.G16
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, q+106044, b)
	a = m.M
	goto a
r:
	n = 0
	goto g
F:
	ag = m.G1
	Fn548(m, ag+58166, 36, ag+3302)
	a = m.M
	goto r
G:
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ad {
		goto s
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ae
	if ae != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	af = m.G1
	Fn548(m, af+58166, 36, af+3302)
	a = m.M
	goto r
p:
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < V {
		goto t
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = W
	if W != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = X + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	Y = m.Env.PyObject_VectorcallMethod(m, aR, b+56, int32(-2147483646), int32(0))
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto i
	}
	v = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		ab = v
		goto L
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto i
	}
	ab = aa
L:
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	if ac != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	if Y != 0 {
		r = Y
		goto I
	}
	goto d
H:
	U = m.Env.PyObject_Call(m, d, f, i)
	a = m.M
	if U == 0 {
		goto f
	}
	e = U
	goto p
}
func Fn593(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, ay, b, c, w, x, f, y, z, az, t, u, A, B, C, aA int32
	var aB, g, D, E, F, G, H, I, J, K, L, N, p, O, q, aC int32
	var aD, aE, h, P, aF, aG, j, aH, aI, d, o, Q, R, i, aJ, S int32
	var aK, aL, T, aM, aN, aO, aP, U, e, V, W, X, aQ, aR, Y, Z int32
	var v, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, r, ak, al, n, am int32
	var an, ao, ap, aq, ar, as, s, aS, aT, aU, at, au, av, aw, ax, l int32
	var aV int64
	_, _ = aE, aU
	k = 0
	ay = m.G0
	b = ay - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == k {
		l = k
		goto b
	}
	w = 1
	if w < l2 {
		goto u
	}
	x = w
v:
	f = m.Env.PyTuple_FromArray(m, l1+4, x+-1)
	a = m.M
	if f != 0 {
		goto w
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		l = k
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z == 0 {
		as = k
		goto j
	}
	l = k
b:
	m.G0 = b + 64
	return l
a:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto k
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = au
	if au != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto l
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	ax = m.G1
	Fn548(m, ax+24171, 39, ax+3302)
	a = m.M
	l = k
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 24177
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 106664
	aS = m.G16
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, s+106044, b+32)
	a = m.M
	goto a
j:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = as
	goto b
w:
	az = m.G1
	aV = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aV
	if l3 == 0 {
		goto n
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto a
	}
	if t == 0 {
		goto n
	}
	if l2 == 0 {
		goto x
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < A {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = A + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
x:
	B = 1
	if l2 < B {
		goto z
	}
	C = B
A:
	aA = m.G1
	aB = Fn587(m, l3, l1+l2<<2, b+56, c, b+52, C, t, aA+24177)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aB < 0 {
		goto B
	}
	if 0 < l2 {
		h = g
		goto c
	}
	D = (1 - l2) & 7
	if D == 0 {
		I = l2
		goto C
	}
	E = l2
	F = D
D:
	if g == 0 {
		goto m
	}
	G = E + 1
	H = F + -1
	if H != 0 {
		E = G
		F = H
		goto D
	}
	I = G
C:
	if uint32(l2+6) < 7 {
		h = g
		goto c
	}
	J = I + -1
E:
	if g == 0 {
		goto m
	}
	K = J + 8
	if K != 0 {
		J = K
		goto E
	}
	h = g
c:
	P = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[2])))
	j = Fn588(m, aG, b+56)
	a = m.M
	if j == 0 {
		goto F
	}
	aH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[4])))
	d = Fn589(m, j, aI)
	a = m.M
	if d == 0 {
		goto G
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o + 1
	if o == 1073741823 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto o
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	i = m.Env.PyDict_Copy(m, c)
	a = m.M
	if i == 0 {
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aJ)+64))
	if S == 0 {
		goto H
	}
	aK = m.G1
	aL = m.Env.Py_EnterRecursiveCall(m, aK+14034)
	a = m.M
	if aL != 0 {
		goto f
	}
	T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, d, f, i)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if T != 0 {
		e = T
		goto p
	}
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM != 0 {
		goto f
	}
	aN = m.G1
	aO = m.G24
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	m.Env.PyErr_SetString(m, aP, aN+52899)
	a = m.M
f:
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
	aj = m.G1
	Fn548(m, aj+24171, 45, aj+3302)
	a = m.M
	r = 0
I:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		n = r
		goto g
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		n = r
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	n = r
g:
	if h == 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < am {
		goto h
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	if an != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		goto q
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	if ap != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		l = n
		goto b
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		l = n
		goto b
	}
	as = n
	goto j
u:
	x = l2
	goto v
n:
	if l2 < 1 {
		goto J
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < O {
		h = p
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = O + 1
	h = p
	goto c
z:
	C = l2
	goto A
B:
	if g == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < L {
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	if N != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 24177
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 106664
	aC = m.G16
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, q+106044, b)
	a = m.M
	goto a
r:
	n = 0
	goto g
F:
	ag = m.G1
	Fn548(m, ag+24171, 44, ag+3302)
	a = m.M
	goto r
G:
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ad {
		goto s
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ae
	if ae != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	af = m.G1
	Fn548(m, af+24171, 44, af+3302)
	a = m.M
	goto r
p:
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < V {
		goto t
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = W
	if W != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = X + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	Y = m.Env.PyObject_VectorcallMethod(m, aR, b+56, int32(-2147483646), int32(0))
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto i
	}
	v = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		ab = v
		goto L
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto i
	}
	ab = aa
L:
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	if ac != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	if Y != 0 {
		r = Y
		goto I
	}
	goto d
H:
	U = m.Env.PyObject_Call(m, d, f, i)
	a = m.M
	if U == 0 {
		goto f
	}
	e = U
	goto p
}
func Fn594(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, ay, b, c, w, x, f, y, z, az, t, u, A, B, C, aA int32
	var aB, g, D, E, F, G, H, I, J, K, L, N, p, O, q, aC int32
	var aD, aE, h, P, aF, aG, j, aH, aI, d, o, Q, R, i, aJ, S int32
	var aK, aL, T, aM, aN, aO, aP, U, e, V, W, X, aQ, aR, Y, Z int32
	var v, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, r, ak, al, n, am int32
	var an, ao, ap, aq, ar, as, s, aS, aT, aU, at, au, av, aw, ax, l int32
	var aV int64
	_, _ = aE, aU
	k = 0
	ay = m.G0
	b = ay - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == k {
		l = k
		goto b
	}
	w = 1
	if w < l2 {
		goto u
	}
	x = w
v:
	f = m.Env.PyTuple_FromArray(m, l1+4, x+-1)
	a = m.M
	if f != 0 {
		goto w
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		l = k
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z == 0 {
		as = k
		goto j
	}
	l = k
b:
	m.G0 = b + 64
	return l
a:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto k
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = au
	if au != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto l
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	ax = m.G1
	Fn548(m, ax+69946, 47, ax+3302)
	a = m.M
	l = k
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 69952
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 106664
	aS = m.G16
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, s+106044, b+32)
	a = m.M
	goto a
j:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = as
	goto b
w:
	az = m.G1
	aV = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aV
	if l3 == 0 {
		goto n
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto a
	}
	if t == 0 {
		goto n
	}
	if l2 == 0 {
		goto x
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < A {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = A + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
x:
	B = 1
	if l2 < B {
		goto z
	}
	C = B
A:
	aA = m.G1
	aB = Fn587(m, l3, l1+l2<<2, b+56, c, b+52, C, t, aA+69952)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aB < 0 {
		goto B
	}
	if 0 < l2 {
		h = g
		goto c
	}
	D = (1 - l2) & 7
	if D == 0 {
		I = l2
		goto C
	}
	E = l2
	F = D
D:
	if g == 0 {
		goto m
	}
	G = E + 1
	H = F + -1
	if H != 0 {
		E = G
		F = H
		goto D
	}
	I = G
C:
	if uint32(l2+6) < 7 {
		h = g
		goto c
	}
	J = I + -1
E:
	if g == 0 {
		goto m
	}
	K = J + 8
	if K != 0 {
		J = K
		goto E
	}
	h = g
c:
	P = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[2])))
	j = Fn588(m, aG, b+56)
	a = m.M
	if j == 0 {
		goto F
	}
	aH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[1])))
	d = Fn589(m, j, aI)
	a = m.M
	if d == 0 {
		goto G
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o + 1
	if o == 1073741823 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto o
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	i = m.Env.PyDict_Copy(m, c)
	a = m.M
	if i == 0 {
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aJ)+64))
	if S == 0 {
		goto H
	}
	aK = m.G1
	aL = m.Env.Py_EnterRecursiveCall(m, aK+14034)
	a = m.M
	if aL != 0 {
		goto f
	}
	T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, d, f, i)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if T != 0 {
		e = T
		goto p
	}
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM != 0 {
		goto f
	}
	aN = m.G1
	aO = m.G24
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	m.Env.PyErr_SetString(m, aP, aN+52899)
	a = m.M
f:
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
	aj = m.G1
	Fn548(m, aj+69946, 53, aj+3302)
	a = m.M
	r = 0
I:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		n = r
		goto g
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		n = r
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	n = r
g:
	if h == 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < am {
		goto h
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	if an != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		goto q
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	if ap != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		l = n
		goto b
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		l = n
		goto b
	}
	as = n
	goto j
u:
	x = l2
	goto v
n:
	if l2 < 1 {
		goto J
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < O {
		h = p
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = O + 1
	h = p
	goto c
z:
	C = l2
	goto A
B:
	if g == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < L {
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	if N != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 69952
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 106664
	aC = m.G16
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, q+106044, b)
	a = m.M
	goto a
r:
	n = 0
	goto g
F:
	ag = m.G1
	Fn548(m, ag+69946, 52, ag+3302)
	a = m.M
	goto r
G:
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ad {
		goto s
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ae
	if ae != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	af = m.G1
	Fn548(m, af+69946, 52, af+3302)
	a = m.M
	goto r
p:
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < V {
		goto t
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = W
	if W != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = X + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	Y = m.Env.PyObject_VectorcallMethod(m, aR, b+56, int32(-2147483646), int32(0))
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto i
	}
	v = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		ab = v
		goto L
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto i
	}
	ab = aa
L:
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	if ac != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	if Y != 0 {
		r = Y
		goto I
	}
	goto d
H:
	U = m.Env.PyObject_Call(m, d, f, i)
	a = m.M
	if U == 0 {
		goto f
	}
	e = U
	goto p
}
func Fn595(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, ay, b, c, w, x, f, y, z, az, t, u, A, B, C, aA int32
	var aB, g, D, E, F, G, H, I, J, K, L, N, p, O, q, aC int32
	var aD, aE, h, P, aF, aG, j, aH, aI, d, o, Q, R, i, aJ, S int32
	var aK, aL, T, aM, aN, aO, aP, U, e, V, W, X, aQ, aR, Y, Z int32
	var v, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, r, ak, al, n, am int32
	var an, ao, ap, aq, ar, as, s, aS, aT, aU, at, au, av, aw, ax, l int32
	var aV int64
	_, _ = aE, aU
	k = 0
	ay = m.G0
	b = ay - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == k {
		l = k
		goto b
	}
	w = 1
	if w < l2 {
		goto u
	}
	x = w
v:
	f = m.Env.PyTuple_FromArray(m, l1+4, x+-1)
	a = m.M
	if f != 0 {
		goto w
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		l = k
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z == 0 {
		as = k
		goto j
	}
	l = k
b:
	m.G0 = b + 64
	return l
a:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto k
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = au
	if au != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto l
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	ax = m.G1
	Fn548(m, ax+69915, 55, ax+3302)
	a = m.M
	l = k
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 69921
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 106664
	aS = m.G16
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, s+106044, b+32)
	a = m.M
	goto a
j:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = as
	goto b
w:
	az = m.G1
	aV = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aV
	if l3 == 0 {
		goto n
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto a
	}
	if t == 0 {
		goto n
	}
	if l2 == 0 {
		goto x
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < A {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = A + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
x:
	B = 1
	if l2 < B {
		goto z
	}
	C = B
A:
	aA = m.G1
	aB = Fn587(m, l3, l1+l2<<2, b+56, c, b+52, C, t, aA+69921)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aB < 0 {
		goto B
	}
	if 0 < l2 {
		h = g
		goto c
	}
	D = (1 - l2) & 7
	if D == 0 {
		I = l2
		goto C
	}
	E = l2
	F = D
D:
	if g == 0 {
		goto m
	}
	G = E + 1
	H = F + -1
	if H != 0 {
		E = G
		F = H
		goto D
	}
	I = G
C:
	if uint32(l2+6) < 7 {
		h = g
		goto c
	}
	J = I + -1
E:
	if g == 0 {
		goto m
	}
	K = J + 8
	if K != 0 {
		J = K
		goto E
	}
	h = g
c:
	P = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[2])))
	j = Fn588(m, aG, b+56)
	a = m.M
	if j == 0 {
		goto F
	}
	aH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[4])))
	d = Fn589(m, j, aI)
	a = m.M
	if d == 0 {
		goto G
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o + 1
	if o == 1073741823 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto o
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	i = m.Env.PyDict_Copy(m, c)
	a = m.M
	if i == 0 {
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aJ)+64))
	if S == 0 {
		goto H
	}
	aK = m.G1
	aL = m.Env.Py_EnterRecursiveCall(m, aK+14034)
	a = m.M
	if aL != 0 {
		goto f
	}
	T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, d, f, i)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if T != 0 {
		e = T
		goto p
	}
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM != 0 {
		goto f
	}
	aN = m.G1
	aO = m.G24
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	m.Env.PyErr_SetString(m, aP, aN+52899)
	a = m.M
f:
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
	aj = m.G1
	Fn548(m, aj+69915, 61, aj+3302)
	a = m.M
	r = 0
I:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		n = r
		goto g
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		n = r
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	n = r
g:
	if h == 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < am {
		goto h
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	if an != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		goto q
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	if ap != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		l = n
		goto b
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		l = n
		goto b
	}
	as = n
	goto j
u:
	x = l2
	goto v
n:
	if l2 < 1 {
		goto J
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < O {
		h = p
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = O + 1
	h = p
	goto c
z:
	C = l2
	goto A
B:
	if g == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < L {
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	if N != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 69921
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 106664
	aC = m.G16
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, q+106044, b)
	a = m.M
	goto a
r:
	n = 0
	goto g
F:
	ag = m.G1
	Fn548(m, ag+69915, 60, ag+3302)
	a = m.M
	goto r
G:
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ad {
		goto s
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ae
	if ae != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	af = m.G1
	Fn548(m, af+69915, 60, af+3302)
	a = m.M
	goto r
p:
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < V {
		goto t
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = W
	if W != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = X + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	Y = m.Env.PyObject_VectorcallMethod(m, aR, b+56, int32(-2147483646), int32(0))
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto i
	}
	v = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		ab = v
		goto L
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto i
	}
	ab = aa
L:
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	if ac != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	if Y != 0 {
		r = Y
		goto I
	}
	goto d
H:
	U = m.Env.PyObject_Call(m, d, f, i)
	a = m.M
	if U == 0 {
		goto f
	}
	e = U
	goto p
}
func Fn710(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, aC, b, aD, x, y, E, aE, aF, i, r, aG, aH, aI, s, F int32
	var c, G, aJ, H, aK, I, aL, t, aM, aN, aO, J, K, aP, d, L int32
	var aQ, N, aR, O, aS, aT, P, aU, aV, aW, aX, Q, R, e, S, T int32
	var U, V, W, aY, z, aZ, l, X, Y, a0, a1, a2, Z, f, a3, a4 int32
	var A, B, aa, ab, ac, ad, j, n, ae, af, o, ag, ah, ai, aj, C int32
	var ak, k, u, al, am, an, ao, ap, aq, ar, as, at, au, av, g, h int32
	var aw, v, p, ax, ay, w, az, aA, aB, q int32
	var a5 int64
	_, _ = aI, aO
	D = 0
	aC = m.G0
	b = aC - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	aD = m.G1
	a5 = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a5
	if l3 == D {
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
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 44718
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 106664
	aM = m.G16
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, t+106044, b)
	a = m.M
b:
	aB = m.G1
	Fn619(m, aB+44697, 67, aB+2155)
	a = m.M
	q = 0
c:
	m.G0 = b + 64
	return q
i:
	L = 68
	if d == 0 {
		g = c
		h = L
		goto a
	}
	aQ = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[10])))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aR)+64))
	if O == 0 {
		goto u
	}
	aS = m.G1
	aT = m.Env.Py_EnterRecursiveCall(m, aS+14034)
	a = m.M
	if aT != 0 {
		goto d
	}
	P = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, d, N, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if P != 0 {
		e = P
		goto j
	}
	aU = m.Env.PyErr_Occurred(m)
	a = m.M
	if aU != 0 {
		goto d
	}
	aV = m.G1
	aW = m.G24
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	m.Env.PyErr_SetString(m, aX, aV+52899)
	a = m.M
d:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		g = c
		h = L
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	as = 68
	if ar != 0 {
		g = c
		h = as
		goto a
	}
	at = d
	au = c
	av = as
v:
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	g = au
	h = av
a:
	aw = m.G1
	Fn619(m, aw+44697, h, aw+2155)
	a = m.M
	v = g
	p = 0
w:
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ax {
		goto k
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ay
	if ay != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	w = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if w == 0 {
		q = p
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < az {
		q = p
		goto c
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aA
	if aA != 0 {
		q = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	q = p
	goto c
x:
	aP = m.Env.PyObject_GetAttr(m, c, H)
	a = m.M
	d = aP
	goto i
y:
	if i == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < J {
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	if K != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
e:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = G + 1
z:
	aJ = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[9])))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aK)+72))
	if I == 0 {
		goto x
	}
	aL = m.T0[I].(func(*base.Module, int32, int32) int32)(m, c, H)
	a = m.M
	d = aL
	goto i
g:
	if l2 != 1 {
		goto t
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	c = s
	goto e
h:
	aE = m.G1
	aF = Fn705(m, l3, l1+l2<<2, b+56, b+52, l2, x, aE+44718)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aF < 0 {
		goto y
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
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 44718
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 106664
	aG = m.G16
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, r+106044, b+32)
	a = m.M
	goto b
s:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < E {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = E + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	goto h
j:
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
	W = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[11])))
	z = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[12])))
	aZ = *(*int32)(unsafe.Add(a, uint32(z)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aY, z, aZ)
	a = m.M
	if l == 0 {
		goto C
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		f = l
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = X + 1
	f = l
n:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a4 = m.G32
	if a3 == a4 {
		goto D
	}
	j = 0
	n = f
	ae = b + 60
	af = -2147483647
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	o = Fn611(m, n, ae, af)
	a = m.M
	if j == 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ag {
		goto f
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ah
	if ah != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
f:
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ai {
		goto o
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aj
	if aj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	C = 69
	if o != 0 {
		goto F
	}
	g = e
	h = C
	goto a
u:
	Q = 0
	R = m.Env.PyObject_Call(m, d, N, Q)
	a = m.M
	if R == Q {
		goto d
	}
	e = R
	goto j
p:
	g = e
	h = 69
	goto a
C:
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		goto G
	}
	a0 = m.G20
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_GivenExceptionMatches(m, Y, a1)
	a = m.M
	if a2 == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
G:
	Z = Fn622(m, z)
	a = m.M
	if Z == 0 {
		goto p
	}
	f = Z
	goto n
D:
	A = *(*int32)(unsafe.Add(a, uint32(f)+8))
	B = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aa {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aa + 1
H:
	ab = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ab {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ab + 1
I:
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ac {
		goto q
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	if ad != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	j = B
	n = A
	ae = b + 56
	af = 2
	goto E
F:
	ak = 0
	k = m.Env.PyList_New(m, ak)
	a = m.M
	if k == ak {
		goto J
	}
	u = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if u != 0 {
		*(*int32)(unsafe.Add(a, uint32(u)+20)) = k
		*(*int32)(unsafe.Add(a, uint32(u)+16)) = o
		v = e
		p = u
		goto w
	}
J:
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < al {
		goto r
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = am
	if am != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	if k == 0 {
		g = e
		h = C
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if !(an <= 1073741823) {
		g = e
		h = C
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	ap = 69
	if ao != 0 {
		g = e
		h = ap
		goto a
	}
	at = k
	au = e
	av = ap
	goto v
}
func Fn1434(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, at, b, H, k, I, u, J, v, K, w, L, x, au, av, y int32
	var N, z, O, A, P, l, aw, ax, ay, B, az, aA, Q, R, C, D int32
	var aB, E, F, e, f, aC, aD, aE, aF, S, aG, T, d, g, aH, U int32
	var aI, aJ, c, aK, aL, V, n, W, aM, aN, aO, X, o, Y, Z, aP int32
	var aa, ab, ac, ad, ae, af, h, p, ag, ah, ai, aj, ak, al, i, q int32
	var aQ, aR, aS, r, am, an, s, ao, ap, t, aq, ar, as, j int32
	var aT, aU int64
	_, _ = ay, aS
	G = 0
	at = m.G0
	b = at - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	H = m.G1
	aT = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aU
	if l3 == G {
		goto k
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto k
	}
	I = l1 + l2<<2
	switch l2 {
	case 0:
		goto s
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 14318
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 29040
	aw = m.G16
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, l+106044, b)
	a = m.M
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+84))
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
	t = *(*int32)(unsafe.Add(a, uint32(b)+88))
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
	as = m.G1
	Fn1332(m, as+14293, 205, as+2799)
	a = m.M
	j = 0
d:
	m.G0 = b + 96
	return j
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if r == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	if an != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 14318
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 29040
	aQ = m.G16
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, q+106044, b+32)
	a = m.M
	goto b
v:
	i = f + 2
	goto a
w:
	i = f + 3
	goto a
x:
	i = l2 + D
	goto a
e:
	aG = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[15])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+88))
	g = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aH)+72))
	if U == 0 {
		goto y
	}
	aI = m.T0[U].(func(*base.Module, int32, int32) int32)(m, g, T)
	a = m.M
	c = aI
z:
	if c == 0 {
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = m.G11
	if aK != aL {
		goto A
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+16))
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if V <= n {
		goto n
	}
	if n <= V>>1 {
		goto n
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = W + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n + 1
	aM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(aM+n<<2))) = d
f:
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
	ad = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ae {
		h = ad
		goto p
	}
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(af))) = ae + 1
	h = af
p:
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if p == 0 {
		goto j
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ag {
		goto j
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ah
	if ah != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ai {
		goto q
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aj
	if aj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	if d == 0 {
		j = h
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		j = h
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = h
	goto d
r:
	Q = 3
	R = l2 & Q
	if R == Q {
		F = l2
		goto C
	}
	C = b + 80 + l2<<2
	D = 0
D:
	aB = *(*int32)(unsafe.Add(a, uint32(C)))
	if aB == 0 {
		goto x
	}
	E = D + 1
	if R^E != 3 {
		C = C + 4
		D = E
		goto D
	}
	F = l2 + E
C:
	if uint32(l2) < 3 {
		goto e
	}
	e = b + 80 + F<<2
	f = F
E:
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if aC == 0 {
		i = f
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aD != 0 {
		goto F
	}
	i = f + 1
	goto a
s:
	B = 0
	az = m.G1
	aA = Fn1408(m, l3, I, b+64, B, b+80, l2, k, az+14318, B)
	a = m.M
	if aA < B {
		goto b
	}
	goto r
k:
	if l2 != 3 {
		goto u
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < O {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = O + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < P {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = P + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	goto e
l:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < L {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = L + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	x = 0
	au = m.G1
	av = Fn1408(m, l3, I, b+64, x, b+80, l2, k, au+14318, x)
	a = m.M
	if av < x {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto r
m:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < K {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = K + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	goto l
t:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < J {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = J + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = u
	goto m
F:
	aE = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if aE == 0 {
		goto v
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aF == 0 {
		goto w
	}
	S = f + 4
	if S != 3 {
		e = e + 16
		f = S
		goto E
	}
	goto e
y:
	aJ = m.Env.PyObject_GetAttr(m, g, T)
	a = m.M
	c = aJ
	goto z
i:
	Fn1314(m, c)
	a = m.M
	aa = m.G1
	Fn1332(m, aa+14293, 216, aa+2799)
	a = m.M
	h = 0
	goto p
n:
	aP = m.Env.PyList_Append(m, c, d)
	a = m.M
	if 0 <= aP {
		goto f
	}
	goto i
A:
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	X = 0
	o = m.Env.PyObject_VectorcallMethod(m, aO, b+64, int32(-2147483646), X)
	a = m.M
	if o == X {
		goto i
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
	goto f
}
func Fn1509(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, ay, b, az, z, A, H, aA, aB, h, r, aC, aD, aE, s, I int32
	var B, f, t, aF, aG, aH, J, K, C, L, N, O, P, Q, u, v int32
	var aI, w, aJ, aK, aL, aM, aN, d, R, aO, aP, S, e, T, D, U int32
	var V, W, aQ, aR, aS, aT, aU, aV, aW, aX, l, j, X, Y, Z, aa int32
	var E, c, ab, aY, aZ, k, F, ac, ad, ae, a0, a1, a2, a3, a4, a5 int32
	var a6, a7, af, ag, a8, i, ah, ai, aj, n, ak, al, am, an, ao, x int32
	var o, p, ap, aq, ar, as, g, y, at, au, av, q int32
	var a9, ba, bb, aw, ax int64
	var bc, bd float64
	_, _ = aE, aH
	G = 0
	ay = m.G0
	b = ay - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	az = m.G1
	a9 = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a9
	if l3 == G {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto a
	}
	if z == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 55866
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 106664
	aF = m.G16
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, t+106044, b)
	a = m.M
a:
	av = m.G1
	Fn1463(m, av+55849, 49, av+2859)
	a = m.M
	q = 0
e:
	m.G0 = b + 80
	return q
b:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		q = g
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < at {
		q = g
		goto e
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = au
	if au != 0 {
		q = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	q = g
	goto e
k:
	ap = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ap {
		goto l
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aq
	if aq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
l:
	if p == 0 {
		g = o
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ar {
		g = o
		goto b
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = as
	if as != 0 {
		g = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	g = o
	goto b
m:
	ao = m.G1
	Fn1463(m, ao+55849, an, ao+2859)
	a = m.M
	x = al
	o = 0
	p = am
	goto k
n:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	if u != 0 {
		goto t
	}
	n = c
u:
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ak {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ak + 1
v:
	x = E
	o = n
	p = n
	goto k
o:
	g = 0
	goto b
p:
	aa = m.G1
	Fn1463(m, aa+55849, 51, aa+2859)
	a = m.M
	goto o
g:
	if u&v != -1 {
		goto w
	}
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI != 0 {
		goto c
	}
w:
	w = m.Env.PyLong_FromSsize_t(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	if w == 0 {
		goto p
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aK = m.G27
	if aJ != aK {
		goto x
	}
	aL = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[18])))
	e = w
	T = aM
y:
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if D&1 == 0 {
		goto z
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = U + 1
A:
	E = e
	c = e
	goto n
B:
	if -1 < f {
		goto C
	}
	C = 3
	L = base.I32_div_u_s(0-f, C)
	N = L*C + f
	O = N >> 31
	u = O&C + N
	v = O - L
	goto g
D:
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
h:
	f = m.Env.PyObject_Size(m, B)
	a = m.M
	switch f + 1 {
	case 0:
		goto p
	case 1:
		u = f
		v = f
		goto g
	default:
		goto B
	}
i:
	if l2 != 1 {
		goto s
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < I {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = I + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	B = s
	goto h
j:
	aA = m.G1
	aB = Fn1510(m, l3, l1+l2<<2, b+64, b+76, l2, z, aA+55866)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aB < 0 {
		goto D
	}
	if l2 != 0 {
		B = h
		goto h
	}
	if h != 0 {
		B = h
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 55866
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 106664
	aC = m.G16
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, r+106044, b+32)
	a = m.M
	goto a
r:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < H {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = H + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto j
C:
	P = 3
	Q = base.I32_div_u_s(f, P)
	u = f - Q*P
	v = Q
	goto g
c:
	Z = m.G1
	Fn1463(m, Z+55849, 51, Z+2859)
	a = m.M
	goto o
G:
	if d == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	if j != 0 {
		E = l
		c = j
		goto n
	}
	al = l
	am = 0
	an = 53
	goto m
H:
	aV = m.G25
	if R != aV {
		goto I
	}
	bc = *(*float64)(unsafe.Add(a, uint32(d)+8))
	aW = m.Env.PyFloat_FromDouble(m, base.F64_mul(bc, float64(4)))
	a = m.M
	l = d
	j = aW
	goto f
x:
	aN = Fn1511(m, b+64)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aN < 0 {
		goto G
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aO = m.G27
	aP = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[18])))
	if R != aO {
		goto H
	}
	e = d
	T = S
	goto y
z:
	if D&-8 != 8 {
		goto J
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if D&2 != 0 {
		goto K
	}
	W = V
L:
	aQ = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(W)<<2)
	a = m.M
	l = e
	j = aQ
	goto f
J:
	aR = m.G27
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+48))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	aU = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, e, T)
	a = m.M
	l = e
	j = aU
	goto f
K:
	W = 0 - V
	goto L
I:
	aX = m.Env.PyNumber_Multiply(m, d, S)
	a = m.M
	l = d
	j = aX
	goto f
t:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = m.G27
	aZ = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[18])))
	if ab != aY {
		goto M
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if F&1 == 0 {
		goto N
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ac {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ac + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	ah = k
P:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto q
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	n = ah
	goto u
d:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	if i != 0 {
		ah = i
		goto P
	}
	al = E
	am = c
	an = 55
	goto m
Q:
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ad != 0 {
		goto R
	}
	ag = af
S:
	a8 = m.Env.PyLong_FromLong(m, ag+4)
	a = m.M
	i = a8
	goto d
M:
	a5 = m.G25
	if ab != a5 {
		goto T
	}
	bd = *(*float64)(unsafe.Add(a, uint32(c)+8))
	a6 = m.Env.PyFloat_FromDouble(m, base.F64_add(bd, float64(4)))
	a = m.M
	i = a6
	goto d
N:
	ad = F & 2
	ae = int32(uint32(F) >> 3)
	if ae == 1 {
		goto Q
	}
	if ae != 2 {
		goto U
	}
	ba = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	bb = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	aw = ba<<30 | bb
	if ad != 0 {
		goto V
	}
	ax = aw
W:
	a0 = m.Env.PyLong_FromLongLong(m, ax+4)
	a = m.M
	i = a0
	goto d
U:
	a1 = m.G27
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+48))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, c, k)
	a = m.M
	i = a4
	goto d
V:
	ax = 0 - aw
	goto W
T:
	a7 = m.Env.PyNumber_InPlaceAdd(m, c, k)
	a = m.M
	i = a7
	goto d
R:
	ag = 0 - af
	goto S
}
func Fn1530(m *base.Module) int32 {
	a := m.M
	var O, b, u, d, g, P, Q, R, S, T, U, V, W, v, i, X int32
	var Y, Z, aa, ab, ac, w, j, ad, ae, af, ag, ah, ai, x, k, aj int32
	var ak, al, am, an, ao, y, e, ap, aq, ar, as, at, au, av, aw, z int32
	var o, ax, ay, az, aA, aB, A, l, aC, aD, aE, aF, aG, aH, B, p int32
	var aI, aJ, aK, aL, aM, C, q, aN, aO, aP, aQ, aR, D, f, aS, aT int32
	var aU, aV, aW, aX, aY, aZ, a0, E, c, a1, a2, a3, a4, a5, a6, a7 int32
	var a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, F, h, bl int32
	var bm, bn, bo, bp, bq, br, bs, G, n, bt, bu, bv, bw, bx, by, H int32
	var I, J, s, K, t, L, N, r int32
	var bz int64
	O = m.G0
	b = O - 128
	m.G0 = b
	u = -1
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		r = u
		goto b
	}
	g = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	S = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S
	T = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	U = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[24])))
	V = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[25])))
	W = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[26])))
	v = Fn1542(m, b+60, b+64, U, V, W, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[27]))) = v
	if v == 0 {
		goto a
	}
	i = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[24])))
	ab = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[31])))
	ac = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[32])))
	w = Fn1542(m, b+56, b+64, aa, ab, ac, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[33]))) = w
	if w == 0 {
		goto a
	}
	j = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[24])))
	ah = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[36])))
	ai = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[37])))
	x = Fn1542(m, b+52, b+64, ag, ah, ai, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[38]))) = x
	if x == 0 {
		goto a
	}
	k = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = al
	am = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[24])))
	an = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[42])))
	ao = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[43])))
	y = Fn1542(m, b+48, b+64, am, an, ao, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[44]))) = y
	if y == 0 {
		goto a
	}
	e = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ap
	bz = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = bz
	aq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = as
	at = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = at
	au = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[24])))
	av = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[51])))
	aw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[52])))
	z = Fn1542(m, b+44, b+64, au, av, aw, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[53]))) = z
	if z == 0 {
		goto a
	}
	o = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[24])))
	aA = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[55])))
	aB = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[56])))
	A = Fn1542(m, b+40, b+64, az, aA, aB, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[57]))) = A
	if A == 0 {
		goto a
	}
	l = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[24])))
	aG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[60])))
	aH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[61])))
	B = Fn1542(m, b+36, b+64, aF, aG, aH, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[62]))) = B
	if B == 0 {
		goto a
	}
	p = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[24])))
	aL = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[64])))
	aM = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[65])))
	C = Fn1542(m, b+32, b+64, aK, aL, aM, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[66]))) = C
	if C == 0 {
		goto a
	}
	q = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[24])))
	aQ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[68])))
	aR = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[69])))
	D = Fn1542(m, b+28, b+64, aP, aQ, aR, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[70]))) = D
	if D == 0 {
		goto a
	}
	f = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[24])))
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[74])))
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[75])))
	E = Fn1542(m, b+24, b+64, aY, aZ, a0, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[76]))) = E
	if E == 0 {
		goto a
	}
	c = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[88])))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[89])))
	F = Fn1542(m, b+20, b+64, bi, bj, bk, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[90]))) = F
	if F == 0 {
		goto a
	}
	h = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[24])))
	br = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[94])))
	bs = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[95])))
	G = Fn1542(m, b+16, b+64, bq, br, bs, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[96]))) = G
	if G == 0 {
		goto a
	}
	n = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[24])))
	bx = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[98])))
	by = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[99])))
	H = Fn1542(m, b+12, b+64, bw, bx, by, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[100]))) = H
	if H == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		r = 0
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	s = 0
	if J == s {
		N = s
		goto c
	}
	r = s
b:
	m.G0 = b + 128
	return r
c:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	r = N
	goto b
a:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		r = u
		goto b
	}
	t = -1
	L = K + t
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		r = t
		goto b
	}
	N = t
	goto c
}
func Fn1881(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ay, b, E, az, v, w, F, x, G, y, aA, aB, H, aC, I, aD int32
	var J, z, aE, l, aF, aG, aH, n, K, L, o, N, A, B, O, aI int32
	var P, aJ, Q, aK, g, aL, R, S, T, aM, aN, aO, p, U, V, W int32
	var d, X, j, e, aP, aQ, aR, Y, Z, aa, q, C, aS, aT, aU, ab int32
	var ac, aV, aW, c, ad, ae, af, ag, aX, aY, r, ah, D, ai, aj, ak int32
	var al, am, f, h, aZ, an, a0, ao, a1, a2, ap, aq, ar, as, s, at int32
	var i, t, au, av, u, aw, ax, k int32
	var a3 int64
	_, _, _ = aH, aL, aO
	ay = m.G0
	b = ay - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	E = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = az
	a3 = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a3
	if l3 == 0 {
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
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 86521
	aL = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto s
	}
	R = g + 7696
t:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R
	if l2 < 1 {
		goto u
	}
	S = 2
v:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = S
	if l2 < 1 {
		goto w
	}
	T = g + 29040
x:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T
	aM = m.G16
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, g+106044, b)
	a = m.M
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if p == 0 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < U {
		goto f
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = V
	if V != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	W = m.G1
	Fn1841(m, W+83087, 40, W+1324)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if t == 0 {
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < au {
		goto h
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = av
	if av != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if u == 0 {
		k = i
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aw {
		k = i
		goto c
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ax
	if ax != 0 {
		k = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	k = i
	goto c
d:
	at = m.G1
	Fn1841(m, at+83087, s, at+1324)
	a = m.M
	i = 0
	goto g
a:
	aZ = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[105])))
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(a0)+76))
	if ao == 0 {
		goto y
	}
	a1 = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, f, an, h)
	a = m.M
	ap = a1
z:
	if 0 <= ap {
		goto A
	}
	s = 43
	goto d
i:
	X = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if d != X {
		goto B
	}
	f = j
	h = X
	goto a
k:
	switch l2 + -1 {
	case 0:
		A = 0
		goto n
	case 1:
		goto C
	default:
		goto r
	}
e:
	n = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if n == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < K {
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = L
	if L != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
l:
	y = 0
	aA = m.G1
	aB = Fn1882(m, l3, l1+l2<<2, b+64, y, b+56, l2, v, aA+86521, y)
	a = m.M
	if aB < y {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if H != 0 {
		z = H
		goto D
	}
	aC = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < I {
		goto E
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = I + 1
E:
	J = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	z = J
D:
	if l2 != 0 {
		d = z
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aE != 0 {
		d = z
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 86521
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 106664
	aF = m.G16
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, l+106044, b+32)
	a = m.M
	goto e
m:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < G {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = G + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	goto l
q:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < F {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = F + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	goto m
n:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	if A != 0 {
		d = A
		goto i
	}
	aI = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < P {
		goto I
	}
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aJ))) = P + 1
I:
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	aK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	f = aK
	h = Q
	goto a
C:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < N {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = N + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	A = o
	goto n
s:
	R = g + 8377
	goto t
u:
	S = 1
	goto v
w:
	T = g + 106664
	goto x
B:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		aP = m.G1
		aQ = m.G6
		aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
		m.Env.PyErr_SetString(m, aR, aP+52746)
		a = m.M
		s = 42
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	Z = b + 68
	aa = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[103])))
	C = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[104])))
	if C != aS {
		goto L
	}
	ab = 24
M:
	ac = *(*int32)(unsafe.Add(a, uint32(q+ab)))
	if ac == 0 {
		goto o
	}
	aV = m.T0[ac].(func(*base.Module, int32, int32, int32, int32) int32)(m, q, Z, -2147483646, 0)
	a = m.M
	c = aV
N:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto p
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	af = 42
	if c == 0 {
		s = af
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ag + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	r = m.Env.PyObject_VectorcallMethod(m, aY, b+64, int32(-2147483646), int32(0))
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto j
	}
	D = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		aj = D
		goto P
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto j
	}
	aj = ai
P:
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if r == 0 {
		s = af
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		f = j
		h = d
		goto a
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = am
	if am != 0 {
		f = j
		h = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	f = j
	h = d
	goto a
o:
	aW = m.Env.PyObject_VectorcallDict(m, q, Z, int32(-2147483646), int32(0))
	a = m.M
	c = aW
	goto N
L:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(C)+85)))
	if aT&8 == 0 {
		goto o
	}
	aU = *(*int32)(unsafe.Add(a, uint32(C)+28))
	ab = aU
	goto M
y:
	a2 = m.Env.PyObject_SetAttr(m, f, an, h)
	a = m.M
	ap = a2
	goto z
A:
	aq = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ar {
		i = aq
		goto g
	}
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(as))) = ar + 1
	i = as
	goto g
}
func Fn2231(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, at, b, H, n, I, v, J, w, K, x, L, au, av, y, N int32
	var z, O, A, P, o, aw, ax, ay, az, aA, Q, R, B, C, aB, D int32
	var E, h, i, aC, aD, aE, aF, S, e, f, d, c, T, U, aG, aH int32
	var V, p, W, aI, aJ, aK, X, q, Y, Z, aL, aa, F, ab, ac, ad int32
	var ae, af, j, ag, ah, g, ai, aj, ak, al, k, r, aM, aN, aO, s int32
	var am, an, t, ao, ap, u, aq, ar, as, l int32
	var aP, aQ int64
	_, _ = ay, aO
	G = 0
	at = m.G0
	b = at - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	H = m.G1
	aP = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aQ
	if l3 == G {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto l
	}
	I = l1 + l2<<2
	switch l2 {
	case 0:
		goto s
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 56798
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29040
	aw = m.G16
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, o+106044, b)
	a = m.M
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if t == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if u == 0 {
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aq {
		goto h
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ar
	if ar != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	as = m.G1
	Fn2071(m, as+56734, 551, as+2406)
	a = m.M
	l = 0
d:
	m.G0 = b + 96
	return l
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if s == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < am {
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = an
	if an != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 56798
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 29040
	aM = m.G16
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, r+106044, b+32)
	a = m.M
	goto b
v:
	k = i + 2
	goto a
w:
	k = i + 3
	goto a
x:
	k = l2 + C
	goto a
e:
	e = *(*int32)(unsafe.Add(a, uint32(b)+88))
	f = *(*int32)(unsafe.Add(a, uint32(b)+84))
	d = *(*int32)(unsafe.Add(a, uint32(b)+80))
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = T + 1
y:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = U + 1
z:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	aG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aH = m.G11
	if aG != aH {
		goto A
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+16))
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if V <= p {
		goto o
	}
	if p <= V>>1 {
		goto o
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = W + 1
B:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p + 1
	aI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(aI+p<<2))) = c
f:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto p
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	ad = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ae {
		j = ad
		goto q
	}
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(af))) = ae + 1
	j = af
q:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		g = j
		goto j
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		g = j
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = j
j:
	if f == 0 {
		goto k
	}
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
	if e == 0 {
		l = g
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		l = g
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		l = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	l = g
	goto d
r:
	Q = 3
	R = l2 & Q
	if R == Q {
		E = l2
		goto C
	}
	B = b + 80 + l2<<2
	C = 0
D:
	aB = *(*int32)(unsafe.Add(a, uint32(B)))
	if aB == 0 {
		goto x
	}
	D = C + 1
	if R^D != 3 {
		B = B + 4
		C = D
		goto D
	}
	E = l2 + D
C:
	if uint32(l2) < 3 {
		goto e
	}
	h = b + 80 + E<<2
	i = E
E:
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	if aC == 0 {
		k = i
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aD != 0 {
		goto F
	}
	k = i + 1
	goto a
s:
	az = m.G1
	aA = Fn2161(m, l3, I, b+64, b+80, l2, n, az+56798)
	a = m.M
	if aA < 0 {
		goto b
	}
	goto r
l:
	if l2 != 3 {
		goto u
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < O {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = O + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < P {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = P + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	goto e
m:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	au = m.G1
	av = Fn2161(m, l3, I, b+64, b+80, l2, n, au+56798)
	a = m.M
	if av < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto r
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	goto m
t:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	goto n
F:
	aE = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aE == 0 {
		goto v
	}
	aF = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aF == 0 {
		goto w
	}
	S = i + 4
	if S != 3 {
		h = h + 16
		i = S
		goto E
	}
	goto e
i:
	Fn2049(m, c)
	a = m.M
	aa = m.G1
	Fn2071(m, aa+56734, 552, aa+2406)
	a = m.M
	F = 0
	if d == F {
		g = F
		goto j
	}
	j = F
	goto q
o:
	aL = m.Env.PyList_Append(m, d, c)
	a = m.M
	if 0 <= aL {
		goto f
	}
	goto i
A:
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	X = 0
	q = m.Env.PyObject_VectorcallMethod(m, aK, b+64, int32(-2147483646), X)
	a = m.M
	if q == X {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Y {
		goto f
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Z
	if Z != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto f
}
func Fn2239(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, an, b, ao, t, u, z, ap, aq, i, n, ar, as, at, o, A int32
	var d, au, B, av, C, aw, p, ax, ay, az, D, E, aA, f, aB, F int32
	var aC, G, aD, aE, aF, aG, H, aH, aI, aJ, I, J, c, K, L, aK int32
	var aL, aM, aN, N, O, j, P, aO, aP, aQ, aR, Q, R, S, T, U int32
	var aS, aT, V, W, v, aU, q, w, h, X, aV, aW, g, Y, x, Z int32
	var aa, ab, ac, aX, aY, k, ad, ae, af, aZ, a0, a1, a2, r, ag, ah int32
	var ai, aj, e, s, ak, al, am, l int32
	var a3 int64
	var a4 float64
	_, _, _ = at, az, a2
	y = 0
	an = m.G0
	b = an - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	ao = m.G1
	a3 = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a3
	if l3 == y {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto c
	}
	if t == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p + 14715
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p + 106664
	ax = m.G16
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, p+106044, b+16)
	a = m.M
c:
	am = m.G1
	Fn2071(m, am+14689, 578, am+2406)
	a = m.M
	l = 0
d:
	m.G0 = b + 80
	return l
j:
	if f == 0 {
		goto b
	}
	aB = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[112])))
	aC = m.G26
	if f == F {
		c = aC
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aD = m.G27
	if G != aD {
		goto t
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	aF = m.G14
	aG = m.G26
	if aE&1 != 0 {
		goto u
	}
	H = aF
v:
	c = H
e:
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		goto k
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	aK = m.G26
	if c == aK {
		goto l
	}
	aL = m.G14
	if c == aL {
		goto l
	}
	aM = m.G5
	if c != aM {
		goto w
	}
l:
	aN = m.G26
	O = base.B2i32(c == aN)
x:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if O == 0 {
		goto y
	}
	if 1073741823 < j {
		goto m
	}
	P = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	aO = m.G26
	if d == aO {
		goto n
	}
	aP = m.G14
	if d == aP {
		goto n
	}
	aQ = m.G5
	if d != aQ {
		goto z
	}
n:
	aR = m.G26
	R = base.B2i32(d == aR)
A:
	if R != 0 {
		goto B
	}
	S = m.G26
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < T {
		e = S
		goto a
	}
	U = m.G26
	*(*int32)(unsafe.Add(a, uint32(U))) = T + 1
	e = U
a:
	s = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if s == 0 {
		l = e
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ak {
		l = e
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = al
	if al != 0 {
		l = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	l = e
	goto d
C:
	aA = m.Env.PyObject_GetAttr(m, d, B)
	a = m.M
	f = aA
	goto j
D:
	if i == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = E
	if E != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto c
f:
	au = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[111])))
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(av)+72))
	if C == 0 {
		goto C
	}
	aw = m.T0[C].(func(*base.Module, int32, int32) int32)(m, d, B)
	a = m.M
	f = aw
	goto j
h:
	if l2 != 1 {
		goto s
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < A {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = A + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	d = o
	goto f
i:
	ap = m.G1
	aq = Fn2161(m, l3, l1+l2<<2, b+72, b+68, l2, t, ap+14715)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aq < 0 {
		goto D
	}
	if l2 != 0 {
		d = i
		goto f
	}
	if i != 0 {
		d = i
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = n + 14715
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n + 106664
	ar = m.G16
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, n+106044, b+48)
	a = m.M
	goto c
r:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < z {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = z + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	goto i
b:
	aj = m.G1
	Fn2071(m, aj+14689, 579, aj+2406)
	a = m.M
	e = 0
	goto a
o:
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	goto b
p:
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		goto b
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ah
	if ah != 0 {
		goto b
	}
	ai = r
	goto o
G:
	af = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = af + 52150
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aZ
	a0 = m.G16
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, af+28805, b)
	a = m.M
	r = g
	goto p
H:
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		goto b
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	if ae == 0 {
		ai = f
		goto o
	}
	goto b
t:
	aH = m.G25
	if G != aH {
		goto I
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(f)+8))
	aI = m.G14
	aJ = m.G26
	if base.F64_eq(a4, float64(0)) != 0 {
		goto J
	}
	I = aI
K:
	c = I
	goto e
u:
	H = aG
	goto v
I:
	J = m.Env.PyObject_RichCompare(m, f, F, int32(2))
	a = m.M
	if J == 0 {
		goto H
	}
	c = J
	goto e
J:
	I = aJ
	goto K
w:
	N = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if N < 0 {
		r = c
		goto p
	}
	O = N
	goto x
z:
	Q = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if Q < 0 {
		goto b
	}
	R = Q
	goto A
y:
	if 1073741823 < j {
		e = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
	if j == 1073741823 {
		e = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		e = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = c
	goto a
B:
	aS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aT = m.G33
	if aS != aT {
		goto L
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		h = d
		goto q
	}
	W = V + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	q = d
	w = W
M:
	if 1073741823 < w {
		h = q
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = w + 1
	h = q
q:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	g = m.Env.PyObject_VectorcallMethod(m, aW, b+72, int32(-2147483647), X)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Y {
		goto g
	}
	x = Y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = x
	if x != 0 {
		aa = x
		goto N
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		goto g
	}
	aa = Z
N:
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	if g == 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aX = m.G58
	if ac == aX {
		goto O
	}
	aY = m.G5
	if g != aY {
		goto G
	}
O:
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < k {
		e = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = k + 1
	if k == 1073741823 {
		e = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	if k != 0 {
		e = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	e = g
	goto a
L:
	v = m.Env.PyObject_Str(m, d)
	a = m.M
	if v == 0 {
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(v)))
	q = v
	w = aU
	goto M
}
func Fn2399(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, at, b, I, n, J, t, K, u, L, v, N, w, au, av, x int32
	var O, y, P, z, Q, o, aw, ax, ay, A, az, aA, R, S, B, C int32
	var aB, D, E, d, e, aC, aD, aE, aF, T, f, g, h, i, U, aG int32
	var aH, aI, F, aJ, aK, V, aL, W, aM, aN, aO, aP, c, X, Y, Z int32
	var aQ, aR, aa, ab, G, ac, ad, ae, af, j, ag, ah, ai, aj, ak, al int32
	var k, p, aS, aT, aU, q, am, an, r, ao, ap, s, aq, ar, as, l int32
	var aV, aW int64
	_, _ = ay, aU
	H = 0
	at = m.G0
	b = at - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	I = m.G1
	aV = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aW
	if l3 == H {
		goto k
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto k
	}
	J = l1 + l2<<2
	switch l2 {
	case 0:
		goto r
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 43634
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29040
	aw = m.G16
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, o+106044, b)
	a = m.M
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if r == 0 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ao {
		goto f
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ap
	if ap != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aq {
		goto g
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ar
	if ar != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	as = m.G1
	Fn2266(m, as+43613, 254, as+777)
	a = m.M
	l = 0
d:
	m.G0 = b + 96
	return l
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if q == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < am {
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	if an != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 43634
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 29040
	aS = m.G16
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, p+106044, b+32)
	a = m.M
	goto b
u:
	k = e + 2
	goto a
v:
	k = e + 3
	goto a
w:
	k = l2 + C
	goto a
e:
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	g = *(*int32)(unsafe.Add(a, uint32(b)+68))
	h = *(*int32)(unsafe.Add(a, uint32(b)+64))
	i = m.Env.PyDict_New(m)
	a = m.M
	if i == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	U = b + 80 | 4
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[116])))
	aI = m.G8
	F = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	if aH != F {
		goto x
	}
	V = 24
y:
	aL = m.G8
	W = *(*int32)(unsafe.Add(a, uint32(aL+V)))
	if W == 0 {
		goto o
	}
	aM = m.G8
	aN = m.T0[W].(func(*base.Module, int32, int32, int32, int32) int32)(m, aM, U, -2147483645, 0)
	a = m.M
	c = aN
z:
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < X {
		goto p
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Y
	if Y != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	if c == 0 {
		goto n
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Z + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	aa = m.Env.PyObject_VectorcallMethod(m, aR, b+80, int32(-2147483646), int32(0))
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto h
	}
	G = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		ad = G
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto h
	}
	ad = ac
B:
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	if aa != 0 {
		j = aa
		goto C
	}
n:
	af = m.G1
	Fn2266(m, af+43613, 255, af+777)
	a = m.M
	j = 0
C:
	if h == 0 {
		goto i
	}
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ag {
		goto i
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ah
	if ah != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	if g == 0 {
		goto j
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ai {
		goto j
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aj
	if aj != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	if f == 0 {
		l = j
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		l = j
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		l = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	l = j
	goto d
q:
	R = 3
	S = l2 & R
	if S == R {
		E = l2
		goto D
	}
	B = b + 64 + l2<<2
	C = 0
E:
	aB = *(*int32)(unsafe.Add(a, uint32(B)))
	if aB == 0 {
		goto w
	}
	D = C + 1
	if S^D != 3 {
		B = B + 4
		C = D
		goto E
	}
	E = l2 + D
D:
	if uint32(l2) < 3 {
		goto e
	}
	d = b + 64 + E<<2
	e = E
F:
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if aC == 0 {
		k = e
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aD != 0 {
		goto G
	}
	k = e + 1
	goto a
r:
	A = 0
	az = m.G1
	aA = Fn2356(m, l3, J, b+80, A, b+64, l2, n, az+43634, A)
	a = m.M
	if aA < A {
		goto b
	}
	goto q
k:
	if l2 != 3 {
		goto t
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < O {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = O + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < P {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = P + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Q {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Q + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	goto e
l:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < N {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = N + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	w = 0
	au = m.G1
	av = Fn2356(m, l3, J, b+80, w, b+64, l2, n, au+43634, w)
	a = m.M
	if av < w {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto q
m:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < L {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = L + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	goto l
s:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	goto m
G:
	aE = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if aE == 0 {
		goto u
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if aF == 0 {
		goto v
	}
	T = e + 4
	if T != 3 {
		d = d + 16
		e = T
		goto F
	}
	goto e
o:
	aO = m.G8
	aP = m.Env.PyObject_VectorcallDict(m, aO, U, int32(-2147483645), int32(0))
	a = m.M
	c = aP
	goto z
x:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(F)+85)))
	if aJ&8 == 0 {
		goto o
	}
	aK = *(*int32)(unsafe.Add(a, uint32(F)+28))
	V = aK
	goto y
}
func Fn2410(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, bd, r, b, be, bf, H, ad, bg, bh, bi, n, ae, bj, bk, bl int32
	var af, bm, bn, ag, ah, s, ai, t, aj, bo, ak, I, J, K, L, al int32
	var u, am, bp, bq, br, bs, an, ao, c, v, ap, aq, ar, N, f, e int32
	var w, p, bt, bu, as, bv, O, at, P, au, av, Q, R, aw, ax, S int32
	var x, ay, az, bw, aA, T, bx, aB, by, aC, bz, bA, bB, aD, bC, d int32
	var U, aE, bD, bE, aF, aG, aH, y, bF, aI, bG, V, aJ, aK, aL, aM int32
	var g, z, h, bH, bI, aN, bJ, W, aO, X, aP, Y, aQ, Z, aR, aS int32
	var bK, bL, bM, o, A, B, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 int32
	var a3, a4, C, a5, a6, aa, a7, bN, a8, D, a9, ba, E, F, bb, i int32
	var j, k, l, ab, bO, bc, G, ac int32
	_ = bl
	q = 0
	bd = m.G0
	r = bd - 16
	m.G0 = r
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	be = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch be {
	case 0:
		goto u
	case 1:
		goto v
	default:
		ac = q
	}
j:
	m.G0 = r + 16
	return ac
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2277(m, l0)
	a = m.M
	ac = G
	goto j
a:
	Fn2243(m, l)
	a = m.M
	Fn2243(m, i)
	a = m.M
	Fn2243(m, j)
	a = m.M
	ab = 0
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bO == ab {
		G = ab
		goto b
	}
	bc = m.G1
	Fn2388(m)
	a = m.M
	Fn2266(m, bc+37055, k, bc+777)
	a = m.M
	G = ab
	goto b
c:
	bb = 0
	i = bb
	j = E
	k = F
	l = bb
	goto a
k:
	N = an
	f = ao
	e = ap
	w = aq
	p = ar
l:
	switch N {
	case 0:
		goto w
	default:
	}
	if w != 0 {
		goto x
	}
	g = f
	z = e
	h = p
y:
	bH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bI = m.G11
	aN = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bH != bI {
		goto z
	}
	if h < aN {
		goto A
	}
	o = g
	A = z
	B = h
e:
	aT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aT {
		goto m
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aU
	if aU != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	N = 0
	f = o
	e = A
	p = B
	goto l
v:
	al = *(*int32)(unsafe.Add(a, uint32(b)+20))
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	am = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
	if l2 == u {
		goto B
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+36))
	br = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+24))
	an = 1
	ao = am
	c = al
	v = br
	ap = bs
	aq = bp
	ar = bq
	goto k
u:
	bf = m.G5
	if l2 == bf {
		goto C
	}
	H = 0
	ad = 375
	if l2 == H {
		E = H
		F = ad
		goto c
	}
	bg = m.G1
	bh = m.G16
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	m.Env.PyErr_SetString(m, bi, bg+38697)
	a = m.M
	E = H
	F = ad
	goto c
C:
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if n == 0 {
		ae = m.G1
		*(*int32)(unsafe.Add(a, uint32(r))) = ae + 97854
		bj = m.G43
		bk = *(*int32)(unsafe.Add(a, uint32(bj)))
		bl = m.Env.PyErr_Format(m, bk, ae+10539, r)
		a = m.M
		E = 0
		F = 375
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bm = m.G11
	if af == bm {
		goto D
	}
	bn = m.G13
	if af != bn {
		goto E
	}
D:
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	if ag <= 1073741823 {
		goto F
	}
	I = q
	J = n
	K = 0
	L = 0
n:
	an = 0
	ao = I
	c = J
	v = K
	ap = L
	aq = q
	ar = q
	goto k
E:
	s = 0
	ai = 375
	t = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if t == s {
		E = s
		F = ai
		goto c
	}
	aj = 0
	bo = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bo)+112))
	if ak == aj {
		i = aj
		j = s
		k = ai
		l = t
		goto a
	}
	I = s
	J = t
	K = ak
	L = -1
	goto n
F:
	*(*int32)(unsafe.Add(a, uint32(n))) = ag + 1
	ah = 0
	I = q
	J = n
	K = ah
	L = ah
	goto n
B:
	i = u
	j = am
	k = 375
	l = al
	goto a
o:
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a1
	if C == 0 {
		goto f
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a5 {
		goto f
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a6
	if a6 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
f:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < a7 {
		a8 = aa
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = a7 + 1
	bN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a8 = bN
G:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a4
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if D == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a9 {
		goto g
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ba
	if ba != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	ac = a8
	goto j
d:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		goto p
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	aX = m.G5
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < aY {
		G = aX
		goto b
	}
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aY + 1
	G = aZ
	goto b
H:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d
x:
	aR = m.T0[w].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if aR == 0 {
		goto I
	}
	a0 = f
	a1 = aR
	a2 = e
	a3 = w
	a4 = p
	goto o
w:
	if v != 0 {
		goto J
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bu = m.G11
	as = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bt != bu {
		goto K
	}
	if as <= e {
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	O = *(*int32)(unsafe.Add(a, uint32(bv+e<<2)))
	at = *(*int32)(unsafe.Add(a, uint32(O)))
	if at < 1073741824 {
		av = at
		Q = O
		goto q
	}
	R = O
r:
	ax = R
	S = e + 1
L:
	x = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ax
	if x == 0 {
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ay {
		goto h
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = az
	if az != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	bw = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[118])))
	T = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(T)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(bx)+72))
	if aB == 0 {
		goto M
	}
	by = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, T, aA)
	a = m.M
	d = by
N:
	U = 376
	if d != 0 {
		goto O
	}
	i = 0
	j = 0
	k = U
	l = c
	goto a
M:
	bC = m.Env.PyObject_GetAttr(m, T, aA)
	a = m.M
	d = bC
	goto N
P:
	aC = m.Env.PyErr_Occurred(m)
	a = m.M
	if aC == 0 {
		goto d
	}
	bz = m.G15
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = Fn2288(m, aC, bA)
	a = m.M
	if bB != 0 {
		goto H
	}
	aD = 0
	i = aD
	j = aD
	k = 375
	l = c
	goto a
J:
	aw = m.T0[v].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if aw == 0 {
		goto P
	}
	ax = aw
	S = e
	goto L
q:
	*(*int32)(unsafe.Add(a, uint32(Q))) = av + 1
	R = Q
	goto r
K:
	if as <= e {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+e<<2+16)))
	au = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < au {
		R = P
		goto r
	}
	av = au
	Q = P
	goto q
O:
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bD = m.G11
	if aE == bD {
		goto Q
	}
	bE = m.G13
	if aE != bE {
		goto R
	}
Q:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		g = d
		z = S
		h = 0
		goto y
	}
	aG = aF + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	aH = 0
	V = aG
	aJ = d
	aK = aH
	aL = aH
S:
	if 1073741823 < V {
		goto s
	}
	aM = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aM
	if aM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	N = 1
	f = aJ
	e = S
	w = aK
	p = aL
	goto l
R:
	y = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if y == 0 {
		i = d
		j = 0
		k = U
		l = c
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(bF)+112))
	if aI == 0 {
		i = d
		j = y
		k = U
		l = c
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d)))
	V = bG
	aJ = y
	aK = aI
	aL = -1
	goto S
i:
	a0 = g
	a1 = Z
	a2 = z
	a3 = 0
	a4 = h + 1
	goto o
t:
	*(*int32)(unsafe.Add(a, uint32(Y))) = aQ + 1
	Z = Y
	goto i
z:
	if h < aN {
		goto T
	}
	o = g
	A = z
	B = h
	goto e
A:
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	W = *(*int32)(unsafe.Add(a, uint32(bJ+h<<2)))
	aO = *(*int32)(unsafe.Add(a, uint32(W)))
	if aO < 1073741824 {
		Y = W
		aQ = aO
		goto t
	}
	Z = W
	goto i
T:
	X = *(*int32)(unsafe.Add(a, uint32(g+h<<2+16)))
	aP = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aP {
		Z = X
		goto i
	}
	Y = X
	aQ = aP
	goto t
I:
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		o = f
		A = e
		B = p
		goto e
	}
	bK = m.G15
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = Fn2288(m, aS, bL)
	a = m.M
	if bM == 0 {
		i = 0
		j = f
		k = 376
		l = c
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	o = f
	A = e
	B = p
	goto e
}
func Fn2898(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, aE, b, d, z, A, g, B, C, aF, v, w, D, E, F, aG int32
	var aH, h, G, H, I, J, K, L, N, O, P, Q, r, R, s, aI int32
	var aJ, aK, c, S, aL, x, aM, q, T, U, aN, aO, aP, V, e, f int32
	var aQ, W, aR, aS, X, aT, aU, aV, aW, Y, i, Z, aa, ab, ac, aX int32
	var ad, aY, ae, aZ, a0, af, t, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, a1, k, ar, y, n, o, as, at, p, au, av, aw, ax, ay int32
	var u, a2, a3, a4, az, aA, aB, aC, aD, l int32
	var a5 int64
	_, _ = aK, a4
	j = 0
	aE = m.G0
	b = aE - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == j {
		l = j
		goto b
	}
	z = 1
	if z < l2 {
		goto t
	}
	A = z
u:
	g = m.Env.PyTuple_FromArray(m, l1+4, A+-1)
	a = m.M
	if g != 0 {
		goto v
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < B {
		l = j
		goto b
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C == 0 {
		ay = j
		goto h
	}
	l = j
b:
	m.G0 = b + 80
	return l
a:
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto i
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aB {
		goto j
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	if aC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	aD = m.G1
	Fn2841(m, aD+83785, 77, aD+2281)
	a = m.M
	l = j
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 86521
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 106664
	a2 = m.G16
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, u+106044, b+32)
	a = m.M
	goto a
h:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = ay
	goto b
v:
	aF = m.G1
	a5 = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a5
	if l3 == 0 {
		goto l
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto a
	}
	if v == 0 {
		goto l
	}
	if l2 == 0 {
		goto w
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < D {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = D + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
w:
	E = 1
	if l2 < E {
		goto y
	}
	F = E
z:
	aG = m.G1
	aH = Fn2888(m, l3, l1+l2<<2, b+64, d, b+76, F, v, aG+86521, 1)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aH < 0 {
		goto A
	}
	if 0 < l2 {
		c = h
		goto e
	}
	G = (1 - l2) & 7
	if G == 0 {
		L = l2
		goto B
	}
	H = l2
	I = G
C:
	if h == 0 {
		goto k
	}
	J = H + 1
	K = I + -1
	if K != 0 {
		H = J
		I = K
		goto C
	}
	L = J
B:
	if uint32(l2+6) < 7 {
		c = h
		goto e
	}
	N = L + -1
D:
	if h == 0 {
		goto k
	}
	O = N + 8
	if O != 0 {
		N = O
		goto D
	}
	c = h
e:
	S = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[120])))
	x = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[121])))
	aM = *(*int32)(unsafe.Add(a, uint32(x)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, aL, x, aM)
	a = m.M
	if q == 0 {
		goto E
	}
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < T {
		e = q
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = T + 1
	e = q
m:
	f = m.Env.PyDict_Copy(m, d)
	a = m.M
	if f == 0 {
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aQ)+64))
	if W == 0 {
		goto F
	}
	aR = m.G1
	aS = m.Env.Py_EnterRecursiveCall(m, aR+14034)
	a = m.M
	if aS != 0 {
		goto d
	}
	X = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, e, g, f)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if X != 0 {
		i = X
		goto n
	}
	aT = m.Env.PyErr_Occurred(m)
	a = m.M
	if aT != 0 {
		goto d
	}
	aU = m.G1
	aV = m.G24
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	m.Env.PyErr_SetString(m, aW, aU+52899)
	a = m.M
d:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto o
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	if f == 0 {
		k = c
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		k = c
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	if ap != 0 {
		k = c
		goto c
	}
	aq = f
G:
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	k = a1
c:
	ar = m.G1
	Fn2841(m, ar+83785, 93, ar+2281)
	a = m.M
	y = 0
	if k == y {
		p = y
		goto f
	}
	n = k
	o = y
g:
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		p = o
		goto f
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = at
	if at != 0 {
		p = o
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	p = o
f:
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < au {
		goto p
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = av
	if av != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		l = p
		goto b
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		l = p
		goto b
	}
	ay = p
	goto h
t:
	A = l2
	goto u
l:
	if l2 < 1 {
		goto H
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < R {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = R + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	c = r
	goto e
y:
	F = l2
	goto z
A:
	if h == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < P {
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	if Q != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 86521
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 106664
	aI = m.G16
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, s+106044, b)
	a = m.M
	goto a
E:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto J
	}
	aN = m.G20
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_GivenExceptionMatches(m, U, aO)
	a = m.M
	if aP == 0 {
		k = c
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
J:
	V = Fn2847(m, x)
	a = m.M
	if V == 0 {
		k = c
		goto c
	}
	e = V
	goto m
n:
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto q
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ab {
		goto r
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	if ac != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	aX = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[122])))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(aY)+76))
	if ae == 0 {
		goto K
	}
	aZ = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, c, ad, i)
	a = m.M
	af = aZ
L:
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if af < 0 {
		goto M
	}
	if 1073741823 < t {
		goto s
	}
	ag = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ag
	if ag != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	ah = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ai {
		n = c
		o = ah
		goto g
	}
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai + 1
	n = c
	o = aj
	goto g
F:
	Y = m.Env.PyObject_Call(m, e, g, f)
	a = m.M
	if Y == 0 {
		goto d
	}
	i = Y
	goto n
K:
	a0 = m.Env.PyObject_SetAttr(m, c, ad, i)
	a = m.M
	af = a0
	goto L
M:
	if 1073741823 < t {
		goto N
	}
	ak = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ak
	if ak == 0 {
		aq = i
		goto G
	}
N:
	al = m.G1
	Fn2841(m, al+83785, 93, al+2281)
	a = m.M
	n = c
	o = 0
	goto g
}
func Fn3181(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, aK, b, aL, F, G, S, aM, aN, n, w, aO, aP, aQ, x, T int32
	var o, U, c, V, y, aR, aS, aT, W, X, Y, aU, aV, Z, aa, z int32
	var aW, ab, ac, ad, d, H, g, f, aX, aY, ae, aZ, I, af, J, ag int32
	var K, ah, L, ai, aj, a0, a1, a2, ak, al, am, an, h, N, ao, ap int32
	var O, aq, s, a3, a4, ar, as, at, a5, P, au, a6, a7, A, av, aw int32
	var e, ax, B, ay, a8, a9, i, p, j, k, az, aA, aB, aC, t, u int32
	var aD, ba, Q, C, D, aE, q, r, aF, aG, l, E, aH, aI, aJ, v int32
	var bb int64
	_, _ = aQ, aT
	R = 0
	aK = m.G0
	b = aK - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	aL = m.G1
	bb = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bb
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
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 49204
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 106664
	aR = m.G16
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, y+106044, b)
	a = m.M
a:
	aJ = m.G1
	Fn3061(m, aJ+49192, 218, aJ+1860)
	a = m.M
	v = 0
c:
	m.G0 = b + 80
	return v
b:
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E == 0 {
		v = l
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aH {
		v = l
		goto c
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aI
	if aI != 0 {
		v = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	v = l
	goto c
w:
	Y = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aU = m.G11
	if Y == aU {
		goto x
	}
	aV = m.G13
	if Y != aV {
		goto y
	}
x:
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Z {
		aa = 0
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = Z + 1
	aa = 0
z:
	ad = 0
	d = o
	H = aa
A:
	g = ad
	f = 0
m:
	if H != 0 {
		goto B
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aY = m.G11
	ae = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aX != aY {
		goto C
	}
	if ae <= g {
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	I = *(*int32)(unsafe.Add(a, uint32(aZ+g<<2)))
	af = *(*int32)(unsafe.Add(a, uint32(I)))
	if af < 1073741824 {
		K = I
		ah = af
		goto n
	}
	L = I
o:
	h = L
	N = g + 1
D:
	if f == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	O = 0
	aq = 223
	s = Fn3182(m, h, 1, O)
	a = m.M
	if s != 0 {
		goto E
	}
	i = h
	p = d
	j = aq
	k = O
e:
	az = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < az {
		goto p
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aA
	if aA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	if k == 0 {
		t = i
		u = j
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aB {
		t = i
		u = j
		goto f
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aC
	if aC != 0 {
		t = i
		u = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	t = i
	u = j
f:
	aD = m.G1
	Fn3061(m, aD+49192, u, aD+1860)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = ba
	C = 0
	D = t
F:
	if 1073741823 < Q {
		q = C
		r = D
		goto h
	}
	aE = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		q = C
		r = D
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = C
	r = D
h:
	if r == 0 {
		l = q
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aF {
		l = q
		goto b
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aG
	if aG != 0 {
		l = q
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	l = q
	goto b
G:
	if n == 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < W {
		goto a
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	if X != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto a
i:
	U = 0
	c = m.Env.PyList_New(m, U)
	a = m.M
	if c != 0 {
		goto w
	}
	V = m.G1
	Fn3061(m, V+49192, 219, V+1860)
	a = m.M
	l = U
	goto b
k:
	if l2 != 1 {
		goto v
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < T {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = T + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	o = x
	goto i
l:
	aM = m.G1
	aN = Fn3150(m, l3, l1+l2<<2, b+64, b+76, l2, F, aM+49204)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aN < 0 {
		goto G
	}
	if l2 != 0 {
		o = n
		goto i
	}
	if n != 0 {
		o = n
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 49204
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 106664
	aO = m.G16
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, w+106044, b+32)
	a = m.M
	goto a
u:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < S {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = S + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	goto l
y:
	z = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if z == 0 {
		t = 0
		u = 222
		goto f
	}
	aW = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aW)+112))
	if ab != 0 {
		ad = -1
		d = z
		H = ab
		goto A
	}
	ac = 0
	i = ac
	p = z
	j = 222
	k = ac
	goto e
q:
	i = e
	p = d
	j = 225
	k = O
	goto e
d:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if am <= 1073741823 {
		goto J
	}
	q = c
	r = f
	goto h
B:
	ai = m.T0[H].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if ai != 0 {
		h = ai
		N = g
		goto D
	}
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj == 0 {
		goto d
	}
	a0 = m.G15
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = Fn3083(m, aj, a1)
	a = m.M
	if a2 != 0 {
		goto K
	}
	i = f
	p = d
	j = 222
	k = 0
	goto e
n:
	*(*int32)(unsafe.Add(a, uint32(K))) = ah + 1
	L = K
	goto o
C:
	if ae <= g {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(d+16+g<<2)))
	ag = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ag {
		L = J
		goto o
	}
	K = J
	ah = ag
	goto n
K:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d
J:
	an = am + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	Q = an
	C = c
	D = f
	goto F
E:
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[124])))
	ar = m.Env.PySequence_Contains(m, s, a4)
	a = m.M
	if !(0 <= ar) {
		i = h
		p = d
		j = aq
		k = s
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < as {
		goto s
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = at
	if at != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	if ar == 1 {
		goto L
	}
	e = h
j:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+16))
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ax <= B {
		goto t
	}
	if B <= ax>>1 {
		goto t
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ay + 1
M:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B + 1
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(a8+B<<2))) = e
	g = N
	f = e
	goto m
L:
	a5 = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[125])))
	au = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < au {
		A = P
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = au + 1
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[125])))
	A = a7
N:
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < av {
		e = A
		goto j
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aw
	if aw != 0 {
		e = A
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	e = A
	goto j
t:
	a9 = m.Env.PyList_Append(m, c, e)
	a = m.M
	if a9 != -1 {
		g = N
		f = e
		goto m
	}
	goto q
	goto q
}
func Fn3668(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, ax, b, ay, s, t, C, az, aA, j, o, aB, aC, aD, p, D int32
	var d, aE, E, aF, F, aG, q, aH, aI, aJ, G, H, aK, f, u, I int32
	var J, aL, aM, e, K, v, L, N, O, aN, aO, aP, aQ, P, Q, R int32
	var S, T, aR, w, aS, l, U, V, aT, aU, aV, W, aW, X, aX, Y int32
	var aY, aZ, c, r, x, Z, y, a0, a1, k, aa, a2, a3, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, z, al, am, an, ao, g, ap, aq, ar int32
	var as, at, A, h, i, au, av, aw, n int32
	var a4 int64
	_, _ = aD, aJ
	B = 0
	ax = m.G0
	b = ax - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	ay = m.G1
	a4 = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a4
	if l3 == B {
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
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 11061
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 106664
	aH = m.G16
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, q+106044, b)
	a = m.M
b:
	aw = m.G1
	Fn3552(m, aw+11031, 168, aw+3459)
	a = m.M
	n = 0
d:
	m.G0 = b + 64
	return n
i:
	u = 169
	if f == 0 {
		g = u
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < I {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = I + 1
s:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	aL = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	e = m.Env.PyObject_VectorcallMethod(m, aM, b+56, int32(-2147483647), J)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		goto e
	}
	v = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = v
	if v != 0 {
		N = v
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		goto e
	}
	N = L
t:
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
	if e == 0 {
		g = u
		goto a
	}
	aN = m.G26
	if e == aN {
		goto j
	}
	aO = m.G14
	if e == aO {
		goto j
	}
	aP = m.G5
	if e != aP {
		goto u
	}
j:
	aQ = m.G26
	Q = base.B2i32(e == aQ)
v:
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	if Q == 0 {
		goto w
	}
	T = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[129])))
	w = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[130])))
	aS = *(*int32)(unsafe.Add(a, uint32(w)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aR, w, aS)
	a = m.M
	if l == 0 {
		goto x
	}
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		h = d
		i = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = U + 1
	h = d
	i = l
c:
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < au {
		n = i
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = av
	if av != 0 {
		n = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	n = i
	goto d
y:
	aK = m.Env.PyObject_GetAttr(m, d, E)
	a = m.M
	f = aK
	goto i
z:
	if j == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	if H != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
f:
	aE = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[127])))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	F = *(*int32)(unsafe.Add(a, uint32(aF)+72))
	if F == 0 {
		goto y
	}
	aG = m.T0[F].(func(*base.Module, int32, int32) int32)(m, d, E)
	a = m.M
	f = aG
	goto i
g:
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
	d = p
	goto f
h:
	az = m.G1
	aA = Fn3650(m, l3, l1+l2<<2, b+56, b+52, l2, s, az+11061)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aA < 0 {
		goto z
	}
	if l2 != 0 {
		d = j
		goto f
	}
	if j != 0 {
		d = j
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 11061
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 106664
	aB = m.G16
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, o+106044, b+32)
	a = m.M
	goto b
q:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	goto h
l:
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	as = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn3552(m, as+11031, ar, as+3459)
	a = m.M
	A = 0
	if at == A {
		n = A
		goto d
	}
	h = at
	i = A
	goto c
a:
	ap = m.G1
	Fn3552(m, ap+11031, g, ap+3459)
	a = m.M
	h = d
	i = 0
	goto c
C:
	if 1073741823 < y {
		g = r
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		am = z
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		g = r
		goto a
	}
	am = al
D:
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	ao = 171
	if an == 0 {
		aq = c
		ar = ao
		goto l
	}
	g = ao
	goto a
E:
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		g = u
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	ak = 169
	if aj != 0 {
		g = ak
		goto a
	}
	aq = e
	ar = ak
	goto l
u:
	P = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if P < 0 {
		goto E
	}
	Q = P
	goto v
w:
	aW = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[127])))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if Y == 0 {
		goto F
	}
	aY = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, d, X)
	a = m.M
	c = aY
G:
	r = 171
	if c == 0 {
		g = r
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		y = x
		goto H
	}
	Z = x + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	y = Z
H:
	a0 = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	a1 = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[131])))
	if k == 0 {
		goto C
	}
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aa {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aa + 1
I:
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[132])))
	ab = m.Env.PyObject_VectorcallMethod(m, a3, b+56, int32(-2147483647), k)
	a = m.M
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
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ae {
		goto n
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = af
	if af != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto o
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if ab == 0 {
		g = r
		goto a
	}
	h = d
	i = ab
	goto c
x:
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		goto p
	}
	aT = m.G20
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_GivenExceptionMatches(m, V, aU)
	a = m.M
	if aV != 0 {
		goto J
	}
	g = 170
	goto a
p:
	W = Fn3555(m, w)
	a = m.M
	if W != 0 {
		h = d
		i = W
		goto c
	}
	g = 170
	goto a
J:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
F:
	aZ = m.Env.PyObject_GetAttr(m, d, X)
	a = m.M
	c = aZ
	goto G
}
func Fn3762(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, aD, b, aE, l, t, H, aF, aG, u, I, v, w, x, y, J int32
	var z, K, A, aH, L, N, O, B, P, C, Q, R, aI, g, S, T int32
	var U, V, W, X, Y, Z, n, aa, o, aJ, aK, aL, h, aM, ab, ac int32
	var aN, D, aO, i, ad, ae, aP, aQ, aR, af, c, aS, ag, aT, ah, aU int32
	var aV, d, p, ai, aW, aX, E, F, aj, ak, al, am, e, j, an, ao int32
	var ap, aq, ar, as, at, au, av, aw, f, q, ax, ay, r, aY, aZ, a0 int32
	var az, a1, a2, a3, s, aA, aB, aC, k int32
	var a4 int64
	_, _, _ = aL, a0, a3
	G = 0
	aD = m.G0
	b = aD - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	aE = m.G1
	a4 = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a4
	if l3 == G {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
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
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 17699
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 106664
	aJ = m.G16
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, o+106044, b)
	a = m.M
c:
	aC = m.G1
	Fn3724(m, aC+17678, 26, aC+1218)
	a = m.M
	k = 0
d:
	m.G0 = b + 96
	return k
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if s == 0 {
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aA {
		goto c
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aB
	if aB != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	az = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = az + 17699
	a1 = m.G16
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, az+106620, b+64)
	a = m.M
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 17699
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 106664
	aY = m.G16
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, r+106044, b+32)
	a = m.M
	goto b
e:
	aM = m.G5
	if h != aM {
		goto r
	}
	ab = m.Env.PyDict_New(m)
	a = m.M
	if ab == 0 {
		goto a
	}
	f = ab
j:
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if q == 0 {
		k = f
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ax {
		k = f
		goto d
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ay
	if ay != 0 {
		k = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	k = f
	goto d
g:
	if l2 != 1 {
		goto p
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aa + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
	h = n
	goto e
h:
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+87)))
	if aG&4 == 0 {
		goto t
	}
	u = l2 << 2
	I = l1 + u
	v = b + 88 + u
	w = 0
u:
	x = w << 2
	y = *(*int32)(unsafe.Add(a, uint32(l3+16+x)))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if J == 0 {
		goto v
	}
	z = v + 4
	K = J
	A = b + 80 + u
w:
	aH = *(*int32)(unsafe.Add(a, uint32(K)))
	if aH == y {
		goto x
	}
	L = 4
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if N != 0 {
		z = z + L
		K = N
		A = A + L
		goto w
	}
v:
	O = Fn3763(m, y, b+88, v, b+84)
	a = m.M
	if O != 1 {
		goto y
	}
	B = *(*int32)(unsafe.Add(a, uint32(I+x)))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
A:
	R = w + 1
	if R != l {
		w = R
		goto u
	}
B:
	g = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if 0 < l2 {
		h = g
		goto e
	}
	S = (1 - l2) & 7
	if S == 0 {
		X = l2
		goto C
	}
	T = l2
	U = S
D:
	if g == 0 {
		goto i
	}
	V = T + 1
	W = U + -1
	if W != 0 {
		T = V
		U = W
		goto D
	}
	X = V
C:
	if uint32(l2+6) < 7 {
		h = g
		goto e
	}
	Y = X + -1
E:
	if g == 0 {
		goto i
	}
	Z = Y + 8
	if Z != 0 {
		Y = Z
		goto E
	}
	h = g
	goto e
o:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < H {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = H + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	goto h
y:
	if O != -1 {
		goto q
	}
	goto b
t:
	aI = Fn3764(m, l3, b+88, b+80, l2, l)
	a = m.M
	if aI < 0 {
		goto b
	}
	goto B
x:
	C = *(*int32)(unsafe.Add(a, uint32(I+x)))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
G:
	*(*int32)(unsafe.Add(a, uint32(A))) = C
	goto A
a:
	aw = m.G1
	Fn3724(m, aw+17678, 27, aw+1218)
	a = m.M
	f = 0
	goto j
r:
	ac = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[134])))
	D = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[135])))
	aO = *(*int32)(unsafe.Add(a, uint32(D)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aN, D, aO)
	a = m.M
	if i == 0 {
		goto H
	}
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		c = i
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ad + 1
	c = i
k:
	aS = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[136])))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if ah == 0 {
		goto I
	}
	aU = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, c, ag)
	a = m.M
	d = aU
J:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto K
	}
	if 1073741823 < p {
		goto l
	}
	ai = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	aW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aX = m.G32
	if aW == aX {
		goto L
	}
	e = 0
	j = d
	an = b + 92
	ao = -2147483647
M:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	ap = 0
	aq = Fn3722(m, j, an, ao, ap)
	a = m.M
	if e == ap {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto f
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < at {
		goto m
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = au
	if au != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	if aq == 0 {
		goto a
	}
	f = aq
	goto j
H:
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae == 0 {
		goto N
	}
	aP = m.G20
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_GivenExceptionMatches(m, ae, aQ)
	a = m.M
	if aR == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	af = Fn3725(m, D)
	a = m.M
	if af == 0 {
		goto a
	}
	c = af
	goto k
I:
	aV = m.Env.PyObject_GetAttr(m, c, ag)
	a = m.M
	d = aV
	goto J
K:
	if 1073741823 < p {
		goto a
	}
	av = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
L:
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aj {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aj + 1
O:
	ak = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ak {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ak + 1
P:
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
	e = F
	j = E
	an = b + 88
	ao = 2
	goto M
}
func Fn4028(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ay, b, L, az, s, N, B, O, C, P, D, aA, aB, E, Q, F int32
	var R, t, aC, aD, aE, G, aF, aG, S, H, I, T, aH, U, V, J int32
	var h, i, aI, aJ, aK, aL, W, X, u, K, Y, aM, Z, aa, l, aN int32
	var aO, ab, ac, ad, ae, af, c, ag, v, d, ah, aP, aQ, aR, ai, aS int32
	var aT, aU, n, aj, aV, aW, aX, aY, e, o, p, ak, al, j, k, am int32
	var g, f, an, ao, w, ap, aq, x, ar, as, q, y, aZ, a0, a1, z int32
	var at, au, A, av, aw, ax, r int32
	var a2 int64
	_, _, _ = aE, aN, a1
	ay = m.G0
	b = ay - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	L = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = az
	a2 = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a2
	if l3 == 0 {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
		goto l
	}
	N = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto m
	case 2:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 65769
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 29040
	aC = m.G16
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, t+106044, b)
	a = m.M
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < av {
		goto h
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aw
	if aw != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	ax = m.G1
	Fn3811(m, ax+65740, 5069, ax+1634)
	a = m.M
	r = 0
e:
	m.G0 = b + 80
	return r
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < at {
		goto d
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = au
	if au != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 65769
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 29040
	aZ = m.G16
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, y+106044, b+32)
	a = m.M
	goto c
t:
	q = h + 2
	goto b
u:
	q = h + 3
	goto b
f:
	X = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[139])))
	K = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[140])))
	if Y < 1 {
		goto n
	}
	aM = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if aM != 12 {
		goto n
	}
	Z = m.G1
	aa = Y + -1
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[140]))) = aa
	l = *(*int32)(unsafe.Add(a, uint32(Z+935220+aa<<2)+2636))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	aN = m.Env.PyObject_Init(m, l, u)
	a = m.M
	m.Env.PyObject_GC_Track(m, l)
	a = m.M
	c = l
v:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = K
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ag {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ag + 1
w:
	v = 5109
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		j = v
		k = c
		goto a
	}
	ah = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[141])))
	aQ = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[142])))
	aR = m.Env.PyDict_SetItem(m, d, aP, aQ)
	a = m.M
	if aR < 0 {
		goto i
	}
	ai = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[143])))
	aT = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[142])))
	aU = m.Env.PyDict_SetItem(m, d, aS, aT)
	a = m.M
	if aU < 0 {
		goto i
	}
	n = m.G1
	aj = 0
	aV = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[144])))
	aW = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[145])))
	aX = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[146])))
	aY = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[147])))
	e = Fn3795(m, n+762056, aj, aV, c, aW, aX, aY)
	a = m.M
	if e == aj {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = d
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o + 1
	if o == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= p {
		g = c
		f = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = p + 1
	if p == 1073741823 {
		g = c
		f = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
		g = c
		f = e
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = c
	f = e
g:
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		goto o
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ao
	if ao != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		goto k
	}
	ap = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ap {
		goto k
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aq
	if aq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		r = f
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ar {
		r = f
		goto e
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = as
	if as != 0 {
		r = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	r = f
	goto e
p:
	S = (2 - l2) & 3
	if S == 0 {
		J = l2
		goto x
	}
	H = l2
	I = b + 72 + l2<<2
	T = S
y:
	aH = *(*int32)(unsafe.Add(a, uint32(I)))
	if aH == 0 {
		q = H
		goto b
	}
	U = H + 1
	V = T + -1
	if V != 0 {
		H = U
		I = I + 4
		T = V
		goto y
	}
	J = U
x:
	if uint32(l2+1) < 3 {
		goto f
	}
	h = J
	i = b + 72 + J<<2
z:
	aI = *(*int32)(unsafe.Add(a, uint32(i)))
	if aI == 0 {
		q = h
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aJ != 0 {
		goto A
	}
	q = h + 1
	goto b
q:
	G = 0
	aF = m.G1
	aG = Fn3972(m, l3, N, b+56, G, b+72, l2, s, aF+65769, G)
	a = m.M
	if aG < G {
		goto c
	}
	goto p
l:
	if l2 != 2 {
		goto s
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Q {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Q + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < R {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = R + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	goto f
m:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	D = 0
	aA = m.G1
	aB = Fn3972(m, l3, N, b+56, D, b+72, l2, s, aA+65769, D)
	a = m.M
	if aB < D {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto p
r:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto m
A:
	aK = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aK == 0 {
		goto t
	}
	aL = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aL == 0 {
		goto u
	}
	W = h + 4
	if W != 2 {
		h = W
		i = i + 16
		goto z
	}
	goto f
a:
	am = m.G1
	Fn3811(m, am+65740, j, am+1634)
	a = m.M
	g = k
	f = 0
	goto g
n:
	aO = *(*int32)(unsafe.Add(a, uint32(u)+152))
	ab = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, u, 0)
	a = m.M
	if ab != 0 {
		c = ab
		goto v
	}
	ac = 5069
	ad = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ae {
		j = ac
		k = ad
		goto a
	}
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(af))) = ae + 1
	j = ac
	k = af
	goto a
i:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		j = v
		k = c
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		j = v
		k = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = v
	k = c
	goto a
}
func Fn4977(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aC, b, d, aD, x, aE, aF, aG, A, aH, B, aI, C, e, D, aJ int32
	var E, aK, F, f, G, aL, H, aM, I, g, J, aN, K, aO, L, h int32
	var N, aP, O, aQ, P, i, Q, aR, R, aS, S, j, c, k, T, U int32
	var aT, aU, aV, aW, aX, l, V, W, y, aY, aZ, a0, a1, z, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, n, a2 int32
	var a3, a4, o, an, ao, p, ap, aq, q, ar, as, r, at, au, s, av int32
	var aw, t, ax, ay, u, az, aA, aB, v int32
	var w, a5, a6, a7, a8 int64
	_, _, _ = aX, a1, a4
	aC = m.G0
	b = aC - 144
	m.G0 = b
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	d = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aD
	a5 = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a8
	if l3 == 0 {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto a
	}
	if x == 0 {
		goto j
	}
	if l2 != 0 {
		goto k
	}
	aE = m.G1
	aF = Fn4926(m, l3, l1+l2<<2, b+64, b+112, 0, x, aE+10913)
	a = m.M
	if -1 < aF {
		goto s
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+112))
	l = aG
t:
	if l == 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < V {
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = W
	if W != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
a:
	o = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if o == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < an {
		goto b
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ao
	if ao != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if p == 0 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ap {
		goto c
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aq
	if aq != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if q == 0 {
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ar {
		goto d
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = as
	if as != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if r == 0 {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < at {
		goto e
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = au
	if au != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if s == 0 {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto f
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if t == 0 {
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		goto g
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if u == 0 {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < az {
		goto h
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aA
	if aA != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	aB = m.G1
	Fn4659(m, aB+10886, 389, aB+1823)
	a = m.M
	v = 0
i:
	m.G0 = b + 144
	return v
k:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n + 10913
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n + 29040
	a2 = m.G16
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, n+106044, b+16)
	a = m.M
	goto a
u:
	z = Fn4978(m, c, k, e, f, g, h, i, j)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto l
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Z {
		goto m
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aa
	if aa != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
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
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		goto o
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	if ae != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < af {
		goto p
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ag
	if ag != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ah {
		goto q
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ai
	if ai != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aj {
		goto r
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ak
	if ak != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < al {
		v = z
		goto i
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = am
	if am != 0 {
		v = z
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	v = z
	goto i
j:
	if l2 != 0 {
		goto k
	}
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 10913
	aY = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aY
	aZ = m.G16
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, y+96156, b)
	a = m.M
	goto a
s:
	A = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if A != 0 {
		e = A
		goto v
	}
	aH = m.G5
	B = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < B {
		goto w
	}
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(aI))) = B + 1
w:
	C = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = C
	e = C
v:
	D = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if D != 0 {
		f = D
		goto x
	}
	aJ = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < E {
		goto y
	}
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(aK))) = E + 1
y:
	F = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = F
	f = F
x:
	G = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if G != 0 {
		g = G
		goto z
	}
	aL = m.G5
	H = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < H {
		goto A
	}
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(aM))) = H + 1
A:
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = I
	g = I
z:
	J = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if J != 0 {
		h = J
		goto B
	}
	aN = m.G26
	K = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < K {
		goto C
	}
	aO = m.G26
	*(*int32)(unsafe.Add(a, uint32(aO))) = K + 1
C:
	L = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = L
	h = L
B:
	N = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if N != 0 {
		i = N
		goto D
	}
	aP = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < O {
		goto E
	}
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aQ))) = O + 1
E:
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = P
	i = P
D:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if Q != 0 {
		j = Q
		goto F
	}
	aR = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < R {
		goto G
	}
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(aS))) = R + 1
G:
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = S
	j = S
F:
	c = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if c != 0 {
		goto H
	}
	T = b + 64
I:
	U = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(T)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = U + 10913
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aU
	aV = m.G16
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, U+96156, b+48)
	a = m.M
	l = c
	goto t
H:
	k = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if k != 0 {
		goto u
	}
	T = b + 64 | 4
	goto I
}
func Fn5519(m *base.Module) int32 {
	a := m.M
	var v, b, k, e, f, w, x, y, z, A, l, c, B, C, D, E int32
	var F, G, H, I, J, K, L, N, O, P, n, d, Q, R, S, T int32
	var U, V, W, X, Y, Z, o, g, aa, ab, ac, ad, ae, p, q, r int32
	var i, s, j, t, u, h int32
	var af int64
	v = m.G0
	b = v - 64
	m.G0 = b
	k = -1
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == 0 {
		h = k
		goto a
	}
	f = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	x = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	y = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[156])))
	z = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[157])))
	A = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[158])))
	l = Fn5525(m, b+12, b+16, y, z, A, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[159]))) = l
	if l == 0 {
		goto b
	}
	c = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
	D = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = D
	af = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = af
	E = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E
	F = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = F
	G = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G
	H = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = H
	I = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I
	J = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = J
	K = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	L = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = L
	N = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[156])))
	O = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[171])))
	P = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[172])))
	n = Fn5525(m, b+8, b+16, N, O, P, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[173]))) = n
	if n == 0 {
		goto b
	}
	d = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = R
	S = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = S
	T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = T
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U
	V = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V
	W = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W
	X = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[156])))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[178])))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[179])))
	o = Fn5525(m, b+4, b+16, X, Y, Z, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[180]))) = o
	if o == 0 {
		goto b
	}
	g = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[156])))
	ad = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[182])))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[183])))
	p = Fn5525(m, b, b+16, ac, ad, ae, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[184]))) = p
	if p == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < q {
		h = 0
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	i = 0
	if r == i {
		u = i
		goto c
	}
	h = i
a:
	m.G0 = b + 64
	return h
c:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = u
	goto a
b:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < s {
		h = k
		goto a
	}
	j = -1
	t = s + j
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	if t != 0 {
		h = j
		goto a
	}
	u = j
	goto c
}
func Fn5866(m *base.Module) int32 {
	a := m.M
	var s, b, t, u, i, f, v, w, x, y, z, A, B, C, D, E int32
	var F, G, H, I, J, K, L, N, O, P, Q, R, S, T, U, j int32
	var d, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj int32
	var ak, al, am, an, ao, ap, aq, ar, as, at, au, k, c, av, aw, ax int32
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN int32
	var aO, aP, aQ, aR, aS, aT, aU, aV, l, e, aW, aX, aY, aZ, a0, a1 int32
	var a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh int32
	var bi, bj, bk, bl, n, g, bm, bn, bo, bp, o, h, bq, br, bs, p int32
	var bt, bu, q, r int32
	var bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG int64
	s = m.G0
	b = s - 144
	m.G0 = b
	t = m.G62
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	u = m.G1
	i = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[185]))) = i
	if i == 0 {
		goto a
	}
	f = m.G1
	bv = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[186])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bw
	v = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	w = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	x = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	z = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z
	A = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A
	B = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = B
	C = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C
	D = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = D
	E = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	F = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	G = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	H = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
	I = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	J = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	K = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	L = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	N = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	O = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	P = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Q
	bx = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = bx
	R = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
	S = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = S
	T = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = T
	U = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = U
	j = m.Env.PyTuple_FromArray(m, b, int32(31))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[214]))) = j
	if j == 0 {
		goto a
	}
	d = m.G1
	by = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[186])))
	*(*int64)(unsafe.Add(a, uint32(b))) = by
	bz = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bz
	V = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = V
	W = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = W
	X = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = al
	am = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = am
	an = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aq
	bA = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bA
	ar = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = as
	at = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = at
	au = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = au
	k = m.Env.PyTuple_FromArray(m, b, int32(32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[216]))) = k
	if k == 0 {
		goto a
	}
	c = m.G1
	bB = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[186])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bB
	av = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aw
	bC = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bC
	ax = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aR
	bD = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = bD
	aS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aV
	l = m.Env.PyTuple_FromArray(m, b, int32(33))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[219]))) = l
	if l == 0 {
		goto a
	}
	e = m.G1
	bE = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[186])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bE
	aW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aW
	bF = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = bF
	aX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bh
	bG = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bG
	bi = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bl
	n = m.Env.PyTuple_FromArray(m, b, int32(32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[220]))) = n
	if n == 0 {
		goto a
	}
	g = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bp
	o = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[225]))) = o
	if o == 0 {
		goto a
	}
	h = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bq
	br = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bs
	p = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[227]))) = p
	if p == 0 {
		goto a
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = bt
	bu = m.G1
	q = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[228]))) = q
	if q != 0 {
		r = 0
		goto b
	}
a:
	r = -1
b:
	m.G0 = b + 144
	return r
}
func Fn6581(m *base.Module, l0 int32) {
	a := m.M
	var aD, aE, aF, aG, aH, aI, aJ, b, C, D, c, E, F, d, G, H int32
	var e, I, J, f, K, L, g, N, O, h, P, Q, i, R, S, j int32
	var T, U, k, V, W, l, X, Y, n, Z, aa, o, ab, ac, p, ad int32
	var ae, q, af, ag, r, ah, ai, s, aj, ak, t, al, am, u, an, ao int32
	var v, ap, aq, w, ar, as, x, at, au, y, av, aw, z, ax, ay, A int32
	var az, aA, aK, aB, B, aL, aC, aM int32
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+196))
	if aE == 0 {
		goto a
	}
	aF = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if aF != 0 {
		goto a
	}
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+24))
	if aI != aG+3480 {
		goto a
	}
	aJ = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if aJ != 0 {
		goto A
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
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
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		goto c
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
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
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < G {
		goto d
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H != 0 {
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
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < I {
		goto e
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J != 0 {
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
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		goto f
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L != 0 {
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
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		goto g
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	if O != 0 {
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
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < P {
		goto h
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	if Q != 0 {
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
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < R {
		goto i
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = S
	if S != 0 {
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
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		goto j
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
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
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < V {
		goto k
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = W
	if W != 0 {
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
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto l
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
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
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if o == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ab {
		goto n
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ac
	if ac != 0 {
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
	ad = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ad {
		goto o
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ae
	if ae != 0 {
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
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < af {
		goto p
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ag
	if ag != 0 {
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
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ah {
		goto q
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ai
	if ai != 0 {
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
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aj {
		goto r
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ak
	if ak != 0 {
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
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < al {
		goto s
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = am
	if am != 0 {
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
	an = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < an {
		goto t
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ao
	if ao != 0 {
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
	ap = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ap {
		goto u
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aq
	if aq != 0 {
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
	ar = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ar {
		goto v
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = as
	if as != 0 {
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
	at = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < at {
		goto w
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = au
	if au != 0 {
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
	av = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < av {
		goto x
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aw
	if aw != 0 {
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
	ax = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ax {
		goto y
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ay
	if ay != 0 {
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
	az = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < az {
		goto z
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aA
	if aA != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
z:
	aK = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[229])))
	if 7 < B {
		goto B
	}
	aL = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	if aL != 108 {
		goto B
	}
	aC = m.G1
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[229]))) = B + 1
	*(*int32)(unsafe.Add(a, uint32(aC+957284+B<<2)+uint32(_consts[230]))) = l0
	return
A:
	return
B:
	aM = *(*int32)(unsafe.Add(a, uint32(aB)+160))
	m.T0[aM].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto A
}
func Fn6804(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, aD, b, aE, v, w, E, x, aF, aG, g, r, aH, aI, aJ, s int32
	var F, d, G, H, aK, y, aL, l, I, t, aM, aN, aO, J, K, L int32
	var aP, aQ, aR, N, O, h, n, o, P, Q, R, S, T, U, aS, aT int32
	var c, V, W, X, Y, Z, aa, ab, ac, ad, aU, z, aV, p, ae, af int32
	var aW, aX, aY, ag, k, aZ, a0, e, ah, ai, aj, ak, al, am, a1, a2 int32
	var an, ao, a3, ap, a4, a5, a6, aq, ar, A, as, at, au, av, aw, ax int32
	var f, ay, B, az, C, u, aA, i, j, aB, aC, q int32
	var a7 int64
	_, _ = aJ, aO
	D = 0
	aD = m.G0
	b = aD - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	aE = m.G1
	a7 = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a7
	if l3 == D {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto b
	}
	if v == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 248
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 106664
	aM = m.G16
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, t+106044, b)
	a = m.M
b:
	O = m.G1
	Fn6255(m, O+232, 1019, O+2714)
	a = m.M
	q = 0
d:
	m.G0 = b + 80
	return q
c:
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aB {
		q = i
		goto d
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	if aC != 0 {
		q = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	q = i
	goto d
i:
	if 1073741823 < C {
		i = u
		j = d
		goto c
	}
	aA = C + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		i = u
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = u
	j = d
	goto c
a:
	ay = m.G1
	Fn6255(m, ay+232, f, ay+2714)
	a = m.M
	B = 0
	az = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if az == B {
		q = B
		goto d
	}
	i = B
	j = az
	goto c
j:
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	f = ax
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	aS = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	c = m.Env.PyObject_VectorcallMethod(m, aT, b+64, int32(-2147483645), int32(0))
	a = m.M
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
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < X {
		goto l
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Y
	if Y != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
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
	ab = 1020
	if c == 0 {
		f = ab
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ac + 1
x:
	ad = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[232])))
	z = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[235])))
	aV = *(*int32)(unsafe.Add(a, uint32(z)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, aU, z, aV)
	a = m.M
	if p == 0 {
		goto y
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		k = p
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ae + 1
	k = p
n:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	e = m.Env.PyObject_VectorcallMethod(m, a0, b+64, int32(-2147483646), int32(0))
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto o
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aj {
		goto p
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ak
	if ak != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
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
	if e == 0 {
		f = ab
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+87)))
	if a2&1 == 0 {
		goto z
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if an <= 1073741823 {
		goto A
	}
	i = e
	j = d
	goto c
r:
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		goto s
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	R = 1020
	if o == 0 {
		f = R
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < S {
		f = R
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = T
	U = 1020
	if T == 0 {
		aw = o
		ax = U
		goto j
	}
	f = U
	goto a
e:
	n = m.Env.PyDict_New(m)
	a = m.M
	if n != 0 {
		goto w
	}
	o = h
	goto r
B:
	L = m.Env.PyErr_Occurred(m)
	a = m.M
	if L == 0 {
		goto C
	}
	aP = m.G20
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_GivenExceptionMatches(m, L, aQ)
	a = m.M
	if aR == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
C:
	N = Fn6258(m, y)
	a = m.M
	if N != 0 {
		h = N
		goto e
	}
D:
	o = 0
	goto r
E:
	if g == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	if K != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < G {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = G + 1
F:
	H = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[232])))
	y = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[233])))
	aL = *(*int32)(unsafe.Add(a, uint32(y)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aK, y, aL)
	a = m.M
	if l == 0 {
		goto B
	}
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < I {
		h = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = I + 1
	h = l
	goto e
g:
	if l2 != 1 {
		goto v
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	d = s
	goto f
h:
	x = 0
	aF = m.G1
	aG = Fn6687(m, l3, l1+l2<<2, b+64, x, b+60, l2, v, aF+248, x)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aG < x {
		goto E
	}
	if l2 != 0 {
		d = g
		goto f
	}
	if g != 0 {
		d = g
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 248
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 106664
	aH = m.G16
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, r+106044, b+32)
	a = m.M
	goto b
u:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < E {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = E + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	goto h
t:
	aq = 1021
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		f = aq
		goto a
	}
	A = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		at = A
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		f = aq
		goto a
	}
	at = as
I:
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	av = 1021
	if au != 0 {
		f = av
		goto a
	}
	aw = c
	ax = av
	goto j
y:
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto J
	}
	aW = m.G20
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_GivenExceptionMatches(m, af, aX)
	a = m.M
	if aY == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
J:
	ag = Fn6258(m, z)
	a = m.M
	if ag == 0 {
		goto t
	}
	k = ag
	goto n
z:
	a3 = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ap {
		goto K
	}
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a4))) = ap + 1
K:
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	a6 = m.G5
	C = a5
	u = a6
	goto i
A:
	ao = an + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	C = ao
	u = e
	goto i
}
func Fn6835(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, aq, b, ar, u, v, A, w, as, at, g, p, au, av, aw, q int32
	var B, e, C, D, ax, ay, f, E, F, G, az, x, aA, l, H, r int32
	var aB, aC, aD, I, J, K, aE, aF, aG, L, h, N, O, P, Q, R int32
	var S, aH, T, aI, U, aJ, aK, c, aL, aM, aN, aO, V, W, i, X int32
	var aP, y, Y, aQ, aR, d, aS, aT, Z, aa, ab, aU, aV, n, ac, s int32
	var ad, ae, af, ag, ah, ai, aj, ak, j, al, am, k, t, an, ao, ap int32
	var o int32
	var aW int64
	_, _ = aw, aD
	z = 0
	aq = m.G0
	b = aq - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	ar = m.G1
	aW = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[236])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aW
	if l3 == z {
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
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 61420
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 106664
	aB = m.G16
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, r+106044, b)
	a = m.M
a:
	ap = m.G1
	Fn6255(m, ap+61404, 1733, ap+2714)
	a = m.M
	o = 0
e:
	m.G0 = b + 64
	return o
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if t == 0 {
		o = k
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < an {
		o = k
		goto e
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ao
	if ao != 0 {
		o = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	o = k
	goto e
c:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		k = j
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		k = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	k = j
	goto f
l:
	j = 0
	goto c
g:
	ak = m.G1
	Fn6255(m, ak+61404, 1735, ak+2714)
	a = m.M
	goto l
v:
	aj = m.G1
	Fn6255(m, aj+61404, 1734, aj+2714)
	a = m.M
	k = 0
	goto f
h:
	N = m.Env.PyObject_IsInstance(m, f, h)
	a = m.M
	if N == -1 {
		s = h
		goto m
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < O {
		goto n
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	if P != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	if N != 0 {
		goto w
	}
	Q = m.G14
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < R {
		j = Q
		goto c
	}
	S = m.G14
	*(*int32)(unsafe.Add(a, uint32(S))) = R + 1
	j = S
	goto c
x:
	K = m.Env.PyErr_Occurred(m)
	a = m.M
	if K == 0 {
		goto y
	}
	aE = m.G20
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_GivenExceptionMatches(m, K, aF)
	a = m.M
	if aG == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
y:
	L = Fn6258(m, x)
	a = m.M
	if L == 0 {
		goto g
	}
	h = L
	goto h
z:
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
i:
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < C {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = C + 1
A:
	D = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	f = m.Env.PyObject_VectorcallMethod(m, ay, b+56, int32(-2147483646), int32(0))
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto o
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	if f == 0 {
		goto v
	}
	G = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[232])))
	x = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[238])))
	aA = *(*int32)(unsafe.Add(a, uint32(x)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, az, x, aA)
	a = m.M
	if l == 0 {
		goto x
	}
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < H {
		h = l
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = H + 1
	h = l
	goto h
j:
	if l2 != 1 {
		goto u
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < B {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	e = q
	goto i
k:
	w = 0
	as = m.G1
	at = Fn6687(m, l3, l1+l2<<2, b+56, w, b+52, l2, u, as+61420, w)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if at < w {
		goto z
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 61420
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 106664
	au = m.G16
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, p+106044, b+32)
	a = m.M
	goto a
t:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < A {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = A + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	goto k
b:
	ai = m.G1
	Fn6255(m, ai+61404, 1735, ai+2714)
	a = m.M
	goto l
p:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	goto b
D:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto b
	}
	ah = c
	goto p
m:
	ad = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ad {
		goto b
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ae
	if ae == 0 {
		ah = s
		goto p
	}
	goto b
w:
	aH = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[239])))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aI)+72))
	if U == 0 {
		goto E
	}
	aJ = m.T0[U].(func(*base.Module, int32, int32) int32)(m, f, T)
	a = m.M
	c = aJ
F:
	if c == 0 {
		goto g
	}
	aL = m.G26
	if c == aL {
		goto q
	}
	aM = m.G14
	if c == aM {
		goto q
	}
	aN = m.G5
	if c != aN {
		goto G
	}
q:
	aO = m.G26
	W = base.B2i32(c == aO)
H:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if W != 0 {
		goto I
	}
	if 1073741823 < i {
		goto r
	}
	X = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	aP = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[240])))
	Y = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Y {
		d = y
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Y + 1
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[240])))
	d = aR
d:
	aS = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[241])))
	Z = m.Env.PySequence_Contains(m, d, aT)
	a = m.M
	if Z < 0 {
		goto J
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto s
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	aU = m.G14
	aV = m.G26
	if Z == 1 {
		goto K
	}
	n = aU
L:
	ac = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ac {
		j = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ac + 1
	j = n
	goto c
E:
	aK = m.Env.PyObject_GetAttr(m, f, T)
	a = m.M
	c = aK
	goto F
G:
	V = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if V < 0 {
		goto D
	}
	W = V
	goto H
I:
	if 1073741823 < i {
		d = c
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i + 1
	if i == 1073741823 {
		d = c
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		d = c
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = c
	goto d
J:
	if d == 0 {
		goto b
	}
	s = d
	goto m
K:
	n = aV
	goto L
}
func Fn7114(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, aC, b, aD, s, F, y, G, aE, aF, aG, aH, aI, t, aJ, aK int32
	var aL, z, H, I, aM, A, aN, o, J, u, aO, aP, aQ, K, aR, aS int32
	var aT, L, c, N, aU, B, aV, p, O, P, aW, aX, aY, Q, d, R int32
	var e, S, T, aZ, a0, a1, a2, a3, C, D, U, V, W, X, j, Y int32
	var f, Z, aa, a4, l, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al int32
	var am, v, an, ao, ap, g, h, k, i, aq, ar, as, at, au, av, n int32
	var aw, q, w, ax, ay, x, az, aA, aB, r int32
	var a5 int64
	_, _ = aL, aQ
	E = 0
	aC = m.G0
	b = aC - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	aD = m.G1
	a5 = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[242])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a5
	if l3 == E {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto b
	}
	if s == 0 {
		goto i
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 39340
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 106664
	aO = m.G16
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, u+106044, b)
	a = m.M
b:
	aB = m.G1
	Fn7008(m, aB+39184, 31, aB+808)
	a = m.M
	r = 0
d:
	m.G0 = b + 80
	return r
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < az {
		goto b
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aA
	if aA != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto b
k:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		r = q
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ax {
		r = q
		goto d
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ay
	if ay != 0 {
		r = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	r = q
	goto d
a:
	aw = m.G1
	Fn7008(m, aw+39184, n, aw+808)
	a = m.M
	q = 0
	goto k
e:
	N = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[243])))
	B = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[245])))
	aV = *(*int32)(unsafe.Add(a, uint32(B)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, aU, B, aV)
	a = m.M
	if p == 0 {
		goto x
	}
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < O {
		d = p
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = O + 1
	d = p
l:
	R = 44
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto y
	}
	g = 0
	h = d
	k = c
	i = R
c:
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aq {
		goto m
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ar
	if ar != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	if h == 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < as {
		goto f
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = at
	if at != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
f:
	if g == 0 {
		n = i
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < au {
		n = i
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = av
	if av != 0 {
		n = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	n = i
	goto a
z:
	K = m.Env.PyErr_Occurred(m)
	a = m.M
	if K == 0 {
		goto n
	}
	aR = m.G20
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_GivenExceptionMatches(m, K, aS)
	a = m.M
	if aT != 0 {
		goto A
	}
	n = 41
	goto a
g:
	I = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[243])))
	A = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[244])))
	aN = *(*int32)(unsafe.Add(a, uint32(A)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, aM, A, aN)
	a = m.M
	if o == 0 {
		goto z
	}
	J = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < J {
		c = o
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = J + 1
	c = o
	goto e
i:
	if l2 != 1 {
		goto w
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < H {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = H + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto g
u:
	aG = m.G1
	aH = Fn7109(m, l3, F, b+64, b+60, l2, s, aG+39340)
	a = m.M
	if aH < 0 {
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aI != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 39340
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 106664
	aJ = m.G16
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, t+106044, b+32)
	a = m.M
	goto b
v:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = G + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	aE = m.G1
	aF = Fn7109(m, l3, F, b+64, b+60, l2, s, aE+39340)
	a = m.M
	if 0 <= aF {
		goto g
	}
	goto j
n:
	L = Fn7011(m, A)
	a = m.M
	if L != 0 {
		c = L
		goto e
	}
	n = 41
	goto a
A:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
o:
	ap = 0
	g = ap
	h = ap
	k = c
	i = 42
	goto c
x:
	P = m.Env.PyErr_Occurred(m)
	a = m.M
	if P == 0 {
		goto D
	}
	aW = m.G20
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_GivenExceptionMatches(m, P, aX)
	a = m.M
	if aY == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
D:
	Q = Fn7011(m, B)
	a = m.M
	if Q == 0 {
		goto o
	}
	d = Q
	goto l
y:
	S = 0
	T = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[246])))
	a0 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[247])))
	a1 = m.Env.PyDict_SetItem(m, e, aZ, a0)
	a = m.M
	if a1 < S {
		g = e
		h = d
		k = c
		i = R
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = m.G32
	if a2 == a3 {
		goto E
	}
	j = c
	Y = b + 64 | 4
	f = S
	Z = -2147483648
F:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	aa = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a4
	l = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[249])))
	if l == 0 {
		goto G
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ab {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ab + 1
H:
	ac = m.Env.PyObject_Vectorcall(m, j, Y, Z, l)
	a = m.M
	if f == 0 {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		goto h
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	if ae != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto p
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		goto q
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aj {
		goto r
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ak
	if ak != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < al {
		goto s
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = am
	if am != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	if ac != 0 {
		q = ac
		goto k
	}
	n = 41
	goto a
E:
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
I:
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
J:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto t
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	j = C
	Y = b + 64
	f = D
	Z = 1
	goto F
G:
	v = 41
	if f == 0 {
		g = e
		h = d
		k = j
		i = v
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < an {
		g = e
		h = d
		k = j
		i = v
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	if ao != 0 {
		g = e
		h = d
		k = j
		i = v
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = e
	h = d
	k = j
	i = v
	goto c
}
func Fn7115(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ax, b, I, ay, r, J, A, K, B, L, az, aA, C, N, D, O int32
	var s, aB, aC, aD, aE, aF, P, E, F, Q, aG, R, S, G, i, j int32
	var aH, aI, aJ, aK, T, aL, c, e, aM, aN, aO, U, V, W, aP, X int32
	var aQ, Y, aR, aS, d, Z, aT, aU, aV, aW, aa, ab, ac, ad, ae, H int32
	var aX, aY, k, af, ag, t, l, ah, ai, f, g, aj, aZ, ak, al, am int32
	var an, u, v, n, o, ao, ap, h, w, aq, ar, p, x, a0, a1, a2 int32
	var y, as, at, z, au, av, aw, q int32
	var a3 int64
	_, _ = aD, a2
	ax = m.G0
	b = ax - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	I = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ay
	a3 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[251])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a3
	if l3 == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto c
	}
	if r == 0 {
		goto i
	}
	J = l1 + l2<<2
	switch l2 {
	case 0:
		goto r
	case 1:
		goto j
	case 2:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 3768
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 29040
	aB = m.G16
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, s+106044, b)
	a = m.M
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < au {
		goto g
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = av
	if av != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	aw = m.G1
	Fn7008(m, aw+3732, 47, aw+808)
	a = m.M
	q = 0
e:
	m.G0 = b + 80
	return q
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < as {
		goto d
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = at
	if at != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 3768
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 29040
	a0 = m.G16
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, x+106044, b+32)
	a = m.M
	goto c
u:
	p = i + 2
	goto b
v:
	p = i + 3
	goto b
f:
	aL = m.G26
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aL == e {
		goto k
	}
	aM = m.G14
	if e == aM {
		goto k
	}
	aN = m.G5
	if e != aN {
		goto w
	}
k:
	aO = m.G26
	W = base.B2i32(e == aO)
x:
	if W != 0 {
		goto y
	}
	aP = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[252])))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aQ)+72))
	if Y == 0 {
		goto z
	}
	aR = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, c, X)
	a = m.M
	d = aR
A:
	Z = 49
	if d != 0 {
		goto B
	}
	f = Z
	g = 0
a:
	Fn6989(m, g)
	a = m.M
	aj = m.G1
	Fn7008(m, aj+3732, f, aj+808)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	u = aZ
	v = 0
l:
	if u == 0 {
		h = v
		goto h
	}
	n = u
	o = v
m:
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ao {
		h = o
		goto h
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ap
	if ap != 0 {
		h = o
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	h = o
h:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		q = h
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aq {
		q = h
		goto e
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ar
	if ar != 0 {
		q = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	q = h
	goto e
n:
	P = (2 - l2) & 3
	if P == 0 {
		G = l2
		goto C
	}
	E = l2
	F = b + 72 + l2<<2
	Q = P
D:
	aG = *(*int32)(unsafe.Add(a, uint32(F)))
	if aG == 0 {
		p = E
		goto b
	}
	R = E + 1
	S = Q + -1
	if S != 0 {
		E = R
		F = F + 4
		Q = S
		goto D
	}
	G = R
C:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = G
	j = b + 72 + G<<2
E:
	aH = *(*int32)(unsafe.Add(a, uint32(j)))
	if aH == 0 {
		p = i
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if aI != 0 {
		goto F
	}
	p = i + 1
	goto b
r:
	aE = m.G1
	aF = Fn7109(m, l3, J, b+56, b+72, l2, r, aE+3768)
	a = m.M
	if aF < 0 {
		goto c
	}
	goto n
i:
	if l2 != 2 {
		goto t
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < N {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = N + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < O {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = O + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto f
j:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < L {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = L + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	az = m.G1
	aA = Fn7109(m, l3, J, b+56, b+72, l2, r, az+3768)
	a = m.M
	if aA < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto n
s:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < K {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = K + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto j
F:
	aJ = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if aJ == 0 {
		goto u
	}
	aK = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if aK == 0 {
		goto v
	}
	T = i + 4
	if T != 2 {
		i = T
		j = j + 16
		goto E
	}
	goto f
y:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		u = c
		v = e
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = an + 1
	u = c
	v = e
	goto l
K:
	ak = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < al {
		n = c
		o = ak
		goto m
	}
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(am))) = al + 1
	n = c
	o = am
	goto m
w:
	U = 0
	V = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if U <= V {
		W = V
		goto x
	}
	f = 48
	g = U
	goto a
z:
	aS = m.Env.PyObject_GetAttr(m, c, X)
	a = m.M
	d = aS
	goto A
B:
	aT = m.G26
	if d == aT {
		goto o
	}
	aU = m.G14
	if d == aU {
		goto o
	}
	aV = m.G5
	if d != aV {
		goto L
	}
o:
	aW = m.G26
	ab = base.B2i32(d == aW)
M:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto p
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	if ab == 0 {
		goto K
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 1
N:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	k = m.Env.PyObject_VectorcallMethod(m, aY, b+56, int32(-2147483647), H)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto q
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	t = 50
	if k == 0 {
		f = t
		g = H
		goto a
	}
	l = 0
	Fn7040(m, k, l, l)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ah {
		f = t
		g = l
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ai
	if ai != 0 {
		f = t
		g = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	f = t
	g = l
	goto a
L:
	aa = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if aa < 0 {
		f = Z
		g = d
		goto a
	}
	ab = aa
	goto M
}
func Fn9120(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, aA, b, H, v, w, I, x, J, y, K, z, aB, aC, L, aD int32
	var N, aE, O, k, aF, A, aG, l, P, B, C, Q, D, R, aH, S int32
	var aI, T, e, aJ, U, V, aK, aL, aM, f, W, aN, aO, aP, E, aQ int32
	var g, X, Y, aR, aS, aT, Z, c, aU, aV, F, G, aa, ab, ac, ad int32
	var d, h, ae, af, ag, ah, ai, aj, ak, al, i, n, am, an, o, ao int32
	var ap, p, aq, ar, as, q, aW, aX, aY, r, at, au, s, av, aw, t int32
	var ax, ay, az, j int32
	var aZ, a0 int64
	_, _, _ = aJ, aM, aY
	u = 0
	aA = m.G0
	b = aA - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	H = m.G1
	aZ = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[254])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[255])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a0
	if l3 == u {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto d
	}
	if v == 0 {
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
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 86838
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e + 29040
	aJ = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto v
	}
	U = e + 7696
w:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U
	if l2 < 2 {
		goto x
	}
	V = 3
y:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = V
	aK = m.G16
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, e+106044, b)
	a = m.M
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if s == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto e
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		goto f
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	az = m.G1
	Fn8824(m, az+86771, 1037, az+1770)
	a = m.M
	j = 0
c:
	m.G0 = b + 96
	return j
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if r == 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < at {
		goto b
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = au
	if au != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 86838
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 29040
	aW = m.G16
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, q+106044, b+32)
	a = m.M
	goto d
a:
	W = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aP = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[256])))
	E = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[257])))
	aQ = *(*int32)(unsafe.Add(a, uint32(E)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, aP, E, aQ)
	a = m.M
	if g == 0 {
		goto z
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < X {
		c = g
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = X + 1
	c = g
o:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aV = m.G32
	if aU == aV {
		goto A
	}
	d = 0
	h = c
	ae = b + 80 | 4
	af = -2147483645
B:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	ag = Fn8812(m, h, ae, af)
	a = m.M
	if d == 0 {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		goto g
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aj {
		goto p
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	if ak != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	if ag != 0 {
		i = ag
		goto C
	}
q:
	al = m.G1
	Fn8824(m, al+86771, 1038, al+1770)
	a = m.M
	i = 0
C:
	n = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if n == 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < am {
		goto h
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = an
	if an != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
h:
	o = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if o == 0 {
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ao {
		goto i
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ap
	if ap != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
i:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		j = i
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aq {
		j = i
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ar
	if ar != 0 {
		j = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	j = i
	goto c
j:
	switch l2 + -2 {
	case 0:
		B = u
		goto r
	case 1:
		goto D
	default:
		goto u
	}
k:
	z = 0
	aB = m.G1
	aC = Fn8985(m, l3, l1+l2<<2, b+80, z, b+64, l2, v, aB+86838, z)
	a = m.M
	if aC < z {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if L != 0 {
		k = L
		goto E
	}
	aD = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < N {
		goto F
	}
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(aE))) = N + 1
F:
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	k = O
E:
	if 1 < uint32(l2) {
		f = k
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if aF == 0 {
		as = l2
		goto n
	}
	A = l2 + 1
	if A == 2 {
		f = k
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b+64+A<<2)))
	if aG == 0 {
		as = A
		goto n
	}
	f = k
	goto a
l:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	goto k
m:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	goto l
t:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	goto m
r:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	if B != 0 {
		f = B
		goto a
	}
	aH = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < S {
		goto L
	}
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(aI))) = S + 1
L:
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = T
	f = T
	goto a
D:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < P {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = P + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	B = l
	goto r
v:
	U = e + 8377
	goto w
x:
	V = 2
	goto y
z:
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		goto N
	}
	aR = m.G20
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_GivenExceptionMatches(m, Y, aS)
	a = m.M
	if aT == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	Z = Fn8822(m, E)
	a = m.M
	if Z == 0 {
		goto q
	}
	c = Z
	goto o
A:
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aa {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aa + 1
O:
	ab = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ab {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ab + 1
P:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto s
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	d = G
	h = F
	ae = b + 80
	af = 4
	goto B
}
func Fn9398(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, aE, b, H, x, y, I, z, J, A, K, aF, aG, L, aH, N int32
	var aI, O, k, aJ, B, aK, l, P, C, D, Q, E, R, aL, S, aM int32
	var T, g, aN, U, V, aO, aP, aQ, e, W, n, F, G, X, aR, Y int32
	var Z, f, aS, aT, aa, ab, ac, ad, c, ae, af, ag, aU, h, aV, aW int32
	var aX, aY, aZ, o, ah, ai, i, aj, ak, al, am, an, ao, d, p, ap int32
	var aq, q, ar, as, r, at, au, av, s, a0, a1, a2, t, aw, ax, u int32
	var ay, az, v, aA, aB, aC, j int32
	var a3, a4, aD int64
	_, _, _, _ = aN, aQ, aS, a2
	w = 0
	aE = m.G0
	b = aE - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	H = m.G1
	a3 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[258])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a4
	if l3 == w {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto e
	}
	if x == 0 {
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
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 15500
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 29040
	aN = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto u
	}
	U = g + 7696
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U
	if l2 < 2 {
		goto w
	}
	V = 3
x:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = V
	aO = m.G16
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, g+106044, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u == 0 {
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ay {
		goto f
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = az
	if az != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if v == 0 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aA {
		goto g
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aB
	if aB != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	aC = m.G1
	Fn9168(m, aC+15482, 526, aC+3054)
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
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aw {
		goto b
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ax
	if ax != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 15500
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 29040
	a0 = m.G16
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, s+106044, b+32)
	a = m.M
	goto e
a:
	W = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[260])))
	F = *(*int32)(unsafe.Add(a, uint32(b)+84))
	G = *(*int32)(unsafe.Add(a, uint32(b)+80))
	X = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[261])))
	if X < 1 {
		goto p
	}
	aR = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aR != 20 {
		goto p
	}
	Y = m.G1
	Z = X + -1
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[261]))) = Z
	f = *(*int32)(unsafe.Add(a, uint32(Y+984068+Z<<2)+1952))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aD
	*(*int64)(unsafe.Add(a, uint32(f))) = aD
	aS = m.Env.PyObject_Init(m, f, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, f)
	a = m.M
	c = f
y:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = G
	ae = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ae {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ae + 1
z:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = F
	af = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < af {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = af + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ag + 1
B:
	aU = m.G2
	h = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[262])))
	aW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[263])))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[264])))
	aY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[265])))
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[266])))
	o = Fn9331(m, aV, aU+5250, aW, c, aX, aY, aZ)
	a = m.M
	if o == 0 {
		i = c
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		d = o
		goto d
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai == 0 {
		an = c
		ao = o
		goto q
	}
	d = o
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if p == 0 {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ap {
		goto i
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aq
	if aq != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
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
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if r == 0 {
		j = d
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < at {
		j = d
		goto c
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = au
	if au != 0 {
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	j = d
	goto c
k:
	switch l2 + -2 {
	case 0:
		C = w
		goto r
	case 1:
		goto C
	default:
		goto t
	}
l:
	aF = m.G1
	aG = Fn9319(m, l3, l1+l2<<2, b+64, b+80, l2, x, aF+15500)
	a = m.M
	if aG < 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if L != 0 {
		k = L
		goto D
	}
	aH = m.G14
	N = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < N {
		goto E
	}
	aI = m.G14
	*(*int32)(unsafe.Add(a, uint32(aI))) = N + 1
E:
	O = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	k = O
D:
	if 1 < uint32(l2) {
		e = k
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if aJ == 0 {
		av = l2
		goto o
	}
	B = l2 + 1
	if B == 2 {
		e = k
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b+80+B<<2)))
	if aK == 0 {
		av = B
		goto o
	}
	e = k
	goto a
m:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < K {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = K + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	goto l
n:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < J {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = J + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	goto m
s:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < I {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = I + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	goto n
r:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < R {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = R + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	if C != 0 {
		e = C
		goto a
	}
	aL = m.G14
	S = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < S {
		goto K
	}
	aM = m.G14
	*(*int32)(unsafe.Add(a, uint32(aM))) = S + 1
K:
	T = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = T
	e = T
	goto a
C:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < P {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = P + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	C = l
	goto r
u:
	U = g + 8377
	goto v
w:
	V = 2
	goto x
q:
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	d = ao
	goto d
h:
	aj = m.G1
	Fn9168(m, aj+15482, 526, aj+3054)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ak {
		d = 0
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = al
	am = 0
	if al != 0 {
		d = am
		goto d
	}
	an = i
	ao = am
	goto q
p:
	aT = *(*int32)(unsafe.Add(a, uint32(n)+152))
	aa = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if aa != 0 {
		c = aa
		goto y
	}
	ab = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ac {
		i = ab
		goto h
	}
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(ad))) = ac + 1
	i = ad
	goto h
}
func Fn9480(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, aF, b, c, A, B, f, C, D, aG, v, w, E, F, G, aH int32
	var aI, g, H, I, J, K, L, N, O, P, Q, R, p, S, q, aJ int32
	var aK, aL, r, T, aM, x, aN, n, U, V, aO, aP, aQ, W, h, aR int32
	var aS, y, z, X, Y, Z, aa, o, k, ab, ac, d, ad, ae, af, ag int32
	var e, aT, ah, aU, aV, ai, aW, aX, aY, aZ, aj, s, ak, al, am, an int32
	var ao, ap, aq, ar, as, l, t, at, au, av, aw, ax, ay, az, u, a0 int32
	var a1, a2, aA, aB, aC, aD, aE, j int32
	var a3 int64
	_, _ = aL, a2
	i = 0
	aF = m.G0
	b = aF - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = i
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == i {
		j = i
		goto b
	}
	A = 1
	if A < l2 {
		goto u
	}
	B = A
v:
	f = m.Env.PyTuple_FromArray(m, l1+4, B+-1)
	a = m.M
	if f != 0 {
		goto w
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		j = i
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D == 0 {
		az = i
		goto i
	}
	j = i
b:
	m.G0 = b + 64
	return j
a:
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		goto j
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	if aB != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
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
	aE = m.G1
	Fn9418(m, aE+5355, 162, aE+3069)
	a = m.M
	j = i
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 5363
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 106664
	a0 = m.G16
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, u+106044, b+32)
	a = m.M
	goto a
i:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = az
	goto b
w:
	aG = m.G1
	a3 = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[267])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a3
	if l3 == 0 {
		goto m
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto a
	}
	if v == 0 {
		goto m
	}
	if l2 == 0 {
		goto x
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < E {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = E + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
x:
	F = 1
	if l2 < F {
		goto z
	}
	G = F
A:
	aH = m.G1
	aI = Fn9470(m, l3, l1+l2<<2, b+56, c, b+52, G, v, aH+5363, 1)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aI < 0 {
		goto B
	}
	if 0 < l2 {
		r = g
		goto e
	}
	H = (1 - l2) & 7
	if H == 0 {
		N = l2
		goto C
	}
	I = l2
	J = H
D:
	if g == 0 {
		goto l
	}
	K = I + 1
	L = J + -1
	if L != 0 {
		I = K
		J = L
		goto D
	}
	N = K
C:
	if uint32(l2+6) < 7 {
		r = g
		goto e
	}
	O = N + -1
E:
	if g == 0 {
		goto l
	}
	P = O + 8
	if P != 0 {
		O = P
		goto E
	}
	r = g
e:
	T = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[268])))
	x = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[269])))
	aN = *(*int32)(unsafe.Add(a, uint32(x)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aM, x, aN)
	a = m.M
	if n == 0 {
		goto F
	}
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < U {
		h = n
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = U + 1
	h = n
n:
	aR = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aS = m.G32
	if aR == aS {
		goto G
	}
	o = h
	k = 0
	ab = -2147483647
	ac = b + 60
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	d = Fn9416(m, o, ac, ab)
	a = m.M
	if k == 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ad {
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ae
	if ae != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
f:
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < af {
		goto o
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ag
	if ag != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	if d == 0 {
		goto c
	}
	e = m.Env.PyDict_Copy(m, c)
	a = m.M
	if e == 0 {
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(aT)+64))
	if ah == 0 {
		goto I
	}
	aU = m.G1
	aV = m.Env.Py_EnterRecursiveCall(m, aU+14034)
	a = m.M
	if aV != 0 {
		goto d
	}
	ai = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, d, f, e)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ai != 0 {
		s = ai
		goto p
	}
	aW = m.Env.PyErr_Occurred(m)
	a = m.M
	if aW != 0 {
		goto d
	}
	aX = m.G1
	aY = m.G24
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	m.Env.PyErr_SetString(m, aZ, aX+52899)
	a = m.M
d:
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
	if e == 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	as = m.G1
	Fn9418(m, as+5355, 167, as+3069)
	a = m.M
	l = 0
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if t == 0 {
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < at {
		goto h
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = au
	if au != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto r
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		j = l
		goto b
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		j = l
		goto b
	}
	az = l
	goto i
u:
	B = l2
	goto v
m:
	if l2 < 1 {
		goto J
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < S {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = S + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	r = p
	goto e
z:
	G = l2
	goto A
B:
	if g == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Q {
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = R
	if R != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 5363
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 106664
	aJ = m.G16
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, q+106044, b)
	a = m.M
	goto a
F:
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		goto L
	}
	aO = m.G20
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_GivenExceptionMatches(m, V, aP)
	a = m.M
	if aQ == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
L:
	W = Fn9427(m, x)
	a = m.M
	if W == 0 {
		goto c
	}
	h = W
	goto n
G:
	y = *(*int32)(unsafe.Add(a, uint32(h)+8))
	z = *(*int32)(unsafe.Add(a, uint32(h)+12))
	X = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < X {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = X + 1
M:
	Y = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Y {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Y + 1
N:
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		goto s
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aa
	if aa != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	o = y
	k = z
	ab = 2
	ac = b + 56
	goto H
p:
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
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		l = s
		goto g
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		l = s
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	l = s
	goto g
I:
	aj = m.Env.PyObject_Call(m, d, f, e)
	a = m.M
	if aj == 0 {
		goto d
	}
	s = aj
	goto p
}
func Fn10240(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, az, b, G, x, y, H, z, I, A, J, B, aA, aB, K, aC int32
	var L, aD, N, k, aE, C, aF, l, O, D, E, P, F, Q, aG, R int32
	var aH, S, h, aI, T, U, aJ, aK, aL, e, i, c, n, d, V, aM int32
	var W, aN, X, aO, aP, Y, o, Z, aQ, aa, aR, ab, aS, aT, ac, aU int32
	var ad, aV, ae, aW, aX, af, ag, ah, ai, aj, f, ak, g, p, al, am int32
	var q, an, ao, r, ap, aq, ar, s, aY, aZ, a0, t, as, at, u, au int32
	var av, v, aw, ax, ay, j int32
	var a1, a2 int64
	_, _, _ = aI, aL, a0
	w = 0
	az = m.G0
	b = az - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	G = m.G1
	a1 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[270])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[271])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a2
	if l3 == w {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto e
	}
	if x == 0 {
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 86521
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 29040
	aI = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto t
	}
	T = h + 7696
u:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	if l2 < 2 {
		goto v
	}
	U = 3
w:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	aJ = m.G16
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, h+106044, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u == 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < au {
		goto f
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = av
	if av != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if v == 0 {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aw {
		goto g
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ax
	if ax != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	ay = m.G1
	Fn9992(m, ay+86324, 1571, ay+1036)
	a = m.M
	j = 0
d:
	m.G0 = b + 96
	return j
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if t == 0 {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < as {
		goto c
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = at
	if at != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 86521
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 29040
	aY = m.G16
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, s+106044, b+32)
	a = m.M
	goto e
a:
	i = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	n = 1572
	d = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if d == 0 {
		f = n
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < V {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = V + 1
x:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
	aM = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[272])))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aN)+76))
	if X == 0 {
		goto y
	}
	aO = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, c, W, d)
	a = m.M
	Y = aO
z:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if Y < 0 {
		goto A
	}
	if 1073741823 < o {
		goto o
	}
	Z = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	aQ = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[273])))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aR)+76))
	if ab == 0 {
		goto B
	}
	aS = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, c, aa, i)
	a = m.M
	ac = aS
C:
	if 0 <= ac {
		goto D
	}
	f = 1573
b:
	ak = m.G1
	Fn9992(m, ak+86324, f, ak+1036)
	a = m.M
	g = 0
p:
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if p == 0 {
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < al {
		goto h
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = am
	if am != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
h:
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if q == 0 {
		goto i
	}
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < an {
		goto i
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ao
	if ao != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if r == 0 {
		j = g
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ap {
		j = g
		goto d
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aq
	if aq != 0 {
		j = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	j = g
	goto d
j:
	switch l2 + -2 {
	case 0:
		D = w
		goto q
	case 1:
		goto E
	default:
		goto s
	}
k:
	B = 0
	aA = m.G1
	aB = Fn10093(m, l3, l1+l2<<2, b+64, B, b+80, l2, x, aA+86521, B)
	a = m.M
	if aB < B {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if K != 0 {
		k = K
		goto F
	}
	aC = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < L {
		goto G
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = L + 1
G:
	N = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	k = N
F:
	if 1 < uint32(l2) {
		e = k
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if aE == 0 {
		ar = l2
		goto n
	}
	C = l2 + 1
	if C == 2 {
		e = k
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b+80+C<<2)))
	if aF == 0 {
		ar = C
		goto n
	}
	e = k
	goto a
l:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < J {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = J + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	goto k
m:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < I {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = I + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	goto l
r:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < H {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = H + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	goto m
q:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = P + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Q {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Q + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	if D != 0 {
		e = D
		goto a
	}
	aG = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < R {
		goto M
	}
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(aH))) = R + 1
M:
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	e = S
	goto a
E:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < O {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = O + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	D = l
	goto q
t:
	T = h + 8377
	goto u
v:
	U = 2
	goto w
y:
	aP = m.Env.PyObject_SetAttr(m, c, W, d)
	a = m.M
	Y = aP
	goto z
A:
	if 1073741823 < o {
		f = n
		goto b
	}
	aj = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		f = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = n
	goto b
B:
	aT = m.Env.PyObject_SetAttr(m, c, aa, i)
	a = m.M
	ac = aT
	goto C
D:
	aU = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[274])))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(aV)+76))
	if ae == 0 {
		goto O
	}
	aW = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, c, ad, e)
	a = m.M
	af = aW
P:
	if 0 <= af {
		goto Q
	}
	f = 1574
	goto b
O:
	aX = m.Env.PyObject_SetAttr(m, c, ad, e)
	a = m.M
	af = aX
	goto P
Q:
	ag = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ah {
		g = ag
		goto p
	}
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah + 1
	g = ai
	goto p
}
func Fn10242(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ay, b, J, az, o, K, y, L, z, N, A, aA, aB, B, O, C int32
	var P, p, aC, aD, aE, D, aF, aG, Q, E, F, R, aH, S, T, G int32
	var f, g, aI, aJ, aK, aL, U, c, V, h, aM, aN, aO, aP, W, X int32
	var q, Y, Z, d, r, e, aa, aQ, ab, aR, ac, aS, aT, ad, s, ae int32
	var aU, af, aV, ag, aW, aX, ah, ai, aj, ak, al, j, H, I, am, k int32
	var i, an, ao, t, ap, aq, u, ar, as, l, v, aY, aZ, a0, w, at int32
	var au, x, av, aw, ax, n int32
	var a1 int64
	_, _ = aE, a0
	ay = m.G0
	b = ay - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	J = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = az
	a1 = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[276])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a1
	if l3 == 0 {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto b
	}
	if o == 0 {
		goto j
	}
	K = l1 + l2<<2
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 86521
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 29040
	aC = m.G16
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, p+106044, b)
	a = m.M
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < av {
		goto g
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aw
	if aw != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	ax = m.G1
	Fn9992(m, ax+85825, 1597, ax+1036)
	a = m.M
	n = 0
d:
	m.G0 = b + 80
	return n
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < at {
		goto c
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = au
	if au != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 86521
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 29040
	aY = m.G16
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, v+106044, b+32)
	a = m.M
	goto b
u:
	l = f + 2
	goto a
v:
	l = f + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = V + 1
w:
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aM = m.G26
	if c == aM {
		goto l
	}
	aN = m.G14
	if c == aN {
		goto l
	}
	aO = m.G5
	if c != aO {
		goto x
	}
l:
	aP = m.G26
	X = base.B2i32(c == aP)
y:
	if X == 0 {
		goto z
	}
	d = c
h:
	r = 1600
	e = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if e == 0 {
		j = r
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aa + 1
A:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = d
	aQ = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[272])))
	aR = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(aR)+76))
	if ac == 0 {
		goto B
	}
	aS = m.T0[ac].(func(*base.Module, int32, int32, int32) int32)(m, h, ab, e)
	a = m.M
	ad = aS
C:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if ad < 0 {
		goto D
	}
	if 1073741823 < s {
		goto m
	}
	ae = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	aU = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[277])))
	aV = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(aV)+76))
	if ag == 0 {
		goto E
	}
	aW = m.T0[ag].(func(*base.Module, int32, int32, int32) int32)(m, h, af, d)
	a = m.M
	ah = aW
F:
	if 0 <= ah {
		goto G
	}
	j = 1601
f:
	H = d
	I = j
n:
	am = m.G1
	Fn9992(m, am+85825, I, am+1036)
	a = m.M
	k = H
	i = 0
o:
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ap {
		goto i
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aq
	if aq != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		n = i
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ar {
		n = i
		goto d
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = as
	if as != 0 {
		n = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	n = i
	goto d
q:
	Q = (2 - l2) & 3
	if Q == 0 {
		G = l2
		goto H
	}
	E = l2
	F = b + 72 + l2<<2
	R = Q
I:
	aH = *(*int32)(unsafe.Add(a, uint32(F)))
	if aH == 0 {
		l = E
		goto a
	}
	S = E + 1
	T = R + -1
	if T != 0 {
		E = S
		F = F + 4
		R = T
		goto I
	}
	G = S
H:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = G
	g = b + 72 + G<<2
J:
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if aI == 0 {
		l = f
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aJ != 0 {
		goto K
	}
	l = f + 1
	goto a
r:
	D = 0
	aF = m.G1
	aG = Fn10093(m, l3, K, b+56, D, b+72, l2, o, aF+86521, D)
	a = m.M
	if aG < D {
		goto b
	}
	goto q
j:
	if l2 != 2 {
		goto t
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto e
k:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	A = 0
	aA = m.G1
	aB = Fn10093(m, l3, K, b+56, A, b+72, l2, o, aA+86521, A)
	a = m.M
	if aB < A {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto q
s:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto k
K:
	aK = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aK == 0 {
		goto u
	}
	aL = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aL == 0 {
		goto v
	}
	U = f + 4
	if U != 2 {
		f = U
		g = g + 16
		goto J
	}
	goto e
x:
	W = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= W {
		X = W
		goto y
	}
	H = c
	I = 1598
	goto n
z:
	q = m.Env.PyObject_Repr(m, c)
	a = m.M
	if q == 0 {
		H = c
		I = 1599
		goto n
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		d = q
		goto h
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		d = q
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = q
	goto h
B:
	aT = m.Env.PyObject_SetAttr(m, h, ab, e)
	a = m.M
	ad = aT
	goto C
D:
	if 1073741823 < s {
		j = r
		goto f
	}
	al = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		j = r
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = r
	goto f
E:
	aX = m.Env.PyObject_SetAttr(m, h, af, d)
	a = m.M
	ah = aX
	goto F
G:
	ai = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if !(aj <= 1073741823) {
		k = d
		i = ai
		goto o
	}
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(ak))) = aj + 1
	k = d
	i = ak
	goto o
}
func Fn10945(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aQ, q, d, aR, aS, aT, aU, aV, r, Q, aW, aX, aY, R, aZ, a0 int32
	var S, T, t, a1, U, B, V, C, a2, a3, b, s, D, l, a4, a5 int32
	var W, a6, E, X, F, Y, G, Z, H, aa, ab, a7, a8, a9, I, ac int32
	var ad, ae, af, ag, ah, J, u, ai, aj, ba, ak, K, bb, al, bc, bd int32
	var c, k, be, L, am, bf, bg, bh, bi, bj, bk, bl, i, bm, an, bn int32
	var ao, bo, bp, ap, bq, br, bs, bt, aq, j, ar, as, at, au, bu, bv int32
	var bw, bx, av, aw, ax, ay, az, N, aA, by, aB, v, aC, aD, aE, aF int32
	var aG, e, f, g, h, w, x, y, z, aH, aI, n, o, p, aJ, aK int32
	var aL, aM, aN, aO, O, bz, aP, A, P int32
	_, _ = aY, bh
	aQ = m.G0
	q = aQ - 32
	m.G0 = q
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aR {
	case 0:
		goto v
	case 1:
		goto w
	default:
		P = 0
	}
k:
	m.G0 = q + 32
	return P
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn10715(m, l0)
	a = m.M
	P = A
	goto k
b:
	O = 0
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bz == O {
		A = O
		goto c
	}
	aP = m.G1
	Fn10905(m)
	a = m.M
	Fn10704(m, aP+37055, 345, aP+3421)
	a = m.M
	A = O
	goto c
d:
	if n == 0 {
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aJ {
		goto f
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aK
	if aK != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	if p == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aL {
		goto g
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aM
	if aM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	if o == 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aN {
		goto b
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aO
	if aO != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
l:
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aH {
		n = w
		o = y
		p = z
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aI
	if aI != 0 {
		n = w
		o = y
		p = z
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	n = w
	o = y
	p = z
	goto d
a:
	if f == 0 {
		n = e
		o = g
		p = h
		goto d
	}
	w = e
	x = f
	y = g
	z = h
	goto l
m:
	aG = 0
	e = aG
	f = aE
	g = aF
	h = aG
	goto a
h:
	l = D
x:
	if s != 0 {
		goto y
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a5 = m.G11
	W = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if a4 != a5 {
		goto z
	}
	if W <= l {
		goto e
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	E = *(*int32)(unsafe.Add(a, uint32(a6+l<<2)))
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if X < 1073741824 {
		G = E
		Z = X
		goto n
	}
	H = E
o:
	ah = H
	J = l + 1
A:
	u = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ah
	if u == 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	ba = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[278])))
	K = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(K)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bb)+72))
	if al == 0 {
		goto B
	}
	bc = m.T0[al].(func(*base.Module, int32, int32) int32)(m, K, ak)
	a = m.M
	c = bc
C:
	k = 0
	if c == k {
		aE = b
		aF = k
		goto m
	}
	be = *(*int32)(unsafe.Add(a, uint32(d)+8))
	L = *(*int32)(unsafe.Add(a, uint32(be)+8))
	if L != 0 {
		goto D
	}
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = am + 21605
	bf = m.G17
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, am+67147, q+16)
	a = m.M
	e = c
	f = b
	g = k
	h = 0
	goto a
w:
	V = *(*int32)(unsafe.Add(a, uint32(d)+20))
	C = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = C
	if l2 == C {
		aE = V
		aF = C
		goto m
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	b = V
	s = a2
	D = a3
	goto h
v:
	aS = m.G5
	if l2 == aS {
		goto E
	}
	if l2 == 0 {
		goto b
	}
	aT = m.G1
	aU = m.G16
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	m.Env.PyErr_SetString(m, aV, aT+38697)
	a = m.M
	goto b
E:
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if r == 0 {
		Q = m.G1
		*(*int32)(unsafe.Add(a, uint32(q))) = Q + 97854
		aW = m.G43
		aX = *(*int32)(unsafe.Add(a, uint32(aW)))
		aY = m.Env.PyErr_Format(m, aX, Q+10539, q)
		a = m.M
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aZ = m.G11
	if R == aZ {
		goto F
	}
	a0 = m.G13
	if R != a0 {
		goto G
	}
F:
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < S {
		T = 0
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = S + 1
	T = 0
H:
	b = r
	s = T
	D = 0
	goto h
G:
	t = m.Env.PyObject_GetIter(m, r)
	a = m.M
	if t == 0 {
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	U = *(*int32)(unsafe.Add(a, uint32(a1)+112))
	if U != 0 {
		b = t
		s = U
		D = -1
		goto h
	}
	B = 0
	w = B
	x = t
	y = B
	z = B
	goto l
I:
	N = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aA {
		aB = N
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aA + 1
	by = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aB = by
J:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = J
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if v == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aC {
		goto j
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aD
	if aD != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	P = aB
	goto k
e:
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
	ae = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < af {
		A = ae
		goto c
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = af + 1
	A = ag
	goto c
y:
	aa = m.T0[s].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if aa != 0 {
		ah = aa
		J = l
		goto A
	}
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab == 0 {
		goto e
	}
	a7 = m.G15
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = Fn10727(m, ab, a8)
	a = m.M
	if a9 != 0 {
		goto K
	}
	I = 0
	e = I
	f = b
	g = I
	h = I
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
	H = G
	goto o
z:
	if W <= l {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(b+16+l<<2)))
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		H = F
		goto o
	}
	G = F
	Z = Y
	goto n
K:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
B:
	bd = m.Env.PyObject_GetAttr(m, K, ak)
	a = m.M
	c = bd
	goto C
D:
	bi = m.G5
	if L == bi {
		bj = m.G1
		bk = m.G16
		bl = *(*int32)(unsafe.Add(a, uint32(bk)))
		m.Env.PyErr_SetString(m, bl, bj+66863)
		a = m.M
		e = c
		f = b
		g = k
		h = 0
		goto a
	}
	i = m.Env.PyDict_Copy(m, L)
	a = m.M
	if i == 0 {
		e = c
		f = b
		g = k
		h = 0
		goto a
	}
	bm = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[279])))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bn)+64))
	if ao == 0 {
		goto L
	}
	bo = m.G1
	bp = m.Env.Py_EnterRecursiveCall(m, bo+14034)
	a = m.M
	if bp != 0 {
		e = c
		f = b
		g = k
		h = i
		goto a
	}
	ap = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, c, an, i)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ap != 0 {
		j = ap
		goto q
	}
	bq = m.Env.PyErr_Occurred(m)
	a = m.M
	if bq != 0 {
		e = c
		f = b
		g = k
		h = i
		goto a
	}
	br = m.G1
	bs = m.G24
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	m.Env.PyErr_SetString(m, bt, br+52899)
	a = m.M
	e = c
	f = b
	g = k
	h = i
	goto a
q:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto r
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < at {
		goto s
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = au
	if au != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	bu = m.G26
	if j == bu {
		goto t
	}
	bv = m.G14
	if j == bv {
		goto t
	}
	bw = m.G5
	if j != bw {
		goto M
	}
t:
	bx = m.G26
	ax = base.B2i32(j == bx)
N:
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ay {
		goto u
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = az
	if az != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	if ax == 0 {
		l = J
		goto x
	}
	goto I
L:
	aq = m.Env.PyObject_Call(m, c, an, i)
	a = m.M
	if aq == 0 {
		e = c
		f = b
		g = k
		h = i
		goto a
	}
	j = aq
	goto q
M:
	av = 0
	aw = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if av <= aw {
		ax = aw
		goto N
	}
	e = 0
	f = b
	g = j
	h = av
	goto a
}
func Fn11138(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, ay, b, az, y, z, G, aA, H, aB, d, q, aC, aD, aE, r int32
	var I, j, J, s, K, aF, L, N, k, aG, t, aH, aI, aJ, O, P int32
	var aK, Q, R, S, T, U, V, c, W, l, aL, aM, aN, aO, n, A int32
	var B, X, Y, aP, C, aQ, o, Z, aa, aR, aS, aT, ab, f, aU, ac int32
	var ad, u, D, aV, aW, aX, ae, af, aY, aZ, g, ag, ah, ai, aj, v int32
	var E, a0, a1, a2, ak, al, a3, a4, h, am, an, a5, ao, ap, aq, ar int32
	var w, as, at, e, i, au, av, x, aw, ax, p int32
	var a6 int64
	_, _, _ = aE, aG, aJ
	F = 0
	ay = m.G0
	b = ay - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	az = m.G1
	a6 = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a6
	if l3 == F {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto a
	}
	if y == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 47590
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 106664
	aH = m.G16
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, t+106044, b)
	a = m.M
a:
	V = m.G1
	Fn11072(m, V+47497, 122, V+1381)
	a = m.M
	p = 0
b:
	m.G0 = b + 80
	return p
c:
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < au {
		goto i
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = av
	if av != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		p = e
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aw {
		p = e
		goto b
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ax
	if ax != 0 {
		p = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	p = e
	goto b
t:
	Y = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[285])))
	C = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[287])))
	aQ = *(*int32)(unsafe.Add(a, uint32(C)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, aP, C, aQ)
	a = m.M
	if o == 0 {
		goto u
	}
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Z {
		f = o
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = Z + 1
	f = o
j:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aU
	ac = b + 68
	ad = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[288])))
	D = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[289])))
	if D != aV {
		goto v
	}
	ae = 24
w:
	af = *(*int32)(unsafe.Add(a, uint32(u+ae)))
	if af == 0 {
		goto k
	}
	aY = m.T0[af].(func(*base.Module, int32, int32, int32, int32) int32)(m, u, ac, -2147483646, 0)
	a = m.M
	g = aY
x:
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ag {
		goto l
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	if ah != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if g == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ai = b + 68
	aj = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[288])))
	E = *(*int32)(unsafe.Add(a, uint32(v)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[289])))
	if E != a0 {
		goto y
	}
	ak = 24
z:
	al = *(*int32)(unsafe.Add(a, uint32(v+ak)))
	if al == 0 {
		goto m
	}
	a3 = m.T0[al].(func(*base.Module, int32, int32, int32, int32) int32)(m, v, ai, -2147483646, 0)
	a = m.M
	h = a3
A:
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < am {
		goto n
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	if an != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if h == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	a5 = m.G9
	ao = Fn11069(m, a5, b+68, -2147483647)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ap {
		goto o
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aq
	if aq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	if ao != 0 {
		w = ao
		goto B
	}
d:
	ar = m.G1
	Fn11072(m, ar+47497, 136, ar+1381)
	a = m.M
	w = 0
B:
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		e = w
		i = c
		goto c
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = at
	if at != 0 {
		e = w
		i = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	e = w
	i = c
	goto c
e:
	X = m.G1
	Fn11072(m, X+47497, A, X+1381)
	a = m.M
	e = 0
	i = B
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = W + 1
C:
	l = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[283])))
	aM = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[284])))
	aN = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[285])))
	aO = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[286])))
	n = Fn11066(m, l+882720, 0, aL, c, aM, aN, aO)
	a = m.M
	if n != 0 {
		goto t
	}
	A = 129
	B = c
	goto e
q:
	aK = *(*int32)(unsafe.Add(a, uint32(s)+152))
	Q = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, s, 0)
	a = m.M
	if Q != 0 {
		c = Q
		goto p
	}
	R = 122
	S = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < T {
		A = R
		B = S
		goto e
	}
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(U))) = T + 1
	A = R
	B = U
	goto e
D:
	if d == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
f:
	J = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[281])))
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[282])))
	if K < 1 {
		goto q
	}
	aF = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if aF != 12 {
		goto q
	}
	L = m.G1
	N = K + -1
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[282]))) = N
	k = *(*int32)(unsafe.Add(a, uint32(L+1018564+N<<2)+680))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
	aG = m.Env.PyObject_Init(m, k, s)
	a = m.M
	m.Env.PyObject_GC_Track(m, k)
	a = m.M
	c = k
	goto p
g:
	if l2 != 1 {
		goto s
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < I {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = I + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	j = r
	goto f
h:
	aA = m.G1
	H = 0
	aB = Fn11118(m, l3, l1+l2<<2, b+64, b+60, l2, y, aA+47590, H)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aB < H {
		goto D
	}
	if l2 != 0 {
		j = d
		goto f
	}
	if d != 0 {
		j = d
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 47590
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 106664
	aC = m.G16
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, q+106044, b+32)
	a = m.M
	goto a
r:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < G {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = G + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto h
u:
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto G
	}
	aR = m.G20
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_GivenExceptionMatches(m, aa, aS)
	a = m.M
	if aT == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
G:
	ab = Fn11074(m, C)
	a = m.M
	if ab == 0 {
		goto d
	}
	f = ab
	goto j
k:
	aZ = m.Env.PyObject_VectorcallDict(m, u, ac, int32(-2147483646), int32(0))
	a = m.M
	g = aZ
	goto x
v:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(D)+85)))
	if aW&8 == 0 {
		goto k
	}
	aX = *(*int32)(unsafe.Add(a, uint32(D)+28))
	ae = aX
	goto w
m:
	a4 = m.Env.PyObject_VectorcallDict(m, v, ai, int32(-2147483646), int32(0))
	a = m.M
	h = a4
	goto A
y:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+85)))
	if a1&8 == 0 {
		goto m
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(E)+28))
	ak = a2
	goto z
}
func Fn11550(m *base.Module) int32 {
	a := m.M
	var S, b, w, c, n, T, U, V, W, X, x, h, Y, Z, aa, ab int32
	var ac, ad, y, i, ae, af, ag, ah, ai, aj, z, o, ak, al, am, an int32
	var ao, A, d, ap, aq, ar, as, at, au, av, B, e, aw, ax, ay, az int32
	var aA, aB, aC, C, f, aD, aE, aF, aG, aH, aI, aJ, D, g, aK, aL int32
	var aM, aN, aO, aP, aQ, E, p, aR, aS, aT, aU, aV, F, j, aW, aX int32
	var aY, aZ, a0, a1, G, k, a2, a3, a4, a5, a6, a7, H, q, a8, a9 int32
	var ba, bb, bc, I, l, bd, be, bf, bg, bh, bi, J, r, bj, bk, bl int32
	var bm, bn, K, s, bo, bp, bq, br, bs, L, N, O, u, P, v, Q int32
	var R, t int32
	S = m.G0
	b = S - 80
	m.G0 = b
	w = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		t = w
		goto b
	}
	n = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	U = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	V = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[292])))
	W = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[293])))
	X = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[294])))
	x = Fn11562(m, b+64, b+68, V, W, X, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[295]))) = x
	if x == 0 {
		goto a
	}
	h = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[292])))
	ac = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[298])))
	ad = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[299])))
	y = Fn11562(m, b+60, b+68, ab, ac, ad, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[300]))) = y
	if y == 0 {
		goto a
	}
	i = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[292])))
	ai = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[303])))
	aj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[304])))
	z = Fn11562(m, b+56, b+68, ah, ai, aj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[305]))) = z
	if z == 0 {
		goto a
	}
	o = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = al
	am = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[292])))
	an = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[307])))
	ao = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[308])))
	A = Fn11562(m, b+52, b+68, am, an, ao, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[309]))) = A
	if A == 0 {
		goto a
	}
	d = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = as
	at = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[292])))
	au = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[313])))
	av = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[314])))
	B = Fn11562(m, b+48, b+68, at, au, av, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[315]))) = B
	if B == 0 {
		goto a
	}
	e = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[292])))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[313])))
	aC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[317])))
	C = Fn11562(m, b+44, b+68, aA, aB, aC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[318]))) = C
	if C == 0 {
		goto a
	}
	f = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[292])))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[320])))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[314])))
	D = Fn11562(m, b+40, b+68, aH, aI, aJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[321]))) = D
	if D == 0 {
		goto a
	}
	g = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[292])))
	aP = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[320])))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[323])))
	E = Fn11562(m, b+36, b+68, aO, aP, aQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[324]))) = E
	if E == 0 {
		goto a
	}
	p = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[292])))
	aU = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[326])))
	aV = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[327])))
	F = Fn11562(m, b+32, b+68, aT, aU, aV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[328]))) = F
	if F == 0 {
		goto a
	}
	j = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[292])))
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[331])))
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[332])))
	G = Fn11562(m, b+28, b+68, aZ, a0, a1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[333]))) = G
	if G == 0 {
		goto a
	}
	k = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[292])))
	a6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[335])))
	a7 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[332])))
	H = Fn11562(m, b+24, b+68, a5, a6, a7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[336]))) = H
	if H == 0 {
		goto a
	}
	q = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[292])))
	bb = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[338])))
	bc = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[339])))
	I = Fn11562(m, b+20, b+68, ba, bb, bc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[340]))) = I
	if I == 0 {
		goto a
	}
	l = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[292])))
	bh = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[343])))
	bi = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[344])))
	J = Fn11562(m, b+16, b+68, bg, bh, bi, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[345]))) = J
	if J == 0 {
		goto a
	}
	r = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[292])))
	bm = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[347])))
	bn = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[348])))
	K = Fn11562(m, b+12, b+68, bl, bm, bn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[349]))) = K
	if K == 0 {
		goto a
	}
	s = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[292])))
	br = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[351])))
	bs = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[352])))
	L = Fn11562(m, b+8, b+68, bq, br, bs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[353]))) = L
	if L == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		t = 0
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	u = 0
	if O == u {
		R = u
		goto c
	}
	t = u
b:
	m.G0 = b + 80
	return t
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	t = R
	goto b
a:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		t = w
		goto b
	}
	v = -1
	Q = P + v
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		t = v
		goto b
	}
	R = v
	goto c
}
func Fn11705(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var au, b, G, av, o, H, w, I, x, J, aw, ax, y, K, z, L int32
	var p, ay, az, aA, aB, aC, N, A, B, O, aD, P, Q, C, e, f int32
	var aE, aF, aG, aH, R, S, aI, aJ, aK, D, aL, i, T, U, aM, aN int32
	var aO, V, c, aP, aQ, E, F, W, X, Y, Z, g, aa, j, ab, d int32
	var ac, ad, ae, af, ag, q, ah, aR, aS, k, ai, aj, ak, h, r, al int32
	var am, s, an, ao, l, t, aT, aU, aV, u, ap, aq, v, ar, as, at int32
	var n int32
	var aW int64
	_, _ = aA, aV
	au = m.G0
	b = au - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	G = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	aW = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[355])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aW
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
	H = l1 + l2<<2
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 80825
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 29040
	ay = m.G16
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, p+106044, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ar {
		goto g
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = as
	if as != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	at = m.G1
	Fn11639(m, at+80789, 85, at+934)
	a = m.M
	n = 0
e:
	m.G0 = b + 80
	return n
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		goto d
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	if aq != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 80825
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 29040
	aT = m.G16
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, t+106044, b+32)
	a = m.M
	goto c
u:
	l = e + 2
	goto b
v:
	l = e + 3
	goto b
f:
	S = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aK = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[356])))
	D = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[357])))
	aL = *(*int32)(unsafe.Add(a, uint32(D)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aK, D, aL)
	a = m.M
	if i == 0 {
		goto w
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		c = i
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = T + 1
	c = i
l:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aQ = m.G32
	if aP == aQ {
		goto x
	}
	g = 0
	aa = b + 60
	j = c
	ab = -2147483647
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	d = Fn11636(m, j, aa, ab)
	a = m.M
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
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ae {
		goto m
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = af
	if af != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	if d == 0 {
		goto a
	}
	ag = m.Env.PySequence_Contains(m, d, aJ)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if ag < 0 {
		goto z
	}
	if 1073741823 < q {
		goto n
	}
	ah = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	aR = m.G14
	aS = m.G26
	if ag == 1 {
		goto A
	}
	k = aR
B:
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ai {
		h = k
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ai + 1
	h = k
o:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		goto i
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = am
	if am != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
i:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		n = h
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < an {
		n = h
		goto e
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ao
	if ao != 0 {
		n = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	n = h
	goto e
p:
	N = (2 - l2) & 3
	if N == 0 {
		C = l2
		goto C
	}
	A = l2
	B = b + 72 + l2<<2
	O = N
D:
	aD = *(*int32)(unsafe.Add(a, uint32(B)))
	if aD == 0 {
		l = A
		goto b
	}
	P = A + 1
	Q = O + -1
	if Q != 0 {
		A = P
		B = B + 4
		O = Q
		goto D
	}
	C = P
C:
	if uint32(l2+1) < 3 {
		goto f
	}
	e = C
	f = b + 72 + C<<2
E:
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if aE == 0 {
		l = e
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aF != 0 {
		goto F
	}
	l = e + 1
	goto b
r:
	aB = m.G1
	aC = Fn11679(m, l3, H, b+56, b+72, l2, o, aB+80825)
	a = m.M
	if aC < 0 {
		goto c
	}
	goto p
j:
	if l2 != 2 {
		goto t
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto f
k:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	aw = m.G1
	ax = Fn11679(m, l3, H, b+56, b+72, l2, o, aw+80825)
	a = m.M
	if ax < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto p
s:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto k
F:
	aG = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aG == 0 {
		goto u
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aH == 0 {
		goto v
	}
	R = e + 4
	if R != 2 {
		e = R
		f = f + 16
		goto E
	}
	goto f
a:
	ak = m.G1
	Fn11639(m, ak+80789, 87, ak+934)
	a = m.M
	h = 0
	goto o
w:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto K
	}
	aM = m.G20
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_GivenExceptionMatches(m, U, aN)
	a = m.M
	if aO == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	V = Fn11645(m, D)
	a = m.M
	if V == 0 {
		goto a
	}
	c = V
	goto l
x:
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
L:
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < X {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = X + 1
M:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto q
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	g = F
	aa = b + 56
	j = E
	ab = 2
	goto y
z:
	if 1073741823 < q {
		goto a
	}
	aj = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
A:
	k = aS
	goto B
}
func Fn11963(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, aL, b, aM, C, D, S, aN, aO, g, v, aP, aQ, aR, w, T int32
	var e, aS, aT, U, x, aU, aV, aW, V, W, X, Y, Z, h, aa, aX int32
	var aY, c, E, ab, ac, ad, aZ, ae, a0, a1, a2, a3, j, af, k, a4 int32
	var a5, d, a6, y, a7, a8, a9, ag, i, ba, bb, l, ah, ai, bc, bd int32
	var F, G, aj, ak, al, am, an, H, n, ao, o, ap, aq, ar, as, p int32
	var I, at, au, av, aw, z, q, r, s, ax, ay, az, aA, aB, aC, aD int32
	var aE, aF, aG, J, t, K, L, N, O, aH, be, P, Q, A, aI, f int32
	var B, aJ, aK, u int32
	var bf int64
	_, _, _ = aR, aW, a3
	R = 0
	aL = m.G0
	b = aL - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	aM = m.G1
	bf = *(*int64)(unsafe.Add(a, uint32(aM)+uint32(_consts[358])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bf
	if l3 == R {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto a
	}
	if C == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x + 54544
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x + 106664
	aU = m.G16
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, x+106044, b+16)
	a = m.M
a:
	Z = m.G1
	Fn11761(m, Z+54534, 153, Z+1278)
	a = m.M
	u = 0
c:
	m.G0 = b + 80
	return u
b:
	B = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if B == 0 {
		u = f
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aJ {
		u = f
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aK
	if aK != 0 {
		u = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	u = f
	goto c
k:
	if 1073741823 < P {
		f = A
		goto b
	}
	aI = P + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aI
	if aI != 0 {
		f = A
		goto b
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	f = A
	goto b
f:
	Fn11720(m, J)
	a = m.M
	Fn11720(m, L)
	a = m.M
	Fn11720(m, O)
	a = m.M
	Fn11720(m, K)
	a = m.M
	aH = m.G1
	Fn11761(m, aH+54534, N, aH+1278)
	a = m.M
	if t != 0 {
		goto u
	}
	f = 0
	goto b
l:
	J = aC
	t = 0
	K = aD
	L = aE
	N = aF
	O = aG
	goto f
m:
	aB = 0
	aC = aB
	aD = aB
	aE = ay
	aF = az
	aG = aA
	goto l
g:
	aa = 155
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[359])))
	c = m.Env.PyUnicode_Split(m, h, aY, int32(-1))
	a = m.M
	if c != 0 {
		goto v
	}
	E = 0
	aC = h
	aD = E
	aE = E
	aF = aa
	aG = E
	goto l
w:
	X = m.Env.PyObject_Str(m, e)
	a = m.M
	if X != 0 {
		h = X
		goto g
	}
	Y = 0
	ay = Y
	az = 155
	aA = Y
	goto m
x:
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
h:
	aS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aT = m.G33
	if aS != aT {
		goto w
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		h = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = U + 1
	h = e
	goto g
i:
	if l2 != 1 {
		goto t
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < T {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = T + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	e = w
	goto h
j:
	aN = m.G1
	aO = Fn11947(m, l3, l1+l2<<2, b+72, b+68, l2, C, aN+54544)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aO < 0 {
		goto x
	}
	if l2 != 0 {
		e = g
		goto h
	}
	if g != 0 {
		e = g
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v + 54544
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v + 106664
	aP = m.G16
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, v+106044, b+48)
	a = m.M
	goto a
s:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < S {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = S + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	goto j
v:
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto n
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aZ = m.G11
	if ad != aZ {
		ae = m.G1
		a0 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = ae + 7995
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = a0
		a1 = m.G16
		a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
		a3 = m.Env.PyErr_Format(m, a2, ae+28805, b)
		a = m.M
		ay = c
		az = aa
		aA = 0
		goto m
	}
	j = 0
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if af != -1 {
		goto A
	}
	q = j
	r = 156
	s = 0
d:
	ax = 0
	J = ax
	t = c
	K = ax
	L = q
	N = r
	O = s
	goto f
A:
	if af < 3 {
		goto B
	}
	k = 157
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[360])))
	d = Fn11756(m, a5)
	a = m.M
	if d == 0 {
		z = j
		goto e
	}
	a6 = m.G1
	y = m.Env.PyObject_Repr(m, e)
	a = m.M
	if y == 0 {
		q = j
		r = k
		s = d
		goto d
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[361])))
	a8 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	a9 = m.G33
	if a8 == a9 {
		i = y
		goto C
	}
	ag = Fn11948(m, y, a7)
	a = m.M
	if ag == 0 {
		q = j
		r = k
		s = d
		goto d
	}
	i = ag
C:
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[362])))
	l = m.Env.PyUnicode_Concat(m, bb, i)
	a = m.M
	if l != 0 {
		goto D
	}
	J = 0
	t = c
	K = i
	L = j
	N = k
	O = d
	goto f
e:
	q = z
	r = k
	s = 0
	goto d
B:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if av <= 1073741823 {
		goto E
	}
	f = c
	goto b
D:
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
	bc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bd = m.G32
	if bc == bd {
		goto F
	}
	an = b + 76
	H = 0
	n = d
	ao = -2147483647
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	o = Fn11754(m, n, an, ao)
	a = m.M
	Fn11720(m, H)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ap {
		goto p
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aq
	if aq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	ar = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ar {
		goto q
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = as
	if as != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	p = 0
	if o == p {
		z = p
		goto e
	}
	I = 0
	Fn11795(m, o, I, I, I)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < at {
		z = p
		goto e
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = au
	if au != 0 {
		z = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	q = p
	r = k
	s = 0
	goto d
F:
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aj {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aj + 1
H:
	ak = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ak {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ak + 1
I:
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
	an = b + 72
	H = G
	n = F
	ao = 2
	goto G
E:
	aw = av + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	P = aw
	Q = c
	A = c
	goto k
u:
	be = *(*int32)(unsafe.Add(a, uint32(t)))
	P = be
	Q = t
	A = 0
	goto k
}
func Fn12129(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, b, D, au, k, E, v, F, w, G, av, aw, x, H, y, I int32
	var l, ax, ay, az, aA, aB, J, z, A, K, aC, L, N, B, e, f int32
	var aD, aE, aF, aG, O, aH, P, g, aI, Q, aJ, aK, c, aL, R, aM int32
	var S, aN, aO, T, aP, aQ, aR, aS, U, V, i, W, X, aT, Y, Z int32
	var n, C, aU, aV, aW, aa, ab, aX, aY, d, ac, ad, aZ, a0, o, p int32
	var ae, af, ag, ah, ai, aj, h, q, ak, al, am, an, j, r, a1, a2 int32
	var a3, s, ao, ap, t, aq, ar, as, u int32
	var a4 int64
	_, _ = az, a3
	at = m.G0
	b = at - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	D = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = au
	a4 = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a4
	if l3 == 0 {
		goto k
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto c
	}
	if k == 0 {
		goto k
	}
	E = l1 + l2<<2
	switch l2 {
	case 0:
		goto r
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 9421
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 29040
	ax = m.G16
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, l+106044, b)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if t == 0 {
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aq {
		goto f
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ar
	if ar != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	as = m.G1
	Fn11761(m, as+9403, 1241, as+1278)
	a = m.M
	u = 0
g:
	m.G0 = b + 80
	return u
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if s == 0 {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ao {
		goto d
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ap
	if ap != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 9421
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 29040
	a1 = m.G16
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, r+106044, b+32)
	a = m.M
	goto c
u:
	j = e + 2
	goto b
v:
	j = e + 3
	goto b
e:
	aH = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[365])))
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aI)+72))
	if Q == 0 {
		goto w
	}
	aJ = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, g, P)
	a = m.M
	c = aJ
x:
	if c == 0 {
		goto a
	}
	aL = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[366])))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aM)+64))
	if S == 0 {
		goto y
	}
	aN = m.G1
	aO = m.Env.Py_EnterRecursiveCall(m, aN+14034)
	a = m.M
	if aO != 0 {
		goto h
	}
	T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, c, R, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if T != 0 {
		i = T
		goto m
	}
	aP = m.Env.PyErr_Occurred(m)
	a = m.M
	if aP != 0 {
		goto h
	}
	aQ = m.G1
	aR = m.G24
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	m.Env.PyErr_SetString(m, aS, aQ+52899)
	a = m.M
h:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto a
	}
	ai = c
z:
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
a:
	aj = m.G1
	Fn11761(m, aj+9403, 1252, aj+1278)
	a = m.M
	h = 0
i:
	q = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if q == 0 {
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		goto j
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = al
	if al != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < am {
		u = h
		goto g
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	if an != 0 {
		u = h
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	u = h
	goto g
n:
	J = (2 - l2) & 3
	if J == 0 {
		B = l2
		goto A
	}
	z = l2
	A = b + 56 + l2<<2
	K = J
B:
	aC = *(*int32)(unsafe.Add(a, uint32(A)))
	if aC == 0 {
		j = z
		goto b
	}
	L = z + 1
	N = K + -1
	if N != 0 {
		z = L
		A = A + 4
		K = N
		goto B
	}
	B = L
A:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = B
	f = b + 56 + B<<2
C:
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if aD == 0 {
		j = e
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aE != 0 {
		goto D
	}
	j = e + 1
	goto b
r:
	aA = m.G1
	aB = Fn11947(m, l3, E, b+64, b+56, l2, k, aA+9421)
	a = m.M
	if aB < 0 {
		goto c
	}
	goto n
k:
	if l2 != 2 {
		goto t
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < H {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = H + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < I {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = I + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto e
l:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	av = m.G1
	aw = Fn11947(m, l3, E, b+64, b+56, l2, k, av+9421)
	a = m.M
	if aw < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
s:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	goto l
D:
	aF = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aF == 0 {
		goto u
	}
	aG = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aG == 0 {
		goto v
	}
	O = e + 4
	if O != 2 {
		e = O
		f = f + 16
		goto C
	}
	goto e
w:
	aK = m.Env.PyObject_GetAttr(m, g, P)
	a = m.M
	c = aK
	goto x
m:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto o
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	aT = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	Y = b + 68
	Z = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[367])))
	C = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[368])))
	if C != aU {
		goto I
	}
	aa = 24
J:
	ab = *(*int32)(unsafe.Add(a, uint32(n+aa)))
	if ab == 0 {
		goto p
	}
	aX = m.T0[ab].(func(*base.Module, int32, int32, int32, int32) int32)(m, n, Y, -2147483646, 0)
	a = m.M
	d = aX
K:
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
	if d == 0 {
		goto a
	}
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[369])))
	o = m.Env.PyUnicode_Join(m, a0, d)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		goto L
	}
	if 1073741823 < p {
		h = o
		goto i
	}
	ae = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		h = o
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = o
	goto i
y:
	U = 0
	V = m.Env.PyObject_Call(m, c, R, U)
	a = m.M
	if V == U {
		goto h
	}
	i = V
	goto m
p:
	aY = m.Env.PyObject_VectorcallDict(m, n, Y, int32(-2147483646), int32(0))
	a = m.M
	d = aY
	goto K
I:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(C)+85)))
	if aV&8 == 0 {
		goto p
	}
	aW = *(*int32)(unsafe.Add(a, uint32(C)+28))
	aa = aW
	goto J
L:
	if 1073741823 < p {
		goto a
	}
	af = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af != 0 {
		goto a
	}
	ai = d
	goto z
}
func Fn12145(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, ax, b, ay, A, B, E, az, aA, l, u, aB, aC, aD, v, F int32
	var e, aE, G, aF, H, aG, w, aH, aI, aJ, I, J, aK, j, K, C int32
	var aL, L, aM, N, aN, aO, n, O, p, P, Q, R, S, aP, T, x int32
	var aQ, aR, aS, U, d, V, W, aT, X, aU, Y, aV, aW, c, q, r int32
	var Z, aX, aa, ab, ac, y, aY, aZ, ad, a0, a1, a2, a3, o, a4, a5 int32
	var k, ae, af, ag, ah, a6, a7, ai, a8, a9, aj, ak, al, am, an, ao int32
	var ap, aq, ar, as, f, g, h, i, at, s, z, au, av, aw, t int32
	var ba int64
	_, _ = aD, aJ
	D = 0
	ax = m.G0
	b = ax - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	ay = m.G1
	ba = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[370])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ba
	if l3 == D {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto b
	}
	if A == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 89210
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 106664
	aH = m.G16
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, w+106044, b)
	a = m.M
b:
	aw = m.G1
	Fn11761(m, aw+89186, 1427, aw+1278)
	a = m.M
	t = 0
c:
	m.G0 = b + 80
	return t
i:
	K = 1428
	if j != 0 {
		goto t
	}
	C = 0
	f = C
	g = C
	h = C
	i = K
a:
	Fn11720(m, h)
	a = m.M
	Fn11720(m, g)
	a = m.M
	Fn11720(m, f)
	a = m.M
	at = m.G1
	Fn11761(m, at+89186, i, at+1278)
	a = m.M
	s = 0
u:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		t = s
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < au {
		t = s
		goto c
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = av
	if av != 0 {
		t = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	t = s
	goto c
v:
	aK = m.Env.PyObject_GetAttr(m, e, G)
	a = m.M
	j = aK
	goto i
w:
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
d:
	aE = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[371])))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aF)+72))
	if H == 0 {
		goto v
	}
	aG = m.T0[H].(func(*base.Module, int32, int32) int32)(m, e, G)
	a = m.M
	j = aG
	goto i
g:
	if l2 != 1 {
		goto s
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	e = v
	goto d
h:
	az = m.G1
	aA = Fn11947(m, l3, l1+l2<<2, b+64, b+60, l2, A, az+89210)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aA < 0 {
		goto w
	}
	if l2 != 0 {
		e = l
		goto d
	}
	if l != 0 {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 89210
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 106664
	aB = m.G16
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, u+106044, b+32)
	a = m.M
	goto b
r:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < E {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = E + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	goto h
t:
	aL = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[372])))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aM)+72))
	if N == 0 {
		goto z
	}
	aN = m.T0[N].(func(*base.Module, int32, int32) int32)(m, e, L)
	a = m.M
	n = aN
A:
	if n != 0 {
		goto B
	}
	O = 0
	f = O
	g = O
	h = j
	i = K
	goto a
z:
	aO = m.Env.PyObject_GetAttr(m, e, L)
	a = m.M
	n = aO
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	p = Fn11754(m, j, b+68, -2147483647)
	a = m.M
	if p == 0 {
		f = 0
		g = n
		h = j
		i = 1428
		goto a
	}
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
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	aP = m.G1
	T = 0
	x = m.Env.PyObject_Str(m, p)
	a = m.M
	if x == T {
		goto l
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[361])))
	aR = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aS = m.G33
	if aR == aS {
		d = x
		goto C
	}
	U = Fn11948(m, x, aQ)
	a = m.M
	if U == 0 {
		goto l
	}
	d = U
C:
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < V {
		goto m
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = W
	if W != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
m:
	aT = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[373])))
	aU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aU)+72))
	if Y == 0 {
		goto D
	}
	aV = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, e, X)
	a = m.M
	c = aV
E:
	q = 1429
	r = 0
	if c != 0 {
		goto F
	}
	f = 0
	g = d
	h = r
	i = q
	goto a
l:
	f = p
	g = 0
	h = T
	i = 1428
	goto a
D:
	aW = m.Env.PyObject_GetAttr(m, e, X)
	a = m.M
	c = aW
	goto E
F:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+87)))
	if aX&1 == 0 {
		goto G
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		o = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aa + 1
	o = c
e:
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[374])))
	k = m.Env.PyObject_Format(m, o, a5)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ae {
		goto n
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = af
	if af != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	if k == 0 {
		f = c
		g = d
		h = r
		i = q
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto o
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[359])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	ai = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ak = 25
	al = 31
	am = 2
	an = 7
	ao = Fn11991(m, b+64, 3, a8+a9+1, aj<<(uint(ak)%32)>>(uint(al)%32)+int32(uint32(aj)>>(uint(am)%32))&an|(ai<<(uint(ak)%32)>>(uint(al)%32)+int32(uint32(ai)>>(uint(am)%32))&an))
	a = m.M
	if ao != 0 {
		goto H
	}
	f = 0
	g = d
	h = k
	i = 1428
	goto a
G:
	ab = *(*int32)(unsafe.Add(a, uint32(Z)+48))
	if ab == 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+64))
	if ac == 0 {
		goto f
	}
	y = m.T0[ac].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if y == 0 {
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aZ = m.G27
	if aY == aZ {
		o = y
		goto e
	}
	ad = Fn12073(m, y)
	a = m.M
	if ad != 0 {
		o = ad
		goto e
	}
	f = c
	g = d
	h = r
	i = q
	goto a
f:
	a0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a0 != 0 {
		f = c
		g = d
		h = r
		i = q
		goto a
	}
	a1 = m.G1
	a2 = m.G16
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	m.Env.PyErr_SetString(m, a3, a1+76905)
	a = m.M
	f = c
	g = d
	h = r
	i = q
	goto a
H:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto p
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ar {
		goto q
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = as
	if as != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	s = ao
	goto u
}
func Fn12301(m *base.Module) int32 {
	a := m.M
	var F, b, q, f, g, G, H, I, J, K, L, N, O, P, Q, R int32
	var r, l, S, T, U, V, W, s, i, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, t, d, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int32
	var as, at, au, av, aw, ax, u, c, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, v, e, aR, aS, aT int32
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, w, h, a4, a5, a6, a7 int32
	var a8, a9, ba, bb, bc, bd, x, j, be, bf, bg, bh, bi, bj, bk, bl int32
	var bm, y, k, bn, bo, bp, bq, br, bs, bt, bu, z, A, B, o, C int32
	var p, D, E, n int32
	var bv, bw, bx, by, bz, bA, bB int64
	F = m.G0
	b = F - 128
	m.G0 = b
	q = -1
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == 0 {
		n = q
		goto b
	}
	g = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = G
	H = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	I = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	K = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	L = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	N = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	O = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[382])))
	P = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[383])))
	Q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[384])))
	R = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R
	r = Fn12327(m, b+44, b+48, O, P, Q, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[386]))) = r
	if r == 0 {
		goto a
	}
	l = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[387])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[382])))
	V = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[388])))
	W = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[389])))
	s = Fn12327(m, b+40, b+48, U, V, W, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[390]))) = s
	if s == 0 {
		goto a
	}
	i = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[391])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[392])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[393])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[394])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[382])))
	ae = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[395])))
	af = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[396])))
	t = Fn12327(m, b+36, b+48, ad, ae, af, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[397]))) = t
	if t == 0 {
		goto a
	}
	d = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[391])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[398])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[399])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[400])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[392])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[401])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = al
	am = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[402])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	an = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[403])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[404])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[405])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[406])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[393])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = as
	at = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[407])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = at
	bv = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bv
	au = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[409])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = au
	av = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[382])))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[410])))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[411])))
	u = Fn12327(m, b+32, b+48, av, aw, ax, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[412]))) = u
	if u == 0 {
		goto a
	}
	c = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[413])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[399])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[414])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aA
	bw = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[415])))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = bw
	aB = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[416])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB
	bx = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[417])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bx
	aC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[391])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[398])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[419])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[420])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[421])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[422])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[423])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[424])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[425])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[426])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[382])))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[427])))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[428])))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[429])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aQ
	v = Fn12327(m, b+28, b+48, aN, aO, aP, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[430]))) = v
	if v == 0 {
		goto a
	}
	e = m.G1
	by = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[413])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = by
	aR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aR
	bz = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[417])))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = bz
	aS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[391])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[398])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[432])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[421])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[402])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[424])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[425])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[426])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[433])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[382])))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[434])))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[435])))
	w = Fn12327(m, b+24, b+48, a1, a2, a3, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[436]))) = w
	if w == 0 {
		goto a
	}
	h = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[415])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a5
	bA = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[437])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bA
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[438])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[399])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[439])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[382])))
	bb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[383])))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[440])))
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[441])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bd
	x = Fn12327(m, b+20, b+48, ba, bb, bc, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[442]))) = x
	if x == 0 {
		goto a
	}
	j = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[391])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[417])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[443])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[398])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[444])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[382])))
	bl = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[445])))
	bm = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[446])))
	y = Fn12327(m, b+16, b+48, bk, bl, bm, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[447]))) = y
	if y == 0 {
		goto a
	}
	k = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[391])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[448])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[443])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bq
	bB = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[398])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bB
	br = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[449])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[382])))
	bt = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[450])))
	bu = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[451])))
	z = Fn12327(m, b+12, b+48, bs, bt, bu, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[452]))) = z
	if z == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < A {
		n = 0
		goto b
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	o = 0
	if B == o {
		E = o
		goto c
	}
	n = o
b:
	m.G0 = b + 128
	return n
c:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	n = E
	goto b
a:
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < C {
		n = q
		goto b
	}
	p = -1
	D = C + p
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if D != 0 {
		n = p
		goto b
	}
	E = p
	goto c
}
