//go:build !arm64 && !amd64

package p140

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p139"
	"unsafe"
)

func Fn1083(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ai, g, b, aj, ak, q, al, am, an, e, C, ao, ap, aq, D, E int32
	var ar, as, F, G, r, k, at, H, I, s, au, av, l, c, h, f int32
	var aw, ax, J, ay, t, K, u, L, N, v, w, O, P, az, aA, aB int32
	var Q, R, S, T, U, x, V, n, W, X, aC, d, Y, aD, aE, aF int32
	var Z, aG, aa, ab, ac, y, ad, aH, ae, o, af, ag, z, i, j, A int32
	var aI, ah, p, B int32
	_, _ = aq, aF
	ai = m.G0
	g = ai - 32
	m.G0 = g
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aj {
	case 0:
		goto m
	case 1:
		goto n
	default:
		B = 0
	}
h:
	m.G0 = g + 32
	return B
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn882(m, l0)
	a = m.M
	B = p
	goto h
a:
	Fn836(m, j)
	a = m.M
	Fn836(m, i)
	a = m.M
	A = 0
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aI == A {
		p = A
		goto b
	}
	ah = m.G1
	Fn1063(m)
	a = m.M
	Fn868(m, ah+26603, 1132, ah+2649)
	a = m.M
	p = A
	goto b
e:
	i = z
	j = 0
	goto a
c:
	f = l
o:
	if h != 0 {
		goto p
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = m.G32
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aw != ax {
		goto q
	}
	if J <= f {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+12))
	t = *(*int32)(unsafe.Add(a, uint32(ay+f<<2)))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if K < 1073741824 {
		N = K
		v = t
		goto i
	}
	w = t
j:
	x = f + 1
	V = w
r:
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = V
	if n == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	if X != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	if d != 0 {
		goto s
	}
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = Y + 73241
	aD = m.G13
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, Y+57119, g+16)
	a = m.M
t:
	i = 0
	j = c
	goto a
n:
	I = *(*int32)(unsafe.Add(a, uint32(b)+20))
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	if l2 == s {
		i = s
		j = I
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+28))
	av = *(*int32)(unsafe.Add(a, uint32(b)+24))
	l = av
	c = I
	h = au
	goto c
m:
	ak = m.G5
	if l2 == ak {
		goto u
	}
	q = 0
	if l2 == q {
		z = q
		goto e
	}
	al = m.G1
	am = m.G12
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	m.Env.PyErr_SetString(m, an, al+27013)
	a = m.M
	z = q
	goto e
u:
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e == 0 {
		C = m.G1
		*(*int32)(unsafe.Add(a, uint32(g))) = C + 97487
		ao = m.G38
		ap = *(*int32)(unsafe.Add(a, uint32(ao)))
		aq = m.Env.PyErr_Format(m, ap, C+7505, g)
		a = m.M
		D = 0
		i = D
		j = D
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ar = m.G32
	if E == ar {
		goto v
	}
	as = m.G31
	if E != as {
		goto w
	}
v:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if F <= 1073741823 {
		goto x
	}
	l = 0
	c = e
	h = 0
	goto c
w:
	r = 0
	k = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if k == r {
		z = r
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(k)+4))
	H = *(*int32)(unsafe.Add(a, uint32(at)+112))
	if H == 0 {
		i = r
		j = k
		goto a
	}
	l = -1
	c = k
	h = H
	goto c
x:
	*(*int32)(unsafe.Add(a, uint32(e))) = F + 1
	G = 0
	l = G
	c = e
	h = G
	goto c
y:
	y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ad {
		ae = y
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ad + 1
	aH = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ae = aH
z:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < af {
		goto g
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ag
	if ag != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	B = ae
	goto h
s:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Z + 1
A:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aa = m.Env.PyObject_IsSubclass(m, d, aG)
	a = m.M
	if aa == -1 {
		i = d
		j = c
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto k
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if aa == 0 {
		f = x
		goto o
	}
	goto y
d:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto l
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	S = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < T {
		p = S
		goto b
	}
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(U))) = T + 1
	p = U
	goto b
p:
	O = m.T0[h].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if O != 0 {
		x = f
		V = O
		goto r
	}
	P = m.Env.PyErr_Occurred(m)
	a = m.M
	if P == 0 {
		goto d
	}
	az = m.G23
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = Fn893(m, P, aA)
	a = m.M
	if aB == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(v))) = N + 1
	w = v
	goto j
q:
	if J <= f {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+16+f<<2)))
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < L {
		w = u
		goto j
	}
	N = L
	v = u
	goto i
}
func Fn1507(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn1241(m, l0)
	a = m.M
	W = k
	goto r
a:
	j = 0
	Fn1174(m, j)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aw == j {
		k = j
		goto b
	}
	V = m.G1
	Fn1446(m)
	a = m.M
	Fn1222(m, V+84134, b, V+1806)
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
	aa = m.G12
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	m.Env.PyErr_SetString(m, ab, Z+27013)
	a = m.M
	b = u
	goto a
w:
	v = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[0])))
	l = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[1])))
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
	ae = m.G16
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_GivenExceptionMatches(m, x, af)
	a = m.M
	if ag != 0 {
		goto y
	}
	b = 697
	goto a
j:
	y = Fn1225(m, l)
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
	ah = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[0])))
	n = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[2])))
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
	aj = m.G16
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_GivenExceptionMatches(m, B, ak)
	a = m.M
	if al != 0 {
		goto A
	}
	b = 698
	goto a
k:
	C = Fn1225(m, n)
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
	am = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[0])))
	o = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[3])))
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
	ao = m.G16
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_GivenExceptionMatches(m, F, ap)
	a = m.M
	if aq != 0 {
		goto C
	}
	b = 699
	goto a
l:
	G = Fn1225(m, o)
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
	H = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[4])))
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
func Fn1513(m *base.Module, l0 int32, l1 int32) int32 {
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
	J = m.G29
	if h != J {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = m.G29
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
	ag = m.G28
	if h != ag {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = m.G28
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
	N = m.G28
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
	S = m.G29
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
	U = m.G37
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if U != q {
		b = q
		goto a
	}
	V = m.G37
	r = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < r {
		goto b
	}
	W = m.G37
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = s
	if s != 0 {
		goto b
	}
	X = m.G37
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
	ad = m.G12
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, ac+104678, c)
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
	ar = m.G37
	D = m.T0[C].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if ar != D {
		b = D
		goto a
	}
	as = m.G37
	E = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < E {
		goto c
	}
	at = m.G37
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = F
	if F != 0 {
		goto c
	}
	au = m.G37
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
	aA = m.G12
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, az+104678, c+16)
	a = m.M
	b = 0
	goto a
l:
	ao = m.G29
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
	am = m.G28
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
func Fn1768(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, W, b, X, q, r, z, Y, Z, e, l, aa, ab, ac, n, A int32
	var c, B, ad, s, ae, g, C, o, af, ag, ah, D, E, F, G, ai int32
	var aj, ak, t, al, u, h, H, I, J, K, L, N, am, v, an, i int32
	var O, P, Q, ao, ap, aq, w, ar, x, f, R, p, as, at, j, S int32
	var T, d, U, V, k int32
	var au int64
	_, _ = ac, ah
	y = 0
	W = m.G0
	b = W - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	X = m.G1
	au = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = au
	if l3 == y {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto a
	}
	if q == 0 {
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
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 44214
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 104833
	af = m.G12
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, o+104287, b)
	a = m.M
a:
	L = m.G1
	Fn1622(m, L+44195, 477, L+2331)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
b:
	if c == 0 {
		k = d
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		k = d
		goto c
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		k = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = d
	goto c
d:
	T = m.G1
	Fn1622(m, T+44195, 478, T+2331)
	a = m.M
	d = 0
	goto b
f:
	N = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[6])))
	v = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[8])))
	an = *(*int32)(unsafe.Add(a, uint32(v)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, am, v, an)
	a = m.M
	if i == 0 {
		goto o
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		p = i
		goto g
	}
	P = O + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	x = P
	f = i
p:
	if 1073741823 < x {
		p = f
		goto g
	}
	R = x + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	if R != 0 {
		p = f
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	p = f
g:
	as = m.G10
	at = m.G9
	if c == p {
		goto q
	}
	j = as
r:
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		d = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = S + 1
	d = j
	goto b
h:
	I = m.G9
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < J {
		d = I
		goto b
	}
	K = m.G9
	*(*int32)(unsafe.Add(a, uint32(K))) = J + 1
	d = K
	goto b
k:
	if 1073741823 < u {
		goto l
	}
	H = u + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	if c != h {
		goto f
	}
	goto h
s:
	G = m.Env.PyErr_Occurred(m)
	a = m.M
	if G == 0 {
		goto t
	}
	ai = m.G16
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_GivenExceptionMatches(m, G, aj)
	a = m.M
	if ak == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
t:
	t = Fn1634(m, s)
	a = m.M
	if t == 0 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	u = al
	h = t
	goto k
u:
	F = C + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	u = F
	h = g
	goto k
v:
	if e == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
e:
	B = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[6])))
	s = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[7])))
	ae = *(*int32)(unsafe.Add(a, uint32(s)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, ad, s, ae)
	a = m.M
	if g == 0 {
		goto s
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if C < 1073741824 {
		goto u
	}
	if c == g {
		goto h
	}
	goto f
i:
	if l2 != 1 {
		goto n
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < A {
		c = n
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = A + 1
	c = n
	goto e
j:
	Y = m.G1
	Z = Fn1721(m, l3, l1+l2<<2, b+64, b+76, l2, q, Y+44214)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z < 0 {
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 44214
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 104833
	aa = m.G12
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, l+104287, b+32)
	a = m.M
	goto a
m:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < z {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = z + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto j
l:
	if c != h {
		goto f
	}
	goto h
o:
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q == 0 {
		goto x
	}
	ao = m.G16
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_GivenExceptionMatches(m, Q, ap)
	a = m.M
	if aq == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
x:
	w = Fn1634(m, v)
	a = m.M
	if w == 0 {
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(w)))
	x = ar
	f = w
	goto p
q:
	j = at
	goto r
}
func Fn2786(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, S, b, T, n, i, U, V, g, W, o, w, X, p, x, j int32
	var Y, Z, aa, y, z, A, B, q, c, d, C, ab, ac, ad, ae, h int32
	var af, ag, r, ah, ai, aj, ak, D, E, F, G, H, e, al, am, an int32
	var ao, ap, s, I, J, K, aq, ar, as, t, L, at, N, O, u, k int32
	var P, f, Q, R, l int32
	var au int64
	_ = aa
	v = 0
	S = m.G0
	b = S - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v
	T = m.G1
	au = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = au
	if l3 == v {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n <= -1 {
		goto a
	}
	if n == 0 {
		goto h
	}
	if l2 != 0 {
		goto i
	}
	i = 0
	U = m.G1
	V = Fn2754(m, l3, l1+l2<<2, b+32, i, b+44, i, n, U+71264, i)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if V < i {
		goto o
	}
	if g != 0 {
		c = g
		goto e
	}
	W = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[10])))
	w = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741824 <= w {
		c = o
		goto e
	}
	B = w
	q = o
p:
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
	c = q
e:
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		goto q
	}
	C = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[11])))
	ac = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[12])))
	ad = m.Env.PyDict_SetItem(m, d, ab, ac)
	a = m.M
	if ad < 0 {
		goto r
	}
	ae = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[10])))
	af = m.G5
	if h != af {
		goto s
	}
	ag = m.G5
	if c != ag {
		goto c
	}
d:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if N <= 1073741823 {
		goto t
	}
	f = d
b:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		l = f
		goto f
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		l = f
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = f
f:
	m.G0 = b + 48
	return l
a:
	A = m.G1
	Fn2648(m, A+71238, 455, A+2613)
	a = m.M
	l = 0
	goto f
o:
	if g == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	if z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 71264
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 21920
	Y = m.G12
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, j+104287, b)
	a = m.M
	goto a
h:
	if l2 != 0 {
		goto i
	}
	X = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[10])))
	x = *(*int32)(unsafe.Add(a, uint32(p)))
	if x < 1073741824 {
		B = x
		q = p
		goto p
	}
	c = p
	goto e
j:
	if 1073741823 < u {
		f = k
		goto b
	}
	P = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		f = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = k
	goto b
g:
	L = m.G1
	Fn2648(m, L+71238, t, L+2613)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	u = at
	k = 0
	goto j
k:
	if K == 0 {
		goto d
	}
	aq = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[13])))
	as = m.Env.PyDict_SetItem(m, d, ar, c)
	a = m.M
	if 0 <= as {
		goto d
	}
	t = 465
	goto g
c:
	H = 463
	e = m.Env.PyObject_RichCompare(m, c, h, int32(3))
	a = m.M
	if e == 0 {
		t = H
		goto g
	}
	al = m.G9
	if e == al {
		goto l
	}
	am = m.G10
	if e == am {
		goto l
	}
	an = m.G5
	if e != an {
		goto u
	}
l:
	ao = m.G9
	s = base.B2i32(e == ao)
v:
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < I {
		goto m
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if s < 0 {
		t = H
		goto g
	}
	K = s
	goto k
q:
	G = m.G1
	Fn2648(m, G+71238, 462, G+2613)
	a = m.M
	f = 0
	goto b
r:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		goto n
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	F = m.G1
	Fn2648(m, F+71238, 462, F+2613)
	a = m.M
	f = 0
	goto b
s:
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = m.G29
	if r == ah {
		goto c
	}
	ai = m.G28
	if r != ai {
		goto w
	}
	if c == h {
		goto d
	}
	goto c
w:
	aj = m.G27
	if r != aj {
		goto c
	}
	if c == h {
		goto d
	}
	ak = m.Env.PyUnicode_Equal(m, c, h)
	a = m.M
	K = base.B2i32(ak == 0)
	goto k
u:
	ap = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	s = ap
	goto v
t:
	O = N + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	u = O
	k = d
	goto j
}
func Fn3079(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, n, c, o, f, p, g, q, r, s, e, h, t, u, i, d int32
	var v, j, w, x, k, l int32
	b = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if b == 0 {
		goto a
	}
	n = m.G5
	c = *(*int32)(unsafe.Add(a, uint32(n)))
	if c < 1073741824 {
		goto d
	}
	o = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
b:
	p = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
c:
	r = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	e = *(*int32)(unsafe.Add(a, uint32(s)+8))
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < h {
		i = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = h + 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	u = *(*int32)(unsafe.Add(a, uint32(t)+8))
	i = u
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	d = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b
	v = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < j {
		goto f
	}
	w = m.G5
	*(*int32)(unsafe.Add(a, uint32(w))) = j + 1
f:
	x = m.G5
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = x
	return d
a:
	Fn3049(m, b)
	a = m.M
	k = 0
	Fn3049(m, k)
	a = m.M
	l = m.G1
	Fn3081(m, l+80610, 1850, l+843)
	a = m.M
	return k
g:
	g = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(g))) = c + 2
	if 1073741821 < c {
		goto c
	}
	q = m.G5
	*(*int32)(unsafe.Add(a, uint32(q))) = c + 3
	goto c
d:
	f = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(f))) = c + 1
	if c != 1073741823 {
		goto g
	}
	goto b
	goto b
}
func Fn3281(m *base.Module, l0 int32, l1 int32) int32 {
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
	J = m.G29
	if h != J {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = m.G29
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
	ag = m.G28
	if h != ag {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = m.G28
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
	N = m.G28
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
	S = m.G29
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
	U = m.G37
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if U != q {
		b = q
		goto a
	}
	V = m.G37
	r = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < r {
		goto b
	}
	W = m.G37
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = s
	if s != 0 {
		goto b
	}
	X = m.G37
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
	ad = m.G12
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, ac+104678, c)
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
	ar = m.G37
	D = m.T0[C].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if ar != D {
		b = D
		goto a
	}
	as = m.G37
	E = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < E {
		goto c
	}
	at = m.G37
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = F
	if F != 0 {
		goto c
	}
	au = m.G37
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
	aA = m.G12
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, az+104678, c+16)
	a = m.M
	b = 0
	goto a
l:
	ao = m.G29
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
	am = m.G28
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
func Fn3310(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var al, b, f, x, y, am, an, ao, t, z, n, A, B, o, C, ap int32
	var aq, ar, as, D, at, E, au, av, g, F, G, aw, H, I, J, h int32
	var K, ax, ay, c, az, L, aA, aB, aC, aD, aE, u, v, N, O, P int32
	var Q, R, p, j, S, aF, T, aG, i, U, k, V, W, X, Y, l int32
	var Z, aa, ab, ac, ad, ae, d, e, q, r, s, af, ag, ah, ai, aj int32
	var ak, w int32
	_, _, _ = ao, ar, aC
	al = m.G0
	b = al - 48
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	x = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if x != 0 {
		goto i
	}
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 48115
	am = m.G13
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, y+57119, b)
	a = m.M
	d = 1169
	e = 0
a:
	q = 0
	r = d
	s = e
b:
	af = 0
	ag = q
	ah = r
	ai = s
j:
	Fn3049(m, af)
	a = m.M
	Fn3049(m, ag)
	a = m.M
	Fn3049(m, ai)
	a = m.M
	aj = 0
	Fn3049(m, aj)
	a = m.M
	ak = m.G1
	Fn3081(m, ak+48135, ah, ak+843)
	a = m.M
	w = aj
d:
	m.G0 = b + 48
	return w
i:
	t = 0
	z = Fn3203(m, x, l1, 1)
	a = m.M
	if z == 0 {
		d = 1169
		e = t
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = z
	if n == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < A {
		goto c
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = B
	if B != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
c:
	o = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if o == 0 {
		C = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = C + 47858
		ap = m.G13
		aq = *(*int32)(unsafe.Add(a, uint32(ap)))
		ar = m.Env.PyErr_Format(m, aq, C+57119, b+16)
		a = m.M
		d = 1170
		e = t
		goto a
	}
	as = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[14])))
	at = *(*int32)(unsafe.Add(a, uint32(o)+4))
	E = *(*int32)(unsafe.Add(a, uint32(at)+72))
	if E == 0 {
		goto k
	}
	au = m.T0[E].(func(*base.Module, int32, int32) int32)(m, o, D)
	a = m.M
	g = au
l:
	F = 1170
	if g == 0 {
		d = F
		e = t
		goto a
	}
	G = 0
	aw = *(*int32)(unsafe.Add(a, uint32(f)+16))
	H = Fn3251(m, aw, g)
	a = m.M
	if G <= H {
		goto m
	}
	af = g
	ag = 0
	ah = F
	ai = G
	goto j
k:
	av = m.Env.PyObject_GetAttr(m, o, D)
	a = m.M
	g = av
	goto l
m:
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto e
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	if J != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
e:
	if H == 0 {
		goto n
	}
	h = 1171
	K = 0
	ax = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[15])))
	c = Fn3063(m, ay)
	a = m.M
	if c != 0 {
		goto o
	}
	q = K
	r = h
	s = 0
	goto b
n:
	ac = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ad {
		w = ac
		goto d
	}
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad + 1
	w = ae
	goto d
o:
	az = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if az == 0 {
		L = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 45663
		aA = m.G13
		aB = *(*int32)(unsafe.Add(a, uint32(aA)))
		aC = m.Env.PyErr_Format(m, aB, L+57119, b+32)
		a = m.M
		q = K
		r = h
		s = c
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = m.G21
	if aD == aE {
		goto p
	}
	R = b + 40
	p = 0
	j = c
	S = -2147483647
q:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	aF = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aF
	T = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aG
	i = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[17])))
	if i == 0 {
		q = p
		r = h
		s = j
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < U {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = U + 1
r:
	k = m.Env.PyObject_Vectorcall(m, j, R, S, i)
	a = m.M
	Fn3049(m, p)
	a = m.M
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
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < X {
		goto g
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Y
	if Y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	l = 0
	if k == l {
		d = h
		e = l
		goto a
	}
	Z = 0
	Fn3118(m, k, Z, Z)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aa {
		d = h
		e = l
		goto a
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ab
	if ab != 0 {
		d = h
		e = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	d = h
	e = l
	goto a
p:
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < N {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = N + 1
s:
	O = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < O {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = O + 1
t:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto h
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	R = b + 36
	p = v
	j = u
	S = 2
	goto q
}
func Fn3447(m *base.Module, l0 int32, l1 int32) int32 {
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
	J = m.G29
	if h != J {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = m.G29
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
	ag = m.G28
	if h != ag {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = m.G28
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
	N = m.G28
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
	S = m.G29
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
	U = m.G37
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if U != q {
		b = q
		goto a
	}
	V = m.G37
	r = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < r {
		goto b
	}
	W = m.G37
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = s
	if s != 0 {
		goto b
	}
	X = m.G37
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
	ad = m.G12
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, ac+104678, c)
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
	ar = m.G37
	D = m.T0[C].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if ar != D {
		b = D
		goto a
	}
	as = m.G37
	E = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < E {
		goto c
	}
	at = m.G37
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = F
	if F != 0 {
		goto c
	}
	au = m.G37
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
	aA = m.G12
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, az+104678, c+16)
	a = m.M
	b = 0
	goto a
l:
	ao = m.G29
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
	am = m.G28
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
func Fn4113(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, b, u, S, f, v, n, w, o, x, T, U, p, y, q, z int32
	var g, V, W, X, Y, Z, A, r, s, B, aa, C, D, t, c, d int32
	var ab, ac, ad, ae, E, af, ag, F, G, h, H, I, i, J, K, e int32
	var j, ah, ai, aj, k, L, N, l, O, P, Q int32
	var ak int64
	_, _ = X, aj
	R = m.G0
	b = R - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	u = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	ak = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	if l3 == 0 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f < 0 {
		goto c
	}
	if f == 0 {
		goto h
	}
	v = l1 + l2<<2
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
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 31413
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 21920
	V = m.G12
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, g+104287, b)
	a = m.M
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < O {
		goto f
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	if P != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
f:
	Q = m.G1
	Fn4053(m, Q+31312, 122, Q+1180)
	a = m.M
e:
	m.G0 = b + 80
	return 0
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 31413
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 21920
	ah = m.G12
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, j+104287, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	af = m.G60
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	F = 0
	Fn4097(m, ag, F)
	a = m.M
	G = m.G1
	Fn4053(m, G+31312, 139, G+1180)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if h == F {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < H {
		goto g
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	if I != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if i == 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < J {
		goto e
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	if K != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto e
j:
	A = (2 - l2) & 3
	if A == 0 {
		t = l2
		goto p
	}
	r = l2
	s = b + 72 + l2<<2
	B = A
q:
	aa = *(*int32)(unsafe.Add(a, uint32(s)))
	if aa == 0 {
		e = r
		goto a
	}
	C = r + 1
	D = B + -1
	if D != 0 {
		r = C
		s = s + 4
		B = D
		goto q
	}
	t = C
p:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = t
	d = b + 72 + t<<2
r:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if ab == 0 {
		e = c
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ac != 0 {
		goto s
	}
	e = c + 1
	goto a
k:
	Y = m.G1
	Z = Fn4093(m, l3, v, b+56, b+72, l2, f, Y+31413)
	a = m.M
	if Z < 0 {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto b
i:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	T = m.G1
	U = Fn4093(m, l3, v, b+56, b+72, l2, f, T+31413)
	a = m.M
	if U < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < w {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = w + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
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
	E = c + 4
	if E != 2 {
		c = E
		d = d + 16
		goto r
	}
	goto b
	goto b
}
func Fn4320(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, R, b, S, q, r, u, T, U, f, i, V, W, X, j, v int32
	var c, w, x, Y, Z, d, y, z, aa, A, ab, B, ac, k, ad, ae int32
	var af, C, D, ag, e, l, E, n, F, ah, ai, G, H, I, J, h int32
	var K, aj, o, s, L, N, g, O, P, Q, p int32
	var ak int64
	_, _ = X, af
	t = 0
	R = m.G0
	b = R - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	S = m.G1
	ak = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	if l3 == t {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto a
	}
	if q == 0 {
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
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 73961
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 104833
	ad = m.G12
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, k+104287, b)
	a = m.M
a:
	Q = m.G1
	Fn4200(m, Q+73838, 298, Q+784)
	a = m.M
	p = 0
e:
	m.G0 = b + 64
	return p
b:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		p = g
		goto e
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		p = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	p = g
	goto e
m:
	N = m.G1
	Fn4200(m, N+73838, 299, N+784)
	a = m.M
	g = 0
	goto b
h:
	l = 300
	if e == 0 {
		h = l
		goto c
	}
	E = Fn4297(m, d, e)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if E < 0 {
		goto n
	}
	if 1073741823 < n {
		goto i
	}
	F = n + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	if E == 0 {
		goto o
	}
	ah = m.G23
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	G = 0
	Fn4236(m, ai, G, G)
	a = m.M
	h = 301
c:
	K = m.G1
	Fn4200(m, K+73838, h, K+784)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	o = 0
	s = aj
p:
	if 1073741823 < s {
		g = o
		goto b
	}
	L = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		g = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = o
	goto b
q:
	ag = m.Env.PyObject_GetAttr(m, c, A)
	a = m.M
	e = ag
	goto h
r:
	if f == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < C {
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if D != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
d:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = w + 1
s:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	d = m.Env.PyObject_VectorcallMethod(m, Z, b+56, int32(-2147483647), x)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		goto j
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if d == 0 {
		goto m
	}
	aa = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[22])))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B = *(*int32)(unsafe.Add(a, uint32(ab)+72))
	if B == 0 {
		goto q
	}
	ac = m.T0[B].(func(*base.Module, int32, int32) int32)(m, c, A)
	a = m.M
	e = ac
	goto h
f:
	if l2 != 1 {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		c = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = v + 1
	c = j
	goto d
g:
	T = m.G1
	U = Fn4280(m, l3, l1+l2<<2, b+56, b+52, l2, q, T+73961)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if U < 0 {
		goto r
	}
	if l2 != 0 {
		c = f
		goto d
	}
	if f != 0 {
		c = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 73961
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 104833
	V = m.G12
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, i+104287, b+32)
	a = m.M
	goto a
k:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < u {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = u + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	goto g
n:
	if 1073741823 < n {
		h = l
		goto c
	}
	J = n + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J != 0 {
		h = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = l
	goto c
o:
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if !(H <= 1073741823) {
		g = d
		goto b
	}
	I = H + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	o = d
	s = I
	goto p
}
func Fn4524(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, W, b, w, p, q, x, r, y, X, z, Y, A, Z, B, aa int32
	var C, d, ab, s, ac, t, D, u, E, ad, F, ae, G, e, af, ag int32
	var ah, f, ai, aj, g, h, H, I, i, J, K, j, L, N, O, k int32
	var ak, al, am, l, P, Q, n, R, S, o, T, U, V, c int32
	var an, ao int64
	_, _ = ah, am
	v = 0
	W = m.G0
	b = W - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	w = m.G1
	an = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ao
	if l3 == v {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto d
	}
	if p == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 59692
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e + 21920
	af = m.G12
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, e+104287, b)
	a = m.M
a:
	n = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if n == 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < R {
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = S
	if S != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
e:
	o = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if o == 0 {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < T {
		goto f
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = U
	if U != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	V = m.G1
	Fn4346(m, V+59685, 283, V+2225)
	a = m.M
	c = 0
b:
	m.G0 = b + 96
	return c
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if l == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < P {
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Q
	if Q != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 59692
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 21920
	ak = m.G12
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, k+104287, b+32)
	a = m.M
	goto d
c:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+84))
	g = Fn4525(m, ai, aj, f)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if h == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < H {
		goto g
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	if I != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	i = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if i == 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < J {
		goto h
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	if K != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	j = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if j == 0 {
		c = g
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < L {
		c = g
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = N
	if N != 0 {
		c = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	c = g
	goto b
i:
	if l2 != 2 {
		goto n
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	ad = m.G9
	F = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < F {
		goto q
	}
	ae = m.G9
	*(*int32)(unsafe.Add(a, uint32(ae))) = F + 1
q:
	G = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	f = G
	goto c
j:
	X = m.G1
	z = 0
	Y = Fn4490(m, l3, l1+l2<<2, b+64, b+80, l2, p, X+59692, z)
	a = m.M
	if Y < z {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if A != 0 {
		d = A
		goto r
	}
	Z = m.G9
	B = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < B {
		goto s
	}
	aa = m.G9
	*(*int32)(unsafe.Add(a, uint32(aa))) = B + 1
s:
	C = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	d = C
r:
	if 1 < uint32(l2) {
		f = d
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if ab == 0 {
		O = l2
		goto l
	}
	s = l2 + 1
	if s == 2 {
		f = d
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b+80+s<<2)))
	if ac == 0 {
		O = s
		goto l
	}
	f = d
	goto c
k:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < y {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = y + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	goto j
m:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < x {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = x + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	goto k
}
func Fn4616(m *base.Module, l0 int32, l1 int32) int32 {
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
	J = m.G29
	if h != J {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = m.G29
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
	ag = m.G28
	if h != ag {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = m.G28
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
	N = m.G28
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
	S = m.G29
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
	U = m.G37
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if U != q {
		b = q
		goto a
	}
	V = m.G37
	r = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < r {
		goto b
	}
	W = m.G37
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = s
	if s != 0 {
		goto b
	}
	X = m.G37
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
	ad = m.G12
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, ac+104678, c)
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
	ar = m.G37
	D = m.T0[C].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if ar != D {
		b = D
		goto a
	}
	as = m.G37
	E = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < E {
		goto c
	}
	at = m.G37
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = F
	if F != 0 {
		goto c
	}
	au = m.G37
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
	aA = m.G12
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, az+104678, c+16)
	a = m.M
	b = 0
	goto a
l:
	ao = m.G29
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
	am = m.G28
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
func Fn4913(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, U, b, V, o, p, w, W, X, d, j, Y, Z, aa, k, x int32
	var q, y, ab, r, ac, f, z, l, ad, ae, af, A, B, C, ag, ah int32
	var ai, D, c, aj, ak, s, t, E, F, G, H, e, g, I, J, al int32
	var u, K, L, N, O, P, Q, h, n, R, S, T, i int32
	var am int64
	_, _ = aa, af
	v = 0
	U = m.G0
	b = U - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	V = m.G1
	am = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = am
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 56086
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 104833
	ad = m.G12
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, l+104287, b)
	a = m.M
a:
	T = m.G1
	Fn4766(m, T+56079, 601, T+922)
	a = m.M
	i = 0
b:
	m.G0 = b + 96
	return i
i:
	n = *(*int32)(unsafe.Add(a, uint32(b)+60))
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
	Fn4766(m, Q+56079, 607, Q+922)
	a = m.M
	h = 0
	goto i
d:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = m.G21
	if aj == ak {
		goto n
	}
	e = 0
	g = c
	I = b + 64 | 4
	J = -2147483644
o:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q
	al = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	K = Fn4772(m, g, I, J)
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
	ag = m.G16
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_GivenExceptionMatches(m, C, ah)
	a = m.M
	if ai == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
q:
	D = Fn4790(m, r)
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
	ab = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[26])))
	r = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[27])))
	ac = *(*int32)(unsafe.Add(a, uint32(r)+12))
	f = m.Env.X_PyDict_GetItem_KnownHash(m, ab, r, ac)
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
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	q = k
	goto f
h:
	W = m.G1
	X = Fn4845(m, l3, l1+l2<<2, b+64, b+60, l2, o, W+56086)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if X < 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 56086
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 104833
	Y = m.G12
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, j+104287, b+32)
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
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	goto h
n:
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < E {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = E + 1
u:
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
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
	e = t
	g = s
	I = b + 64
	J = 5
	goto o
}
func Fn4926(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	au = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[29])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 61649
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 104833
	ae = m.G12
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, k+104287, b)
	a = m.M
a:
	T = m.G1
	Fn4766(m, T+61633, 763, T+922)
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
	ai = m.G9
	if c == ai {
		goto i
	}
	aj = m.G10
	if c == aj {
		goto i
	}
	ak = m.G5
	if c != ak {
		goto n
	}
i:
	al = m.G9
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
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = an
	l = 767
	ao = m.G22
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	h = Fn4772(m, ap, b+60, -2147483647)
	a = m.M
	if h == r {
		f = r
		g = l
		goto b
	}
	n = 0
	Fn4865(m, h, n)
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
	Fn4752(m, f)
	a = m.M
	N = m.G1
	Fn4766(m, N+61633, g, N+922)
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
	x = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[30])))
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
	X = Fn4845(m, l3, l1+l2<<2, b+56, b+52, l2, p, W+61649)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 61649
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 104833
	Y = m.G12
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, i+104287, b+32)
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
	J = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[31])))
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
func Fn4927(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	au = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[29])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 61226
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 104833
	ae = m.G12
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, k+104287, b)
	a = m.M
a:
	T = m.G1
	Fn4766(m, T+61210, 770, T+922)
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
	ai = m.G9
	if c == ai {
		goto i
	}
	aj = m.G10
	if c == aj {
		goto i
	}
	ak = m.G5
	if c != ak {
		goto n
	}
i:
	al = m.G9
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
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = an
	l = 774
	ao = m.G22
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	h = Fn4772(m, ap, b+60, -2147483647)
	a = m.M
	if h == r {
		f = r
		g = l
		goto b
	}
	n = 0
	Fn4865(m, h, n)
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
	Fn4752(m, f)
	a = m.M
	N = m.G1
	Fn4766(m, N+61210, g, N+922)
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
	x = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[30])))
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
	X = Fn4845(m, l3, l1+l2<<2, b+56, b+52, l2, p, W+61226)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 61226
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 104833
	Y = m.G12
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, i+104287, b+32)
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
	J = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[33])))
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
func Fn4930(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, O, b, P, n, o, r, Q, R, e, h, S, T, U, i, s int32
	var c, V, t, W, u, X, j, Y, Z, aa, v, w, ab, d, k, ac int32
	var ad, ae, af, x, y, z, A, B, C, ag, ah, D, E, F, ai, p int32
	var G, aj, ak, H, I, g, J, f, K, L, N, l int32
	var al int64
	_, _ = U, aa
	q = 0
	O = m.G0
	b = O - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	P = m.G1
	al = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = al
	if l3 == q {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto a
	}
	if n == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 59308
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 104833
	Y = m.G12
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, j+104287, b)
	a = m.M
a:
	N = m.G1
	Fn4766(m, N+59292, 790, N+922)
	a = m.M
	l = 0
d:
	m.G0 = b + 64
	return l
h:
	k = 792
	if d == 0 {
		g = k
		goto b
	}
	ac = m.G9
	if d == ac {
		goto i
	}
	ad = m.G10
	if d == ad {
		goto i
	}
	ae = m.G5
	if d != ae {
		goto n
	}
i:
	af = m.G9
	y = base.B2i32(d == af)
o:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		goto j
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if y != 0 {
		goto p
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
q:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	ag = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	D = m.Env.PyObject_VectorcallMethod(m, ah, b+56, int32(-2147483647), C)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		goto k
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if D != 0 {
		f = D
		goto e
	}
	g = 793
b:
	J = m.G1
	Fn4766(m, J+59292, g, J+922)
	a = m.M
	f = 0
e:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		l = f
		goto d
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		l = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = f
	goto d
r:
	ab = m.Env.PyObject_GetAttr(m, c, t)
	a = m.M
	d = ab
	goto h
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
c:
	V = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[30])))
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	u = *(*int32)(unsafe.Add(a, uint32(W)+72))
	if u == 0 {
		goto r
	}
	X = m.T0[u].(func(*base.Module, int32, int32) int32)(m, c, t)
	a = m.M
	d = X
	goto h
f:
	if l2 != 1 {
		goto m
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < s {
		c = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = s + 1
	c = i
	goto c
g:
	Q = m.G1
	R = Fn4845(m, l3, l1+l2<<2, b+56, b+52, l2, n, Q+59308)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if R < 0 {
		goto s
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 59308
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 104833
	S = m.G12
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = m.Env.PyErr_Format(m, T, h+104287, b+32)
	a = m.M
	goto a
l:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < r {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = r + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	goto g
u:
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		g = k
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I != 0 {
		g = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = k
	goto b
n:
	x = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if x < 0 {
		goto u
	}
	y = x
	goto o
p:
	ai = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[34])))
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < G {
		f = p
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = G + 1
	aj = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[34])))
	f = ak
	goto e
}
func Fn5247(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, ae, ac+104442)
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
		ag = m.G23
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
	D = 53414
n:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C + D
	ak = m.G6
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, C+47277, b+16)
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
	aY = m.G24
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
	m.Env.PyErr_SetString(m, aV, aT+8332)
	a = m.M
	d = Q
	goto a
i:
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	aI = Fn5191(m, g, l1, b+28)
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
	aO = Fn5217(m, aN, h, l2)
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
	D = 3925
	goto n
w:
	aq = m.G5
	if l1 != aq {
		ar = m.G1
		as = m.G6
		at = *(*int32)(unsafe.Add(a, uint32(as)))
		m.Env.PyErr_SetString(m, at, ar+57674)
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
	av = m.G24
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	l = 0
	j = Fn5200(m, g, aw, l, l, l, l)
	a = m.M
	if j == l {
		goto f
	}
	ax = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(j)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[36])))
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
	aB = m.Env.PyArg_UnpackTuple(m, F, aA+3925, int32(1), int32(3), b)
	a = m.M
	if aB == o {
		d = o
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aG = Fn5200(m, g, aC, aD, aE, aF, 0)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	I = Fn5217(m, aH, aG, l2)
	a = m.M
	if I != 0 {
		d = I
		goto a
	}
	goto f
t:
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[37])))
	J = 0
	Fn5198(m, k, base.B2i32(aK == aL), J)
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
	aR = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[36])))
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
	a8 = m.G23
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
	a2 = m.G18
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
	a3 = m.G18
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
	a4 = m.G18
	e = base.B2i32(f == a4)
	goto b
}
func Fn5273(m *base.Module, l0 int32) {
	a := m.M
	var Z, aa, ab, ac, ad, ae, af, b, s, t, c, u, v, d, w, x int32
	var e, y, z, f, A, B, g, C, D, h, E, F, i, G, H, j int32
	var I, J, k, K, L, l, N, O, n, P, Q, o, R, S, p, T int32
	var U, q, V, W, ag, X, r, ah, Y, ai int32
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+196))
	if aa == 0 {
		goto a
	}
	ab = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if ab != 0 {
		goto a
	}
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+24))
	if ae != ac+2762 {
		goto a
	}
	af = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if af != 0 {
		goto q
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t != 0 {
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
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		goto c
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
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
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < w {
		goto d
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x != 0 {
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
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto e
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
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
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < A {
		goto f
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	if B != 0 {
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
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < C {
		goto g
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	if D != 0 {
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
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < E {
		goto h
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = F
	if F != 0 {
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
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < G {
		goto i
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	if H != 0 {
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
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < I {
		goto j
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = J
	if J != 0 {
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
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < K {
		goto k
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	if L != 0 {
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
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < N {
		goto l
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = O
	if O != 0 {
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
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < P {
		goto m
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Q
	if Q != 0 {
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
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < R {
		goto n
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = S
	if S != 0 {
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
	q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if q == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	V = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < V {
		goto p
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = W
	if W != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	ag = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[38])))
	if 7 < r {
		goto r
	}
	ah = *(*int32)(unsafe.Add(a, uint32(X)+16))
	if ah != 68 {
		goto r
	}
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[38]))) = r + 1
	*(*int32)(unsafe.Add(a, uint32(Y+920676+r<<2+972))) = l0
	return
q:
	return
r:
	ai = *(*int32)(unsafe.Add(a, uint32(X)+160))
	m.T0[ai].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto q
}
func Fn5694(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, ae, ac+104442)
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
		ag = m.G23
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
	D = 53414
n:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C + D
	ak = m.G6
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, C+47277, b+16)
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
	aY = m.G24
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
	m.Env.PyErr_SetString(m, aV, aT+8332)
	a = m.M
	d = Q
	goto a
i:
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	aI = Fn5639(m, g, l1, b+28)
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
	aO = Fn5664(m, aN, h, l2)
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
	D = 3925
	goto n
w:
	aq = m.G5
	if l1 != aq {
		ar = m.G1
		as = m.G6
		at = *(*int32)(unsafe.Add(a, uint32(as)))
		m.Env.PyErr_SetString(m, at, ar+57674)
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
	av = m.G24
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	l = 0
	j = Fn5648(m, g, aw, l, l, l, l)
	a = m.M
	if j == l {
		goto f
	}
	ax = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(j)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[39])))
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
	aB = m.Env.PyArg_UnpackTuple(m, F, aA+3925, int32(1), int32(3), b)
	a = m.M
	if aB == o {
		d = o
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aG = Fn5648(m, g, aC, aD, aE, aF, 0)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	I = Fn5664(m, aH, aG, l2)
	a = m.M
	if I != 0 {
		d = I
		goto a
	}
	goto f
t:
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[40])))
	J = 0
	Fn5646(m, k, base.B2i32(aK == aL), J)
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
	aR = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[39])))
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
	a8 = m.G23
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
	a2 = m.G18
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
	a3 = m.G18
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
	a4 = m.G18
	e = base.B2i32(f == a4)
	goto b
}
func Fn5766(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, X, b, Y, r, s, w, t, Z, aa, e, k, ab, ac, ad, l int32
	var x, f, y, n, z, ae, A, B, g, af, o, ag, ah, ai, C, D int32
	var aj, E, F, G, H, I, c, u, J, K, ak, h, al, am, an, ao int32
	var ap, p, L, N, i, O, P, Q, R, S, T, d, q, U, V, j int32
	var aq, W int64
	_, _, _ = ad, af, ai
	v = 0
	X = m.G0
	b = X - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	Y = m.G1
	aq = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aq
	if l3 == v {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 36898
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 104833
	ag = m.G12
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, o+104287, b)
	a = m.M
a:
	I = m.G1
	Fn5623(m, I+36830, 24, I+752)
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
	U = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < U {
		j = d
		goto c
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = V
	if V != 0 {
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = d
	goto c
h:
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	d = S
	goto b
d:
	O = m.G1
	Fn5623(m, O+36830, 24, O+752)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		d = 0
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	R = 0
	if Q != 0 {
		d = R
		goto b
	}
	S = R
	T = i
	goto h
i:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < J {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = J + 1
m:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = K + 1
n:
	ak = m.G2
	h = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[44])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[45])))
	an = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[46])))
	ao = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[47])))
	ap = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[48])))
	p = Fn5758(m, al, ak+3033, am, c, an, ao, ap)
	a = m.M
	if p == 0 {
		i = c
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		d = p
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N == 0 {
		S = p
		T = c
		goto h
	}
	d = p
	goto b
j:
	aj = *(*int32)(unsafe.Add(a, uint32(n)+152))
	E = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if E != 0 {
		c = E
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
o:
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
	n = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[42])))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[43])))
	if z < 1 {
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ae != 16 {
		goto j
	}
	A = m.G1
	B = z + -1
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[43]))) = B
	g = *(*int32)(unsafe.Add(a, uint32(A+923956+B<<2)+548))
	W = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(g))) = W
	af = m.Env.PyObject_Init(m, g, n)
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
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < x {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = x + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	f = l
	goto e
g:
	t = 0
	Z = m.G1
	aa = Fn5767(m, l3, l1+l2<<2, b+64, t, b+76, l2, r, Z+36898, t)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aa < t {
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 36898
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 104833
	ab = m.G12
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.Env.PyErr_Format(m, ac, k+104287, b+32)
	a = m.M
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < w {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = w + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto g
}
func Fn5850(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	S = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	ai = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[50])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 6530
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 21920
	V = m.G12
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, h+104287, b)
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
	Fn5798(m, Q+6336, 23, Q+1149)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 6530
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 21920
	af = m.G12
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, j+104287, b+32)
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
	Z = Fn5843(m, l3, w, b+56, b+72, l2, g, Y+6530)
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
	U = Fn5843(m, l3, w, b+56, b+72, l2, g, T+6530)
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
func Fn6120(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, T, b, U, q, r, w, s, V, W, e, k, X, Y, Z, l int32
	var x, f, aa, y, ab, z, ac, n, ad, ae, af, A, B, ag, d, i int32
	var ah, C, ai, D, aj, ak, c, E, F, al, G, am, H, an, ao, t int32
	var I, ap, aq, ar, as, u, J, K, L, N, g, h, O, P, o, p int32
	var Q, R, S, j int32
	var at int64
	_, _ = Z, af
	v = 0
	T = m.G0
	b = T - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	U = m.G1
	at = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = at
	if l3 == v {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto a
	}
	if q == 0 {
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 56481
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 104833
	ad = m.G12
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, n+104287, b)
	a = m.M
a:
	S = m.G1
	Fn5898(m, S+56354, 456, S+1745)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
g:
	i = 0
	if d == i {
		g = i
		h = i
		goto b
	}
	ah = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[53])))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	D = *(*int32)(unsafe.Add(a, uint32(ai)+72))
	if D == 0 {
		goto m
	}
	aj = m.T0[D].(func(*base.Module, int32, int32) int32)(m, d, C)
	a = m.M
	c = aj
n:
	if c != 0 {
		goto o
	}
	g = 0
	h = d
b:
	Fn5873(m, h)
	a = m.M
	Fn5873(m, g)
	a = m.M
	O = m.G1
	Fn5898(m, O+56354, 458, O+1745)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if P == 0 {
		j = i
		goto c
	}
	o = P
	p = i
p:
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Q {
		j = p
		goto c
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = R
	if R != 0 {
		j = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	j = p
	goto c
q:
	ag = m.Env.PyObject_GetAttr(m, f, y)
	a = m.M
	d = ag
	goto g
r:
	if e == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
d:
	aa = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[52])))
	ab = *(*int32)(unsafe.Add(a, uint32(f)+4))
	z = *(*int32)(unsafe.Add(a, uint32(ab)+72))
	if z == 0 {
		goto q
	}
	ac = m.T0[z].(func(*base.Module, int32, int32) int32)(m, f, y)
	a = m.M
	d = ac
	goto g
e:
	if l2 != 1 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < x {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = x + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	f = l
	goto d
f:
	s = 0
	V = m.G1
	W = Fn6017(m, l3, l1+l2<<2, b+64, s, b+76, l2, q, V+56481, s)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if W < s {
		goto r
	}
	if l2 != 0 {
		f = e
		goto d
	}
	if e != 0 {
		f = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 56481
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 104833
	X = m.G12
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, k+104287, b+32)
	a = m.M
	goto a
k:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < w {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = w + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto f
m:
	ak = m.Env.PyObject_GetAttr(m, d, C)
	a = m.M
	c = ak
	goto n
o:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		goto h
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	al = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[54])))
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = *(*int32)(unsafe.Add(a, uint32(am)+64))
	if H == 0 {
		goto u
	}
	an = m.G1
	ao = m.Env.Py_EnterRecursiveCall(m, an+11065)
	a = m.M
	if ao == 0 {
		goto v
	}
	g = c
	h = 0
	goto b
i:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto j
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	o = f
	p = K
	goto p
u:
	u = 0
	J = m.Env.PyObject_Call(m, c, G, u)
	a = m.M
	if J == u {
		g = c
		h = u
		goto b
	}
	K = J
	goto i
v:
	t = 0
	I = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, c, G, t)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if I != 0 {
		K = I
		goto i
	}
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap != 0 {
		g = c
		h = t
		goto b
	}
	aq = m.G1
	ar = m.G19
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	m.Env.PyErr_SetString(m, as, aq+43629)
	a = m.M
	g = c
	h = t
	goto b
}
func Fn6121(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	av = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[51])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 104833
	af = m.G12
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, o+104287, b)
	a = m.M
a:
	U = m.G1
	Fn5898(m, U+325, 460, U+1745)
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
	Fn5873(m, u)
	a = m.M
	N = m.G1
	Fn5898(m, N+325, v, N+1745)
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
	z = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[55])))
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
	Y = Fn6017(m, l3, l1+l2<<2, b+64, t, b+76, l2, r, X+361, t)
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
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 104833
	Z = m.G12
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, l+104287, b+32)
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
	at = m.G9
	au = m.G10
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
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[56])))
	al = m.Env.PyObject_GetOptionalAttr(m, e, ak, b+64)
	a = m.M
	if al != 0 {
		goto v
	}
	am = m.G9
	G = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < G {
		goto w
	}
	an = m.G9
	*(*int32)(unsafe.Add(a, uint32(an))) = G + 1
w:
	ao = m.G9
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
	ap = m.G9
	if c == ap {
		goto l
	}
	aq = m.G10
	if c == aq {
		goto l
	}
	ar = m.G5
	if c != ar {
		goto y
	}
l:
	as = m.G9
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
func Fn6374(m *base.Module, l0 int32, l1 int32) int32 {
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
	J = m.G29
	if h != J {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = m.G29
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
	ag = m.G28
	if h != ag {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = m.G28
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
	N = m.G28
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
	S = m.G29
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
	U = m.G37
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if U != q {
		b = q
		goto a
	}
	V = m.G37
	r = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < r {
		goto b
	}
	W = m.G37
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = s
	if s != 0 {
		goto b
	}
	X = m.G37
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
	ad = m.G12
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, ac+104678, c)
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
	ar = m.G37
	D = m.T0[C].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if ar != D {
		b = D
		goto a
	}
	as = m.G37
	E = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < E {
		goto c
	}
	at = m.G37
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = F
	if F != 0 {
		goto c
	}
	au = m.G37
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
	aA = m.G12
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, az+104678, c+16)
	a = m.M
	b = 0
	goto a
l:
	ao = m.G29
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
	am = m.G28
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
func Fn6482(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	av = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[57])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 89470
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 104833
	aj = m.G12
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, l+104287, b)
	a = m.M
a:
	Y = m.G1
	Fn6430(m, Y+89326, 27, Y+2892)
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
	Fn6414(m, y)
	a = m.M
	Fn6414(m, z)
	a = m.M
	Fn6414(m, A)
	a = m.M
	T = m.G1
	Fn6430(m, T+89326, B, T+2892)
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
	F = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[58])))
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
	ac = Fn6477(m, l3, l1+l2<<2, b+64, u, b+76, l2, s, ab+89470, u)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 89470
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 104833
	ad = m.G12
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, j+104287, b+32)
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
	N = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[59])))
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
	P = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[60])))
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
func Fn6597(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, ae, ac+104442)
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
		ag = m.G23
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
	D = 53414
n:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C + D
	ak = m.G6
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, C+47277, b+16)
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
	aY = m.G24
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
	m.Env.PyErr_SetString(m, aV, aT+8332)
	a = m.M
	d = Q
	goto a
i:
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	aI = Fn6540(m, g, l1, b+28)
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
	aO = Fn6567(m, aN, h, l2)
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
	D = 3925
	goto n
w:
	aq = m.G5
	if l1 != aq {
		ar = m.G1
		as = m.G6
		at = *(*int32)(unsafe.Add(a, uint32(as)))
		m.Env.PyErr_SetString(m, at, ar+57674)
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
	av = m.G24
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	l = 0
	j = Fn6550(m, g, aw, l, l, l, l)
	a = m.M
	if j == l {
		goto f
	}
	ax = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(j)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[61])))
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
	aB = m.Env.PyArg_UnpackTuple(m, F, aA+3925, int32(1), int32(3), b)
	a = m.M
	if aB == o {
		d = o
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aG = Fn6550(m, g, aC, aD, aE, aF, 0)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	I = Fn6567(m, aH, aG, l2)
	a = m.M
	if I != 0 {
		d = I
		goto a
	}
	goto f
t:
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[62])))
	J = 0
	Fn6548(m, k, base.B2i32(aK == aL), J)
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
	aR = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[61])))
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
	a8 = m.G23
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
	a2 = m.G18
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
	a3 = m.G18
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
	a4 = m.G18
	e = base.B2i32(f == a4)
	goto b
}
func Fn6606(m *base.Module, l0 int32) {
	a := m.M
	var Z, aa, ab, ac, ad, ae, af, b, s, t, c, u, v, d, w, x int32
	var e, y, z, f, A, B, g, C, D, h, E, F, i, G, H, j int32
	var I, J, k, K, L, l, N, O, n, P, Q, o, R, S, p, T int32
	var U, q, V, W, ag, X, r, ah, Y, ai int32
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+196))
	if aa == 0 {
		goto a
	}
	ab = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if ab != 0 {
		goto a
	}
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+24))
	if ae != ac+3535 {
		goto a
	}
	af = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if af != 0 {
		goto q
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t != 0 {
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
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		goto c
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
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
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < w {
		goto d
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x != 0 {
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
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto e
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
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
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < A {
		goto f
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	if B != 0 {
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
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < C {
		goto g
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	if D != 0 {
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
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < E {
		goto h
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = F
	if F != 0 {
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
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < G {
		goto i
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	if H != 0 {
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
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < I {
		goto j
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = J
	if J != 0 {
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
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < K {
		goto k
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	if L != 0 {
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
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < N {
		goto l
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = O
	if O != 0 {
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
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < P {
		goto m
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Q
	if Q != 0 {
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
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < R {
		goto n
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = S
	if S != 0 {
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
	q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if q == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	V = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < V {
		goto p
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = W
	if W != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	ag = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[63])))
	if 7 < r {
		goto r
	}
	ah = *(*int32)(unsafe.Add(a, uint32(X)+16))
	if ah != 68 {
		goto r
	}
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[63]))) = r + 1
	*(*int32)(unsafe.Add(a, uint32(Y+931060+r<<2+992))) = l0
	return
q:
	return
r:
	ai = *(*int32)(unsafe.Add(a, uint32(X)+160))
	m.T0[ai].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto q
}
func Fn6713(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, W, b, X, s, t, w, Y, Z, f, l, aa, ab, ac, n, x int32
	var h, y, o, z, ad, A, B, c, ae, p, af, ag, ah, C, D, ai int32
	var E, F, G, H, I, d, u, J, K, aj, i, ak, al, am, an, ao int32
	var q, L, N, j, O, P, Q, R, S, T, e, r, U, V, k int32
	var ap, g int64
	_, _, _ = ac, ae, ah
	v = 0
	W = m.G0
	b = W - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	X = m.G1
	ap = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ap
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 4901
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 104833
	af = m.G12
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, p+104287, b)
	a = m.M
a:
	I = m.G1
	Fn6522(m, I+4847, 112, I+2465)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = e
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < U {
		k = e
		goto c
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = V
	if V != 0 {
		k = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = e
	goto c
h:
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	e = S
	goto b
d:
	O = m.G1
	Fn6522(m, O+4847, 112, O+2465)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < P {
		e = 0
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Q
	R = 0
	if Q != 0 {
		e = R
		goto b
	}
	S = R
	T = j
	goto h
i:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = u
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < J {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = J + 1
m:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = h
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < K {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = K + 1
n:
	aj = m.G2
	i = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[67])))
	al = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[68])))
	am = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[69])))
	an = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[70])))
	ao = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[71])))
	q = Fn6699(m, ak, aj+3558, al, d, am, an, ao)
	a = m.M
	if q == 0 {
		j = d
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		e = q
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N == 0 {
		S = q
		T = d
		goto h
	}
	e = q
	goto b
j:
	ai = *(*int32)(unsafe.Add(a, uint32(o)+152))
	E = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if E != 0 {
		d = E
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
o:
	if f == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < C {
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if D != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
e:
	y = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[65])))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[66])))
	if z < 1 {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if ad != 56 {
		goto j
	}
	A = m.G1
	B = z + -1
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[66]))) = B
	c = *(*int32)(unsafe.Add(a, uint32(A+931060+B<<2)+1064))
	g = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(c))) = g
	ae = m.Env.PyObject_Init(m, c, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	d = c
	goto i
f:
	if l2 != 1 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < x {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = x + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	h = n
	goto e
g:
	Y = m.G1
	Z = Fn6692(m, l3, l1+l2<<2, b+64, b+76, l2, s, Y+4901)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z < 0 {
		goto o
	}
	if l2 != 0 {
		h = f
		goto e
	}
	if f != 0 {
		h = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 4901
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 104833
	aa = m.G12
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, l+104287, b+32)
	a = m.M
	goto a
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < w {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = w + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto g
}
func Fn6723(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, W, b, X, r, s, w, Y, Z, e, k, aa, ab, ac, l, x int32
	var g, y, n, z, ad, A, B, f, ae, o, af, ag, ah, C, D, ai int32
	var E, F, G, H, I, c, t, J, K, aj, h, ak, al, am, an, ao int32
	var p, L, N, i, O, P, Q, R, S, T, d, q, U, V, j int32
	var ap, u int64
	_, _, _ = ac, ae, ah
	v = 0
	W = m.G0
	b = W - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	X = m.G1
	ap = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ap
	if l3 == v {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 30390
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 104833
	af = m.G12
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, o+104287, b)
	a = m.M
a:
	I = m.G1
	Fn6522(m, I+30326, 132, I+2465)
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
	U = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < U {
		j = d
		goto c
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = V
	if V != 0 {
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = d
	goto c
h:
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	d = S
	goto b
d:
	O = m.G1
	Fn6522(m, O+30326, 132, O+2465)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		d = 0
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	R = 0
	if Q != 0 {
		d = R
		goto b
	}
	S = R
	T = i
	goto h
i:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	J = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < J {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = J + 1
m:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < K {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = K + 1
n:
	aj = m.G2
	h = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[67])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[75])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[76])))
	an = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[77])))
	ao = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[71])))
	p = Fn6699(m, ak, aj+3562, al, c, am, an, ao)
	a = m.M
	if p == 0 {
		i = c
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		d = p
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N == 0 {
		S = p
		T = c
		goto h
	}
	d = p
	goto b
j:
	ai = *(*int32)(unsafe.Add(a, uint32(n)+152))
	E = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if E != 0 {
		c = E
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
o:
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
	n = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[73])))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[74])))
	if z < 1 {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ad != 28 {
		goto j
	}
	A = m.G1
	B = z + -1
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[74]))) = B
	f = *(*int32)(unsafe.Add(a, uint32(A+931060+B<<2)+1172))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
	u = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(f))) = u
	ae = m.Env.PyObject_Init(m, f, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, f)
	a = m.M
	c = f
	goto i
f:
	if l2 != 1 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < x {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = x + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	g = l
	goto e
g:
	Y = m.G1
	Z = Fn6692(m, l3, l1+l2<<2, b+64, b+76, l2, r, Y+30390)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z < 0 {
		goto o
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 30390
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 104833
	aa = m.G12
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, k+104287, b+32)
	a = m.M
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < w {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = w + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto g
}
func Fn7518(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, e, O, j, P, Q, R, S, T, U, o, p, V, q, r, s int32
	var t, W, X, Y, Z, u, aa, ab, h, ac, ad, ae, af, ag, ah, ai int32
	var aj, ak, al, am, an, ao, d, ap, k, aq, ar, as, at, au, l, v int32
	var w, av, aw, ax, ay, az, aA, n, x, y, b, aB, z, aC, aD, aE int32
	var aF, aG, aH, A, B, aI, C, D, g, E, F, aJ, G, aK, H, I int32
	var aL, aM, i, J, K, L, f, c int32
	_, _ = ao, au
	N = m.G0
	e = N - 32
	m.G0 = e
	O = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[78])))
	if j != P {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if Q == 0 {
		goto k
	}
	R = m.G1
	S = m.G6
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	m.Env.PyErr_SetString(m, T, R+3386)
	a = m.M
	c = -1
a:
	m.G0 = e + 32
	return c
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = f
	c = 1
	goto a
j:
	s = *(*int32)(unsafe.Add(a, uint32(j)+40))
	if s == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t == 0 {
		goto e
	}
	W = m.T0[t].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	d = W
c:
	if d != 0 {
		goto l
	}
	Fn7520(m, l1)
	a = m.M
	c = -1
	goto a
k:
	U = m.G5
	o = Fn7392(m, l1, U, l2)
	a = m.M
	if o != 1 {
		c = o
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < p {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = p + 1
m:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(V)+40))
	if q == 0 {
		f = l1
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if r == 0 {
		f = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = r
	f = l1
	goto b
d:
	aB = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[78])))
	if z != aC {
		goto n
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aD == 0 {
		goto o
	}
	aE = m.G1
	aF = m.G6
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	m.Env.PyErr_SetString(m, aG, aE+3386)
	a = m.M
	g = -1
f:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		c = g
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F == 0 {
		L = g
		goto g
	}
	c = g
	goto a
e:
	X = m.G73
	if j != X {
		goto h
	}
	Y = m.Env.PyGen_GetCode(m, l1)
	a = m.M
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+25)))
	if Z&1 == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741824 <= u {
		b = l1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = u + 1
	b = l1
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = l1
	aa = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[79])))
	h = m.Env.PyObject_VectorcallMethod(m, ab, e+28, int32(-2147483647), int32(0))
	a = m.M
	if h != 0 {
		d = h
		goto c
	}
	ac = m.G4
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_ExceptionMatches(m, ad)
	a = m.M
	if ae == 0 {
		d = h
		goto c
	}
	af = m.G1
	ag = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[79])))
	ai = m.Env.PyObject_HasAttr(m, l1, ah)
	a = m.M
	m.Env.PyErr_SetRaisedException(m, ag)
	a = m.M
	if ai != 0 {
		d = h
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ak
	al = m.G1
	am = m.G12
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, al+39823, e+16)
	a = m.M
	c = -1
	goto a
l:
	ap = m.Env.PyIter_Check(m, d)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ap != 0 {
		goto p
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	ar = m.G1
	as = m.G12
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, ar+104627, e)
	a = m.M
	l = -1
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < v {
		c = l
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		c = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = l
	goto a
p:
	av = m.G74
	aw = m.G1
	if k == av {
		goto q
	}
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[78])))
	if k != ax {
		b = d
		goto d
	}
q:
	ay = m.G1
	az = m.G12
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	m.Env.PyErr_SetString(m, aA, ay+57801)
	a = m.M
	n = -1
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		c = n
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		c = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = n
	goto a
g:
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = L
	goto a
n:
	aJ = *(*int32)(unsafe.Add(a, uint32(z)+112))
	G = m.T0[aJ].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = G
	if G == 0 {
		goto r
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aK)+40))
	if H == 0 {
		f = b
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if I == 0 {
		f = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = I
	f = b
	goto b
o:
	aH = m.G5
	A = Fn7392(m, b, aH, l2)
	a = m.M
	if A != 1 {
		g = A
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < B {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 1
s:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	C = *(*int32)(unsafe.Add(a, uint32(aI)+40))
	if C == 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if D == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = D
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b
	g = 1
	goto f
r:
	aL = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aM = Fn7408(m, aL, l2)
	a = m.M
	if aM != 0 {
		goto t
	}
	i = 0
u:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		c = i
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		c = i
		goto a
	}
	L = i
	goto g
t:
	i = -1
	goto u
}
func Fn7666(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, e, O, j, P, Q, R, S, T, U, o, p, V, q, r, s int32
	var t, W, X, Y, Z, u, aa, ab, h, ac, ad, ae, af, ag, ah, ai int32
	var aj, ak, al, am, an, ao, d, ap, k, aq, ar, as, at, au, l, v int32
	var w, av, aw, ax, ay, az, aA, n, x, y, b, aB, z, aC, aD, aE int32
	var aF, aG, aH, A, B, aI, C, D, g, E, F, aJ, G, aK, H, I int32
	var aL, aM, i, J, K, L, f, c int32
	_, _ = ao, au
	N = m.G0
	e = N - 32
	m.G0 = e
	O = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[80])))
	if j != P {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if Q == 0 {
		goto k
	}
	R = m.G1
	S = m.G6
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	m.Env.PyErr_SetString(m, T, R+3386)
	a = m.M
	c = -1
a:
	m.G0 = e + 32
	return c
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = f
	c = 1
	goto a
j:
	s = *(*int32)(unsafe.Add(a, uint32(j)+40))
	if s == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t == 0 {
		goto e
	}
	W = m.T0[t].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	d = W
c:
	if d != 0 {
		goto l
	}
	Fn7669(m, l1)
	a = m.M
	c = -1
	goto a
k:
	U = m.G5
	o = Fn7583(m, l1, U, l2)
	a = m.M
	if o != 1 {
		c = o
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < p {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = p + 1
m:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(V)+40))
	if q == 0 {
		f = l1
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if r == 0 {
		f = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = r
	f = l1
	goto b
d:
	aB = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[80])))
	if z != aC {
		goto n
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aD == 0 {
		goto o
	}
	aE = m.G1
	aF = m.G6
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	m.Env.PyErr_SetString(m, aG, aE+3386)
	a = m.M
	g = -1
f:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		c = g
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F == 0 {
		L = g
		goto g
	}
	c = g
	goto a
e:
	X = m.G73
	if j != X {
		goto h
	}
	Y = m.Env.PyGen_GetCode(m, l1)
	a = m.M
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+25)))
	if Z&1 == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741824 <= u {
		b = l1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = u + 1
	b = l1
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = l1
	aa = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[81])))
	h = m.Env.PyObject_VectorcallMethod(m, ab, e+28, int32(-2147483647), int32(0))
	a = m.M
	if h != 0 {
		d = h
		goto c
	}
	ac = m.G4
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_ExceptionMatches(m, ad)
	a = m.M
	if ae == 0 {
		d = h
		goto c
	}
	af = m.G1
	ag = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[81])))
	ai = m.Env.PyObject_HasAttr(m, l1, ah)
	a = m.M
	m.Env.PyErr_SetRaisedException(m, ag)
	a = m.M
	if ai != 0 {
		d = h
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ak
	al = m.G1
	am = m.G12
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, al+39823, e+16)
	a = m.M
	c = -1
	goto a
l:
	ap = m.Env.PyIter_Check(m, d)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ap != 0 {
		goto p
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	ar = m.G1
	as = m.G12
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, ar+104627, e)
	a = m.M
	l = -1
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < v {
		c = l
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		c = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = l
	goto a
p:
	av = m.G74
	aw = m.G1
	if k == av {
		goto q
	}
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[80])))
	if k != ax {
		b = d
		goto d
	}
q:
	ay = m.G1
	az = m.G12
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	m.Env.PyErr_SetString(m, aA, ay+57801)
	a = m.M
	n = -1
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		c = n
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		c = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = n
	goto a
g:
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = L
	goto a
n:
	aJ = *(*int32)(unsafe.Add(a, uint32(z)+112))
	G = m.T0[aJ].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = G
	if G == 0 {
		goto r
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aK)+40))
	if H == 0 {
		f = b
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if I == 0 {
		f = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = I
	f = b
	goto b
o:
	aH = m.G5
	A = Fn7583(m, b, aH, l2)
	a = m.M
	if A != 1 {
		g = A
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < B {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 1
s:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	C = *(*int32)(unsafe.Add(a, uint32(aI)+40))
	if C == 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if D == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = D
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b
	g = 1
	goto f
r:
	aL = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aM = Fn7600(m, aL, l2)
	a = m.M
	if aM != 0 {
		goto t
	}
	i = 0
u:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		c = i
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		c = i
		goto a
	}
	L = i
	goto g
t:
	i = -1
	goto u
}
func Fn7741(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	D = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[82])))
	if D < 1 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if al != 60 {
		goto d
	}
	E = m.G1
	F = D + -1
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[82]))) = F
	c = *(*int32)(unsafe.Add(a, uint32(E+938660+F<<2)+508))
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
	Z = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[82])))
	if Z < 1 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aA != 60 {
		goto g
	}
	aa = m.G1
	ab = Z + -1
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[82]))) = ab
	d = *(*int32)(unsafe.Add(a, uint32(aa+938660+ab<<2)+508))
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
func Fn7784(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, e, O, j, P, Q, R, S, T, U, o, p, V, q, r, s int32
	var t, W, X, Y, Z, u, aa, ab, h, ac, ad, ae, af, ag, ah, ai int32
	var aj, ak, al, am, an, ao, d, ap, k, aq, ar, as, at, au, l, v int32
	var w, av, aw, ax, ay, az, aA, n, x, y, b, aB, z, aC, aD, aE int32
	var aF, aG, aH, A, B, aI, C, D, g, E, F, aJ, G, aK, H, I int32
	var aL, aM, i, J, K, L, f, c int32
	_, _ = ao, au
	N = m.G0
	e = N - 32
	m.G0 = e
	O = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[83])))
	if j != P {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if Q == 0 {
		goto k
	}
	R = m.G1
	S = m.G6
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	m.Env.PyErr_SetString(m, T, R+3386)
	a = m.M
	c = -1
a:
	m.G0 = e + 32
	return c
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = f
	c = 1
	goto a
j:
	s = *(*int32)(unsafe.Add(a, uint32(j)+40))
	if s == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t == 0 {
		goto e
	}
	W = m.T0[t].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	d = W
c:
	if d != 0 {
		goto l
	}
	Fn7786(m, l1)
	a = m.M
	c = -1
	goto a
k:
	U = m.G5
	o = Fn7699(m, l1, U, l2)
	a = m.M
	if o != 1 {
		c = o
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < p {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = p + 1
m:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(V)+40))
	if q == 0 {
		f = l1
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if r == 0 {
		f = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = r
	f = l1
	goto b
d:
	aB = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[83])))
	if z != aC {
		goto n
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aD == 0 {
		goto o
	}
	aE = m.G1
	aF = m.G6
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	m.Env.PyErr_SetString(m, aG, aE+3386)
	a = m.M
	g = -1
f:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		c = g
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F == 0 {
		L = g
		goto g
	}
	c = g
	goto a
e:
	X = m.G73
	if j != X {
		goto h
	}
	Y = m.Env.PyGen_GetCode(m, l1)
	a = m.M
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+25)))
	if Z&1 == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741824 <= u {
		b = l1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = u + 1
	b = l1
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = l1
	aa = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[84])))
	h = m.Env.PyObject_VectorcallMethod(m, ab, e+28, int32(-2147483647), int32(0))
	a = m.M
	if h != 0 {
		d = h
		goto c
	}
	ac = m.G4
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_ExceptionMatches(m, ad)
	a = m.M
	if ae == 0 {
		d = h
		goto c
	}
	af = m.G1
	ag = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[84])))
	ai = m.Env.PyObject_HasAttr(m, l1, ah)
	a = m.M
	m.Env.PyErr_SetRaisedException(m, ag)
	a = m.M
	if ai != 0 {
		d = h
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ak
	al = m.G1
	am = m.G12
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, al+39823, e+16)
	a = m.M
	c = -1
	goto a
l:
	ap = m.Env.PyIter_Check(m, d)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ap != 0 {
		goto p
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	ar = m.G1
	as = m.G12
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, ar+104627, e)
	a = m.M
	l = -1
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < v {
		c = l
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		c = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = l
	goto a
p:
	av = m.G74
	aw = m.G1
	if k == av {
		goto q
	}
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[83])))
	if k != ax {
		b = d
		goto d
	}
q:
	ay = m.G1
	az = m.G12
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	m.Env.PyErr_SetString(m, aA, ay+57801)
	a = m.M
	n = -1
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		c = n
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		c = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = n
	goto a
g:
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = L
	goto a
n:
	aJ = *(*int32)(unsafe.Add(a, uint32(z)+112))
	G = m.T0[aJ].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = G
	if G == 0 {
		goto r
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aK)+40))
	if H == 0 {
		f = b
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if I == 0 {
		f = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = I
	f = b
	goto b
o:
	aH = m.G5
	A = Fn7699(m, b, aH, l2)
	a = m.M
	if A != 1 {
		g = A
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < B {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 1
s:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	C = *(*int32)(unsafe.Add(a, uint32(aI)+40))
	if C == 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if D == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = D
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b
	g = 1
	goto f
r:
	aL = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aM = Fn7716(m, aL, l2)
	a = m.M
	if aM != 0 {
		goto t
	}
	i = 0
u:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		c = i
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		c = i
		goto a
	}
	L = i
	goto g
t:
	i = -1
	goto u
}
func Fn7905(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, ae, ac+104442)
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
		ag = m.G23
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
	D = 53414
n:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C + D
	ak = m.G6
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, C+47277, b+16)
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
	aY = m.G24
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
	m.Env.PyErr_SetString(m, aV, aT+8332)
	a = m.M
	d = Q
	goto a
i:
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	aI = Fn7849(m, g, l1, b+28)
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
	aO = Fn7875(m, aN, h, l2)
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
	D = 3925
	goto n
w:
	aq = m.G5
	if l1 != aq {
		ar = m.G1
		as = m.G6
		at = *(*int32)(unsafe.Add(a, uint32(as)))
		m.Env.PyErr_SetString(m, at, ar+57674)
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
	av = m.G24
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	l = 0
	j = Fn7859(m, g, aw, l, l, l, l)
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
	aB = m.Env.PyArg_UnpackTuple(m, F, aA+3925, int32(1), int32(3), b)
	a = m.M
	if aB == o {
		d = o
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aG = Fn7859(m, g, aC, aD, aE, aF, 0)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	I = Fn7875(m, aH, aG, l2)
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
	Fn7857(m, k, base.B2i32(aK == aL), J)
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
	a8 = m.G23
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
	a2 = m.G18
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
	a3 = m.G18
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
	a4 = m.G18
	e = base.B2i32(f == a4)
	goto b
}
func Fn8024(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, Q, b, R, o, p, t, q, S, T, f, j, U, V, W, k int32
	var u, d, X, v, Y, w, Z, l, aa, ab, ac, x, y, ad, c, z int32
	var h, A, ae, af, e, B, C, D, E, F, G, i, H, r, I, J int32
	var K, L, g, N, O, P, n int32
	var ag int64
	_, _ = W, ac
	s = 0
	Q = m.G0
	b = Q - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	R = m.G1
	ag = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ag
	if l3 == s {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto a
	}
	if o == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 16737
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 104833
	aa = m.G12
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, l+104287, b)
	a = m.M
a:
	P = m.G1
	Fn7816(m, P+16703, 145, P+1028)
	a = m.M
	n = 0
e:
	m.G0 = b + 80
	return n
h:
	if c == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = z + 1
n:
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	A = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	e = m.Env.PyObject_VectorcallMethod(m, af, b+64, int32(-2147483645), int32(0))
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto i
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < D {
		goto j
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = E
	if E != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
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
	if e == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= i {
		g = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = i + 1
	if i == 1073741823 {
		g = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	if i != 0 {
		g = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = e
c:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		n = g
		goto e
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if O != 0 {
		n = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	n = g
	goto e
p:
	ad = m.Env.PyObject_GetAttr(m, d, v)
	a = m.M
	c = ad
	goto h
q:
	if f == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < x {
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	if y != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
d:
	X = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[88])))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = *(*int32)(unsafe.Add(a, uint32(Y)+72))
	if w == 0 {
		goto p
	}
	Z = m.T0[w].(func(*base.Module, int32, int32) int32)(m, d, v)
	a = m.M
	c = Z
	goto h
f:
	if l2 != 1 {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		d = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
	d = k
	goto d
g:
	q = 0
	S = m.G1
	T = Fn8002(m, l3, l1+l2<<2, b+64, q, b+60, l2, o, S+16737, q)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if T < q {
		goto q
	}
	if l2 != 0 {
		d = f
		goto d
	}
	if f != 0 {
		d = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 16737
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 104833
	U = m.G12
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, j+104287, b+32)
	a = m.M
	goto a
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < t {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = t + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	goto g
b:
	L = m.G1
	Fn7816(m, L+16703, 147, L+1028)
	a = m.M
	g = 0
	goto c
o:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto b
	}
	r = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		J = r
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto b
	}
	J = I
s:
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
}
func Fn8181(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, ae, ac+104442)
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
		ag = m.G23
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
	D = 53414
n:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C + D
	ak = m.G6
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, C+47277, b+16)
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
	aY = m.G24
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
	m.Env.PyErr_SetString(m, aV, aT+8332)
	a = m.M
	d = Q
	goto a
i:
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	aI = Fn8123(m, g, l1, b+28)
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
	aO = Fn8150(m, aN, h, l2)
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
	D = 3925
	goto n
w:
	aq = m.G5
	if l1 != aq {
		ar = m.G1
		as = m.G6
		at = *(*int32)(unsafe.Add(a, uint32(as)))
		m.Env.PyErr_SetString(m, at, ar+57674)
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
	av = m.G24
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	l = 0
	j = Fn8133(m, g, aw, l, l, l, l)
	a = m.M
	if j == l {
		goto f
	}
	ax = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(j)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[91])))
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
	aB = m.Env.PyArg_UnpackTuple(m, F, aA+3925, int32(1), int32(3), b)
	a = m.M
	if aB == o {
		d = o
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aG = Fn8133(m, g, aC, aD, aE, aF, 0)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	I = Fn8150(m, aH, aG, l2)
	a = m.M
	if I != 0 {
		d = I
		goto a
	}
	goto f
t:
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[92])))
	J = 0
	Fn8131(m, k, base.B2i32(aK == aL), J)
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
	aR = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[91])))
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
	a8 = m.G23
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
	a2 = m.G18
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
	a3 = m.G18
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
	a4 = m.G18
	e = base.B2i32(f == a4)
	goto b
}
func Fn8218(m *base.Module, l0 int32) {
	a := m.M
	var Z, aa, ab, ac, ad, ae, af, b, s, t, c, u, v, d, w, x int32
	var e, y, z, f, A, B, g, C, D, h, E, F, i, G, H, j int32
	var I, J, k, K, L, l, N, O, n, P, Q, o, R, S, p, T int32
	var U, q, V, W, ag, X, r, ah, Y, ai int32
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+196))
	if aa == 0 {
		goto a
	}
	ab = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if ab != 0 {
		goto a
	}
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+24))
	if ae != ac+4481 {
		goto a
	}
	af = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if af != 0 {
		goto q
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t != 0 {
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
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		goto c
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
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
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < w {
		goto d
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x != 0 {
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
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto e
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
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
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < A {
		goto f
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	if B != 0 {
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
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < C {
		goto g
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	if D != 0 {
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
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < E {
		goto h
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = F
	if F != 0 {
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
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < G {
		goto i
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	if H != 0 {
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
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < I {
		goto j
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = J
	if J != 0 {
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
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < K {
		goto k
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	if L != 0 {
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
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < N {
		goto l
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = O
	if O != 0 {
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
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < P {
		goto m
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Q
	if Q != 0 {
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
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < R {
		goto n
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = S
	if S != 0 {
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
	q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if q == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	V = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < V {
		goto p
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = W
	if W != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	ag = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[93])))
	if 7 < r {
		goto r
	}
	ah = *(*int32)(unsafe.Add(a, uint32(X)+16))
	if ah != 68 {
		goto r
	}
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[93]))) = r + 1
	*(*int32)(unsafe.Add(a, uint32(Y+941972+r<<2+2476))) = l0
	return
q:
	return
r:
	ai = *(*int32)(unsafe.Add(a, uint32(X)+160))
	m.T0[ai].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto q
}
func Fn8341(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, W, b, X, r, s, v, Y, Z, e, k, aa, ab, ac, l, w int32
	var g, x, n, y, ad, z, A, f, ae, o, af, ag, ah, B, C, ai int32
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
	ap = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[94])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 67397
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 104833
	af = m.G12
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, o+104287, b)
	a = m.M
a:
	H = m.G1
	Fn8105(m, H+67340, 160, H+1715)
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
	Fn8105(m, N+67340, 160, N+1715)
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
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = J + 1
n:
	aj = m.G2
	h = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[97])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[98])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[99])))
	an = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[100])))
	ao = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[101])))
	p = Fn8343(m, ak, aj+4508, al, c, am, an, ao)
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
	n = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[95])))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[96])))
	if y < 1 {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ad != 20 {
		goto j
	}
	z = m.G1
	A = y + -1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[96]))) = A
	f = *(*int32)(unsafe.Add(a, uint32(z+941972+A<<2)+2332))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	V = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(f))) = V
	ae = m.Env.PyObject_Init(m, f, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, f)
	a = m.M
	c = f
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
	g = l
	goto e
g:
	Y = m.G1
	Z = Fn8316(m, l3, l1+l2<<2, b+64, b+76, l2, r, Y+67397)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z < 0 {
		goto o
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 67397
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 104833
	aa = m.G12
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, k+104287, b+32)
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
func Fn8395(m *base.Module, l0 int32, l1 int32) int32 {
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
	J = m.G29
	if h != J {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = m.G29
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
	ag = m.G28
	if h != ag {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = m.G28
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
	N = m.G28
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
	S = m.G29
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
	U = m.G37
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if U != q {
		b = q
		goto a
	}
	V = m.G37
	r = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < r {
		goto b
	}
	W = m.G37
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = s
	if s != 0 {
		goto b
	}
	X = m.G37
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
	ad = m.G12
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, ac+104678, c)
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
	ar = m.G37
	D = m.T0[C].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if ar != D {
		b = D
		goto a
	}
	as = m.G37
	E = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < E {
		goto c
	}
	at = m.G37
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = F
	if F != 0 {
		goto c
	}
	au = m.G37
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
	aA = m.G12
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, az+104678, c+16)
	a = m.M
	b = 0
	goto a
l:
	ao = m.G29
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
	am = m.G28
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
func Fn8687(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, e, O, j, P, Q, R, S, T, U, o, p, V, q, r, s int32
	var t, W, X, Y, Z, u, aa, ab, h, ac, ad, ae, af, ag, ah, ai int32
	var aj, ak, al, am, an, ao, d, ap, k, aq, ar, as, at, au, l, v int32
	var w, av, aw, ax, ay, az, aA, n, x, y, b, aB, z, aC, aD, aE int32
	var aF, aG, aH, A, B, aI, C, D, g, E, F, aJ, G, aK, H, I int32
	var aL, aM, i, J, K, L, f, c int32
	_, _ = ao, au
	N = m.G0
	e = N - 32
	m.G0 = e
	O = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[102])))
	if j != P {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if Q == 0 {
		goto k
	}
	R = m.G1
	S = m.G6
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	m.Env.PyErr_SetString(m, T, R+3386)
	a = m.M
	c = -1
a:
	m.G0 = e + 32
	return c
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = f
	c = 1
	goto a
j:
	s = *(*int32)(unsafe.Add(a, uint32(j)+40))
	if s == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t == 0 {
		goto e
	}
	W = m.T0[t].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	d = W
c:
	if d != 0 {
		goto l
	}
	Fn8689(m, l1)
	a = m.M
	c = -1
	goto a
k:
	U = m.G5
	o = Fn8496(m, l1, U, l2)
	a = m.M
	if o != 1 {
		c = o
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < p {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = p + 1
m:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(V)+40))
	if q == 0 {
		f = l1
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if r == 0 {
		f = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = r
	f = l1
	goto b
d:
	aB = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[102])))
	if z != aC {
		goto n
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aD == 0 {
		goto o
	}
	aE = m.G1
	aF = m.G6
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	m.Env.PyErr_SetString(m, aG, aE+3386)
	a = m.M
	g = -1
f:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		c = g
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F == 0 {
		L = g
		goto g
	}
	c = g
	goto a
e:
	X = m.G73
	if j != X {
		goto h
	}
	Y = m.Env.PyGen_GetCode(m, l1)
	a = m.M
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+25)))
	if Z&1 == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741824 <= u {
		b = l1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = u + 1
	b = l1
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = l1
	aa = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[103])))
	h = m.Env.PyObject_VectorcallMethod(m, ab, e+28, int32(-2147483647), int32(0))
	a = m.M
	if h != 0 {
		d = h
		goto c
	}
	ac = m.G4
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_ExceptionMatches(m, ad)
	a = m.M
	if ae == 0 {
		d = h
		goto c
	}
	af = m.G1
	ag = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[103])))
	ai = m.Env.PyObject_HasAttr(m, l1, ah)
	a = m.M
	m.Env.PyErr_SetRaisedException(m, ag)
	a = m.M
	if ai != 0 {
		d = h
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ak
	al = m.G1
	am = m.G12
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, al+39823, e+16)
	a = m.M
	c = -1
	goto a
l:
	ap = m.Env.PyIter_Check(m, d)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ap != 0 {
		goto p
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	ar = m.G1
	as = m.G12
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, ar+104627, e)
	a = m.M
	l = -1
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < v {
		c = l
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		c = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = l
	goto a
p:
	av = m.G74
	aw = m.G1
	if k == av {
		goto q
	}
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[102])))
	if k != ax {
		b = d
		goto d
	}
q:
	ay = m.G1
	az = m.G12
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	m.Env.PyErr_SetString(m, aA, ay+57801)
	a = m.M
	n = -1
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		c = n
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		c = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = n
	goto a
g:
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = L
	goto a
n:
	aJ = *(*int32)(unsafe.Add(a, uint32(z)+112))
	G = m.T0[aJ].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = G
	if G == 0 {
		goto r
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aK)+40))
	if H == 0 {
		f = b
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if I == 0 {
		f = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = I
	f = b
	goto b
o:
	aH = m.G5
	A = Fn8496(m, b, aH, l2)
	a = m.M
	if A != 1 {
		g = A
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < B {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 1
s:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	C = *(*int32)(unsafe.Add(a, uint32(aI)+40))
	if C == 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if D == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = D
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b
	g = 1
	goto f
r:
	aL = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aM = Fn8512(m, aL, l2)
	a = m.M
	if aM != 0 {
		goto t
	}
	i = 0
u:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		c = i
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		c = i
		goto a
	}
	L = i
	goto g
t:
	i = -1
	goto u
}
func Fn8715(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ad = Fn8678(m, y, D, D, b+40, ac+30743)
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
	c = Fn8476(m, al, b+44, -2147483648, P)
	a = m.M
	if c == P {
		goto c
	}
	Q = 0
	Fn8513(m, c, Q, Q)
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
	Fn8478(m, T+30632, 195, T+2303)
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
	Fn8478(m, O+30632, 194, O+2303)
	a = m.M
	goto b
m:
	ai = m.G1
	aj = Fn8680(m, l3, b+28, b+32, 0, d, ai+30743, 1)
	a = m.M
	if -1 < aj {
		goto j
	}
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 30743
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e + 21920
	af = m.G12
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, e+104287, b)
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
func Fn8953(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, e, O, j, P, Q, R, S, T, U, o, p, V, q, r, s int32
	var t, W, X, Y, Z, u, aa, ab, h, ac, ad, ae, af, ag, ah, ai int32
	var aj, ak, al, am, an, ao, d, ap, k, aq, ar, as, at, au, l, v int32
	var w, av, aw, ax, ay, az, aA, n, x, y, b, aB, z, aC, aD, aE int32
	var aF, aG, aH, A, B, aI, C, D, g, E, F, aJ, G, aK, H, I int32
	var aL, aM, i, J, K, L, f, c int32
	_, _ = ao, au
	N = m.G0
	e = N - 32
	m.G0 = e
	O = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[104])))
	if j != P {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if Q == 0 {
		goto k
	}
	R = m.G1
	S = m.G6
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	m.Env.PyErr_SetString(m, T, R+3386)
	a = m.M
	c = -1
a:
	m.G0 = e + 32
	return c
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = f
	c = 1
	goto a
j:
	s = *(*int32)(unsafe.Add(a, uint32(j)+40))
	if s == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t == 0 {
		goto e
	}
	W = m.T0[t].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	d = W
c:
	if d != 0 {
		goto l
	}
	Fn8955(m, l1)
	a = m.M
	c = -1
	goto a
k:
	U = m.G5
	o = Fn8847(m, l1, U, l2)
	a = m.M
	if o != 1 {
		c = o
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < p {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = p + 1
m:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(V)+40))
	if q == 0 {
		f = l1
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if r == 0 {
		f = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = r
	f = l1
	goto b
d:
	aB = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[104])))
	if z != aC {
		goto n
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aD == 0 {
		goto o
	}
	aE = m.G1
	aF = m.G6
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	m.Env.PyErr_SetString(m, aG, aE+3386)
	a = m.M
	g = -1
f:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		c = g
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F == 0 {
		L = g
		goto g
	}
	c = g
	goto a
e:
	X = m.G73
	if j != X {
		goto h
	}
	Y = m.Env.PyGen_GetCode(m, l1)
	a = m.M
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+25)))
	if Z&1 == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741824 <= u {
		b = l1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = u + 1
	b = l1
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = l1
	aa = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[105])))
	h = m.Env.PyObject_VectorcallMethod(m, ab, e+28, int32(-2147483647), int32(0))
	a = m.M
	if h != 0 {
		d = h
		goto c
	}
	ac = m.G4
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_ExceptionMatches(m, ad)
	a = m.M
	if ae == 0 {
		d = h
		goto c
	}
	af = m.G1
	ag = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[105])))
	ai = m.Env.PyObject_HasAttr(m, l1, ah)
	a = m.M
	m.Env.PyErr_SetRaisedException(m, ag)
	a = m.M
	if ai != 0 {
		d = h
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ak
	al = m.G1
	am = m.G12
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, al+39823, e+16)
	a = m.M
	c = -1
	goto a
l:
	ap = m.Env.PyIter_Check(m, d)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ap != 0 {
		goto p
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	ar = m.G1
	as = m.G12
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, ar+104627, e)
	a = m.M
	l = -1
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < v {
		c = l
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		c = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = l
	goto a
p:
	av = m.G74
	aw = m.G1
	if k == av {
		goto q
	}
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[104])))
	if k != ax {
		b = d
		goto d
	}
q:
	ay = m.G1
	az = m.G12
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	m.Env.PyErr_SetString(m, aA, ay+57801)
	a = m.M
	n = -1
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		c = n
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		c = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = n
	goto a
g:
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = L
	goto a
n:
	aJ = *(*int32)(unsafe.Add(a, uint32(z)+112))
	G = m.T0[aJ].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = G
	if G == 0 {
		goto r
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aK)+40))
	if H == 0 {
		f = b
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if I == 0 {
		f = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = I
	f = b
	goto b
o:
	aH = m.G5
	A = Fn8847(m, b, aH, l2)
	a = m.M
	if A != 1 {
		g = A
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < B {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 1
s:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	C = *(*int32)(unsafe.Add(a, uint32(aI)+40))
	if C == 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if D == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = D
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b
	g = 1
	goto f
r:
	aL = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aM = Fn8863(m, aL, l2)
	a = m.M
	if aM != 0 {
		goto t
	}
	i = 0
u:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		c = i
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		c = i
		goto a
	}
	L = i
	goto g
t:
	i = -1
	goto u
}
func Fn9160(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, ae, ac+104442)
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
		ag = m.G23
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
	D = 53414
n:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C + D
	ak = m.G6
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, C+47277, b+16)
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
	aY = m.G24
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
	m.Env.PyErr_SetString(m, aV, aT+8332)
	a = m.M
	d = Q
	goto a
i:
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	aI = Fn9104(m, g, l1, b+28)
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
	aO = Fn9130(m, aN, h, l2)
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
	D = 3925
	goto n
w:
	aq = m.G5
	if l1 != aq {
		ar = m.G1
		as = m.G6
		at = *(*int32)(unsafe.Add(a, uint32(as)))
		m.Env.PyErr_SetString(m, at, ar+57674)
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
	av = m.G24
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	l = 0
	j = Fn9114(m, g, aw, l, l, l, l)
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
	aB = m.Env.PyArg_UnpackTuple(m, F, aA+3925, int32(1), int32(3), b)
	a = m.M
	if aB == o {
		d = o
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aG = Fn9114(m, g, aC, aD, aE, aF, 0)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	I = Fn9130(m, aH, aG, l2)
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
	Fn9112(m, k, base.B2i32(aK == aL), J)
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
	a8 = m.G23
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
	a2 = m.G18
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
	a3 = m.G18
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
	a4 = m.G18
	e = base.B2i32(f == a4)
	goto b
}
func Fn9459(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn9364(m, Y+11620, 209, Y+2775)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 11637
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 21920
	ag = m.G12
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, l+104287, b)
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
	ab = Fn9426(m, l3, l1+l2<<2, b+32, c, b+24, z, p, aa+11637, 1)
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
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[108])))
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
	Fn9364(m, F+11620, 210, F+2775)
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
func Fn9484(m *base.Module) int32 {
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
	U = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	n = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[110]))) = n
	if n == 0 {
		goto a
	}
	d = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	W = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W
	o = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[113]))) = o
	if o == 0 {
		goto a
	}
	e = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	Y = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	p = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[116]))) = p
	if p == 0 {
		goto a
	}
	q = m.G1
	ay = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b))) = ay
	r = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[118]))) = r
	if r == 0 {
		goto a
	}
	f = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa
	s = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[121]))) = s
	if s == 0 {
		goto a
	}
	g = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ab
	az = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b))) = az
	t = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[124]))) = t
	if t == 0 {
		goto a
	}
	h = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad
	u = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[126]))) = u
	if u == 0 {
		goto a
	}
	i = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	af = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af
	v = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[129]))) = v
	if v == 0 {
		goto a
	}
	j = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	w = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[131]))) = w
	if w == 0 {
		goto a
	}
	x = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[132])))
	y = m.G5
	z = m.Env.PySlice_New(m, y, ai, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[133]))) = z
	if z == 0 {
		goto a
	}
	A = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[134])))
	B = m.G5
	C = m.Env.PySlice_New(m, aj, B, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[135]))) = C
	if C == 0 {
		goto a
	}
	D = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[136])))
	E = m.G5
	F = m.Env.PySlice_New(m, E, ak, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[137]))) = F
	if F == 0 {
		goto a
	}
	G = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[138])))
	H = m.G5
	I = m.Env.PySlice_New(m, H, al, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[139]))) = I
	if I == 0 {
		goto a
	}
	k = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	an = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = an
	J = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[142]))) = J
	if J == 0 {
		goto a
	}
	K = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	L = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[144]))) = L
	if L == 0 {
		goto a
	}
	c = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = as
	at = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = at
	au = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = au
	av = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = av
	N = m.Env.PyTuple_FromArray(m, b, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[152]))) = N
	if N == 0 {
		goto a
	}
	O = m.G1
	aA = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_rotl(aA, int64(32))
	P = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[154]))) = P
	if P == 0 {
		goto a
	}
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	ax = m.G1
	Q = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[155]))) = Q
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
func Fn10018(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ah, j, ai, k, l, d, y, aj, ak, al, z, am, an, A, B, C int32
	var n, ao, D, b, o, r, e, ap, aq, E, ar, s, F, t, G, u int32
	var H, v, I, J, as, at, au, K, L, N, O, P, p, Q, q, R int32
	var S, av, c, T, aw, U, ax, ay, az, aA, h, w, V, W, aB, X int32
	var aC, aD, aE, aF, aG, Y, aH, Z, aI, i, aJ, aa, x, aK, ab, aL int32
	var ac, aM, ad, aN, aO, g, ae, aP, af, f, ag int32
	_ = al
	ah = m.G0
	j = ah - 16
	m.G0 = j
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if ai != 0 {
		ag = 0
		goto l
	}
	k = 0
	if l2 == k {
		g = k
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if d != 0 {
		goto m
	}
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(j))) = y + 97487
	aj = m.G38
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, y+7505, j)
	a = m.M
	g = 0
b:
	Fn9903(m, g)
	a = m.M
	ae = 0
	Fn9903(m, ae)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aP == ae {
		f = k
		goto a
	}
	af = m.G1
	Fn10023(m)
	a = m.M
	Fn9920(m, af+26603, 221, af+1941)
	a = m.M
	f = k
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn9929(m, l0)
	a = m.M
	ag = f
l:
	m.G0 = j + 16
	return ag
m:
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	am = m.G32
	if z == am {
		goto n
	}
	an = m.G31
	if z != an {
		goto o
	}
n:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if A <= 1073741823 {
		goto p
	}
	b = d
	o = 0
	r = 0
f:
	e = r
q:
	if o != 0 {
		goto r
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aq = m.G32
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ap != aq {
		goto s
	}
	if E <= e {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+12))
	s = *(*int32)(unsafe.Add(a, uint32(ar+e<<2)))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if F < 1073741824 {
		u = s
		H = F
		goto g
	}
	v = s
h:
	p = v
	Q = e + 1
t:
	q = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = p
	if q == 0 {
		c = p
		goto i
	}
	R = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < R {
		c = p
		goto i
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = S
	if S != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
u:
	av = *(*int32)(unsafe.Add(a, uint32(l)+12))
	c = av
i:
	T = 0
	aw = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[156])))
	if c == U {
		x = T
		goto j
	}
	ax = m.G5
	if c == ax {
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+4))
	az = m.G27
	if ay != az {
		goto v
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aA != 1 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+16))
	w = h & 32
	V = int32(uint32(h)>>2) & 7
	if V == 1 {
		goto w
	}
	if V != 2 {
		goto x
	}
	if w == 0 {
		goto y
	}
	if h&64 != 0 {
		goto z
	}
	W = 28
A:
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(c+W))))
	i = aB
d:
	if i != 45 {
		goto e
	}
	x = T
j:
	if x == 0 {
		e = Q
		goto q
	}
e:
	aK = m.G9
	ab = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ab {
		goto B
	}
	aL = m.G9
	*(*int32)(unsafe.Add(a, uint32(aL))) = ab + 1
B:
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	aM = m.G9
	if 1073741823 < ac {
		f = aM
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	aN = m.G9
	if ad != 0 {
		f = aN
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	aO = m.G9
	f = aO
	goto a
o:
	C = 0
	n = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if n == C {
		g = C
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(n)+4))
	D = *(*int32)(unsafe.Add(a, uint32(ao)+112))
	if D == 0 {
		g = n
		goto b
	}
	b = n
	o = D
	r = -1
	goto f
p:
	*(*int32)(unsafe.Add(a, uint32(d))) = A + 1
	B = 0
	b = d
	o = B
	r = B
	goto f
c:
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < K {
		goto k
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	if L != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
k:
	N = m.G10
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < O {
		f = N
		goto a
	}
	P = m.G10
	*(*int32)(unsafe.Add(a, uint32(P))) = O + 1
	f = P
	goto a
r:
	I = m.T0[o].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if I != 0 {
		p = I
		Q = e
		goto t
	}
	J = m.Env.PyErr_Occurred(m)
	a = m.M
	if J == 0 {
		goto c
	}
	as = m.G23
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = Fn9940(m, J, at)
	a = m.M
	if au != 0 {
		goto C
	}
	g = b
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
	v = u
	goto h
s:
	if E <= e {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(b+16+e<<2)))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		v = t
		goto h
	}
	u = t
	H = G
	goto g
C:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c
v:
	aJ = m.Env.PyObject_RichCompare(m, c, U, int32(3))
	a = m.M
	aa = Fn10004(m, aJ)
	a = m.M
	if 0 <= aa {
		x = aa
		goto j
	}
	g = b
	goto b
x:
	if w == 0 {
		goto D
	}
	if h&64 != 0 {
		goto E
	}
	Y = 28
F:
	Z = c + Y
G:
	aI = *(*int32)(unsafe.Add(a, uint32(Z)))
	i = aI
	goto d
y:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(aF))))
	i = aG
	goto d
w:
	if w == 0 {
		goto H
	}
	if h&64 != 0 {
		goto I
	}
	X = 28
J:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c+X))))
	i = aC
	goto d
z:
	W = 20
	goto A
H:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	i = aE
	goto d
I:
	X = 20
	goto J
D:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Z = aH
	goto G
E:
	Y = 20
	goto F
}
func Fn10236(m *base.Module, l0 int32, l1 int32) int32 {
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
	J = m.G29
	if h != J {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = m.G29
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
	ag = m.G28
	if h != ag {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = m.G28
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
	N = m.G28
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
	S = m.G29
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
	U = m.G37
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if U != q {
		b = q
		goto a
	}
	V = m.G37
	r = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < r {
		goto b
	}
	W = m.G37
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = s
	if s != 0 {
		goto b
	}
	X = m.G37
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
	ad = m.G12
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, ac+104678, c)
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
	ar = m.G37
	D = m.T0[C].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if ar != D {
		b = D
		goto a
	}
	as = m.G37
	E = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < E {
		goto c
	}
	at = m.G37
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = F
	if F != 0 {
		goto c
	}
	au = m.G37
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
	aA = m.G12
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, az+104678, c+16)
	a = m.M
	b = 0
	goto a
l:
	ao = m.G29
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
	am = m.G28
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
func Fn10276(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ao = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[157])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 45512
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 104833
	ae = m.G12
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, i+104287, b)
	a = m.M
a:
	U = m.G1
	Fn10080(m, U+45494, 817, U+2360)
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
	Fn10080(m, R+45494, q, R+2360)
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
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[158])))
	w = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[159])))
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
	Y = Fn10172(m, l3, l1+l2<<2, b+56, o, b+52, l2, l, X+45512, o)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 45512
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 104833
	Z = m.G12
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, g+104287, b+32)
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
	C = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[160])))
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
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[161])))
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
func Fn10278(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	as = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[157])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 46762
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 104833
	ac = m.G12
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, i+104287, b)
	a = m.M
a:
	R = m.G1
	Fn10080(m, R+46744, 828, R+2360)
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
	B = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[162])))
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
	G = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[163])))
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
	Fn10064(m, J)
	a = m.M
	L = m.G1
	Fn10080(m, L+46744, K, L+2360)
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
	v = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[159])))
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
	V = Fn10172(m, l3, l1+l2<<2, b+64, o, b+76, l2, l, U+46762, o)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 46762
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 104833
	W = m.G12
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = m.Env.PyErr_Format(m, X, g+104287, b+32)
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
	q = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[162])))
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < O {
		k = q
		f = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = O + 1
	aq = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[162])))
	k = ar
	f = c
	goto b
n:
	C = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ah = m.G28
	if C == ah {
		ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
		j = ai & 1
		goto c
	}
	aj = m.G29
	if C == aj {
		at = *(*float64)(unsafe.Add(a, uint32(d)+8))
		j = base.F64_eq(at, float64(0))
		goto c
	}
	ak = m.Env.PyObject_RichCompare(m, d, B, int32(2))
	a = m.M
	D = Fn10203(m, ak)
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
func Fn10321(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	as = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[164])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 17734
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 104833
	ad = m.G12
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, o+104287, b)
	a = m.M
a:
	T = m.G1
	Fn10080(m, T+17724, 1407, T+2360)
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
	Fn10064(m, i)
	a = m.M
	Fn10064(m, j)
	a = m.M
	Q = m.G1
	Fn10080(m, Q+17724, 1408, Q+2360)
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
	ak = m.G31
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
	an = m.Env.Py_EnterRecursiveCall(m, am+11065)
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
	aq = m.G19
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	m.Env.PyErr_SetString(m, ar, ap+43629)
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
	ag = m.G16
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_GivenExceptionMatches(m, C, ah)
	a = m.M
	if ai == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
s:
	D = Fn10099(m, u)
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
	ab = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[165])))
	u = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[166])))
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
	X = Fn10172(m, l3, l1+l2<<2, b+64, t, b+76, l2, r, W+17734, t)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 17734
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 104833
	Y = m.G12
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, l+104287, b+32)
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
func Fn10333(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, b, s, U, k, l, t, n, u, o, V, W, v, X, w, Y int32
	var x, p, Z, f, aa, ab, ac, g, y, z, h, A, q, r, B, ad int32
	var C, ae, D, c, E, af, ag, ah, ai, e, F, G, H, i, I, J int32
	var K, L, d, aj, N, O, P, ak, al, am, j, Q, R, S int32
	var an int64
	_, _, _ = ac, aj, am
	T = m.G0
	b = T - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	s = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	an = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = an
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
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 40778
	aj = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto n
	}
	N = d + 5130
o:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N
	if l2 < 1 {
		goto p
	}
	O = 2
q:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	if l2 < 1 {
		goto r
	}
	P = d + 21920
s:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P
	ak = m.G12
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, d+104287, b)
	a = m.M
a:
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if j == 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto d
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
d:
	S = m.G1
	Fn10080(m, S+40733, 1594, S+2360)
	a = m.M
e:
	m.G0 = b + 80
	return 0
b:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	af = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	ah = m.G6
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	e = Fn10092(m, ai, b+60, -2147483647)
	a = m.M
	if e == E {
		goto f
	}
	Fn10206(m, e, 0)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		goto f
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	H = m.G1
	Fn10080(m, H+40733, 1595, H+2360)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if i == 0 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < I {
		goto g
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	if J != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto e
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
h:
	switch l2 + -1 {
	case 0:
		q = 0
		goto k
	case 1:
		goto t
	default:
		goto m
	}
c:
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if g == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	if z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
i:
	o = 0
	V = m.G1
	W = Fn10172(m, l3, l1+l2<<2, b+56, o, b+72, l2, k, V+40778, o)
	a = m.M
	if W < o {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v != 0 {
		p = v
		goto u
	}
	X = m.G5
	w = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < w {
		goto v
	}
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(Y))) = w + 1
v:
	x = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	p = x
u:
	if l2 != 0 {
		c = p
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Z != 0 {
		c = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 40778
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 104833
	aa = m.G12
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, f+104287, b+32)
	a = m.M
	goto c
j:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < u {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = u + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	goto i
l:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < t {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = t + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	goto j
k:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	if q != 0 {
		c = q
		goto b
	}
	ad = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < C {
		goto z
	}
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae))) = C + 1
z:
	D = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	c = D
	goto b
t:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < A {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = A + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	q = h
	goto k
n:
	N = d + 5883
	goto o
p:
	O = 1
	goto q
r:
	P = d + 104833
	goto s
}
func Fn10493(m *base.Module, l0 int32) {
	a := m.M
	var Z, aa, ab, ac, ad, ae, af, b, s, t, c, u, v, d, w, x int32
	var e, y, z, f, A, B, g, C, D, h, E, F, i, G, H, j int32
	var I, J, k, K, L, l, N, O, n, P, Q, o, R, S, p, T int32
	var U, q, V, W, ag, X, r, ah, Y, ai int32
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+196))
	if aa == 0 {
		goto a
	}
	ab = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if ab != 0 {
		goto a
	}
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+24))
	if ae != ac+5855 {
		goto a
	}
	af = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if af != 0 {
		goto q
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		goto c
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < w {
		goto d
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto e
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < A {
		goto f
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	if B != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if g == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < C {
		goto g
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	if D != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < E {
		goto h
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = F
	if F != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < G {
		goto i
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	if H != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < I {
		goto j
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = J
	if J != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if k == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < K {
		goto k
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	if L != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < N {
		goto l
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = O
	if O != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if n == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < P {
		goto m
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Q
	if Q != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if o == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < R {
		goto n
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = S
	if S != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if p == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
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
	q = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if q == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	V = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < V {
		goto p
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = W
	if W != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	ag = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[170])))
	if 7 < r {
		goto r
	}
	ah = *(*int32)(unsafe.Add(a, uint32(X)+16))
	if ah != 80 {
		goto r
	}
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[170]))) = r + 1
	*(*int32)(unsafe.Add(a, uint32(Y+964852+r<<2+936))) = l0
	return
q:
	return
r:
	ai = *(*int32)(unsafe.Add(a, uint32(X)+160))
	m.T0[ai].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto q
}
func Fn10547(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, aa, b, x, ab, q, ac, h, y, z, ad, ae, af, A, f, o int32
	var B, C, D, E, ag, r, ah, i, F, G, ai, aj, ak, H, e, al int32
	var I, am, J, an, ao, g, K, L, N, O, s, ap, P, aq, ar, as int32
	var at, au, av, aw, ax, ay, az, aA, p, Q, R, S, j, aB, aC, k int32
	var t, T, U, u, aD, aE, l, V, W, n, X, Y, c, d, aF, Z int32
	var v int32
	w = 0
	aa = m.G0
	b = aa - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w
	x = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[171])))
	q = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[172])))
	ac = *(*int32)(unsafe.Add(a, uint32(q)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, ab, q, ac)
	a = m.M
	if h == w {
		goto n
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < y {
		f = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = y + 1
	f = h
b:
	o = 99
	B = m.Env.PyObject_IsInstance(m, l1, f)
	a = m.M
	if B == -1 {
		c = f
		d = o
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < C {
		goto c
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if D != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if B != 0 {
		goto d
	}
	E = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[171])))
	r = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[173])))
	ah = *(*int32)(unsafe.Add(a, uint32(r)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, ag, r, ah)
	a = m.M
	if i == 0 {
		goto o
	}
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < F {
		e = i
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = F + 1
	e = i
e:
	al = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[174])))
	am = *(*int32)(unsafe.Add(a, uint32(e)+4))
	J = *(*int32)(unsafe.Add(a, uint32(am)+72))
	if J == 0 {
		goto p
	}
	an = m.T0[J].(func(*base.Module, int32, int32) int32)(m, e, I)
	a = m.M
	g = an
q:
	if g == 0 {
		c = e
		d = o
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto f
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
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
	if l1 == g {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = m.G27
	if s != ap {
		goto r
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < P {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = P + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
t:
	j = 100
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[175])))
	k = Fn10548(m, b+12, aC)
	a = m.M
	if k != 0 {
		goto u
	}
	c = 0
	d = j
a:
	Fn10425(m, c)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn10425(m, aF)
	a = m.M
	Z = m.G1
	Fn10448(m, Z+45051, d, Z+1987)
	a = m.M
	v = 0
h:
	m.G0 = b + 16
	return v
i:
	c = 0
	d = 99
	goto a
n:
	z = m.Env.PyErr_Occurred(m)
	a = m.M
	if z == 0 {
		goto v
	}
	ad = m.G16
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_GivenExceptionMatches(m, z, ae)
	a = m.M
	if af == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
v:
	A = Fn10451(m, q)
	a = m.M
	if A == 0 {
		goto i
	}
	f = A
	goto b
d:
	Q = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < R {
		v = Q
		goto h
	}
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(S))) = R + 1
	v = S
	goto h
o:
	G = m.Env.PyErr_Occurred(m)
	a = m.M
	if G == 0 {
		goto j
	}
	ai = m.G16
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_GivenExceptionMatches(m, G, aj)
	a = m.M
	if ak != 0 {
		goto w
	}
	c = 0
	d = o
	goto a
j:
	H = Fn10451(m, r)
	a = m.M
	if H != 0 {
		e = H
		goto e
	}
	c = 0
	d = o
	goto a
w:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
p:
	ao = m.Env.PyObject_GetAttr(m, e, I)
	a = m.M
	g = ao
	goto q
r:
	aq = m.G28
	if s != aq {
		goto x
	}
	ar = m.G28
	as = *(*int32)(unsafe.Add(a, uint32(ar)+44))
	at = m.T0[as].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	p = at
k:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	if p != 0 {
		goto t
	}
	c = 0
	d = 100
	goto a
x:
	au = m.G29
	if s == au {
		av = m.G29
		aw = *(*int32)(unsafe.Add(a, uint32(av)+44))
		ax = m.T0[aw].(func(*base.Module, int32) int32)(m, l1)
		a = m.M
		p = ax
		goto k
	}
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[176])))
	aA = m.Env.PyObject_Format(m, l1, az)
	a = m.M
	p = aA
	goto k
u:
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
l:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	aD = m.G12
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	l = Fn10443(m, aE, b+8, -2147483647)
	a = m.M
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
	if l == 0 {
		c = u
		d = j
		goto a
	}
	n = 0
	Fn10485(m, l, n, n)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		c = n
		d = j
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		c = n
		d = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	c = n
	d = j
	goto a
}
func Fn10894(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	al = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[177])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 42484
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 104833
	ad = m.G12
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, l+104287, b)
	a = m.M
a:
	T = m.G1
	Fn10711(m, T+42379, 334, T+2414)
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
	Fn10711(m, Q+42379, 335, Q+2414)
	a = m.M
	h = 0
	goto i
d:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = m.G21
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
	K = Fn10701(m, g, I, J)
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
	ag = m.G16
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_GivenExceptionMatches(m, C, ah)
	a = m.M
	if ai == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
q:
	D = Fn10718(m, s)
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
	ab = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[178])))
	s = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[179])))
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
	X = Fn10842(m, l3, l1+l2<<2, b+56, q, b+52, l2, o, W+42484, q)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 42484
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 104833
	Y = m.G12
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, j+104287, b+32)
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
func Fn10895(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	al = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[177])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 42484
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 104833
	ad = m.G12
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, l+104287, b)
	a = m.M
a:
	T = m.G1
	Fn10711(m, T+42454, 341, T+2414)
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
	Fn10711(m, Q+42454, 342, Q+2414)
	a = m.M
	h = 0
	goto i
d:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = m.G21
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
	K = Fn10701(m, g, I, J)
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
	ag = m.G16
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_GivenExceptionMatches(m, C, ah)
	a = m.M
	if ai == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
q:
	D = Fn10718(m, s)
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
	ab = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[178])))
	s = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[180])))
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
	X = Fn10842(m, l3, l1+l2<<2, b+56, q, b+52, l2, o, W+42484, q)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 42484
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 104833
	Y = m.G12
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, j+104287, b+32)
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
func Fn11224(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aj, e, A, ak, t, al, i, B, C, am, an, ao, D, c, d, ap int32
	var u, E, aq, ar, F, as, v, j, at, au, av, aw, k, ax, ay, w int32
	var x, G, H, I, J, K, l, f, L, N, az, aA, b, O, P, Q int32
	var R, S, T, U, V, aB, aC, aD, aE, W, X, Y, n, q, Z, aa int32
	var ab, ac, ad, ae, af, ag, g, h, ah, o, r, aF, y, s, z, ai int32
	var p int32
	aj = m.G0
	e = aj - 32
	m.G0 = e
	A = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[181])))
	t = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[182])))
	al = *(*int32)(unsafe.Add(a, uint32(t)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, ak, t, al)
	a = m.M
	if i == 0 {
		goto o
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < B {
		c = i
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = B + 1
	c = i
f:
	d = m.Env.PyList_New(m, int32(1))
	a = m.M
	if d == 0 {
		goto g
	}
	ap = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[183])))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		F = u
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
	aq = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[183])))
	F = ar
p:
	as = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(as))) = F
	v = 0
	j = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[184])))
	au = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[185])))
	av = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[181])))
	aw = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[186])))
	k = Fn11011(m, j+850080, v, at, au, av, aw)
	a = m.M
	if k == v {
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = m.G21
	if ax == ay {
		goto q
	}
	K = e | 4
	l = c
	f = v
	L = -2147483644
r:
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	N = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aA
	b = Fn11007(m, l, K, L)
	a = m.M
	if f == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		goto c
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto h
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < S {
		goto i
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	if T != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		goto j
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	if b == 0 {
		goto d
	}
	aB = m.G9
	if b == aB {
		goto k
	}
	aC = m.G10
	if b == aC {
		goto k
	}
	aD = m.G5
	if b != aD {
		goto s
	}
k:
	aE = m.G9
	ab = base.B2i32(b == aE)
t:
	if ab == 0 {
		goto u
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	if ac <= 1073741823 {
		goto v
	}
	p = b
b:
	m.G0 = e + 32
	return p
l:
	if 1073741823 < z {
		p = s
		goto b
	}
	ai = z + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ai
	if ai != 0 {
		p = s
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	p = s
	goto b
e:
	if o == 0 {
		p = r
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(o)))
	y = o
	s = r
	z = aF
	goto l
a:
	ah = m.G1
	Fn11017(m, ah+62656, h, ah+2551)
	a = m.M
	o = g
	r = 0
	goto e
d:
	g = 0
	h = 588
	goto a
o:
	C = m.Env.PyErr_Occurred(m)
	a = m.M
	if C == 0 {
		goto w
	}
	am = m.G16
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_GivenExceptionMatches(m, C, an)
	a = m.M
	if ao == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
w:
	D = Fn11023(m, t)
	a = m.M
	if D == 0 {
		goto d
	}
	c = D
	goto f
g:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto m
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	n = 0
	q = 588
	if d == n {
		g = n
		h = q
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		g = n
		h = q
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		g = n
		h = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = n
	h = q
	goto a
q:
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	G = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < G {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = G + 1
x:
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
y:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto n
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	K = e
	l = w
	f = x
	L = 5
	goto r
s:
	W = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	if 0 <= W {
		ab = W
		goto t
	}
	g = b
	h = 589
	goto a
u:
	ae = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < af {
		o = b
		r = ae
		goto e
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = af + 1
	o = b
	r = ag
	goto e
v:
	ad = ac + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	y = b
	s = b
	z = ad
	goto l
}
func Fn11871(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, K, s, L, N, O, j, P, Q, R, t, S, T, U, V, u int32
	var W, g, k, v, l, w, X, x, y, z, h, A, n, o, p, Y int32
	var Z, q, B, aa, r, ab, ac, ad, C, ae, af, ag, ah, ai, aj, D int32
	var ak, al, am, E, an, F, ao, ap, aq, ar, as, G, at, au, av, aw int32
	var ax, ay, az, aA, i, H, I, aB, aC, c, J, b int32
	var aD, aE, d, e float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = m.G29
	if f != K {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = m.G29
	if s != L {
		goto j
	}
	aD = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aE = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	N = m.G9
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
	aC = m.G10
	c = aC
	goto e
g:
	aB = m.G9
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
	aA = m.G10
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
	V = m.G28
	if f != V {
		goto n
	}
	if l0 == l1 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = m.G28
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
	O = m.G28
	if s != O {
		goto c
	}
	d = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(j) {
		goto s
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = m.G9
	if base.F64_gt(d, base.F64_convert_i32_s(P*(1-j&3))) == 0 {
		goto a
	}
	b = Q
	goto b
s:
	if uint64(base.I64_reinterpret_f64(d)<<1) < 18437736874454810624 {
		goto t
	}
	R = m.G9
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
	S = m.G9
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
	T = m.G9
	if base.F64_gt(d, float64(-1.073741824e+09)) != 0 {
		b = T
		goto b
	}
	goto v
n:
	ah = m.G27
	if f != ah {
		goto w
	}
	if l0 == l1 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = m.G27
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
	aa = m.G29
	if u != aa {
		goto c
	}
	e = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(r) {
		goto x
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ac = m.G9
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
	X = m.G9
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
	ad = m.G9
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
	ae = m.G9
	if base.F64_lt(e, float64(1.073741824e+09)) != 0 {
		b = ae
		goto b
	}
A:
	ag = m.Env.PyObject_RichCompare(m, l0, l1, int32(4))
	a = m.M
	return ag
z:
	af = m.G9
	if C == 0 {
		b = af
		goto b
	}
	if base.F64_gt(e, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto A
w:
	an = m.G35
	if f != an {
		goto B
	}
	if l0 == l1 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = m.G35
	if F != ao {
		goto C
	}
	ap = Fn11872(m, l0, l1)
	a = m.M
	return ap
h:
	al = m.G10
	am = m.G9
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
	as = m.G36
	if f != as {
		goto c
	}
	if l0 == l1 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = m.G36
	if G != at {
		goto F
	}
	au = Fn11874(m, l0, l1)
	a = m.M
	return au
C:
	aq = m.G36
	if F != aq {
		goto c
	}
	ar = Fn11873(m, l0, l1)
	a = m.M
	return ar
F:
	av = m.G35
	if G != av {
		goto c
	}
	aw = Fn11875(m, l0, l1)
	a = m.M
	return aw
k:
	H = 0 - i
	goto l
}
func Fn11938(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, U, b, V, p, q, v, W, X, e, j, Y, Z, aa, k, w int32
	var d, ab, x, ac, y, ad, l, ae, af, ag, z, A, ah, c, B, C int32
	var ai, aj, ak, al, D, E, F, G, r, am, an, n, ao, ap, i, f int32
	var H, I, aq, J, ar, K, as, at, s, L, g, h, N, O, P, Q int32
	var o, R, S, T, t int32
	var au int64
	_, _ = aa, ag
	u = 0
	U = m.G0
	b = U - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	V = m.G1
	au = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[189])))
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 61484
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 104833
	ae = m.G12
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, l+104287, b)
	a = m.M
a:
	T = m.G1
	Fn11626(m, T+61440, 1246, T+2932)
	a = m.M
	t = 0
f:
	m.G0 = b + 64
	return t
g:
	B = 1247
	C = 0
	if c == C {
		L = B
		goto h
	}
	ai = m.G9
	if c == ai {
		goto i
	}
	aj = m.G10
	if c == aj {
		goto i
	}
	ak = m.G5
	if c != ak {
		goto n
	}
i:
	al = m.G9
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
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = an
	n = 1248
	ao = m.G22
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	i = Fn11635(m, ap, b+60, -2147483647)
	a = m.M
	if i == r {
		g = r
		h = n
		goto b
	}
	f = 0
	Fn11676(m, i, f, f, f)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < H {
		g = f
		h = n
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	if I != 0 {
		g = f
		h = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	g = f
	h = n
b:
	Fn11604(m, g)
	a = m.M
	N = m.G1
	Fn11626(m, N+61440, h, N+2932)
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
	x = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[190])))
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
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < w {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = w + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	d = k
	goto c
e:
	W = m.G1
	X = Fn11780(m, l3, l1+l2<<2, b+56, b+52, l2, p, W+61484)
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
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 61484
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 104833
	Y = m.G12
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, j+104287, b+32)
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
	g = 0
	h = L
	goto b
n:
	D = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if D < 0 {
		g = c
		h = B
		goto b
	}
	E = D
	goto o
p:
	aq = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[191])))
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
	L = 1249
	goto h
v:
	at = m.Env.PyObject_GetAttr(m, d, J)
	a = m.M
	s = at
	goto w
}
func Fn12144(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, Q, b, R, n, o, t, p, S, T, e, i, U, V, W, j int32
	var u, d, f, X, Y, Z, k, aa, ab, ac, v, w, x, y, z, l int32
	var q, ad, ae, af, A, B, ag, ah, c, C, D, E, F, ai, aj, G int32
	var H, r, I, J, K, L, g, N, O, P, h int32
	var ak int64
	_, _ = W, ac
	s = 0
	Q = m.G0
	b = Q - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	R = m.G1
	ak = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ak
	if l3 == s {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto a
	}
	if n == 0 {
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
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 5671
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 104833
	aa = m.G12
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, k+104287, b)
	a = m.M
a:
	P = m.G1
	Fn12032(m, P+5646, 185, P+2742)
	a = m.M
	h = 0
b:
	m.G0 = b + 80
	return h
h:
	if d == 0 {
		h = g
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		h = g
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if O != 0 {
		h = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = g
	goto b
d:
	L = m.G1
	Fn12032(m, L+5646, 187, L+2742)
	a = m.M
	g = 0
	goto h
m:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < x {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = x + 1
n:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	y = b + 68
	z = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[194])))
	q = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[195])))
	if q != ad {
		goto o
	}
	A = 24
p:
	B = *(*int32)(unsafe.Add(a, uint32(l+A)))
	if B == 0 {
		goto i
	}
	ag = m.T0[B].(func(*base.Module, int32, int32, int32, int32) int32)(m, l, y, -2147483646, 0)
	a = m.M
	c = ag
q:
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < C {
		goto j
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if D != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if c == 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = E + 1
r:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	ai = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	G = m.Env.PyObject_VectorcallMethod(m, aj, b+64, int32(-2147483647), F)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto e
	}
	r = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		J = r
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto e
	}
	J = I
s:
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
e:
	if G != 0 {
		g = G
		goto h
	}
	goto d
t:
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
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto m
	}
	X = m.G1
	Y = m.G6
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	m.Env.PyErr_SetString(m, Z, X+43478)
	a = m.M
	goto d
f:
	if l2 != 1 {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < u {
		d = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = u + 1
	d = j
	goto c
g:
	p = 0
	S = m.G1
	T = Fn12116(m, l3, l1+l2<<2, b+64, p, b+60, l2, n, S+5671, p)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if T < p {
		goto t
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 5671
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 104833
	U = m.G12
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, i+104287, b+32)
	a = m.M
	goto a
k:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < t {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = t + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	goto g
i:
	ah = m.Env.PyObject_VectorcallDict(m, l, y, int32(-2147483646), int32(0))
	a = m.M
	c = ah
	goto q
o:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(q)+85)))
	if ae&8 == 0 {
		goto i
	}
	af = *(*int32)(unsafe.Add(a, uint32(q)+28))
	A = af
	goto p
}
func Fn12146(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, Q, b, R, n, o, t, p, S, T, e, i, U, V, W, j int32
	var u, d, f, X, Y, Z, k, aa, ab, ac, v, w, x, y, z, l int32
	var q, ad, ae, af, A, B, ag, ah, c, C, D, E, F, ai, aj, G int32
	var H, r, I, J, K, L, g, N, O, P, h int32
	var ak int64
	_, _ = W, ac
	s = 0
	Q = m.G0
	b = Q - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	R = m.G1
	ak = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ak
	if l3 == s {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto a
	}
	if n == 0 {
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
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 34886
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 104833
	aa = m.G12
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, k+104287, b)
	a = m.M
a:
	P = m.G1
	Fn12032(m, P+34861, 192, P+2742)
	a = m.M
	h = 0
b:
	m.G0 = b + 80
	return h
h:
	if d == 0 {
		h = g
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		h = g
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if O != 0 {
		h = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = g
	goto b
d:
	L = m.G1
	Fn12032(m, L+34861, 194, L+2742)
	a = m.M
	g = 0
	goto h
m:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < x {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = x + 1
n:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	y = b + 68
	z = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[194])))
	q = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[195])))
	if q != ad {
		goto o
	}
	A = 24
p:
	B = *(*int32)(unsafe.Add(a, uint32(l+A)))
	if B == 0 {
		goto i
	}
	ag = m.T0[B].(func(*base.Module, int32, int32, int32, int32) int32)(m, l, y, -2147483646, 0)
	a = m.M
	c = ag
q:
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < C {
		goto j
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if D != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if c == 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = E + 1
r:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	ai = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	G = m.Env.PyObject_VectorcallMethod(m, aj, b+64, int32(-2147483647), F)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto e
	}
	r = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		J = r
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto e
	}
	J = I
s:
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
e:
	if G != 0 {
		g = G
		goto h
	}
	goto d
t:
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
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto m
	}
	X = m.G1
	Y = m.G6
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	m.Env.PyErr_SetString(m, Z, X+43478)
	a = m.M
	goto d
f:
	if l2 != 1 {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < u {
		d = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = u + 1
	d = j
	goto c
g:
	p = 0
	S = m.G1
	T = Fn12116(m, l3, l1+l2<<2, b+64, p, b+60, l2, n, S+34886, p)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if T < p {
		goto t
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 34886
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 104833
	U = m.G12
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, i+104287, b+32)
	a = m.M
	goto a
k:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < t {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = t + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	goto g
i:
	ah = m.Env.PyObject_VectorcallDict(m, l, y, int32(-2147483646), int32(0))
	a = m.M
	c = ah
	goto q
o:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(q)+85)))
	if ae&8 == 0 {
		goto i
	}
	af = *(*int32)(unsafe.Add(a, uint32(q)+28))
	A = af
	goto p
}
