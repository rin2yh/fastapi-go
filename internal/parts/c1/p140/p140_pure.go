//go:build !arm64 && !amd64

package p140

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p139"
	"unsafe"
)

func Fn566(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ac, d, j, w, x, y, z, A, ad, ae, af, g, ag, B, C, D int32
	var p, k, E, q, h, ah, ai, i, e, aj, ak, l, r, s, F, G int32
	var t, H, I, al, J, am, u, K, an, L, N, ao, O, ap, aq, ar int32
	var P, as, at, au, av, Q, aw, ax, R, S, ay, az, f, T, U, b int32
	var v, V, W, n, aA, aB, aC, aD, aE, X, Y, o, Z, aa, ab, c int32
	ac = m.G0
	d = ac - 16
	m.G0 = d
	j = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if j == 0 {
		goto k
	}
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < w {
		c = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = w + 1
	c = j
a:
	m.G0 = d + 16
	return c
k:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = x
	y = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if y == x {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z == 0 {
		goto c
	}
	A = 0
	ad = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[0])))
	af = m.Env.PyDict_GetItemRef(m, z, ae, d+4)
	a = m.M
	if af < A {
		c = A
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if g == 0 {
		goto l
	}
	ag = m.G5
	if g != ag {
		goto m
	}
l:
	if g == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < B {
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	if C != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
c:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if D != 0 {
		k = D
		goto h
	}
	p = m.Env.PyDict_New(m)
	a = m.M
	if p != 0 {
		goto n
	}
	c = 0
	goto a
m:
	q = 0
	h = m.Env.PyLong_FromLong(m, int32(1))
	a = m.M
	if h == q {
		b = q
		goto e
	}
	ah = m.G1
	ai = m.Env.Py_EnterRecursiveCall(m, ah+87975)
	a = m.M
	if ai != 0 {
		b = q
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aj = m.G22
	ak = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[1])))
	if e == aj {
		goto b
	}
	if e == l {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if r != 0 {
		goto o
	}
	s = e
p:
	if s == 0 {
		goto q
	}
	F = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if F != l {
		s = F
		goto p
	}
b:
	L = *(*int32)(unsafe.Add(a, uint32(i)+8))
	N = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if N&8 == 0 {
		goto f
	}
	if N&32 != 0 {
		O = 0
		goto r
	}
	ao = *(*int32)(unsafe.Add(a, uint32(i)+12))
	O = ao
r:
	ap = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aq = m.G1
	ar = m.Env.Py_EnterRecursiveCall(m, aq+14230)
	a = m.M
	if ar == 0 {
		goto s
	}
	f = 0
d:
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < T {
		b = f
		goto e
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	if U != 0 {
		b = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = f
e:
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	V = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < V {
		goto i
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = W
	if W != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	n = 0
	if b == n {
		c = n
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+87)))
	if aB&32 != 0 {
		goto t
	}
	aC = m.G1
	aD = m.G16
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+13675)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < X {
		c = n
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	if Y != 0 {
		c = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = n
	goto a
h:
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < E {
		c = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = E + 1
	c = k
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = p
	k = p
	goto h
f:
	Q = d + 12
	if e != l {
		goto u
	}
	R = 24
v:
	S = *(*int32)(unsafe.Add(a, uint32(i+R)))
	if S == 0 {
		goto j
	}
	ay = m.T0[S].(func(*base.Module, int32, int32, int32, int32) int32)(m, i, Q, -2147483647, 0)
	a = m.M
	f = ay
	goto d
q:
	am = m.G23
	if l == am {
		goto b
	}
	u = e
w:
	if u == 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(u)+128))
	an = m.G22
	if K != an {
		u = K
		goto w
	}
	goto b
o:
	G = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if G < 1 {
		goto f
	}
	t = r + 16
	H = G
x:
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if I == l {
		goto b
	}
	al = m.G22
	if I == al {
		goto b
	}
	J = H + -1
	if J == 0 {
		goto f
	}
	t = t + 4
	H = J
	goto x
s:
	P = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, O, h)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if P != 0 {
		f = P
		goto d
	}
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as != 0 {
		f = 0
		goto d
	}
	at = m.G1
	au = m.G24
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	m.Env.PyErr_SetString(m, av, at+53462)
	a = m.M
	f = 0
	goto d
j:
	az = m.Env.PyObject_VectorcallDict(m, i, Q, int32(-2147483647), int32(0))
	a = m.M
	f = az
	goto d
u:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if aw&8 == 0 {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)+28))
	R = ax
	goto v
t:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Z {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 1
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = b
	if o == 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
g:
	c = b
	goto a
}
func Fn1029(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, R, b, S, q, r, w, s, T, U, h, k, V, W, X, l int32
	var x, c, Y, y, Z, z, aa, n, ab, ac, ad, A, B, ae, d, o int32
	var af, ag, ah, ai, C, D, E, F, t, e, aj, G, ak, H, al, am int32
	var i, I, J, an, u, K, ao, ap, p, L, N, f, g, O, P, Q int32
	var j int32
	var aq int64
	_, _ = X, ad
	v = 0
	R = m.G0
	b = R - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	S = m.G1
	aq = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aq
	if l3 == v {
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 44688
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 107829
	ab = m.G16
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.Env.PyErr_Format(m, ac, n+107209, b)
	a = m.M
a:
	Q = m.G1
	Fn780(m, Q+44651, 693, Q+2244)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
h:
	o = 0
	if d == o {
		p = o
		goto d
	}
	af = m.G26
	if d == af {
		goto i
	}
	ag = m.G14
	if d == ag {
		goto i
	}
	ah = m.G5
	if d != ah {
		goto m
	}
i:
	ai = m.G26
	D = base.B2i32(d == ai)
n:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		goto j
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if D == 0 {
		goto o
	}
	t = 0
	e = Fn948(m, c, 1, t)
	a = m.M
	if e == t {
		p = t
		goto d
	}
	aj = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[5])))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+4))
	H = *(*int32)(unsafe.Add(a, uint32(ak)+72))
	if H == 0 {
		goto p
	}
	al = m.T0[H].(func(*base.Module, int32, int32) int32)(m, e, G)
	a = m.M
	i = al
q:
	if i != 0 {
		goto r
	}
	p = e
d:
	Fn746(m, p)
	a = m.M
	L = m.G1
	Fn780(m, L+44651, 697, L+2244)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if N == 0 {
		j = o
		goto c
	}
	f = N
	g = o
b:
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		j = g
		goto c
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		j = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = g
	goto c
s:
	ae = m.Env.PyObject_GetAttr(m, c, y)
	a = m.M
	d = ae
	goto h
t:
	if h == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < A {
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = B
	if B != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
e:
	Y = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[3])))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z = *(*int32)(unsafe.Add(a, uint32(Z)+72))
	if z == 0 {
		goto s
	}
	aa = m.T0[z].(func(*base.Module, int32, int32) int32)(m, c, y)
	a = m.M
	d = aa
	goto h
f:
	if l2 != 1 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < x {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = x + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	c = l
	goto e
g:
	s = 0
	T = m.G1
	U = Fn927(m, l3, l1+l2<<2, b+64, s, b+76, l2, q, T+44688, s)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if U < s {
		goto t
	}
	if l2 != 0 {
		c = h
		goto e
	}
	if h != 0 {
		c = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 44688
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 107829
	V = m.G16
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, k+107209, b+32)
	a = m.M
	goto a
k:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < w {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = w + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto g
m:
	C = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= C {
		D = C
		goto n
	}
	p = d
	goto d
o:
	an = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[4])))
	K = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < K {
		f = c
		g = u
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = K + 1
	ao = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[4])))
	f = c
	g = ap
	goto b
p:
	am = m.Env.PyObject_GetAttr(m, e, G)
	a = m.M
	i = am
	goto q
r:
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if !(I <= 1073741823) {
		f = c
		g = i
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J != 0 {
		f = c
		g = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = c
	g = i
	goto b
}
func Fn1162(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var af, k, ag, o, g, f, w, ah, ai, aj, x, ak, al, y, z, l int32
	var am, A, B, b, p, d, an, ao, C, ap, q, D, r, E, s, F int32
	var t, G, H, aq, ar, as, I, J, K, L, N, u, O, n, P, Q int32
	var at, R, au, av, aw, ax, S, v, ay, T, az, aA, c, aB, aC, aD int32
	var aE, U, V, W, X, aF, Y, aG, Z, aH, aa, aI, aJ, ab, ac, h int32
	var i, j, aK, ad, e, ae int32
	_ = aj
	af = m.G0
	k = af - 16
	m.G0 = k
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if ag != 0 {
		ae = 0
		goto m
	}
	o = 0
	if l2 == o {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if f != 0 {
		goto n
	}
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(k))) = w + 99019
	ah = m.G43
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, w+10711, k)
	a = m.M
e:
	ac = 0
	h = ac
	i = 2951
	j = ac
b:
	Fn746(m, h)
	a = m.M
	Fn746(m, j)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aK == 0 {
		e = o
		goto a
	}
	ad = m.G1
	Fn940(m)
	a = m.M
	Fn780(m, ad+37302, i, ad+2244)
	a = m.M
	e = o
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn791(m, l0)
	a = m.M
	ae = e
m:
	m.G0 = k + 16
	return ae
n:
	x = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ak = m.G11
	if x == ak {
		goto o
	}
	al = m.G13
	if x != al {
		goto p
	}
o:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		z = 0
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = y + 1
	z = 0
q:
	B = 0
	b = f
	p = z
r:
	d = B
f:
	if p != 0 {
		goto s
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ao = m.G11
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if an != ao {
		goto t
	}
	if C <= d {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = *(*int32)(unsafe.Add(a, uint32(ap+d<<2)))
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	if D < 1073741824 {
		s = q
		F = D
		goto g
	}
	t = q
h:
	u = d + 1
	O = t
u:
	n = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = O
	if n == 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Q
	if Q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	at = m.G1
	R = 0
	au = *(*int32)(unsafe.Add(a, uint32(g)+12))
	av = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[6])))
	aw = m.Env.PyObject_HasAttrWithError(m, au, av)
	a = m.M
	switch aw + 1 {
	case 0:
		h = b
		i = 2952
		j = R
		goto b
	case 1:
		d = u
		goto f
	default:
	}
	ax = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[6])))
	v = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(v)+4))
	T = *(*int32)(unsafe.Add(a, uint32(ay)+72))
	if T == 0 {
		goto v
	}
	az = m.T0[T].(func(*base.Module, int32, int32) int32)(m, v, S)
	a = m.M
	c = az
w:
	if c == 0 {
		ab = R
		goto i
	}
	aB = m.G26
	if c == aB {
		goto j
	}
	aC = m.G14
	if c == aC {
		goto j
	}
	aD = m.G5
	if c != aD {
		goto x
	}
j:
	aE = m.G26
	V = base.B2i32(c == aE)
y:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto k
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if V != 0 {
		d = u
		goto f
	}
	aF = m.G26
	Y = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < Y {
		goto z
	}
	aG = m.G26
	*(*int32)(unsafe.Add(a, uint32(aG))) = Y + 1
z:
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	aH = m.G26
	if 1073741823 < Z {
		e = aH
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	aI = m.G26
	if aa != 0 {
		e = aI
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	aJ = m.G26
	e = aJ
	goto a
p:
	l = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if l == 0 {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(l)+4))
	A = *(*int32)(unsafe.Add(a, uint32(am)+112))
	if A != 0 {
		B = -1
		b = l
		p = A
		goto r
	}
	h = l
	i = 2951
	j = 0
	goto b
i:
	h = b
	i = 2951
	j = ab
	goto b
c:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < I {
		goto l
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	if J != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
l:
	K = m.G14
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < L {
		e = K
		goto a
	}
	N = m.G14
	*(*int32)(unsafe.Add(a, uint32(N))) = L + 1
	e = N
	goto a
s:
	G = m.T0[p].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if G != 0 {
		u = d
		O = G
		goto u
	}
	H = m.Env.PyErr_Occurred(m)
	a = m.M
	if H == 0 {
		goto c
	}
	aq = m.G15
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = Fn804(m, H, ar)
	a = m.M
	if as != 0 {
		goto A
	}
	ab = 0
	goto i
g:
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
	t = s
	goto h
t:
	if C <= d {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b+16+d<<2)))
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < E {
		t = r
		goto h
	}
	s = r
	F = E
	goto g
A:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c
v:
	aA = m.Env.PyObject_GetAttr(m, v, S)
	a = m.M
	c = aA
	goto w
x:
	U = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= U {
		V = U
		goto y
	}
	h = b
	i = 2951
	j = c
	goto b
}
func Fn1435(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, b, x, U, g, y, o, z, p, A, q, V, W, r, B, s int32
	var C, h, X, Y, Z, t, aa, ab, D, u, v, E, ac, F, G, w int32
	var c, d, ad, ae, af, ag, H, ah, I, ai, i, J, K, aj, j, L int32
	var ak, N, al, am, e, k, an, ao, ap, l, O, P, n, Q, R, S int32
	var f int32
	var aq int64
	_, _ = Z, ap
	T = m.G0
	b = T - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	x = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	aq = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aq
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
	y = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 9223
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 29282
	X = m.G16
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, h+107209, b)
	a = m.M
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	S = m.G1
	Fn1332(m, S+9198, 218, S+2799)
	a = m.M
	f = 0
e:
	m.G0 = b + 80
	return f
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < O {
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	if P != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 9223
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 29282
	an = m.G16
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, k+107209, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	ah = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < I {
		goto p
	}
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(ai))) = I + 1
p:
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if i == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < J {
		goto g
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	if K != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	aj = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if j == 0 {
		f = aj
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	ak = m.G5
	if 1073741823 < L {
		f = ak
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = N
	al = m.G5
	if N != 0 {
		f = al
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	am = m.G5
	f = am
	goto e
j:
	D = (2 - l2) & 3
	if D == 0 {
		w = l2
		goto q
	}
	u = l2
	v = b + 72 + l2<<2
	E = D
r:
	ac = *(*int32)(unsafe.Add(a, uint32(v)))
	if ac == 0 {
		e = u
		goto a
	}
	F = u + 1
	G = E + -1
	if G != 0 {
		u = F
		v = v + 4
		E = G
		goto r
	}
	w = F
q:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = w
	d = b + 72 + w<<2
s:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if ad == 0 {
		e = c
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ae != 0 {
		goto t
	}
	e = c + 1
	goto a
k:
	t = 0
	aa = m.G1
	ab = Fn1408(m, l3, y, b+56, t, b+72, l2, g, aa+9223, t)
	a = m.M
	if ab < t {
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
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto b
i:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	q = 0
	V = m.G1
	W = Fn1408(m, l3, y, b+56, q, b+72, l2, g, V+9223, q)
	a = m.M
	if W < q {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < z {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = z + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	goto i
t:
	af = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if af == 0 {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ag == 0 {
		goto o
	}
	H = c + 4
	if H != 2 {
		c = H
		d = d + 16
		goto s
	}
	goto b
	goto b
}
func Fn1436(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, b, x, U, f, y, n, z, o, A, p, V, W, q, B, r int32
	var C, g, X, Y, Z, s, aa, ab, D, t, u, E, ac, F, G, v int32
	var c, d, ad, ae, af, ag, H, ah, ai, w, I, h, J, K, i, L int32
	var N, e, j, aj, ak, al, k, O, P, l, Q, R, S int32
	var am int64
	_, _ = Z, al
	T = m.G0
	b = T - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	x = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	am = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = am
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
	y = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 64875
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 29282
	X = m.G16
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, g+107209, b)
	a = m.M
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l == 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		goto f
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
f:
	S = m.G1
	Fn1332(m, S+64803, 237, S+2799)
	a = m.M
e:
	m.G0 = b + 80
	return 0
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if k == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < O {
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = P
	if P != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 64875
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 29282
	aj = m.G16
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, j+107209, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	ah = m.G55
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	w = 0
	Fn1364(m, ai, w, w)
	a = m.M
	I = m.G1
	Fn1332(m, I+64803, 245, I+2799)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if h == w {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		goto g
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if i == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < L {
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = N
	if N != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto e
j:
	D = (2 - l2) & 3
	if D == 0 {
		v = l2
		goto p
	}
	t = l2
	u = b + 72 + l2<<2
	E = D
q:
	ac = *(*int32)(unsafe.Add(a, uint32(u)))
	if ac == 0 {
		e = t
		goto a
	}
	F = t + 1
	G = E + -1
	if G != 0 {
		t = F
		u = u + 4
		E = G
		goto q
	}
	v = F
p:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = v
	d = b + 72 + v<<2
r:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if ad == 0 {
		e = c
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ae != 0 {
		goto s
	}
	e = c + 1
	goto a
k:
	s = 0
	aa = m.G1
	ab = Fn1408(m, l3, y, b+56, s, b+72, l2, f, aa+64875, s)
	a = m.M
	if ab < s {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < B {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < C {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = C + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto b
i:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < A {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = A + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	p = 0
	V = m.G1
	W = Fn1408(m, l3, y, b+56, p, b+72, l2, f, V+64875, p)
	a = m.M
	if W < p {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < z {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = z + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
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
	H = c + 4
	if H != 2 {
		c = H
		d = d + 16
		goto r
	}
	goto b
	goto b
}
func Fn1626(m *base.Module, l0 int32, l1 int32) int32 {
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
	J = m.G25
	if h != J {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = m.G25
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
	ag = m.G27
	if h != ag {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = m.G27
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
	N = m.G27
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
	S = m.G25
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
	U = m.G39
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if U != q {
		b = q
		goto a
	}
	V = m.G39
	r = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < r {
		goto b
	}
	W = m.G39
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = s
	if s != 0 {
		goto b
	}
	X = m.G39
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
	ad = m.G16
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, ac+107609, c)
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
	ar = m.G39
	D = m.T0[C].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if ar != D {
		b = D
		goto a
	}
	as = m.G39
	E = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < E {
		goto c
	}
	at = m.G39
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = F
	if F != 0 {
		goto c
	}
	au = m.G39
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
	aA = m.G16
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, az+107609, c+16)
	a = m.M
	b = 0
	goto a
l:
	ao = m.G25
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
	am = m.G27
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
func Fn1890(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, P, b, Q, n, o, r, p, R, S, e, i, T, U, V, j int32
	var s, c, W, d, t, X, u, Y, v, Z, k, aa, ab, ac, w, x int32
	var ad, g, ae, af, f, y, z, A, B, C, ag, D, E, ah, ai, aj int32
	var ak, F, G, H, I, J, K, h, L, N, O, l int32
	var al int64
	_, _, _ = V, ac, ak
	q = 0
	P = m.G0
	b = P - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	Q = m.G1
	al = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = al
	if l3 == q {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k + 90375
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k + 107829
	aa = m.G16
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, k+107209, b+16)
	a = m.M
b:
	O = m.G1
	Fn1841(m, O+89682, 104, O+1324)
	a = m.M
	l = 0
d:
	m.G0 = b + 80
	return l
g:
	if g == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	ae = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	f = m.Env.PyObject_VectorcallMethod(m, af, b+72, int32(-2147483646), int32(0))
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto h
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < A {
		goto i
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	if B != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	if f == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ag = m.G33
	if C != ag {
		goto o
	}
	h = f
j:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		l = h
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		l = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = h
	goto d
p:
	ad = m.Env.PyObject_GetAttr(m, c, u)
	a = m.M
	g = ad
	goto g
q:
	if e == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
c:
	W = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[12])))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = t + 1
r:
	X = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[13])))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(Y)+72))
	if v == 0 {
		goto p
	}
	Z = m.T0[v].(func(*base.Module, int32, int32) int32)(m, c, u)
	a = m.M
	g = Z
	goto g
e:
	if l2 != 1 {
		goto m
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < s {
		c = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = s + 1
	c = j
	goto c
f:
	p = 0
	R = m.G1
	S = Fn1882(m, l3, l1+l2<<2, b+72, p, b+68, l2, n, R+90375, p)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if S < p {
		goto q
	}
	if l2 != 0 {
		c = e
		goto c
	}
	if e != 0 {
		c = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i + 90375
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = i + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i + 107829
	T = m.G16
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, i+107209, b+48)
	a = m.M
	goto b
l:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < r {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = r + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	goto f
a:
	K = m.G1
	Fn1841(m, K+89682, 106, K+1324)
	a = m.M
	h = 0
	goto j
k:
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto a
n:
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I != 0 {
		goto a
	}
	J = d
	goto k
o:
	D = m.G5
	if f == D {
		h = D
		goto j
	}
	E = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 29556
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	ai = m.G16
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, E+29047, b)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	if G == 0 {
		J = f
		goto k
	}
	goto a
	goto a
}
func Fn2240(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, P, b, Q, n, o, s, R, S, e, i, T, U, V, j, t int32
	var d, f, W, X, Y, k, Z, aa, ab, u, v, w, x, y, l, p int32
	var ac, ad, ae, z, A, af, ag, c, B, C, D, E, ah, ai, F, G int32
	var q, H, I, J, K, g, L, N, O, h int32
	var aj int64
	_, _ = V, ab
	r = 0
	P = m.G0
	b = P - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	Q = m.G1
	aj = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	if l3 == r {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 9266
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 107829
	Z = m.G16
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, k+107209, b)
	a = m.M
a:
	O = m.G1
	Fn2071(m, O+9240, 581, O+2406)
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
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		h = g
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		h = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = g
	goto b
d:
	K = m.G1
	Fn2071(m, K+9240, 582, K+2406)
	a = m.M
	g = 0
	goto h
m:
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < w {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = w + 1
n:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	x = b + 68
	y = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[16])))
	p = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[17])))
	if p != ac {
		goto o
	}
	z = 24
p:
	A = *(*int32)(unsafe.Add(a, uint32(l+z)))
	if A == 0 {
		goto i
	}
	af = m.T0[A].(func(*base.Module, int32, int32, int32, int32) int32)(m, l, x, -2147483646, 0)
	a = m.M
	c = af
q:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < B {
		goto j
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	if C != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if c == 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = D + 1
r:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	ah = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	F = m.Env.PyObject_VectorcallMethod(m, ai, b+64, int32(-2147483647), E)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto e
	}
	q = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
		I = q
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto e
	}
	I = H
s:
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
e:
	if F != 0 {
		g = F
		goto h
	}
	goto d
t:
	if e == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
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
	W = m.G1
	X = m.G6
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, Y, W+53309)
	a = m.M
	goto d
f:
	if l2 != 1 {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		d = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
	d = j
	goto c
g:
	R = m.G1
	S = Fn2161(m, l3, l1+l2<<2, b+64, b+60, l2, n, R+9266)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if S < 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 9266
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 107829
	T = m.G16
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, i+107209, b+32)
	a = m.M
	goto a
k:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < s {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = s + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	goto g
i:
	ag = m.Env.PyObject_VectorcallDict(m, l, x, int32(-2147483646), int32(0))
	a = m.M
	c = ag
	goto q
o:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(p)+85)))
	if ad&8 == 0 {
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)+28))
	z = ae
	goto p
}
func Fn2775(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, R, b, S, p, q, u, r, T, U, e, i, V, W, X, j int32
	var v, c, w, x, Y, Z, d, y, z, A, k, aa, ab, ac, B, C int32
	var D, E, ad, ae, f, F, G, s, l, n, H, I, J, K, g, L int32
	var N, h, O, P, Q, o int32
	var af int64
	_, _ = X, ac
	t = 0
	R = m.G0
	b = R - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	S = m.G1
	af = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = af
	if l3 == t {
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 66781
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 107829
	aa = m.G16
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, k+107209, b)
	a = m.M
a:
	Q = m.G1
	Fn2591(m, Q+66759, 632, Q+2886)
	a = m.M
	o = 0
d:
	m.G0 = b + 64
	return o
b:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		o = h
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		o = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = h
	goto d
n:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = D + 1
o:
	E = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	f = m.Env.PyObject_VectorcallMethod(m, ae, b+56, int32(-2147483646), int32(0))
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < F {
		goto h
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	if G != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	if f == 0 {
		goto p
	}
	s = 0
	l = Fn2708(m, f, s, s)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if l == s {
		goto q
	}
	if 1073741823 < n {
		g = l
		goto e
	}
	H = n + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	if H != 0 {
		g = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = l
e:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		h = g
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		h = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = g
	goto b
r:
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
c:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = w + 1
s:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	d = m.Env.PyObject_VectorcallMethod(m, Z, b+56, int32(-2147483647), x)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if d != 0 {
		goto n
	}
	A = m.G1
	Fn2591(m, A+66759, 638, A+2886)
	a = m.M
	h = 0
	goto b
f:
	if l2 != 1 {
		goto m
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		c = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = v + 1
	c = j
	goto c
g:
	r = 0
	T = m.G1
	U = Fn2694(m, l3, l1+l2<<2, b+56, r, b+52, l2, p, T+66781, r)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if U < r {
		goto r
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
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 66781
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 107829
	V = m.G16
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, i+107209, b+32)
	a = m.M
	goto a
l:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < u {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = u + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	goto g
j:
	g = 0
	goto e
p:
	K = m.G1
	Fn2591(m, K+66759, 639, K+2886)
	a = m.M
	goto j
q:
	if 1073741823 < n {
		goto k
	}
	I = n + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	J = m.G1
	Fn2591(m, J+66759, 639, J+2886)
	a = m.M
	goto j
}
func Fn2776(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, R, b, S, p, q, t, r, T, U, e, i, V, W, X, j int32
	var u, c, v, w, Y, Z, d, x, y, z, k, aa, ab, ac, A, B int32
	var C, D, ad, ae, f, E, F, G, l, n, H, I, J, K, g, L int32
	var N, h, O, P, Q, o int32
	var af int64
	_, _ = X, ac
	s = 0
	R = m.G0
	b = R - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	S = m.G1
	af = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = af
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 66872
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 107829
	aa = m.G16
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, k+107209, b)
	a = m.M
a:
	Q = m.G1
	Fn2591(m, Q+66850, 641, Q+2886)
	a = m.M
	o = 0
d:
	m.G0 = b + 64
	return o
b:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		o = h
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		o = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = h
	goto d
n:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = C + 1
o:
	D = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	f = m.Env.PyObject_VectorcallMethod(m, ae, b+56, int32(-2147483646), int32(0))
	a = m.M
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
	if f == 0 {
		goto p
	}
	G = 0
	l = Fn2708(m, f, 1, G)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if l == G {
		goto q
	}
	if 1073741823 < n {
		g = l
		goto e
	}
	H = n + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	if H != 0 {
		g = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = l
e:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		h = g
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		h = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = g
	goto b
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
c:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = v + 1
s:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	d = m.Env.PyObject_VectorcallMethod(m, Z, b+56, int32(-2147483647), w)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		goto i
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if d != 0 {
		goto n
	}
	z = m.G1
	Fn2591(m, z+66850, 647, z+2886)
	a = m.M
	h = 0
	goto b
f:
	if l2 != 1 {
		goto m
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < u {
		c = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = u + 1
	c = j
	goto c
g:
	r = 0
	T = m.G1
	U = Fn2694(m, l3, l1+l2<<2, b+56, r, b+52, l2, p, T+66872, r)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if U < r {
		goto r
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
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 66872
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 107829
	V = m.G16
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, i+107209, b+32)
	a = m.M
	goto a
l:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < t {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = t + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	goto g
j:
	g = 0
	goto e
p:
	K = m.G1
	Fn2591(m, K+66850, 648, K+2886)
	a = m.M
	goto j
q:
	if 1073741823 < n {
		goto k
	}
	I = n + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	J = m.G1
	Fn2591(m, J+66850, 648, J+2886)
	a = m.M
	goto j
}
func Fn3360(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[23])))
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
	m.Env.PyErr_SetString(m, T, R+4460)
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
	Fn3362(m, l1)
	a = m.M
	c = -1
	goto a
k:
	U = m.G5
	o = Fn3248(m, l1, U, l2)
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
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[23])))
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
	m.Env.PyErr_SetString(m, aG, aE+4460)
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
	X = m.G59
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
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[24])))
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
	ah = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[24])))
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
	am = m.G16
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, al+49882, e+16)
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
	as = m.G16
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, ar+107558, e)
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
	av = m.G60
	aw = m.G1
	if k == av {
		goto q
	}
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[23])))
	if k != ax {
		b = d
		goto d
	}
q:
	ay = m.G1
	az = m.G16
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	m.Env.PyErr_SetString(m, aA, ay+68886)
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
	A = Fn3248(m, b, aH, l2)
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
	aM = Fn3265(m, aL, l2)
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
func Fn3661(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, V, b, W, r, s, y, X, Y, f, i, Z, aa, ab, j, z int32
	var e, ac, A, ad, B, ae, k, af, ag, ah, C, D, ai, c, E, F int32
	var aj, G, ak, H, al, am, d, I, J, an, K, ao, L, ap, N, aq int32
	var ar, t, O, u, v, w, P, l, n, o, p, Q, R, g, q, S int32
	var T, U, h int32
	var as int64
	_, _ = ab, ah
	x = 0
	V = m.G0
	b = V - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	W = m.G1
	as = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = as
	if l3 == x {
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
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 28914
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 107829
	af = m.G16
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, k+107209, b)
	a = m.M
a:
	U = m.G1
	Fn3552(m, U+28884, 120, U+3459)
	a = m.M
	h = 0
b:
	m.G0 = b + 80
	return h
g:
	E = 122
	if c != 0 {
		goto m
	}
	F = 0
	u = F
	v = F
	w = E
h:
	Fn3529(m, u)
	a = m.M
	P = m.G1
	Fn3552(m, P+28884, w, P+3459)
	a = m.M
	l = v
	n = 0
i:
	if l == 0 {
		g = n
		goto c
	}
	o = l
	p = n
n:
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Q {
		g = p
		goto c
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = R
	if R != 0 {
		g = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = p
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		h = g
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < S {
		h = g
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = T
	if T != 0 {
		h = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	h = g
	goto b
o:
	ai = m.Env.PyObject_GetAttr(m, e, A)
	a = m.M
	c = ai
	goto g
p:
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
	ac = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[26])))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	B = *(*int32)(unsafe.Add(a, uint32(ad)+72))
	if B == 0 {
		goto o
	}
	ae = m.T0[B].(func(*base.Module, int32, int32) int32)(m, e, A)
	a = m.M
	c = ae
	goto g
e:
	if l2 != 1 {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < z {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = z + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	e = j
	goto d
f:
	X = m.G1
	Y = Fn3650(m, l3, l1+l2<<2, b+64, b+76, l2, r, X+28914)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y < 0 {
		goto p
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
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 28914
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 107829
	Z = m.G16
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, i+107209, b+32)
	a = m.M
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < y {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = y + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto f
m:
	aj = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[27])))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = *(*int32)(unsafe.Add(a, uint32(ak)+72))
	if H == 0 {
		goto s
	}
	al = m.T0[H].(func(*base.Module, int32, int32) int32)(m, c, G)
	a = m.M
	d = al
t:
	if d != 0 {
		goto u
	}
	u = c
	v = 0
	w = E
	goto h
s:
	am = m.Env.PyObject_GetAttr(m, c, G)
	a = m.M
	d = am
	goto t
u:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto j
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	an = m.G5
	if d == an {
		goto v
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if K <= 1073741823 {
		goto w
	}
	l = d
	n = d
	goto i
v:
	ao = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[28])))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+4))
	N = *(*int32)(unsafe.Add(a, uint32(ap)+72))
	if N == 0 {
		goto x
	}
	aq = m.T0[N].(func(*base.Module, int32, int32) int32)(m, e, L)
	a = m.M
	t = aq
y:
	O = m.G5
	if t == 0 {
		goto z
	}
	o = O
	p = t
	goto n
w:
	*(*int32)(unsafe.Add(a, uint32(d))) = K + 1
	l = d
	n = d
	goto i
x:
	ar = m.Env.PyObject_GetAttr(m, e, L)
	a = m.M
	t = ar
	goto y
z:
	u = 0
	v = O
	w = 123
	goto h
}
func Fn3662(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, Y, b, Z, q, r, y, aa, ab, f, j, ac, ad, ae, k, z int32
	var g, af, A, ag, B, ah, l, ai, aj, ak, C, D, al, d, E, F int32
	var am, G, an, H, ao, ap, c, I, J, aq, ar, as, at, au, av, K int32
	var L, s, t, u, N, O, P, Q, R, S, T, n, h, aw, o, v int32
	var w, U, e, p, V, W, X, i int32
	var ax int64
	_, _ = ae, ak
	x = 0
	Y = m.G0
	b = Y - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	Z = m.G1
	ax = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ax
	if l3 == x {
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
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 28843
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 107829
	ai = m.G16
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, l+107209, b)
	a = m.M
a:
	X = m.G1
	Fn3552(m, X+28813, 125, X+3459)
	a = m.M
	i = 0
b:
	m.G0 = b + 80
	return i
g:
	E = 127
	if d != 0 {
		goto p
	}
	F = 0
	s = F
	t = F
	u = E
h:
	Fn3529(m, s)
	a = m.M
	N = m.G1
	Fn3552(m, N+28813, u, N+3459)
	a = m.M
	n = 0
	h = t
i:
	if h == 0 {
		e = n
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	o = n
	v = aw
	w = h
q:
	if 1073741823 < v {
		e = o
		goto c
	}
	U = v + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = U
	if U != 0 {
		e = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	e = o
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		i = e
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < V {
		i = e
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = W
	if W != 0 {
		i = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	i = e
	goto b
r:
	al = m.Env.PyObject_GetAttr(m, g, A)
	a = m.M
	d = al
	goto g
s:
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
	af = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[26])))
	ag = *(*int32)(unsafe.Add(a, uint32(g)+4))
	B = *(*int32)(unsafe.Add(a, uint32(ag)+72))
	if B == 0 {
		goto r
	}
	ah = m.T0[B].(func(*base.Module, int32, int32) int32)(m, g, A)
	a = m.M
	d = ah
	goto g
e:
	if l2 != 1 {
		goto o
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = z + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	g = k
	goto d
f:
	aa = m.G1
	ab = Fn3650(m, l3, l1+l2<<2, b+64, b+76, l2, q, aa+28843)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ab < 0 {
		goto s
	}
	if l2 != 0 {
		g = f
		goto d
	}
	if f != 0 {
		g = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 28843
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 107829
	ac = m.G16
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, j+107209, b+32)
	a = m.M
	goto a
n:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < y {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = y + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto f
j:
	R = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < S {
		n = R
		h = c
		goto i
	}
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(T))) = S + 1
	n = T
	h = c
	goto i
k:
	if O == 0 {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if P <= 1073741823 {
		goto v
	}
	e = c
	goto c
p:
	am = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[29])))
	an = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = *(*int32)(unsafe.Add(a, uint32(an)+72))
	if H == 0 {
		goto w
	}
	ao = m.T0[H].(func(*base.Module, int32, int32) int32)(m, d, G)
	a = m.M
	c = ao
x:
	if c != 0 {
		goto y
	}
	s = d
	t = 0
	u = E
	goto h
w:
	ap = m.Env.PyObject_GetAttr(m, d, G)
	a = m.M
	c = ap
	goto x
y:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto l
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+87)))
	if ar&16 == 0 {
		goto j
	}
	as = m.G26
	if c == as {
		goto m
	}
	at = m.G14
	if c == at {
		goto m
	}
	au = m.G5
	if c != au {
		goto z
	}
m:
	av = m.G26
	O = base.B2i32(c == av)
	goto k
z:
	K = 0
	L = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if K <= L {
		O = L
		goto k
	}
	s = K
	t = c
	u = 128
	goto h
v:
	Q = P + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	o = c
	v = Q
	w = c
	goto q
}
func Fn3663(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, Y, b, Z, q, r, y, aa, ab, f, j, ac, ad, ae, k, z int32
	var g, af, A, ag, B, ah, l, ai, aj, ak, C, D, al, d, E, F int32
	var am, G, an, H, ao, ap, c, I, J, aq, ar, as, at, K, L, s int32
	var t, u, N, O, P, Q, R, S, T, n, h, au, o, v, w, U int32
	var e, p, V, W, X, i int32
	var av int64
	_, _ = ae, ak
	x = 0
	Y = m.G0
	b = Y - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	Z = m.G1
	av = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = av
	if l3 == x {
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
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 28745
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 107829
	ai = m.G16
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, l+107209, b)
	a = m.M
a:
	X = m.G1
	Fn3552(m, X+28715, 132, X+3459)
	a = m.M
	i = 0
b:
	m.G0 = b + 80
	return i
g:
	E = 134
	if d != 0 {
		goto o
	}
	F = 0
	s = F
	t = F
	u = E
h:
	Fn3529(m, s)
	a = m.M
	N = m.G1
	Fn3552(m, N+28715, u, N+3459)
	a = m.M
	n = 0
	h = t
i:
	if h == 0 {
		e = n
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	o = n
	v = au
	w = h
p:
	if 1073741823 < v {
		e = o
		goto c
	}
	U = v + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = U
	if U != 0 {
		e = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	e = o
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		i = e
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < V {
		i = e
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = W
	if W != 0 {
		i = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	i = e
	goto b
q:
	al = m.Env.PyObject_GetAttr(m, g, A)
	a = m.M
	d = al
	goto g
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
	af = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[26])))
	ag = *(*int32)(unsafe.Add(a, uint32(g)+4))
	B = *(*int32)(unsafe.Add(a, uint32(ag)+72))
	if B == 0 {
		goto q
	}
	ah = m.T0[B].(func(*base.Module, int32, int32) int32)(m, g, A)
	a = m.M
	d = ah
	goto g
e:
	if l2 != 1 {
		goto n
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < z {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = z + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	g = k
	goto d
f:
	aa = m.G1
	ab = Fn3650(m, l3, l1+l2<<2, b+64, b+76, l2, q, aa+28745)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ab < 0 {
		goto r
	}
	if l2 != 0 {
		g = f
		goto d
	}
	if f != 0 {
		g = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 28745
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 107829
	ac = m.G16
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, j+107209, b+32)
	a = m.M
	goto a
m:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < y {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = y + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto f
j:
	if O == 0 {
		goto u
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if P <= 1073741823 {
		goto v
	}
	e = c
	goto c
o:
	am = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[30])))
	an = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = *(*int32)(unsafe.Add(a, uint32(an)+72))
	if H == 0 {
		goto w
	}
	ao = m.T0[H].(func(*base.Module, int32, int32) int32)(m, d, G)
	a = m.M
	c = ao
x:
	if c != 0 {
		goto y
	}
	s = d
	t = 0
	u = E
	goto h
w:
	ap = m.Env.PyObject_GetAttr(m, d, G)
	a = m.M
	c = ap
	goto x
y:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto k
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	aq = m.G26
	if c == aq {
		goto l
	}
	ar = m.G14
	if c == ar {
		goto l
	}
	as = m.G5
	if c != as {
		goto z
	}
l:
	at = m.G26
	O = base.B2i32(c == at)
	goto j
z:
	K = 0
	L = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if K <= L {
		O = L
		goto j
	}
	s = K
	t = c
	u = 135
	goto h
u:
	R = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < S {
		n = R
		h = c
		goto i
	}
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(T))) = S + 1
	n = T
	h = c
	goto i
v:
	Q = P + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	o = c
	v = Q
	w = c
	goto p
}
func Fn3826(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, af, z, ag, ah, ai, aj, A, e, B, ak, C, j, D, E, F int32
	var G, al, am, H, I, an, o, J, K, ao, f, b, ap, d, aq, ar int32
	var as, h, p, q, L, N, r, s, O, t, at, u, P, au, Q, v int32
	var R, w, x, S, T, y, U, av, c, k, aw, ax, V, l, i, W int32
	var X, Y, ay, Z, az, n, aa, ab, ac, aA, aB, aC, aD, ad, aE, g int32
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(af)
	if ae == 0 {
		goto i
	}
	z = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[31])))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = m.G34
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if ah == ag {
		goto j
	}
	A = 58629
k:
	m.Env.PyErr_SetString(m, aj, z+A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
l:
	g = -1
b:
	return g
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = B + 1
n:
	ak = Fn3842(m, e)
	a = m.M
	C = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = C
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j == C {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = E
	if E != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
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
	if ak != 0 {
		goto o
	}
m:
	al = m.G35
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetNone(m, am)
	a = m.M
o:
	H = 0
	I = 1
	an = Fn3830(m, l0, H, l1, I)
	a = m.M
	switch an + I {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = az
r:
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	ac = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[31])))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aC = m.G6
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aB == aA {
		goto s
	}
	ad = 11586
t:
	m.Env.PyErr_SetString(m, aD, ac+ad)
	a = m.M
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aE)
	goto l
j:
	A = 58657
	goto k
q:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = m.G5
	if Y != ay {
		n = Y
		goto r
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	return Z
p:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(J)
	K = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if K == J {
		g = H
		goto b
	}
	ao = m.G35
	f = *(*int32)(unsafe.Add(a, uint32(ao)))
	b = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ap = m.G15
	if b == f {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(ap)))
	if b == d {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+84))
	if -1 < ar {
		goto h
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if as&64 == 0 {
		goto h
	}
	if f == 0 {
		goto u
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == d {
		c = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if p != 0 {
		goto v
	}
	q = b
w:
	if q == 0 {
		goto x
	}
	L = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if L != f {
		q = L
		goto w
	}
	c = h
a:
	k = c
e:
	V = k
y:
	if V == 0 {
		g = -1
		goto b
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(o)+88))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = i
	if l == i {
		g = i
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < W {
		g = i
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	if X != 0 {
		g = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	return 0
h:
	aw = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if aw != 0 {
		goto d
	}
	ax = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	V = ax
	goto y
u:
	Q = 1
	if b == d {
		c = Q
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if v == 0 {
		goto z
	}
	R = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 1 <= R {
		goto A
	}
	k = 0
	goto e
x:
	at = m.G23
	if f == at {
		c = h
		goto a
	}
	u = b
B:
	if u == 0 {
		goto C
	}
	P = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if P != d {
		u = P
		goto B
	}
	c = h
	goto a
v:
	N = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if !(1 <= N) {
		k = 0
		goto e
	}
	r = p + 16
	s = N + -1
D:
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	t = base.B2i32(O == f) | base.B2i32(O == d)
	if t != 0 {
		c = t
		goto a
	}
	if s != 0 {
		r = r + 4
		s = s + -1
		goto D
	}
	c = t
	goto a
C:
	au = m.G23
	k = base.B2i32(d == au)
	goto e
z:
	y = b
E:
	if y == 0 {
		goto F
	}
	U = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if U != d {
		y = U
		goto E
	}
	c = Q
	goto a
A:
	w = v + 16
	x = R + -1
G:
	S = *(*int32)(unsafe.Add(a, uint32(w)))
	T = base.B2i32(S == d)
	if S == d {
		c = T
		goto a
	}
	if x != 0 {
		w = w + 4
		x = x + -1
		goto G
	}
	c = T
	goto a
F:
	av = m.G23
	c = base.B2i32(d == av)
	goto a
s:
	ad = 11618
	goto t
}
func Fn3842(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, b, y, j, z, A, B, k, C, e, f, l, n, D, E, F int32
	var d, i, G, o, p, q, r, s, g, h, t, u, c, v, w int32
	_ = F
	x = m.G0
	b = x - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	y = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[31])))
	if j == z {
		goto d
	}
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[32])))
	if j != B {
		goto e
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = Fn3826(m, C, b+8)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == k {
		c = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < l {
		c = e
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = e
a:
	m.G0 = b + 16
	v = -1
	if c == v {
		goto f
	}
	w = 0
g:
	return w
b:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		c = h
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		c = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	c = h
	goto a
d:
	r = Fn3826(m, l0, b+4)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if s == 0 {
		c = r
		goto a
	}
	g = s
	h = r
	goto b
e:
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[33])))
	F = m.Env.PyObject_GetOptionalAttr(m, l0, E, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto h
	}
	i = 0
	G = m.Env.PyErr_Occurred(m)
	a = m.M
	if G == i {
		c = i
		goto a
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
	c = i
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	o = Fn3796(m, d, b+8|4, -2147483648)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	if o != 0 {
		g = o
		h = 0
		goto b
	}
	c = -1
	goto a
f:
	w = v
	goto g
}
func Fn3988(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, X, b, Y, s, t, x, u, Z, aa, e, k, ab, ac, ad, l int32
	var y, g, z, n, A, ae, B, C, f, af, o, ag, ah, ai, D, E int32
	var aj, F, G, H, I, J, c, v, K, L, ak, h, al, am, an, ao int32
	var ap, p, N, O, i, P, Q, R, S, T, U, d, q, V, W, j int32
	var aq, r int64
	_, _, _ = ad, af, ai
	w = 0
	X = m.G0
	b = X - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	Y = m.G1
	aq = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aq
	if l3 == w {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 56549
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 107829
	ag = m.G16
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, o+107209, b)
	a = m.M
a:
	J = m.G1
	Fn3811(m, J+56477, 1155, J+1634)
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
	V = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < V {
		j = d
		goto c
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = W
	if W != 0 {
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = d
	goto c
h:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	d = T
	goto b
d:
	P = m.G1
	Fn3811(m, P+56477, 1155, P+1634)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Q {
		d = 0
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = R
	S = 0
	if R != 0 {
		d = S
		goto b
	}
	T = S
	U = i
	goto h
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < K {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = K + 1
m:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < L {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = L + 1
n:
	ak = m.G2
	h = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[31])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[37])))
	an = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[38])))
	ao = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[39])))
	ap = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[40])))
	p = Fn3990(m, al, ak+2013, am, c, an, ao, ap)
	a = m.M
	if p == 0 {
		i = c
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		d = p
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O == 0 {
		T = p
		U = c
		goto h
	}
	d = p
	goto b
j:
	aj = *(*int32)(unsafe.Add(a, uint32(n)+152))
	F = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if F != 0 {
		c = F
		goto i
	}
	G = m.G5
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < H {
		i = G
		goto d
	}
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(I))) = H + 1
	i = I
	goto d
o:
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
	z = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[35])))
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[36])))
	if A < 1 {
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ae != 32 {
		goto j
	}
	B = m.G1
	C = A + -1
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[36]))) = C
	f = *(*int32)(unsafe.Add(a, uint32(B+941508+C<<2)+2348))
	r = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(f))) = r
	af = m.Env.PyObject_Init(m, f, n)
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
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < y {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = y + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	g = l
	goto e
g:
	u = 0
	Z = m.G1
	aa = Fn3972(m, l3, l1+l2<<2, b+64, u, b+76, l2, s, Z+56549, u)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aa < u {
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 56549
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 107829
	ab = m.G16
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.Env.PyErr_Format(m, ac, k+107209, b+32)
	a = m.M
	goto a
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = x + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto g
}
func Fn3995(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, X, b, Y, r, s, x, t, Z, aa, e, k, ab, ac, ad, l int32
	var y, g, z, n, A, ae, B, C, f, af, o, ag, ah, ai, D, E int32
	var aj, F, G, H, I, J, c, u, K, L, ak, h, al, am, an, ao int32
	var ap, p, N, O, i, P, Q, R, S, T, U, d, q, V, W, j int32
	var aq, v int64
	_, _, _ = ad, af, ai
	w = 0
	X = m.G0
	b = X - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	Y = m.G1
	aq = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aq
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
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 53143
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 107829
	ag = m.G16
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, o+107209, b)
	a = m.M
a:
	J = m.G1
	Fn3811(m, J+53108, 1170, J+1634)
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
	V = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < V {
		j = d
		goto c
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = W
	if W != 0 {
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = d
	goto c
h:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	d = T
	goto b
d:
	P = m.G1
	Fn3811(m, P+53108, 1170, P+1634)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Q {
		d = 0
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = R
	S = 0
	if R != 0 {
		d = S
		goto b
	}
	T = S
	U = i
	goto h
i:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	K = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < K {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = K + 1
m:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < L {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = L + 1
n:
	ak = m.G2
	h = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[31])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[43])))
	an = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[44])))
	ao = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[45])))
	ap = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[40])))
	p = Fn3990(m, al, ak+2014, am, c, an, ao, ap)
	a = m.M
	if p == 0 {
		i = c
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		d = p
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O == 0 {
		T = p
		U = c
		goto h
	}
	d = p
	goto b
j:
	aj = *(*int32)(unsafe.Add(a, uint32(n)+152))
	F = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if F != 0 {
		c = F
		goto i
	}
	G = m.G5
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < H {
		i = G
		goto d
	}
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(I))) = H + 1
	i = I
	goto d
o:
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
	z = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[41])))
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[42])))
	if A < 1 {
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ae != 28 {
		goto j
	}
	B = m.G1
	C = A + -1
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[42]))) = C
	f = *(*int32)(unsafe.Add(a, uint32(B+941508+C<<2)+2384))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
	v = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(f))) = v
	af = m.Env.PyObject_Init(m, f, n)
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
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < y {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = y + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	g = l
	goto e
g:
	t = 0
	Z = m.G1
	aa = Fn3972(m, l3, l1+l2<<2, b+64, t, b+76, l2, r, Z+53143, t)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aa < t {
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 53143
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 107829
	ab = m.G16
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.Env.PyErr_Format(m, ac, k+107209, b+32)
	a = m.M
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = x + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto g
}
func Fn4006(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[31])))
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
	m.Env.PyErr_SetString(m, T, R+4460)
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
	Fn4007(m, l1)
	a = m.M
	c = -1
	goto a
k:
	U = m.G5
	o = Fn3827(m, l1, U, l2)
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
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[31])))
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
	m.Env.PyErr_SetString(m, aG, aE+4460)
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
	X = m.G59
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
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[46])))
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
	ah = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[46])))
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
	am = m.G16
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, al+49882, e+16)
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
	as = m.G16
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, ar+107558, e)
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
	av = m.G60
	aw = m.G1
	if k == av {
		goto q
	}
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[31])))
	if k != ax {
		b = d
		goto d
	}
q:
	ay = m.G1
	az = m.G16
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	m.Env.PyErr_SetString(m, aA, ay+68886)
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
	A = Fn3827(m, b, aH, l2)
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
	aM = Fn3843(m, aL, l2)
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
func Fn4066(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, af, z, ag, ah, ai, aj, A, e, B, ak, C, j, D, E, F int32
	var G, al, am, H, I, an, o, J, K, ao, f, b, ap, d, aq, ar int32
	var as, h, p, q, L, N, r, s, O, t, at, u, P, au, Q, v int32
	var R, w, x, S, T, y, U, av, c, k, aw, ax, V, l, i, W int32
	var X, Y, ay, Z, az, n, aa, ab, ac, aA, aB, aC, aD, ad, aE, g int32
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(af)
	if ae == 0 {
		goto i
	}
	z = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[47])))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = m.G34
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if ah == ag {
		goto j
	}
	A = 58629
k:
	m.Env.PyErr_SetString(m, aj, z+A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
l:
	g = -1
b:
	return g
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = B + 1
n:
	ak = Fn4081(m, e)
	a = m.M
	C = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = C
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j == C {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = E
	if E != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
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
	if ak != 0 {
		goto o
	}
m:
	al = m.G35
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetNone(m, am)
	a = m.M
o:
	H = 0
	I = 1
	an = Fn4070(m, l0, H, l1, I)
	a = m.M
	switch an + I {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = az
r:
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	ac = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[47])))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aC = m.G6
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aB == aA {
		goto s
	}
	ad = 11586
t:
	m.Env.PyErr_SetString(m, aD, ac+ad)
	a = m.M
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aE)
	goto l
j:
	A = 58657
	goto k
q:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = m.G5
	if Y != ay {
		n = Y
		goto r
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	return Z
p:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(J)
	K = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if K == J {
		g = H
		goto b
	}
	ao = m.G35
	f = *(*int32)(unsafe.Add(a, uint32(ao)))
	b = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ap = m.G15
	if b == f {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(ap)))
	if b == d {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+84))
	if -1 < ar {
		goto h
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if as&64 == 0 {
		goto h
	}
	if f == 0 {
		goto u
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == d {
		c = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if p != 0 {
		goto v
	}
	q = b
w:
	if q == 0 {
		goto x
	}
	L = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if L != f {
		q = L
		goto w
	}
	c = h
a:
	k = c
e:
	V = k
y:
	if V == 0 {
		g = -1
		goto b
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(o)+88))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = i
	if l == i {
		g = i
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < W {
		g = i
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	if X != 0 {
		g = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	return 0
h:
	aw = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if aw != 0 {
		goto d
	}
	ax = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	V = ax
	goto y
u:
	Q = 1
	if b == d {
		c = Q
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if v == 0 {
		goto z
	}
	R = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 1 <= R {
		goto A
	}
	k = 0
	goto e
x:
	at = m.G23
	if f == at {
		c = h
		goto a
	}
	u = b
B:
	if u == 0 {
		goto C
	}
	P = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if P != d {
		u = P
		goto B
	}
	c = h
	goto a
v:
	N = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if !(1 <= N) {
		k = 0
		goto e
	}
	r = p + 16
	s = N + -1
D:
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	t = base.B2i32(O == f) | base.B2i32(O == d)
	if t != 0 {
		c = t
		goto a
	}
	if s != 0 {
		r = r + 4
		s = s + -1
		goto D
	}
	c = t
	goto a
C:
	au = m.G23
	k = base.B2i32(d == au)
	goto e
z:
	y = b
E:
	if y == 0 {
		goto F
	}
	U = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if U != d {
		y = U
		goto E
	}
	c = Q
	goto a
A:
	w = v + 16
	x = R + -1
G:
	S = *(*int32)(unsafe.Add(a, uint32(w)))
	T = base.B2i32(S == d)
	if S == d {
		c = T
		goto a
	}
	if x != 0 {
		w = w + 4
		x = x + -1
		goto G
	}
	c = T
	goto a
F:
	av = m.G23
	c = base.B2i32(d == av)
	goto a
s:
	ad = 11618
	goto t
}
func Fn4081(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, b, y, j, z, A, B, k, C, e, f, l, n, D, E, F int32
	var d, i, G, o, p, q, r, s, g, h, t, u, c, v, w int32
	_ = F
	x = m.G0
	b = x - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	y = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[47])))
	if j == z {
		goto d
	}
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[48])))
	if j != B {
		goto e
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = Fn4066(m, C, b+8)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == k {
		c = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < l {
		c = e
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = e
a:
	m.G0 = b + 16
	v = -1
	if c == v {
		goto f
	}
	w = 0
g:
	return w
b:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		c = h
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		c = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	c = h
	goto a
d:
	r = Fn4066(m, l0, b+4)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if s == 0 {
		c = r
		goto a
	}
	g = s
	h = r
	goto b
e:
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[49])))
	F = m.Env.PyObject_GetOptionalAttr(m, l0, E, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto h
	}
	i = 0
	G = m.Env.PyErr_Occurred(m)
	a = m.M
	if G == i {
		c = i
		goto a
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
	c = i
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	o = Fn4045(m, d, b+8|4, -2147483648)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	if o != 0 {
		g = o
		h = 0
		goto b
	}
	c = -1
	goto a
f:
	w = v
	goto g
}
func Fn4260(m *base.Module, l0 int32) {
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
	if ae != ac+2224 {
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
	r = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[50])))
	if 7 < r {
		goto r
	}
	ah = *(*int32)(unsafe.Add(a, uint32(X)+16))
	if ah != 68 {
		goto r
	}
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[50]))) = r + 1
	*(*int32)(unsafe.Add(a, uint32(Y+944772+r<<2+644))) = l0
	return
q:
	return
r:
	ai = *(*int32)(unsafe.Add(a, uint32(X)+160))
	m.T0[ai].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto q
}
func Fn4358(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, af, z, ag, ah, ai, aj, A, e, B, ak, C, j, D, E, F int32
	var G, al, am, H, I, an, o, J, K, ao, f, b, ap, d, aq, ar int32
	var as, h, p, q, L, N, r, s, O, t, at, u, P, au, Q, v int32
	var R, w, x, S, T, y, U, av, c, k, aw, ax, V, l, i, W int32
	var X, Y, ay, Z, az, n, aa, ab, ac, aA, aB, aC, aD, ad, aE, g int32
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(af)
	if ae == 0 {
		goto i
	}
	z = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[51])))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = m.G34
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if ah == ag {
		goto j
	}
	A = 58629
k:
	m.Env.PyErr_SetString(m, aj, z+A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
l:
	g = -1
b:
	return g
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = B + 1
n:
	ak = Fn4373(m, e)
	a = m.M
	C = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = C
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j == C {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = E
	if E != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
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
	if ak != 0 {
		goto o
	}
m:
	al = m.G35
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetNone(m, am)
	a = m.M
o:
	H = 0
	I = 1
	an = Fn4362(m, l0, H, l1, I)
	a = m.M
	switch an + I {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = az
r:
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	ac = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[51])))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aC = m.G6
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aB == aA {
		goto s
	}
	ad = 11586
t:
	m.Env.PyErr_SetString(m, aD, ac+ad)
	a = m.M
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aE)
	goto l
j:
	A = 58657
	goto k
q:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = m.G5
	if Y != ay {
		n = Y
		goto r
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	return Z
p:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(J)
	K = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if K == J {
		g = H
		goto b
	}
	ao = m.G35
	f = *(*int32)(unsafe.Add(a, uint32(ao)))
	b = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ap = m.G15
	if b == f {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(ap)))
	if b == d {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+84))
	if -1 < ar {
		goto h
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if as&64 == 0 {
		goto h
	}
	if f == 0 {
		goto u
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == d {
		c = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if p != 0 {
		goto v
	}
	q = b
w:
	if q == 0 {
		goto x
	}
	L = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if L != f {
		q = L
		goto w
	}
	c = h
a:
	k = c
e:
	V = k
y:
	if V == 0 {
		g = -1
		goto b
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(o)+88))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = i
	if l == i {
		g = i
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < W {
		g = i
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	if X != 0 {
		g = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	return 0
h:
	aw = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if aw != 0 {
		goto d
	}
	ax = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	V = ax
	goto y
u:
	Q = 1
	if b == d {
		c = Q
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if v == 0 {
		goto z
	}
	R = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 1 <= R {
		goto A
	}
	k = 0
	goto e
x:
	at = m.G23
	if f == at {
		c = h
		goto a
	}
	u = b
B:
	if u == 0 {
		goto C
	}
	P = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if P != d {
		u = P
		goto B
	}
	c = h
	goto a
v:
	N = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if !(1 <= N) {
		k = 0
		goto e
	}
	r = p + 16
	s = N + -1
D:
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	t = base.B2i32(O == f) | base.B2i32(O == d)
	if t != 0 {
		c = t
		goto a
	}
	if s != 0 {
		r = r + 4
		s = s + -1
		goto D
	}
	c = t
	goto a
C:
	au = m.G23
	k = base.B2i32(d == au)
	goto e
z:
	y = b
E:
	if y == 0 {
		goto F
	}
	U = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if U != d {
		y = U
		goto E
	}
	c = Q
	goto a
A:
	w = v + 16
	x = R + -1
G:
	S = *(*int32)(unsafe.Add(a, uint32(w)))
	T = base.B2i32(S == d)
	if S == d {
		c = T
		goto a
	}
	if x != 0 {
		w = w + 4
		x = x + -1
		goto G
	}
	c = T
	goto a
F:
	av = m.G23
	c = base.B2i32(d == av)
	goto a
s:
	ad = 11618
	goto t
}
func Fn4373(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, b, y, j, z, A, B, k, C, e, f, l, n, D, E, F int32
	var d, i, G, o, p, q, r, s, g, h, t, u, c, v, w int32
	_ = F
	x = m.G0
	b = x - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	y = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[51])))
	if j == z {
		goto d
	}
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[52])))
	if j != B {
		goto e
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = Fn4358(m, C, b+8)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == k {
		c = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < l {
		c = e
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = e
a:
	m.G0 = b + 16
	v = -1
	if c == v {
		goto f
	}
	w = 0
g:
	return w
b:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		c = h
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		c = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	c = h
	goto a
d:
	r = Fn4358(m, l0, b+4)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if s == 0 {
		c = r
		goto a
	}
	g = s
	h = r
	goto b
e:
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[53])))
	F = m.Env.PyObject_GetOptionalAttr(m, l0, E, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto h
	}
	i = 0
	G = m.Env.PyErr_Occurred(m)
	a = m.M
	if G == i {
		c = i
		goto a
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
	c = i
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	o = Fn4342(m, d, b+8|4, -2147483648)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	if o != 0 {
		g = o
		h = 0
		goto b
	}
	c = -1
	goto a
f:
	w = v
	goto g
}
func Fn4456(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[51])))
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
	m.Env.PyErr_SetString(m, T, R+4460)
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
	Fn4458(m, l1)
	a = m.M
	c = -1
	goto a
k:
	U = m.G5
	o = Fn4359(m, l1, U, l2)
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
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[51])))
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
	m.Env.PyErr_SetString(m, aG, aE+4460)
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
	X = m.G59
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
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[54])))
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
	ah = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[54])))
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
	am = m.G16
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, al+49882, e+16)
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
	as = m.G16
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, ar+107558, e)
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
	av = m.G60
	aw = m.G1
	if k == av {
		goto q
	}
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[51])))
	if k != ax {
		b = d
		goto d
	}
q:
	ay = m.G1
	az = m.G16
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	m.Env.PyErr_SetString(m, aA, ay+68886)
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
	A = Fn4359(m, b, aH, l2)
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
	aM = Fn4374(m, aL, l2)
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
func Fn5186(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, af, z, ag, ah, ai, aj, A, e, B, ak, C, j, D, E, F int32
	var G, al, am, H, I, an, o, J, K, ao, f, b, ap, d, aq, ar int32
	var as, h, p, q, L, N, r, s, O, t, at, u, P, au, Q, v int32
	var R, w, x, S, T, y, U, av, c, k, aw, ax, V, l, i, W int32
	var X, Y, ay, Z, az, n, aa, ab, ac, aA, aB, aC, aD, ad, aE, g int32
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(af)
	if ae == 0 {
		goto i
	}
	z = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[55])))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = m.G34
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if ah == ag {
		goto j
	}
	A = 58629
k:
	m.Env.PyErr_SetString(m, aj, z+A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
l:
	g = -1
b:
	return g
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = B + 1
n:
	ak = Fn5202(m, e)
	a = m.M
	C = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = C
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j == C {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = E
	if E != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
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
	if ak != 0 {
		goto o
	}
m:
	al = m.G35
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetNone(m, am)
	a = m.M
o:
	H = 0
	I = 1
	an = Fn5190(m, l0, H, l1, I)
	a = m.M
	switch an + I {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = az
r:
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	ac = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[55])))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aC = m.G6
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aB == aA {
		goto s
	}
	ad = 11586
t:
	m.Env.PyErr_SetString(m, aD, ac+ad)
	a = m.M
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aE)
	goto l
j:
	A = 58657
	goto k
q:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = m.G5
	if Y != ay {
		n = Y
		goto r
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	return Z
p:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(J)
	K = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if K == J {
		g = H
		goto b
	}
	ao = m.G35
	f = *(*int32)(unsafe.Add(a, uint32(ao)))
	b = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ap = m.G15
	if b == f {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(ap)))
	if b == d {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+84))
	if -1 < ar {
		goto h
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if as&64 == 0 {
		goto h
	}
	if f == 0 {
		goto u
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == d {
		c = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if p != 0 {
		goto v
	}
	q = b
w:
	if q == 0 {
		goto x
	}
	L = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if L != f {
		q = L
		goto w
	}
	c = h
a:
	k = c
e:
	V = k
y:
	if V == 0 {
		g = -1
		goto b
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(o)+88))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = i
	if l == i {
		g = i
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < W {
		g = i
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	if X != 0 {
		g = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	return 0
h:
	aw = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if aw != 0 {
		goto d
	}
	ax = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	V = ax
	goto y
u:
	Q = 1
	if b == d {
		c = Q
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if v == 0 {
		goto z
	}
	R = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 1 <= R {
		goto A
	}
	k = 0
	goto e
x:
	at = m.G23
	if f == at {
		c = h
		goto a
	}
	u = b
B:
	if u == 0 {
		goto C
	}
	P = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if P != d {
		u = P
		goto B
	}
	c = h
	goto a
v:
	N = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if !(1 <= N) {
		k = 0
		goto e
	}
	r = p + 16
	s = N + -1
D:
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	t = base.B2i32(O == f) | base.B2i32(O == d)
	if t != 0 {
		c = t
		goto a
	}
	if s != 0 {
		r = r + 4
		s = s + -1
		goto D
	}
	c = t
	goto a
C:
	au = m.G23
	k = base.B2i32(d == au)
	goto e
z:
	y = b
E:
	if y == 0 {
		goto F
	}
	U = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if U != d {
		y = U
		goto E
	}
	c = Q
	goto a
A:
	w = v + 16
	x = R + -1
G:
	S = *(*int32)(unsafe.Add(a, uint32(w)))
	T = base.B2i32(S == d)
	if S == d {
		c = T
		goto a
	}
	if x != 0 {
		w = w + 4
		x = x + -1
		goto G
	}
	c = T
	goto a
F:
	av = m.G23
	c = base.B2i32(d == av)
	goto a
s:
	ad = 11618
	goto t
}
func Fn5202(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, b, y, j, z, A, B, k, C, e, f, l, n, D, E, F int32
	var d, i, G, o, p, q, r, s, g, h, t, u, c, v, w int32
	_ = F
	x = m.G0
	b = x - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	y = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[55])))
	if j == z {
		goto d
	}
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[56])))
	if j != B {
		goto e
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = Fn5186(m, C, b+8)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == k {
		c = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < l {
		c = e
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = e
a:
	m.G0 = b + 16
	v = -1
	if c == v {
		goto f
	}
	w = 0
g:
	return w
b:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		c = h
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		c = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	c = h
	goto a
d:
	r = Fn5186(m, l0, b+4)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if s == 0 {
		c = r
		goto a
	}
	g = s
	h = r
	goto b
e:
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[57])))
	F = m.Env.PyObject_GetOptionalAttr(m, l0, E, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto h
	}
	i = 0
	G = m.Env.PyErr_Occurred(m)
	a = m.M
	if G == i {
		c = i
		goto a
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
	c = i
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	o = Fn5198(m, d, b+8|4, -2147483648)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	if o != 0 {
		g = o
		h = 0
		goto b
	}
	c = -1
	goto a
f:
	w = v
	goto g
}
func Fn5404(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, af, z, ag, ah, ai, aj, A, e, B, ak, C, j, D, E, F int32
	var G, al, am, H, I, an, o, J, K, ao, f, b, ap, d, aq, ar int32
	var as, h, p, q, L, N, r, s, O, t, at, u, P, au, Q, v int32
	var R, w, x, S, T, y, U, av, c, k, aw, ax, V, l, i, W int32
	var X, Y, ay, Z, az, n, aa, ab, ac, aA, aB, aC, aD, ad, aE, g int32
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(af)
	if ae == 0 {
		goto i
	}
	z = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[58])))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = m.G34
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if ah == ag {
		goto j
	}
	A = 58629
k:
	m.Env.PyErr_SetString(m, aj, z+A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
l:
	g = -1
b:
	return g
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = B + 1
n:
	ak = Fn5420(m, e)
	a = m.M
	C = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = C
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j == C {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = E
	if E != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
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
	if ak != 0 {
		goto o
	}
m:
	al = m.G35
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetNone(m, am)
	a = m.M
o:
	H = 0
	I = 1
	an = Fn5408(m, l0, H, l1, I)
	a = m.M
	switch an + I {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = az
r:
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	ac = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[58])))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aC = m.G6
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aB == aA {
		goto s
	}
	ad = 11586
t:
	m.Env.PyErr_SetString(m, aD, ac+ad)
	a = m.M
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aE)
	goto l
j:
	A = 58657
	goto k
q:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = m.G5
	if Y != ay {
		n = Y
		goto r
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	return Z
p:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(J)
	K = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if K == J {
		g = H
		goto b
	}
	ao = m.G35
	f = *(*int32)(unsafe.Add(a, uint32(ao)))
	b = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ap = m.G15
	if b == f {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(ap)))
	if b == d {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+84))
	if -1 < ar {
		goto h
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if as&64 == 0 {
		goto h
	}
	if f == 0 {
		goto u
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == d {
		c = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if p != 0 {
		goto v
	}
	q = b
w:
	if q == 0 {
		goto x
	}
	L = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if L != f {
		q = L
		goto w
	}
	c = h
a:
	k = c
e:
	V = k
y:
	if V == 0 {
		g = -1
		goto b
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(o)+88))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = i
	if l == i {
		g = i
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < W {
		g = i
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	if X != 0 {
		g = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	return 0
h:
	aw = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if aw != 0 {
		goto d
	}
	ax = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	V = ax
	goto y
u:
	Q = 1
	if b == d {
		c = Q
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if v == 0 {
		goto z
	}
	R = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 1 <= R {
		goto A
	}
	k = 0
	goto e
x:
	at = m.G23
	if f == at {
		c = h
		goto a
	}
	u = b
B:
	if u == 0 {
		goto C
	}
	P = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if P != d {
		u = P
		goto B
	}
	c = h
	goto a
v:
	N = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if !(1 <= N) {
		k = 0
		goto e
	}
	r = p + 16
	s = N + -1
D:
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	t = base.B2i32(O == f) | base.B2i32(O == d)
	if t != 0 {
		c = t
		goto a
	}
	if s != 0 {
		r = r + 4
		s = s + -1
		goto D
	}
	c = t
	goto a
C:
	au = m.G23
	k = base.B2i32(d == au)
	goto e
z:
	y = b
E:
	if y == 0 {
		goto F
	}
	U = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if U != d {
		y = U
		goto E
	}
	c = Q
	goto a
A:
	w = v + 16
	x = R + -1
G:
	S = *(*int32)(unsafe.Add(a, uint32(w)))
	T = base.B2i32(S == d)
	if S == d {
		c = T
		goto a
	}
	if x != 0 {
		w = w + 4
		x = x + -1
		goto G
	}
	c = T
	goto a
F:
	av = m.G23
	c = base.B2i32(d == av)
	goto a
s:
	ad = 11618
	goto t
}
func Fn5420(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, b, y, j, z, A, B, k, C, e, f, l, n, D, E, F int32
	var d, i, G, o, p, q, r, s, g, h, t, u, c, v, w int32
	_ = F
	x = m.G0
	b = x - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	y = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[58])))
	if j == z {
		goto d
	}
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[59])))
	if j != B {
		goto e
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = Fn5404(m, C, b+8)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == k {
		c = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < l {
		c = e
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = e
a:
	m.G0 = b + 16
	v = -1
	if c == v {
		goto f
	}
	w = 0
g:
	return w
b:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		c = h
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		c = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	c = h
	goto a
d:
	r = Fn5404(m, l0, b+4)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if s == 0 {
		c = r
		goto a
	}
	g = s
	h = r
	goto b
e:
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[60])))
	F = m.Env.PyObject_GetOptionalAttr(m, l0, E, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto h
	}
	i = 0
	G = m.Env.PyErr_Occurred(m)
	a = m.M
	if G == i {
		c = i
		goto a
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
	c = i
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	o = Fn5416(m, d, b+8|4, -2147483648)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	if o != 0 {
		g = o
		h = 0
		goto b
	}
	c = -1
	goto a
f:
	w = v
	goto g
}
func Fn5445(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	D = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[61])))
	if D < 1 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if al != 60 {
		goto d
	}
	E = m.G1
	F = D + -1
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[61]))) = F
	c = *(*int32)(unsafe.Add(a, uint32(E+955668+F<<2)+352))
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
	Z = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[61])))
	if Z < 1 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aA != 60 {
		goto g
	}
	aa = m.G1
	ab = Z + -1
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[61]))) = ab
	d = *(*int32)(unsafe.Add(a, uint32(aa+955668+ab<<2)+352))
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
func Fn5486(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[58])))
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
	m.Env.PyErr_SetString(m, T, R+4460)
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
	Fn5488(m, l1)
	a = m.M
	c = -1
	goto a
k:
	U = m.G5
	o = Fn5405(m, l1, U, l2)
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
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[58])))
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
	m.Env.PyErr_SetString(m, aG, aE+4460)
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
	X = m.G59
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
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[62])))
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
	ah = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[62])))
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
	am = m.G16
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, al+49882, e+16)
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
	as = m.G16
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, ar+107558, e)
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
	av = m.G60
	aw = m.G1
	if k == av {
		goto q
	}
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[58])))
	if k != ax {
		b = d
		goto d
	}
q:
	ay = m.G1
	az = m.G16
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	m.Env.PyErr_SetString(m, aA, ay+68886)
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
	A = Fn5405(m, b, aH, l2)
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
	aM = Fn5421(m, aL, l2)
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
func Fn5916(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ac, d, j, w, x, y, z, A, ad, ae, af, g, ag, B, C, D int32
	var p, k, E, q, h, ah, ai, i, e, aj, ak, l, r, s, F, G int32
	var t, H, I, al, J, am, u, K, an, L, N, ao, O, ap, aq, ar int32
	var P, as, at, au, av, Q, aw, ax, R, S, ay, az, f, T, U, b int32
	var v, V, W, n, aA, aB, aC, aD, aE, X, Y, o, Z, aa, ab, c int32
	ac = m.G0
	d = ac - 16
	m.G0 = d
	j = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if j == 0 {
		goto k
	}
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < w {
		c = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = w + 1
	c = j
a:
	m.G0 = d + 16
	return c
k:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = x
	y = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if y == x {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z == 0 {
		goto c
	}
	A = 0
	ad = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[63])))
	af = m.Env.PyDict_GetItemRef(m, z, ae, d+4)
	a = m.M
	if af < A {
		c = A
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if g == 0 {
		goto l
	}
	ag = m.G5
	if g != ag {
		goto m
	}
l:
	if g == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < B {
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	if C != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
c:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if D != 0 {
		k = D
		goto h
	}
	p = m.Env.PyDict_New(m)
	a = m.M
	if p != 0 {
		goto n
	}
	c = 0
	goto a
m:
	q = 0
	h = m.Env.PyLong_FromLong(m, int32(1))
	a = m.M
	if h == q {
		b = q
		goto e
	}
	ah = m.G1
	ai = m.Env.Py_EnterRecursiveCall(m, ah+87975)
	a = m.M
	if ai != 0 {
		b = q
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aj = m.G22
	ak = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[64])))
	if e == aj {
		goto b
	}
	if e == l {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if r != 0 {
		goto o
	}
	s = e
p:
	if s == 0 {
		goto q
	}
	F = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if F != l {
		s = F
		goto p
	}
b:
	L = *(*int32)(unsafe.Add(a, uint32(i)+8))
	N = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if N&8 == 0 {
		goto f
	}
	if N&32 != 0 {
		O = 0
		goto r
	}
	ao = *(*int32)(unsafe.Add(a, uint32(i)+12))
	O = ao
r:
	ap = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aq = m.G1
	ar = m.Env.Py_EnterRecursiveCall(m, aq+14230)
	a = m.M
	if ar == 0 {
		goto s
	}
	f = 0
d:
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < T {
		b = f
		goto e
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	if U != 0 {
		b = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = f
e:
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	V = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < V {
		goto i
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = W
	if W != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	n = 0
	if b == n {
		c = n
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+87)))
	if aB&32 != 0 {
		goto t
	}
	aC = m.G1
	aD = m.G16
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+13675)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < X {
		c = n
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	if Y != 0 {
		c = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = n
	goto a
h:
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < E {
		c = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = E + 1
	c = k
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = p
	k = p
	goto h
f:
	Q = d + 12
	if e != l {
		goto u
	}
	R = 24
v:
	S = *(*int32)(unsafe.Add(a, uint32(i+R)))
	if S == 0 {
		goto j
	}
	ay = m.T0[S].(func(*base.Module, int32, int32, int32, int32) int32)(m, i, Q, -2147483647, 0)
	a = m.M
	f = ay
	goto d
q:
	am = m.G23
	if l == am {
		goto b
	}
	u = e
w:
	if u == 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(u)+128))
	an = m.G22
	if K != an {
		u = K
		goto w
	}
	goto b
o:
	G = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if G < 1 {
		goto f
	}
	t = r + 16
	H = G
x:
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if I == l {
		goto b
	}
	al = m.G22
	if I == al {
		goto b
	}
	J = H + -1
	if J == 0 {
		goto f
	}
	t = t + 4
	H = J
	goto x
s:
	P = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, O, h)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if P != 0 {
		f = P
		goto d
	}
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as != 0 {
		f = 0
		goto d
	}
	at = m.G1
	au = m.G24
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	m.Env.PyErr_SetString(m, av, at+53462)
	a = m.M
	f = 0
	goto d
j:
	az = m.Env.PyObject_VectorcallDict(m, i, Q, int32(-2147483647), int32(0))
	a = m.M
	f = az
	goto d
u:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if aw&8 == 0 {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)+28))
	R = ax
	goto v
t:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Z {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 1
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = b
	if o == 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
g:
	c = b
	goto a
}
func Fn6434(m *base.Module, l0 int32) {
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
	if ae != ac+3422 {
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
	r = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[65])))
	if 7 < r {
		goto r
	}
	ah = *(*int32)(unsafe.Add(a, uint32(X)+16))
	if ah != 68 {
		goto r
	}
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[65]))) = r + 1
	*(*int32)(unsafe.Add(a, uint32(Y+963572+r<<2)+uint32(_consts[66]))) = l0
	return
q:
	return
r:
	ai = *(*int32)(unsafe.Add(a, uint32(X)+160))
	m.T0[ai].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto q
}
func Fn6784(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, X, b, Y, s, t, x, u, Z, aa, f, l, ab, ac, ad, n int32
	var y, h, z, o, A, ae, B, C, c, af, p, ag, ah, ai, D, E int32
	var aj, F, G, H, I, J, d, v, K, L, ak, i, al, am, an, ao int32
	var ap, q, N, O, j, P, Q, R, S, T, U, e, r, V, W, k int32
	var aq, g int64
	_, _, _ = ad, af, ai
	w = 0
	X = m.G0
	b = X - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	Y = m.G1
	aq = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aq
	if l3 == w {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 46179
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 107829
	ag = m.G16
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, p+107209, b)
	a = m.M
a:
	J = m.G1
	Fn6255(m, J+45987, 858, J+2714)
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
	V = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < V {
		k = e
		goto c
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = W
	if W != 0 {
		k = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = e
	goto c
h:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	e = T
	goto b
d:
	P = m.G1
	Fn6255(m, P+45987, 858, P+2714)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		e = 0
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	S = 0
	if R != 0 {
		e = S
		goto b
	}
	T = S
	U = j
	goto h
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = v
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < K {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = K + 1
m:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = h
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < L {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = L + 1
n:
	ak = m.G2
	i = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[70])))
	am = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[71])))
	an = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[72])))
	ao = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[73])))
	ap = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[74])))
	q = Fn6695(m, al, ak+3527, am, d, an, ao, ap)
	a = m.M
	if q == 0 {
		j = d
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		e = q
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if O == 0 {
		T = q
		U = d
		goto h
	}
	e = q
	goto b
j:
	aj = *(*int32)(unsafe.Add(a, uint32(o)+152))
	F = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if F != 0 {
		d = F
		goto i
	}
	G = m.G5
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < H {
		j = G
		goto d
	}
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(I))) = H + 1
	j = I
	goto d
o:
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
e:
	z = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[68])))
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[69])))
	if A < 1 {
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if ae != 56 {
		goto j
	}
	B = m.G1
	C = A + -1
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[69]))) = C
	c = *(*int32)(unsafe.Add(a, uint32(B+963572+C<<2)+uint32(_consts[75])))
	g = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(c))) = g
	af = m.Env.PyObject_Init(m, c, o)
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
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < y {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = y + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	h = n
	goto e
g:
	u = 0
	Z = m.G1
	aa = Fn6687(m, l3, l1+l2<<2, b+64, u, b+76, l2, s, Z+46179, u)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aa < u {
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 46179
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 107829
	ab = m.G16
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.Env.PyErr_Format(m, ac, l+107209, b+32)
	a = m.M
	goto a
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = x + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto g
}
func Fn6837(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, T, b, U, o, p, v, q, V, W, e, j, X, Y, Z, k int32
	var w, c, aa, x, ab, y, ac, l, ad, ae, af, z, A, ag, g, B int32
	var C, ah, ai, n, aj, D, ak, al, d, E, am, F, an, G, ao, ap int32
	var h, H, I, aq, J, ar, as, r, s, K, L, N, O, P, f, i int32
	var Q, R, S, t int32
	var at int64
	_, _ = Z, af
	u = 0
	T = m.G0
	b = T - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	U = m.G1
	at = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = at
	if l3 == u {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto a
	}
	if o == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 62483
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 107829
	ad = m.G16
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, l+107209, b)
	a = m.M
a:
	S = m.G1
	Fn6255(m, S+62454, 1752, S+2714)
	a = m.M
	t = 0
f:
	m.G0 = b + 80
	return t
g:
	if g != 0 {
		goto m
	}
	s = 1754
h:
	K = 0
	L = s
n:
	Fn6160(m, K)
	a = m.M
	N = m.G1
	Fn6255(m, N+62454, L, N+2714)
	a = m.M
	O = 0
	P = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if P == O {
		t = 0
		goto f
	}
	f = P
	i = O
b:
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Q {
		goto i
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	if R != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	t = i
	goto f
o:
	ag = m.Env.PyObject_GetAttr(m, c, x)
	a = m.M
	g = ag
	goto g
p:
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
	aa = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[77])))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(ab)+72))
	if y == 0 {
		goto o
	}
	ac = m.T0[y].(func(*base.Module, int32, int32) int32)(m, c, x)
	a = m.M
	g = ac
	goto g
d:
	if l2 != 1 {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < w {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = w + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	c = k
	goto c
e:
	q = 0
	V = m.G1
	W = Fn6687(m, l3, l1+l2<<2, b+64, q, b+76, l2, o, V+62483, q)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if W < q {
		goto p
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
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 62483
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 107829
	X = m.G16
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, j+107209, b+32)
	a = m.M
	goto a
k:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < v {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = v + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto e
m:
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < B {
		goto j
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	if C != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	ah = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n = *(*int32)(unsafe.Add(a, uint32(ai)+72))
	if g == ah {
		goto s
	}
	aj = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[77])))
	if n == 0 {
		goto t
	}
	ak = m.T0[n].(func(*base.Module, int32, int32) int32)(m, c, D)
	a = m.M
	d = ak
u:
	E = 1755
	if d == 0 {
		s = E
		goto h
	}
	am = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[79])))
	an = *(*int32)(unsafe.Add(a, uint32(d)+4))
	G = *(*int32)(unsafe.Add(a, uint32(an)+72))
	if G == 0 {
		goto v
	}
	ao = m.T0[G].(func(*base.Module, int32, int32) int32)(m, d, F)
	a = m.M
	h = ao
w:
	if h == 0 {
		K = d
		L = E
		goto n
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		f = c
		i = h
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I != 0 {
		f = c
		i = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = c
	i = h
	goto b
s:
	aq = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[78])))
	if n == 0 {
		goto x
	}
	ar = m.T0[n].(func(*base.Module, int32, int32) int32)(m, c, J)
	a = m.M
	r = ar
y:
	if r != 0 {
		f = c
		i = r
		goto b
	}
	s = 1756
	goto h
t:
	al = m.Env.PyObject_GetAttr(m, c, D)
	a = m.M
	d = al
	goto u
v:
	ap = m.Env.PyObject_GetAttr(m, d, F)
	a = m.M
	h = ap
	goto w
x:
	as = m.Env.PyObject_GetAttr(m, c, J)
	a = m.M
	r = as
	goto y
}
func Fn6906(m *base.Module, l0 int32) float64 {
	a := m.M
	var u, c, f, v, w, x, y, z, A, B, C, D, i, j, d, k int32
	var E, F, G, H, I, J, K, L, N, l, n, o, O, p, e, q int32
	var r, s int32
	var P, Q, R, S, g, h, t, b float64
	_ = N
	u = m.G0
	c = u - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = m.G33
	if f != v {
		goto e
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if w&64 == 0 {
		goto f
	}
	x = m.Env.PyUnicode_AsUTF8AndSize(m, l0, c+8)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	P = Fn6907(m, l0, x, y)
	a = m.M
	b = P
a:
	m.G0 = c + 16
	return b
e:
	z = m.G42
	if f != z {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	R = Fn6907(m, l0, l0+16, A)
	a = m.M
	b = R
	goto a
f:
	Q = Fn6908(m, l0)
	a = m.M
	b = Q
	goto a
g:
	B = m.G38
	if f == B {
		C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		S = Fn6907(m, l0, C, D)
		a = m.M
		b = S
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if i == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+72))
	if j == 0 {
		goto c
	}
	g = float64(-1)
	d = m.T0[j].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if d == 0 {
		b = g
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	E = m.G25
	if k == E {
		e = d
		goto b
	}
	F = m.G25
	G = m.Env.PyType_IsSubtype(m, k, F)
	a = m.M
	if G != 0 {
		e = d
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	J = m.G1
	K = m.G16
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, J+107166, c)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		b = g
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n == 0 {
		s = d
		t = g
		goto d
	}
	b = g
	goto a
d:
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	b = t
	goto a
b:
	h = *(*float64)(unsafe.Add(a, uint32(e)+8))
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < q {
		b = h
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r != 0 {
		b = h
		goto a
	}
	s = e
	t = h
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	o = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	O = m.G25
	p = Fn6235(m, O, c+12, -2147483647, o)
	a = m.M
	if p != 0 {
		e = p
		goto b
	}
	b = float64(-1)
	goto a
}
func Fn7024(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, af, z, ag, ah, ai, aj, A, e, B, ak, C, j, D, E, F int32
	var G, al, am, H, I, an, o, J, K, ao, f, b, ap, d, aq, ar int32
	var as, h, p, q, L, N, r, s, O, t, at, u, P, au, Q, v int32
	var R, w, x, S, T, y, U, av, c, k, aw, ax, V, l, i, W int32
	var X, Y, ay, Z, az, n, aa, ab, ac, aA, aB, aC, aD, ad, aE, g int32
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(af)
	if ae == 0 {
		goto i
	}
	z = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[80])))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = m.G34
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if ah == ag {
		goto j
	}
	A = 58629
k:
	m.Env.PyErr_SetString(m, aj, z+A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
l:
	g = -1
b:
	return g
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = B + 1
n:
	ak = Fn7039(m, e)
	a = m.M
	C = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = C
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j == C {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = E
	if E != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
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
	if ak != 0 {
		goto o
	}
m:
	al = m.G35
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetNone(m, am)
	a = m.M
o:
	H = 0
	I = 1
	an = Fn7028(m, l0, H, l1, I)
	a = m.M
	switch an + I {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = az
r:
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	ac = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[80])))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aC = m.G6
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aB == aA {
		goto s
	}
	ad = 11586
t:
	m.Env.PyErr_SetString(m, aD, ac+ad)
	a = m.M
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aE)
	goto l
j:
	A = 58657
	goto k
q:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = m.G5
	if Y != ay {
		n = Y
		goto r
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	return Z
p:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(J)
	K = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if K == J {
		g = H
		goto b
	}
	ao = m.G35
	f = *(*int32)(unsafe.Add(a, uint32(ao)))
	b = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ap = m.G15
	if b == f {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(ap)))
	if b == d {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+84))
	if -1 < ar {
		goto h
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if as&64 == 0 {
		goto h
	}
	if f == 0 {
		goto u
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == d {
		c = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if p != 0 {
		goto v
	}
	q = b
w:
	if q == 0 {
		goto x
	}
	L = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if L != f {
		q = L
		goto w
	}
	c = h
a:
	k = c
e:
	V = k
y:
	if V == 0 {
		g = -1
		goto b
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(o)+88))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = i
	if l == i {
		g = i
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < W {
		g = i
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	if X != 0 {
		g = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	return 0
h:
	aw = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if aw != 0 {
		goto d
	}
	ax = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	V = ax
	goto y
u:
	Q = 1
	if b == d {
		c = Q
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if v == 0 {
		goto z
	}
	R = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 1 <= R {
		goto A
	}
	k = 0
	goto e
x:
	at = m.G23
	if f == at {
		c = h
		goto a
	}
	u = b
B:
	if u == 0 {
		goto C
	}
	P = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if P != d {
		u = P
		goto B
	}
	c = h
	goto a
v:
	N = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if !(1 <= N) {
		k = 0
		goto e
	}
	r = p + 16
	s = N + -1
D:
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	t = base.B2i32(O == f) | base.B2i32(O == d)
	if t != 0 {
		c = t
		goto a
	}
	if s != 0 {
		r = r + 4
		s = s + -1
		goto D
	}
	c = t
	goto a
C:
	au = m.G23
	k = base.B2i32(d == au)
	goto e
z:
	y = b
E:
	if y == 0 {
		goto F
	}
	U = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if U != d {
		y = U
		goto E
	}
	c = Q
	goto a
A:
	w = v + 16
	x = R + -1
G:
	S = *(*int32)(unsafe.Add(a, uint32(w)))
	T = base.B2i32(S == d)
	if S == d {
		c = T
		goto a
	}
	if x != 0 {
		w = w + 4
		x = x + -1
		goto G
	}
	c = T
	goto a
F:
	av = m.G23
	c = base.B2i32(d == av)
	goto a
s:
	ad = 11618
	goto t
}
func Fn7039(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, b, y, j, z, A, B, k, C, e, f, l, n, D, E, F int32
	var d, i, G, o, p, q, r, s, g, h, t, u, c, v, w int32
	_ = F
	x = m.G0
	b = x - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	y = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[80])))
	if j == z {
		goto d
	}
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[81])))
	if j != B {
		goto e
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = Fn7024(m, C, b+8)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == k {
		c = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < l {
		c = e
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = e
a:
	m.G0 = b + 16
	v = -1
	if c == v {
		goto f
	}
	w = 0
g:
	return w
b:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		c = h
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		c = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	c = h
	goto a
d:
	r = Fn7024(m, l0, b+4)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if s == 0 {
		c = r
		goto a
	}
	g = s
	h = r
	goto b
e:
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[82])))
	F = m.Env.PyObject_GetOptionalAttr(m, l0, E, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto h
	}
	i = 0
	G = m.Env.PyErr_Occurred(m)
	a = m.M
	if G == i {
		c = i
		goto a
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
	c = i
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	o = Fn7012(m, d, b+8|4, -2147483648)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	if o != 0 {
		g = o
		h = 0
		goto b
	}
	c = -1
	goto a
f:
	w = v
	goto g
}
func Fn7171(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, af, z, ag, ah, ai, aj, A, e, B, ak, C, j, D, E, F int32
	var G, al, am, H, I, an, o, J, K, ao, f, b, ap, d, aq, ar int32
	var as, h, p, q, L, N, r, s, O, t, at, u, P, au, Q, v int32
	var R, w, x, S, T, y, U, av, c, k, aw, ax, V, l, i, W int32
	var X, Y, ay, Z, az, n, aa, ab, ac, aA, aB, aC, aD, ad, aE, g int32
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(af)
	if ae == 0 {
		goto i
	}
	z = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[83])))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = m.G34
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if ah == ag {
		goto j
	}
	A = 58629
k:
	m.Env.PyErr_SetString(m, aj, z+A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
l:
	g = -1
b:
	return g
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = B + 1
n:
	ak = Fn7186(m, e)
	a = m.M
	C = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = C
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j == C {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = E
	if E != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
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
	if ak != 0 {
		goto o
	}
m:
	al = m.G35
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetNone(m, am)
	a = m.M
o:
	H = 0
	I = 1
	an = Fn7175(m, l0, H, l1, I)
	a = m.M
	switch an + I {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = az
r:
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	ac = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[83])))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aC = m.G6
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aB == aA {
		goto s
	}
	ad = 11586
t:
	m.Env.PyErr_SetString(m, aD, ac+ad)
	a = m.M
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aE)
	goto l
j:
	A = 58657
	goto k
q:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = m.G5
	if Y != ay {
		n = Y
		goto r
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	return Z
p:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(J)
	K = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if K == J {
		g = H
		goto b
	}
	ao = m.G35
	f = *(*int32)(unsafe.Add(a, uint32(ao)))
	b = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ap = m.G15
	if b == f {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(ap)))
	if b == d {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+84))
	if -1 < ar {
		goto h
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if as&64 == 0 {
		goto h
	}
	if f == 0 {
		goto u
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == d {
		c = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if p != 0 {
		goto v
	}
	q = b
w:
	if q == 0 {
		goto x
	}
	L = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if L != f {
		q = L
		goto w
	}
	c = h
a:
	k = c
e:
	V = k
y:
	if V == 0 {
		g = -1
		goto b
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(o)+88))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = i
	if l == i {
		g = i
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < W {
		g = i
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	if X != 0 {
		g = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	return 0
h:
	aw = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if aw != 0 {
		goto d
	}
	ax = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	V = ax
	goto y
u:
	Q = 1
	if b == d {
		c = Q
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if v == 0 {
		goto z
	}
	R = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 1 <= R {
		goto A
	}
	k = 0
	goto e
x:
	at = m.G23
	if f == at {
		c = h
		goto a
	}
	u = b
B:
	if u == 0 {
		goto C
	}
	P = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if P != d {
		u = P
		goto B
	}
	c = h
	goto a
v:
	N = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if !(1 <= N) {
		k = 0
		goto e
	}
	r = p + 16
	s = N + -1
D:
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	t = base.B2i32(O == f) | base.B2i32(O == d)
	if t != 0 {
		c = t
		goto a
	}
	if s != 0 {
		r = r + 4
		s = s + -1
		goto D
	}
	c = t
	goto a
C:
	au = m.G23
	k = base.B2i32(d == au)
	goto e
z:
	y = b
E:
	if y == 0 {
		goto F
	}
	U = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if U != d {
		y = U
		goto E
	}
	c = Q
	goto a
A:
	w = v + 16
	x = R + -1
G:
	S = *(*int32)(unsafe.Add(a, uint32(w)))
	T = base.B2i32(S == d)
	if S == d {
		c = T
		goto a
	}
	if x != 0 {
		w = w + 4
		x = x + -1
		goto G
	}
	c = T
	goto a
F:
	av = m.G23
	c = base.B2i32(d == av)
	goto a
s:
	ad = 11618
	goto t
}
func Fn7186(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, b, y, j, z, A, B, k, C, e, f, l, n, D, E, F int32
	var d, i, G, o, p, q, r, s, g, h, t, u, c, v, w int32
	_ = F
	x = m.G0
	b = x - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	y = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[83])))
	if j == z {
		goto d
	}
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[84])))
	if j != B {
		goto e
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = Fn7171(m, C, b+8)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == k {
		c = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < l {
		c = e
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = e
a:
	m.G0 = b + 16
	v = -1
	if c == v {
		goto f
	}
	w = 0
g:
	return w
b:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		c = h
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		c = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	c = h
	goto a
d:
	r = Fn7171(m, l0, b+4)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if s == 0 {
		c = r
		goto a
	}
	g = s
	h = r
	goto b
e:
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[85])))
	F = m.Env.PyObject_GetOptionalAttr(m, l0, E, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto h
	}
	i = 0
	G = m.Env.PyErr_Occurred(m)
	a = m.M
	if G == i {
		c = i
		goto a
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
	c = i
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	o = Fn7159(m, d, b+8|4, -2147483648)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	if o != 0 {
		g = o
		h = 0
		goto b
	}
	c = -1
	goto a
f:
	w = v
	goto g
}
func Fn7327(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, af, z, ag, ah, ai, aj, A, e, B, ak, C, j, D, E, F int32
	var G, al, am, H, I, an, o, J, K, ao, f, b, ap, d, aq, ar int32
	var as, h, p, q, L, N, r, s, O, t, at, u, P, au, Q, v int32
	var R, w, x, S, T, y, U, av, c, k, aw, ax, V, l, i, W int32
	var X, Y, ay, Z, az, n, aa, ab, ac, aA, aB, aC, aD, ad, aE, g int32
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(af)
	if ae == 0 {
		goto i
	}
	z = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[86])))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = m.G34
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if ah == ag {
		goto j
	}
	A = 58629
k:
	m.Env.PyErr_SetString(m, aj, z+A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
l:
	g = -1
b:
	return g
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = B + 1
n:
	ak = Fn7342(m, e)
	a = m.M
	C = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = C
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j == C {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = E
	if E != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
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
	if ak != 0 {
		goto o
	}
m:
	al = m.G35
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetNone(m, am)
	a = m.M
o:
	H = 0
	I = 1
	an = Fn7331(m, l0, H, l1, I)
	a = m.M
	switch an + I {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = az
r:
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	ac = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[86])))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aC = m.G6
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aB == aA {
		goto s
	}
	ad = 11586
t:
	m.Env.PyErr_SetString(m, aD, ac+ad)
	a = m.M
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aE)
	goto l
j:
	A = 58657
	goto k
q:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = m.G5
	if Y != ay {
		n = Y
		goto r
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	return Z
p:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(J)
	K = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if K == J {
		g = H
		goto b
	}
	ao = m.G35
	f = *(*int32)(unsafe.Add(a, uint32(ao)))
	b = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ap = m.G15
	if b == f {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(ap)))
	if b == d {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+84))
	if -1 < ar {
		goto h
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if as&64 == 0 {
		goto h
	}
	if f == 0 {
		goto u
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == d {
		c = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if p != 0 {
		goto v
	}
	q = b
w:
	if q == 0 {
		goto x
	}
	L = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if L != f {
		q = L
		goto w
	}
	c = h
a:
	k = c
e:
	V = k
y:
	if V == 0 {
		g = -1
		goto b
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(o)+88))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = i
	if l == i {
		g = i
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < W {
		g = i
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	if X != 0 {
		g = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	return 0
h:
	aw = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if aw != 0 {
		goto d
	}
	ax = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	V = ax
	goto y
u:
	Q = 1
	if b == d {
		c = Q
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if v == 0 {
		goto z
	}
	R = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 1 <= R {
		goto A
	}
	k = 0
	goto e
x:
	at = m.G23
	if f == at {
		c = h
		goto a
	}
	u = b
B:
	if u == 0 {
		goto C
	}
	P = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if P != d {
		u = P
		goto B
	}
	c = h
	goto a
v:
	N = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if !(1 <= N) {
		k = 0
		goto e
	}
	r = p + 16
	s = N + -1
D:
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	t = base.B2i32(O == f) | base.B2i32(O == d)
	if t != 0 {
		c = t
		goto a
	}
	if s != 0 {
		r = r + 4
		s = s + -1
		goto D
	}
	c = t
	goto a
C:
	au = m.G23
	k = base.B2i32(d == au)
	goto e
z:
	y = b
E:
	if y == 0 {
		goto F
	}
	U = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if U != d {
		y = U
		goto E
	}
	c = Q
	goto a
A:
	w = v + 16
	x = R + -1
G:
	S = *(*int32)(unsafe.Add(a, uint32(w)))
	T = base.B2i32(S == d)
	if S == d {
		c = T
		goto a
	}
	if x != 0 {
		w = w + 4
		x = x + -1
		goto G
	}
	c = T
	goto a
F:
	av = m.G23
	c = base.B2i32(d == av)
	goto a
s:
	ad = 11618
	goto t
}
func Fn7342(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, b, y, j, z, A, B, k, C, e, f, l, n, D, E, F int32
	var d, i, G, o, p, q, r, s, g, h, t, u, c, v, w int32
	_ = F
	x = m.G0
	b = x - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	y = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[86])))
	if j == z {
		goto d
	}
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[87])))
	if j != B {
		goto e
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = Fn7327(m, C, b+8)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == k {
		c = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < l {
		c = e
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = e
a:
	m.G0 = b + 16
	v = -1
	if c == v {
		goto f
	}
	w = 0
g:
	return w
b:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		c = h
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		c = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	c = h
	goto a
d:
	r = Fn7327(m, l0, b+4)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if s == 0 {
		c = r
		goto a
	}
	g = s
	h = r
	goto b
e:
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[88])))
	F = m.Env.PyObject_GetOptionalAttr(m, l0, E, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto h
	}
	i = 0
	G = m.Env.PyErr_Occurred(m)
	a = m.M
	if G == i {
		c = i
		goto a
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
	c = i
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	o = Fn7310(m, d, b+8|4, -2147483648)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	if o != 0 {
		g = o
		h = 0
		goto b
	}
	c = -1
	goto a
f:
	w = v
	goto g
}
func Fn7472(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, af, z, ag, ah, ai, aj, A, e, B, ak, C, j, D, E, F int32
	var G, al, am, H, I, an, o, J, K, ao, f, b, ap, d, aq, ar int32
	var as, h, p, q, L, N, r, s, O, t, at, u, P, au, Q, v int32
	var R, w, x, S, T, y, U, av, c, k, aw, ax, V, l, i, W int32
	var X, Y, ay, Z, az, n, aa, ab, ac, aA, aB, aC, aD, ad, aE, g int32
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(af)
	if ae == 0 {
		goto i
	}
	z = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[89])))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = m.G34
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if ah == ag {
		goto j
	}
	A = 58629
k:
	m.Env.PyErr_SetString(m, aj, z+A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
l:
	g = -1
b:
	return g
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = B + 1
n:
	ak = Fn7487(m, e)
	a = m.M
	C = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = C
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j == C {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = E
	if E != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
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
	if ak != 0 {
		goto o
	}
m:
	al = m.G35
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetNone(m, am)
	a = m.M
o:
	H = 0
	I = 1
	an = Fn7476(m, l0, H, l1, I)
	a = m.M
	switch an + I {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = az
r:
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	ac = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[89])))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aC = m.G6
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aB == aA {
		goto s
	}
	ad = 11586
t:
	m.Env.PyErr_SetString(m, aD, ac+ad)
	a = m.M
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aE)
	goto l
j:
	A = 58657
	goto k
q:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = m.G5
	if Y != ay {
		n = Y
		goto r
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	return Z
p:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(J)
	K = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if K == J {
		g = H
		goto b
	}
	ao = m.G35
	f = *(*int32)(unsafe.Add(a, uint32(ao)))
	b = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ap = m.G15
	if b == f {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(ap)))
	if b == d {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+84))
	if -1 < ar {
		goto h
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if as&64 == 0 {
		goto h
	}
	if f == 0 {
		goto u
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == d {
		c = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if p != 0 {
		goto v
	}
	q = b
w:
	if q == 0 {
		goto x
	}
	L = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if L != f {
		q = L
		goto w
	}
	c = h
a:
	k = c
e:
	V = k
y:
	if V == 0 {
		g = -1
		goto b
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(o)+88))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = i
	if l == i {
		g = i
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < W {
		g = i
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	if X != 0 {
		g = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	return 0
h:
	aw = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if aw != 0 {
		goto d
	}
	ax = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	V = ax
	goto y
u:
	Q = 1
	if b == d {
		c = Q
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if v == 0 {
		goto z
	}
	R = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 1 <= R {
		goto A
	}
	k = 0
	goto e
x:
	at = m.G23
	if f == at {
		c = h
		goto a
	}
	u = b
B:
	if u == 0 {
		goto C
	}
	P = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if P != d {
		u = P
		goto B
	}
	c = h
	goto a
v:
	N = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if !(1 <= N) {
		k = 0
		goto e
	}
	r = p + 16
	s = N + -1
D:
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	t = base.B2i32(O == f) | base.B2i32(O == d)
	if t != 0 {
		c = t
		goto a
	}
	if s != 0 {
		r = r + 4
		s = s + -1
		goto D
	}
	c = t
	goto a
C:
	au = m.G23
	k = base.B2i32(d == au)
	goto e
z:
	y = b
E:
	if y == 0 {
		goto F
	}
	U = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if U != d {
		y = U
		goto E
	}
	c = Q
	goto a
A:
	w = v + 16
	x = R + -1
G:
	S = *(*int32)(unsafe.Add(a, uint32(w)))
	T = base.B2i32(S == d)
	if S == d {
		c = T
		goto a
	}
	if x != 0 {
		w = w + 4
		x = x + -1
		goto G
	}
	c = T
	goto a
F:
	av = m.G23
	c = base.B2i32(d == av)
	goto a
s:
	ad = 11618
	goto t
}
func Fn7487(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, b, y, j, z, A, B, k, C, e, f, l, n, D, E, F int32
	var d, i, G, o, p, q, r, s, g, h, t, u, c, v, w int32
	_ = F
	x = m.G0
	b = x - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	y = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[89])))
	if j == z {
		goto d
	}
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[90])))
	if j != B {
		goto e
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = Fn7472(m, C, b+8)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == k {
		c = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < l {
		c = e
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = e
a:
	m.G0 = b + 16
	v = -1
	if c == v {
		goto f
	}
	w = 0
g:
	return w
b:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		c = h
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		c = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	c = h
	goto a
d:
	r = Fn7472(m, l0, b+4)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if s == 0 {
		c = r
		goto a
	}
	g = s
	h = r
	goto b
e:
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[91])))
	F = m.Env.PyObject_GetOptionalAttr(m, l0, E, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto h
	}
	i = 0
	G = m.Env.PyErr_Occurred(m)
	a = m.M
	if G == i {
		c = i
		goto a
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
	c = i
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	o = Fn7460(m, d, b+8|4, -2147483648)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	if o != 0 {
		g = o
		h = 0
		goto b
	}
	c = -1
	goto a
f:
	w = v
	goto g
}
func Fn7578(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ac, d, j, w, x, y, z, A, ad, ae, af, g, ag, B, C, D int32
	var p, k, E, q, h, ah, ai, i, e, aj, ak, l, r, s, F, G int32
	var t, H, I, al, J, am, u, K, an, L, N, ao, O, ap, aq, ar int32
	var P, as, at, au, av, Q, aw, ax, R, S, ay, az, f, T, U, b int32
	var v, V, W, n, aA, aB, aC, aD, aE, X, Y, o, Z, aa, ab, c int32
	ac = m.G0
	d = ac - 16
	m.G0 = d
	j = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if j == 0 {
		goto k
	}
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < w {
		c = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = w + 1
	c = j
a:
	m.G0 = d + 16
	return c
k:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = x
	y = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if y == x {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z == 0 {
		goto c
	}
	A = 0
	ad = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[92])))
	af = m.Env.PyDict_GetItemRef(m, z, ae, d+4)
	a = m.M
	if af < A {
		c = A
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if g == 0 {
		goto l
	}
	ag = m.G5
	if g != ag {
		goto m
	}
l:
	if g == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < B {
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	if C != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
c:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if D != 0 {
		k = D
		goto h
	}
	p = m.Env.PyDict_New(m)
	a = m.M
	if p != 0 {
		goto n
	}
	c = 0
	goto a
m:
	q = 0
	h = m.Env.PyLong_FromLong(m, int32(1))
	a = m.M
	if h == q {
		b = q
		goto e
	}
	ah = m.G1
	ai = m.Env.Py_EnterRecursiveCall(m, ah+87975)
	a = m.M
	if ai != 0 {
		b = q
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aj = m.G22
	ak = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[93])))
	if e == aj {
		goto b
	}
	if e == l {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if r != 0 {
		goto o
	}
	s = e
p:
	if s == 0 {
		goto q
	}
	F = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if F != l {
		s = F
		goto p
	}
b:
	L = *(*int32)(unsafe.Add(a, uint32(i)+8))
	N = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if N&8 == 0 {
		goto f
	}
	if N&32 != 0 {
		O = 0
		goto r
	}
	ao = *(*int32)(unsafe.Add(a, uint32(i)+12))
	O = ao
r:
	ap = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aq = m.G1
	ar = m.Env.Py_EnterRecursiveCall(m, aq+14230)
	a = m.M
	if ar == 0 {
		goto s
	}
	f = 0
d:
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < T {
		b = f
		goto e
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	if U != 0 {
		b = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = f
e:
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	V = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < V {
		goto i
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = W
	if W != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	n = 0
	if b == n {
		c = n
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+87)))
	if aB&32 != 0 {
		goto t
	}
	aC = m.G1
	aD = m.G16
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+13675)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < X {
		c = n
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	if Y != 0 {
		c = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = n
	goto a
h:
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < E {
		c = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = E + 1
	c = k
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = p
	k = p
	goto h
f:
	Q = d + 12
	if e != l {
		goto u
	}
	R = 24
v:
	S = *(*int32)(unsafe.Add(a, uint32(i+R)))
	if S == 0 {
		goto j
	}
	ay = m.T0[S].(func(*base.Module, int32, int32, int32, int32) int32)(m, i, Q, -2147483647, 0)
	a = m.M
	f = ay
	goto d
q:
	am = m.G23
	if l == am {
		goto b
	}
	u = e
w:
	if u == 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(u)+128))
	an = m.G22
	if K != an {
		u = K
		goto w
	}
	goto b
o:
	G = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if G < 1 {
		goto f
	}
	t = r + 16
	H = G
x:
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if I == l {
		goto b
	}
	al = m.G22
	if I == al {
		goto b
	}
	J = H + -1
	if J == 0 {
		goto f
	}
	t = t + 4
	H = J
	goto x
s:
	P = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, O, h)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if P != 0 {
		f = P
		goto d
	}
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as != 0 {
		f = 0
		goto d
	}
	at = m.G1
	au = m.G24
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	m.Env.PyErr_SetString(m, av, at+53462)
	a = m.M
	f = 0
	goto d
j:
	az = m.Env.PyObject_VectorcallDict(m, i, Q, int32(-2147483647), int32(0))
	a = m.M
	f = az
	goto d
u:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if aw&8 == 0 {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)+28))
	R = ax
	goto v
t:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Z {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 1
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = b
	if o == 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
g:
	c = b
	goto a
}
func Fn7671(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, T, b, U, o, p, v, V, W, d, j, X, Y, Z, k, w int32
	var q, x, aa, r, ab, f, y, l, ac, ad, ae, z, A, B, af, ag int32
	var ah, C, c, ai, aj, s, t, D, E, F, G, e, g, H, I, ak int32
	var al, J, K, L, N, O, P, h, n, Q, R, S, i int32
	var am int64
	_, _ = Z, ae
	u = 0
	T = m.G0
	b = T - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	U = m.G1
	am = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = am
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 69125
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 107829
	ac = m.G16
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, l+107209, b)
	a = m.M
a:
	S = m.G1
	Fn7625(m, S+69113, 42, S+2777)
	a = m.M
	i = 0
b:
	m.G0 = b + 80
	return i
i:
	n = *(*int32)(unsafe.Add(a, uint32(b)+60))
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
	Fn7625(m, P+69113, 43, P+2777)
	a = m.M
	h = 0
	goto i
d:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = m.G32
	if ai == aj {
		goto n
	}
	e = 0
	g = c
	H = b + 68
	I = -2147483646
o:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = al
	J = Fn7624(m, g, H, I)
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
	af = m.G20
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_GivenExceptionMatches(m, B, ag)
	a = m.M
	if ah == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
q:
	C = Fn7627(m, r)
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
	aa = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[95])))
	r = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[96])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	q = k
	goto f
h:
	V = m.G1
	W = Fn7665(m, l3, l1+l2<<2, b+64, b+60, l2, o, V+69125)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+60))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 69125
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 107829
	X = m.G16
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, j+107209, b+32)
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
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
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
	H = b + 64
	I = 3
	goto o
}
func Fn7744(m *base.Module, l0 int32) {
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
	if ae != ac+4406 {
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
	r = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[98])))
	if 7 < r {
		goto r
	}
	ah = *(*int32)(unsafe.Add(a, uint32(X)+16))
	if ah != 68 {
		goto r
	}
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[98]))) = r + 1
	*(*int32)(unsafe.Add(a, uint32(Y+977588+r<<2+1164))) = l0
	return
q:
	return
r:
	ai = *(*int32)(unsafe.Add(a, uint32(X)+160))
	m.T0[ai].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto q
}
func Fn7989(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[99])))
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
	m.Env.PyErr_SetString(m, T, R+4460)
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
	Fn7990(m, l1)
	a = m.M
	c = -1
	goto a
k:
	U = m.G5
	o = Fn7848(m, l1, U, l2)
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
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[99])))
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
	m.Env.PyErr_SetString(m, aG, aE+4460)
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
	X = m.G59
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
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[100])))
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
	ah = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[100])))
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
	am = m.G16
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, al+49882, e+16)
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
	as = m.G16
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, ar+107558, e)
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
	av = m.G60
	aw = m.G1
	if k == av {
		goto q
	}
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[99])))
	if k != ax {
		b = d
		goto d
	}
q:
	ay = m.G1
	az = m.G16
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	m.Env.PyErr_SetString(m, aA, ay+68886)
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
	A = Fn7848(m, b, aH, l2)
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
	aM = Fn7864(m, aL, l2)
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
func Fn8395(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[101])))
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
	m.Env.PyErr_SetString(m, T, R+4460)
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
	Fn8397(m, l1)
	a = m.M
	c = -1
	goto a
k:
	U = m.G5
	o = Fn8182(m, l1, U, l2)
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
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[101])))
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
	m.Env.PyErr_SetString(m, aG, aE+4460)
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
	X = m.G59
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
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[102])))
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
	ah = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[102])))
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
	am = m.G16
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, al+49882, e+16)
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
	as = m.G16
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, ar+107558, e)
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
	av = m.G60
	aw = m.G1
	if k == av {
		goto q
	}
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[101])))
	if k != ax {
		b = d
		goto d
	}
q:
	ay = m.G1
	az = m.G16
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	m.Env.PyErr_SetString(m, aA, ay+68886)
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
	A = Fn8182(m, b, aH, l2)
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
	aM = Fn8198(m, aL, l2)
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
func Fn8843(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, W, b, X, t, u, w, Y, Z, d, k, aa, ab, ac, l, x int32
	var c, ad, y, ae, z, af, n, ag, ah, ai, A, B, aj, e, h, f int32
	var C, D, E, ak, F, al, G, am, an, g, i, H, I, J, K, L int32
	var N, O, P, Q, o, p, q, R, S, r, s, T, U, V, j int32
	var ao int64
	_, _ = ac, ai
	v = 0
	W = m.G0
	b = W - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	X = m.G1
	ao = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ao
	if l3 == v {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto a
	}
	if t == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 95397
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 107829
	ag = m.G16
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, n+107209, b)
	a = m.M
a:
	V = m.G1
	Fn8638(m, V+95378, 965, V+1614)
	a = m.M
	j = 0
b:
	m.G0 = b + 80
	return j
g:
	h = 0
	if e == h {
		o = h
		p = h
		q = h
		goto c
	}
	f = m.Env.PyNumber_Negative(m, e)
	a = m.M
	if f != 0 {
		goto n
	}
	C = 0
	o = e
	p = C
	q = C
c:
	Fn8609(m, o)
	a = m.M
	Fn8609(m, p)
	a = m.M
	Fn8609(m, q)
	a = m.M
	R = m.G1
	Fn8638(m, R+95378, 968, R+1614)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if S == 0 {
		j = h
		goto b
	}
	r = S
	s = h
o:
	T = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < T {
		j = s
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = U
	if U != 0 {
		j = s
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	j = s
	goto b
p:
	aj = m.Env.PyObject_GetAttr(m, c, y)
	a = m.M
	e = aj
	goto g
q:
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
d:
	ad = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[104])))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z = *(*int32)(unsafe.Add(a, uint32(ae)+72))
	if z == 0 {
		goto p
	}
	af = m.T0[z].(func(*base.Module, int32, int32) int32)(m, c, y)
	a = m.M
	e = af
	goto g
e:
	if l2 != 1 {
		goto m
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < x {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = x + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	c = l
	goto d
f:
	Y = m.G1
	Z = Fn8739(m, l3, l1+l2<<2, b+64, b+76, l2, t, Y+95397)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z < 0 {
		goto q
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
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 95397
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 107829
	aa = m.G16
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, k+107209, b+32)
	a = m.M
	goto a
l:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < w {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = w + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto f
n:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		goto h
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	ak = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[105])))
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	G = *(*int32)(unsafe.Add(a, uint32(al)+72))
	if G == 0 {
		goto t
	}
	am = m.T0[G].(func(*base.Module, int32, int32) int32)(m, c, F)
	a = m.M
	g = am
u:
	if g != 0 {
		goto v
	}
	P = f
	Q = 0
w:
	o = 0
	p = P
	q = Q
	goto c
t:
	an = m.Env.PyObject_GetAttr(m, c, F)
	a = m.M
	g = an
	goto u
v:
	i = m.Env.PyNumber_FloorDivide(m, f, g)
	a = m.M
	if i == 0 {
		o = g
		p = f
		q = 0
		goto c
	}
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
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		goto j
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	if K != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	L = m.Env.PyNumber_Negative(m, i)
	a = m.M
	if L == 0 {
		P = 0
		Q = i
		goto w
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		goto k
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	if O != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	r = c
	s = L
	goto o
}
func Fn9186(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ar, l, as, h, B, at, au, av, C, aw, ax, D, E, n, ay, F int32
	var b, r, G, d, e, az, aA, H, aB, s, I, t, J, u, K, v int32
	var L, N, aC, aD, aE, O, P, Q, R, S, T, c, w, U, V, x int32
	var y, W, aF, X, aG, Y, aH, aI, f, Z, aa, ab, aJ, ac, aK, ad int32
	var aL, ae, aM, aN, af, ag, ah, i, o, p, g, ai, aj, ak, al, am int32
	var an, ao, z, A, j, k, ap, aq, q int32
	_ = av
	ar = m.G0
	l = ar - 16
	m.G0 = l
	as = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	h = *(*int32)(unsafe.Add(a, uint32(as)+16))
	if h != 0 {
		goto p
	}
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(l))) = B + 25915
	at = m.G17
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, B+68169, l)
	a = m.M
q:
	am = 0
	an = 845
r:
	ao = m.G1
	Fn8914(m, ao+66391, an, ao+1770)
	a = m.M
	z = am
	A = 0
s:
	if z == 0 {
		q = A
		goto c
	}
	j = z
	k = A
d:
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		q = k
		goto c
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	if aq != 0 {
		q = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	q = k
c:
	m.G0 = l + 16
	return q
a:
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ai {
		goto g
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aj
	if aj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	if g == 0 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ak {
		goto e
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	if al != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
e:
	am = p
	an = o
	goto r
h:
	i = af
	o = ag
	p = ah
	g = 0
	goto a
i:
	d = G
	e = 0
j:
	if r != 0 {
		goto t
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aA = m.G11
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if az != aA {
		goto u
	}
	if H <= d {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	s = *(*int32)(unsafe.Add(a, uint32(aB+d<<2)))
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	if I < 1073741824 {
		u = s
		K = I
		goto k
	}
	v = s
l:
	c = v
	w = d + 1
v:
	if e == 0 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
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
	x = 0
	y = 846
	W = Fn9188(m, l1, c)
	a = m.M
	if x <= W {
		goto w
	}
	i = b
	o = y
	p = c
	g = x
	goto a
x:
	ay = *(*int32)(unsafe.Add(a, uint32(n)+4))
	F = *(*int32)(unsafe.Add(a, uint32(ay)+112))
	if F != 0 {
		b = n
		r = F
		G = -1
		goto i
	}
	af = n
	ag = 845
	ah = 0
	goto h
p:
	C = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aw = m.G11
	if C == aw {
		goto y
	}
	ax = m.G13
	if C != ax {
		goto z
	}
y:
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < D {
		E = 0
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = D + 1
	E = 0
A:
	b = h
	r = E
	G = 0
	goto i
z:
	n = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if n != 0 {
		goto x
	}
	goto q
m:
	aJ = m.G26
	ac = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ac {
		goto B
	}
	aK = m.G26
	*(*int32)(unsafe.Add(a, uint32(aK))) = ac + 1
B:
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	aL = m.G26
	if 1073741823 < ad {
		j = c
		k = aL
		goto d
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	aM = m.G26
	if ae != 0 {
		j = c
		k = aM
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	aN = m.G26
	j = c
	k = aN
	goto d
b:
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < O {
		goto n
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	if P != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
n:
	Q = m.G14
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < R {
		T = Q
		goto C
	}
	S = m.G14
	*(*int32)(unsafe.Add(a, uint32(S))) = R + 1
	T = S
C:
	z = e
	A = T
	goto s
t:
	L = m.T0[r].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if L != 0 {
		c = L
		w = d
		goto v
	}
	N = m.Env.PyErr_Occurred(m)
	a = m.M
	if N == 0 {
		goto b
	}
	aC = m.G15
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = Fn8938(m, N, aD)
	a = m.M
	if aE != 0 {
		goto D
	}
	af = b
	ag = 845
	ah = e
	goto h
k:
	*(*int32)(unsafe.Add(a, uint32(u))) = K + 1
	v = u
	goto l
u:
	if H <= d {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(b+16+d<<2)))
	J = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < J {
		v = t
		goto l
	}
	u = t
	K = J
	goto k
D:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
w:
	if W == 0 {
		d = w
		e = c
		goto j
	}
	aF = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[106])))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aG)+72))
	if Y == 0 {
		goto E
	}
	aH = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, c, X)
	a = m.M
	f = aH
F:
	if f != 0 {
		goto G
	}
	i = b
	o = y
	p = c
	g = x
	goto a
E:
	aI = m.Env.PyObject_GetAttr(m, c, X)
	a = m.M
	f = aI
	goto F
G:
	Z = m.Env.PySequence_Contains(m, f, l1)
	a = m.M
	if !(0 <= Z) {
		i = b
		o = y
		p = c
		g = f
		goto a
	}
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
	if Z != 1 {
		d = w
		e = c
		goto j
	}
	goto m
	goto m
}
func Fn9466(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, b, v, S, f, w, n, x, o, y, T, U, p, z, q, A int32
	var g, V, W, X, Y, Z, B, r, s, C, aa, D, E, t, c, d int32
	var ab, ac, ad, ae, F, af, ag, u, G, h, H, I, i, J, K, e int32
	var j, ah, ai, aj, k, L, N, l, O, P, Q int32
	var ak int64
	_, _ = X, aj
	R = m.G0
	b = R - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	v = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	ak = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[108])))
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
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 56964
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 29282
	V = m.G16
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, g+107209, b)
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
	Fn9258(m, Q+56946, 367, Q+3054)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 56964
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 29282
	ah = m.G16
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, j+107209, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	af = m.G55
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	u = 0
	Fn9293(m, ag, u, u)
	a = m.M
	G = m.G1
	Fn9258(m, G+56946, 371, G+3054)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if h == u {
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
	B = (2 - l2) & 3
	if B == 0 {
		t = l2
		goto p
	}
	r = l2
	s = b + 72 + l2<<2
	C = B
q:
	aa = *(*int32)(unsafe.Add(a, uint32(s)))
	if aa == 0 {
		e = r
		goto a
	}
	D = r + 1
	E = C + -1
	if E != 0 {
		r = D
		s = s + 4
		C = E
		goto q
	}
	t = D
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
	Z = Fn9409(m, l3, w, b+56, b+72, l2, f, Y+56964)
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
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = z + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < A {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = A + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto b
i:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < y {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = y + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	T = m.G1
	U = Fn9409(m, l3, w, b+56, b+72, l2, f, T+56964)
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
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < x {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = x + 1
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
	F = c + 4
	if F != 2 {
		c = F
		d = d + 16
		goto r
	}
	goto b
	goto b
}
func Fn10229(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, T, b, U, n, o, r, p, V, W, e, h, X, Y, Z, i int32
	var s, c, aa, t, ab, u, ac, j, ad, ae, af, v, w, ag, d, ah int32
	var x, ai, y, aj, ak, al, am, z, A, B, C, an, ao, k, D, E int32
	var F, G, H, I, J, K, L, N, g, O, P, f, Q, R, S, l int32
	var ap int64
	_, _ = Z, af
	q = 0
	T = m.G0
	b = T - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	U = m.G1
	ap = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ap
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
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 50163
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 107829
	ad = m.G16
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, j+107209, b)
	a = m.M
a:
	S = m.G1
	Fn10082(m, S+50138, 449, S+1036)
	a = m.M
	l = 0
c:
	m.G0 = b + 64
	return l
g:
	if d == 0 {
		goto m
	}
	ah = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[110])))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(ai)+76))
	if y == 0 {
		goto n
	}
	aj = m.G5
	ak = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, c, x, aj)
	a = m.M
	z = ak
o:
	A = 0
	if A <= z {
		goto p
	}
	L = 451
q:
	N = m.G1
	Fn10082(m, N+50138, L, N+1036)
	a = m.M
	g = A
h:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		f = g
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		f = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = g
d:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		l = f
		goto c
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		l = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = f
	goto c
r:
	ag = m.Env.PyObject_GetAttr(m, c, t)
	a = m.M
	d = ag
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
	aa = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[110])))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	u = *(*int32)(unsafe.Add(a, uint32(ab)+72))
	if u == 0 {
		goto r
	}
	ac = m.T0[u].(func(*base.Module, int32, int32) int32)(m, c, t)
	a = m.M
	d = ac
	goto g
e:
	if l2 != 1 {
		goto l
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < s {
		c = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = s + 1
	c = i
	goto b
f:
	p = 0
	V = m.G1
	W = Fn10183(m, l3, l1+l2<<2, b+56, p, b+52, l2, n, V+50163, p)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if W < p {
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 50163
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 107829
	X = m.G16
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, h+107209, b+32)
	a = m.M
	goto a
k:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < r {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = r + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	goto f
m:
	K = m.G1
	Fn10082(m, K+50138, 450, K+1036)
	a = m.M
	f = 0
	goto d
n:
	al = m.G5
	am = m.Env.PyObject_SetAttr(m, c, x, al)
	a = m.M
	z = am
	goto o
p:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < B {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = B + 1
u:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	an = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	k = m.Env.PyObject_VectorcallMethod(m, ao, b+56, int32(-2147483647), C)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		goto i
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if k == 0 {
		L = 452
		goto q
	}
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
	H = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < I {
		g = H
		goto h
	}
	J = m.G5
	*(*int32)(unsafe.Add(a, uint32(J))) = I + 1
	g = J
	goto h
}
func Fn10738(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, b, u, R, f, v, n, w, o, x, S, T, p, y, q, z int32
	var g, U, V, W, X, Y, A, r, s, B, Z, C, D, t, c, d int32
	var aa, ab, ac, ad, E, ae, af, F, h, G, H, i, I, J, e, j int32
	var ag, ah, ai, k, K, L, l, N, O, P int32
	var aj int64
	_, _ = W, ai
	Q = m.G0
	b = Q - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	u = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	aj = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 81404
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 29282
	U = m.G16
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, g+107209, b)
	a = m.M
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l == 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < N {
		goto f
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = O
	if O != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
f:
	P = m.G1
	Fn10672(m, P+81375, 95, P+3015)
	a = m.M
e:
	m.G0 = b + 80
	return 0
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if k == 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < K {
		goto d
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	if L != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 81404
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 29282
	ag = m.G16
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, j+107209, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	ae = m.G71
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	Fn10739(m, af)
	a = m.M
	F = m.G1
	Fn10672(m, F+81375, 99, F+3015)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if h == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		goto g
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if i == 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < I {
		goto e
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	if J != 0 {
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
	Z = *(*int32)(unsafe.Add(a, uint32(s)))
	if Z == 0 {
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
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if aa == 0 {
		e = c
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ab != 0 {
		goto s
	}
	e = c + 1
	goto a
k:
	X = m.G1
	Y = Fn10728(m, l3, v, b+56, b+72, l2, f, X+81404)
	a = m.M
	if Y < 0 {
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
	S = m.G1
	T = Fn10728(m, l3, v, b+56, b+72, l2, f, S+81404)
	a = m.M
	if T < 0 {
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
	ac = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ac == 0 {
		goto n
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ad == 0 {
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
func Fn10740(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, b, u, R, f, v, n, w, o, x, S, T, p, y, q, z int32
	var g, U, V, W, X, Y, A, r, s, B, Z, C, D, t, c, d int32
	var aa, ab, ac, ad, E, ae, af, F, h, G, H, i, I, J, e, j int32
	var ag, ah, ai, k, K, L, l, N, O, P int32
	var aj int64
	_, _ = W, ai
	Q = m.G0
	b = Q - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	u = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	aj = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 73151
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 29282
	U = m.G16
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, g+107209, b)
	a = m.M
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l == 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < N {
		goto f
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = O
	if O != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
f:
	P = m.G1
	Fn10672(m, P+73123, 111, P+3015)
	a = m.M
e:
	m.G0 = b + 80
	return 0
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if k == 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < K {
		goto d
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	if L != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 73151
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 29282
	ag = m.G16
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, j+107209, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	ae = m.G3
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	Fn10739(m, af)
	a = m.M
	F = m.G1
	Fn10672(m, F+73123, 117, F+3015)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if h == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		goto g
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if i == 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < I {
		goto e
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	if J != 0 {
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
	Z = *(*int32)(unsafe.Add(a, uint32(s)))
	if Z == 0 {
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
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if aa == 0 {
		e = c
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ab != 0 {
		goto s
	}
	e = c + 1
	goto a
k:
	X = m.G1
	Y = Fn10728(m, l3, v, b+56, b+72, l2, f, X+73151)
	a = m.M
	if Y < 0 {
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
	S = m.G1
	T = Fn10728(m, l3, v, b+56, b+72, l2, f, S+73151)
	a = m.M
	if T < 0 {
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
	ac = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ac == 0 {
		goto n
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ad == 0 {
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
func Fn10742(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, b, u, R, f, v, n, w, o, x, S, T, p, y, q, z int32
	var g, U, V, W, X, Y, A, r, s, B, Z, C, D, t, c, d int32
	var aa, ab, ac, ad, E, ae, af, F, h, G, H, i, I, J, e, j int32
	var ag, ah, ai, k, K, L, l, N, O, P int32
	var aj int64
	_, _ = W, ai
	Q = m.G0
	b = Q - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	u = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	aj = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 74447
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 29282
	U = m.G16
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, g+107209, b)
	a = m.M
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l == 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < N {
		goto f
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = O
	if O != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
f:
	P = m.G1
	Fn10672(m, P+74419, 132, P+3015)
	a = m.M
e:
	m.G0 = b + 80
	return 0
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if k == 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < K {
		goto d
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	if L != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 74447
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 29282
	ag = m.G16
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, j+107209, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	ae = m.G3
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	Fn10739(m, af)
	a = m.M
	F = m.G1
	Fn10672(m, F+74419, 139, F+3015)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if h == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		goto g
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if i == 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < I {
		goto e
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	if J != 0 {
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
	Z = *(*int32)(unsafe.Add(a, uint32(s)))
	if Z == 0 {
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
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if aa == 0 {
		e = c
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ab != 0 {
		goto s
	}
	e = c + 1
	goto a
k:
	X = m.G1
	Y = Fn10728(m, l3, v, b+56, b+72, l2, f, X+74447)
	a = m.M
	if Y < 0 {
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
	S = m.G1
	T = Fn10728(m, l3, v, b+56, b+72, l2, f, S+74447)
	a = m.M
	if T < 0 {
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
	ac = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ac == 0 {
		goto n
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ad == 0 {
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
func Fn10744(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, b, u, R, f, v, n, w, o, x, S, T, p, y, q, z int32
	var g, U, V, W, X, Y, A, r, s, B, Z, C, D, t, c, d int32
	var aa, ab, ac, ad, E, ae, af, F, h, G, H, i, I, J, e, j int32
	var ag, ah, ai, k, K, L, l, N, O, P int32
	var aj int64
	_, _ = W, ai
	Q = m.G0
	b = Q - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	u = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	aj = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 69738
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 29282
	U = m.G16
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, g+107209, b)
	a = m.M
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l == 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < N {
		goto f
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = O
	if O != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
f:
	P = m.G1
	Fn10672(m, P+69673, 163, P+3015)
	a = m.M
e:
	m.G0 = b + 80
	return 0
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if k == 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < K {
		goto d
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	if L != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 69738
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 29282
	ag = m.G16
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, j+107209, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	ae = m.G3
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	Fn10739(m, af)
	a = m.M
	F = m.G1
	Fn10672(m, F+69673, 170, F+3015)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if h == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		goto g
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if i == 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < I {
		goto e
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	if J != 0 {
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
	Z = *(*int32)(unsafe.Add(a, uint32(s)))
	if Z == 0 {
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
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if aa == 0 {
		e = c
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ab != 0 {
		goto s
	}
	e = c + 1
	goto a
k:
	X = m.G1
	Y = Fn10728(m, l3, v, b+56, b+72, l2, f, X+69738)
	a = m.M
	if Y < 0 {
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
	S = m.G1
	T = Fn10728(m, l3, v, b+56, b+72, l2, f, S+69738)
	a = m.M
	if T < 0 {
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
	ac = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ac == 0 {
		goto n
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ad == 0 {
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
func Fn11047(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, b, x, U, g, y, o, z, p, A, q, V, W, r, B, s int32
	var C, h, X, Y, Z, t, aa, ab, D, u, v, E, ac, F, G, w int32
	var c, d, ad, ae, af, ag, H, ah, I, ai, i, J, K, aj, j, L int32
	var ak, N, al, am, e, k, an, ao, ap, l, O, P, n, Q, R, S int32
	var f int32
	var aq int64
	_, _ = Z, ap
	T = m.G0
	b = T - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	x = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	aq = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aq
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
	y = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 7191
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 29282
	X = m.G16
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, h+107209, b)
	a = m.M
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	S = m.G1
	Fn10794(m, S+7072, 410, S+3421)
	a = m.M
	f = 0
e:
	m.G0 = b + 80
	return f
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < O {
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	if P != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 7191
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 29282
	an = m.G16
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, k+107209, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	ah = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < I {
		goto p
	}
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(ai))) = I + 1
p:
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if i == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < J {
		goto g
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	if K != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	aj = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if j == 0 {
		f = aj
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	ak = m.G5
	if 1073741823 < L {
		f = ak
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = N
	al = m.G5
	if N != 0 {
		f = al
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	am = m.G5
	f = am
	goto e
j:
	D = (2 - l2) & 3
	if D == 0 {
		w = l2
		goto q
	}
	u = l2
	v = b + 72 + l2<<2
	E = D
r:
	ac = *(*int32)(unsafe.Add(a, uint32(v)))
	if ac == 0 {
		e = u
		goto a
	}
	F = u + 1
	G = E + -1
	if G != 0 {
		u = F
		v = v + 4
		E = G
		goto r
	}
	w = F
q:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = w
	d = b + 72 + w<<2
s:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if ad == 0 {
		e = c
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ae != 0 {
		goto t
	}
	e = c + 1
	goto a
k:
	t = 0
	aa = m.G1
	ab = Fn10983(m, l3, y, b+56, t, b+72, l2, g, aa+7191, t)
	a = m.M
	if ab < t {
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
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto b
i:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	q = 0
	V = m.G1
	W = Fn10983(m, l3, y, b+56, q, b+72, l2, g, V+7191, q)
	a = m.M
	if W < q {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < z {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = z + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	goto i
t:
	af = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if af == 0 {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ag == 0 {
		goto o
	}
	H = c + 4
	if H != 2 {
		c = H
		d = d + 16
		goto s
	}
	goto b
	goto b
}
func Fn11048(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, b, x, U, g, y, o, z, p, A, q, V, W, r, B, s int32
	var C, h, X, Y, Z, t, aa, ab, D, u, v, E, ac, F, G, w int32
	var c, d, ad, ae, af, ag, H, ah, I, ai, i, J, K, aj, j, L int32
	var ak, N, al, am, e, k, an, ao, ap, l, O, P, n, Q, R, S int32
	var f int32
	var aq int64
	_, _ = Z, ap
	T = m.G0
	b = T - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	x = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	aq = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aq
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
	y = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 71130
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 29282
	X = m.G16
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, h+107209, b)
	a = m.M
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	S = m.G1
	Fn10794(m, S+71098, 433, S+3421)
	a = m.M
	f = 0
e:
	m.G0 = b + 80
	return f
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < O {
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	if P != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 71130
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 29282
	an = m.G16
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, k+107209, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	ah = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < I {
		goto p
	}
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(ai))) = I + 1
p:
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if i == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < J {
		goto g
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	if K != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	aj = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if j == 0 {
		f = aj
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	ak = m.G5
	if 1073741823 < L {
		f = ak
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = N
	al = m.G5
	if N != 0 {
		f = al
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	am = m.G5
	f = am
	goto e
j:
	D = (2 - l2) & 3
	if D == 0 {
		w = l2
		goto q
	}
	u = l2
	v = b + 72 + l2<<2
	E = D
r:
	ac = *(*int32)(unsafe.Add(a, uint32(v)))
	if ac == 0 {
		e = u
		goto a
	}
	F = u + 1
	G = E + -1
	if G != 0 {
		u = F
		v = v + 4
		E = G
		goto r
	}
	w = F
q:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = w
	d = b + 72 + w<<2
s:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if ad == 0 {
		e = c
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ae != 0 {
		goto t
	}
	e = c + 1
	goto a
k:
	t = 0
	aa = m.G1
	ab = Fn10983(m, l3, y, b+56, t, b+72, l2, g, aa+71130, t)
	a = m.M
	if ab < t {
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
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto b
i:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	q = 0
	V = m.G1
	W = Fn10983(m, l3, y, b+56, q, b+72, l2, g, V+71130, q)
	a = m.M
	if W < q {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < z {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = z + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	goto i
t:
	af = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if af == 0 {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ag == 0 {
		goto o
	}
	H = c + 4
	if H != 2 {
		c = H
		d = d + 16
		goto s
	}
	goto b
	goto b
}
func Fn11071(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, R, b, S, q, r, x, s, T, U, f, j, V, W, X, k int32
	var y, d, l, g, Y, Z, aa, ab, h, z, A, n, t, ac, o, ad int32
	var ae, af, B, C, ag, ah, D, E, ai, aj, c, F, G, ak, al, am int32
	var H, I, J, u, v, p, K, L, N, e, O, P, Q, i int32
	var an int64
	_, _ = X, af
	w = 0
	R = m.G0
	b = R - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	S = m.G1
	an = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
	if l3 == w {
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
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 26478
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 107829
	ad = m.G16
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, o+107209, b)
	a = m.M
a:
	Q = m.G1
	Fn10794(m, Q+26440, 614, Q+3421)
	a = m.M
	i = 0
d:
	m.G0 = b + 80
	return i
b:
	if d == 0 {
		i = e
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		i = e
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		i = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = e
	goto d
c:
	N = m.G1
	Fn10794(m, N+26440, 616, N+3421)
	a = m.M
	e = l
	goto b
h:
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < F {
		goto i
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = G
	if G != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	if c == 0 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = m.G11
	if ak != al {
		goto j
	}
	am = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, c)
	a = m.M
	if am == 0 {
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if H <= 1073741823 {
		goto p
	}
	e = c
	goto b
k:
	aj = m.Env.PyObject_VectorcallDict(m, n, z, int32(-2147483646), int32(0))
	a = m.M
	c = aj
	goto h
l:
	E = *(*int32)(unsafe.Add(a, uint32(n+D)))
	if E == 0 {
		goto k
	}
	ai = m.T0[E].(func(*base.Module, int32, int32, int32, int32) int32)(m, n, z, -2147483646, 0)
	a = m.M
	c = ai
	goto h
q:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(t)+85)))
	if ag&8 == 0 {
		goto k
	}
	ah = *(*int32)(unsafe.Add(a, uint32(t)+28))
	D = ah
	goto l
r:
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
	l = 0
	g = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[121])))
	Z = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[122])))
	aa = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[123])))
	ab = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[124])))
	h = Fn10785(m, g+887424, l, Y, l, Z, aa, ab)
	a = m.M
	if h == l {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	z = b + 68
	A = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[125])))
	t = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[126])))
	if t != ac {
		goto q
	}
	D = 24
	goto l
f:
	if l2 != 1 {
		goto o
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < y {
		d = k
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = y + 1
	d = k
	goto e
g:
	s = 0
	T = m.G1
	U = Fn10983(m, l3, l1+l2<<2, b+64, s, b+60, l2, q, T+26478, s)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if U < s {
		goto r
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
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 26478
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 107829
	V = m.G16
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, j+107209, b+32)
	a = m.M
	goto a
n:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < x {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = x + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	goto g
t:
	if 1073741823 < u {
		goto c
	}
	L = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto c
m:
	if 1073741823 < v {
		e = p
		goto b
	}
	K = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		e = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = p
	goto b
j:
	J = m.Env.PySequence_List(m, c)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if J == 0 {
		goto t
	}
	v = u
	p = J
	goto m
p:
	I = H + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	v = I
	p = c
	goto m
}
func Fn11216(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, Q, b, R, n, o, s, S, t, T, e, i, U, V, W, j int32
	var u, d, f, X, Y, Z, k, aa, ab, ac, v, w, x, y, z, l int32
	var p, ad, ae, af, A, B, ag, ah, c, C, D, E, F, ai, aj, G int32
	var H, q, I, J, K, L, g, N, O, P, h int32
	var ak int64
	_, _ = W, ac
	r = 0
	Q = m.G0
	b = Q - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	R = m.G1
	ak = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ak
	if l3 == r {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 91922
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 107829
	aa = m.G16
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, k+107209, b)
	a = m.M
a:
	P = m.G1
	Fn11162(m, P+91782, 87, P+1381)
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
	Fn11162(m, L+91782, 88, L+1381)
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
	l = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[128])))
	p = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[129])))
	if p != ad {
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
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	G = m.Env.PyObject_VectorcallMethod(m, aj, b+64, int32(-2147483647), F)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto e
	}
	q = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
		J = q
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
	m.Env.PyErr_SetString(m, Z, X+53309)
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
	S = m.G1
	t = 0
	T = Fn11208(m, l3, l1+l2<<2, b+64, b+60, l2, n, S+91922, t)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if T < t {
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 91922
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 107829
	U = m.G16
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, i+107209, b+32)
	a = m.M
	goto a
k:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < s {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = s + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	goto g
i:
	ah = m.Env.PyObject_VectorcallDict(m, l, y, int32(-2147483646), int32(0))
	a = m.M
	c = ah
	goto q
o:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(p)+85)))
	if ae&8 == 0 {
		goto i
	}
	af = *(*int32)(unsafe.Add(a, uint32(p)+28))
	A = af
	goto p
}
func Fn11381(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, b, w, aa, x, p, q, y, r, z, ab, ac, A, g, B, s int32
	var ad, h, ae, af, ag, i, C, D, j, E, t, u, F, k, G, e int32
	var ah, H, v, ai, I, aj, c, ak, J, K, L, al, am, an, l, N int32
	var O, P, ao, Q, R, S, T, U, d, n, V, W, o, X, Y, f int32
	var ap int64
	_, _, _ = ag, ak, an
	Z = m.G0
	b = Z - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	ap = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ap
	x = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto d
	}
	if p == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	c = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 87686
	ak = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto o
	}
	J = c + 7868
p:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J
	if l2 < 1 {
		goto q
	}
	K = 2
r:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	if l2 < 1 {
		goto s
	}
	L = c + 29282
t:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L
	al = m.G16
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, c+107209, b)
	a = m.M
a:
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l == 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < N {
		goto e
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = O
	if O != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	P = m.G1
	Fn11327(m, P+85680, 44, P+896)
	a = m.M
	f = 0
b:
	m.G0 = b + 80
	return f
j:
	if -1 < Q {
		goto u
	}
	R = m.G1
	Fn11327(m, R+85680, 45, R+896)
	a = m.M
	d = 0
k:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < V {
		goto f
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = W
	if W != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		f = d
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		f = d
		goto b
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Y
	if Y != 0 {
		f = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	f = d
	goto b
v:
	ao = m.Env.PyObject_SetAttr(m, v, H, e)
	a = m.M
	Q = ao
	goto j
c:
	ah = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[133])))
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ai = *(*int32)(unsafe.Add(a, uint32(v)+4))
	I = *(*int32)(unsafe.Add(a, uint32(ai)+76))
	if I == 0 {
		goto v
	}
	aj = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, v, H, e)
	a = m.M
	Q = aj
	goto j
g:
	switch l2 + -1 {
	case 0:
		t = 0
		goto l
	case 1:
		goto w
	default:
		goto n
	}
d:
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if i == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < C {
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = D
	if D != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
h:
	ab = m.G1
	ac = Fn11382(m, l3, l1+l2<<2, b+56, b+72, l2, p, ab+87686)
	a = m.M
	if ac < 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A != 0 {
		s = A
		goto x
	}
	g = *(*int32)(unsafe.Add(a, uint32(x)+8))
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < B {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = B + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	s = g
x:
	if l2 != 0 {
		e = s
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ad != 0 {
		e = s
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 87686
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 107829
	ae = m.G16
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, h+107209, b+32)
	a = m.M
	goto d
i:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < z {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = z + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	goto h
m:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < y {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = y + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto i
l:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	if t != 0 {
		e = t
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(x)+8))
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = G + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	e = k
	goto c
w:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < E {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = E + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	t = j
	goto l
o:
	J = c + 8549
	goto p
q:
	K = 1
	goto r
s:
	L = c + 107829
	goto t
u:
	S = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < T {
		d = S
		goto k
	}
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(U))) = T + 1
	d = U
	goto k
}
func Fn11696(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, b, v, S, g, w, o, x, p, y, T, U, q, z, r, A int32
	var h, V, W, X, Y, Z, B, s, t, C, aa, D, E, u, c, d int32
	var ab, ac, ad, ae, F, af, G, ag, i, H, I, ah, j, J, ai, K int32
	var aj, ak, e, k, al, am, an, l, L, N, n, O, P, Q, f int32
	var ao int64
	_, _ = X, an
	R = m.G0
	b = R - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	v = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	ao = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 89201
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 29282
	V = m.G16
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, h+107209, b)
	a = m.M
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < O {
		goto f
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = P
	if P != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	Q = m.G1
	Fn11651(m, Q+89160, 18, Q+3087)
	a = m.M
	f = 0
e:
	m.G0 = b + 80
	return f
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 89201
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 29282
	al = m.G16
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, k+107209, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	af = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < G {
		goto p
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = G + 1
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
	ah = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if j == 0 {
		f = ah
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	ai = m.G5
	if 1073741823 < J {
		f = ai
		goto e
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = K
	aj = m.G5
	if K != 0 {
		f = aj
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	ak = m.G5
	f = ak
	goto e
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
		e = s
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
	c = u
	d = b + 72 + u<<2
s:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if ab == 0 {
		e = c
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ac != 0 {
		goto t
	}
	e = c + 1
	goto a
k:
	Y = m.G1
	Z = Fn11691(m, l3, w, b+56, b+72, l2, g, Y+89201)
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
	U = Fn11691(m, l3, w, b+56, b+72, l2, g, T+89201)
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
	ad = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ad == 0 {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ae == 0 {
		goto o
	}
	F = c + 4
	if F != 2 {
		c = F
		d = d + 16
		goto s
	}
	goto b
	goto b
}
func Fn11697(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, b, v, S, g, w, o, x, p, y, T, U, q, z, r, A int32
	var h, V, W, X, Y, Z, B, s, t, C, aa, D, E, u, c, d int32
	var ab, ac, ad, ae, F, af, G, ag, i, H, I, ah, j, J, ai, K int32
	var aj, ak, e, k, al, am, an, l, L, N, n, O, P, Q, f int32
	var ao int64
	_, _ = X, an
	R = m.G0
	b = R - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	v = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	ao = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 93092
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 29282
	V = m.G16
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, h+107209, b)
	a = m.M
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < O {
		goto f
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = P
	if P != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	Q = m.G1
	Fn11651(m, Q+93051, 20, Q+3087)
	a = m.M
	f = 0
e:
	m.G0 = b + 80
	return f
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 93092
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 29282
	al = m.G16
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, k+107209, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	af = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < G {
		goto p
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = G + 1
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
	ah = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if j == 0 {
		f = ah
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	ai = m.G5
	if 1073741823 < J {
		f = ai
		goto e
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = K
	aj = m.G5
	if K != 0 {
		f = aj
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	ak = m.G5
	f = ak
	goto e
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
		e = s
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
	c = u
	d = b + 72 + u<<2
s:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if ab == 0 {
		e = c
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ac != 0 {
		goto t
	}
	e = c + 1
	goto a
k:
	Y = m.G1
	Z = Fn11691(m, l3, w, b+56, b+72, l2, g, Y+93092)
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
	U = Fn11691(m, l3, w, b+56, b+72, l2, g, T+93092)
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
	ad = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ad == 0 {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ae == 0 {
		goto o
	}
	F = c + 4
	if F != 2 {
		c = F
		d = d + 16
		goto s
	}
	goto b
	goto b
}
func Fn11704(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, b, v, S, g, w, o, x, p, y, T, U, q, z, r, A int32
	var h, V, W, X, Y, Z, B, s, t, C, aa, D, E, u, c, d int32
	var ab, ac, ad, ae, F, af, G, ag, i, H, I, ah, j, J, ai, K int32
	var aj, ak, e, k, al, am, an, l, L, N, n, O, P, Q, f int32
	var ao int64
	_, _ = X, an
	R = m.G0
	b = R - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	v = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	ao = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 56823
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 29282
	V = m.G16
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, h+107209, b)
	a = m.M
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < O {
		goto f
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = P
	if P != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	Q = m.G1
	Fn11651(m, Q+56787, 56, Q+3087)
	a = m.M
	f = 0
e:
	m.G0 = b + 80
	return f
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 56823
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 29282
	al = m.G16
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, k+107209, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	af = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < G {
		goto p
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = G + 1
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
	ah = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if j == 0 {
		f = ah
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	ai = m.G5
	if 1073741823 < J {
		f = ai
		goto e
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = K
	aj = m.G5
	if K != 0 {
		f = aj
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	ak = m.G5
	f = ak
	goto e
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
		e = s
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
	c = u
	d = b + 72 + u<<2
s:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if ab == 0 {
		e = c
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ac != 0 {
		goto t
	}
	e = c + 1
	goto a
k:
	Y = m.G1
	Z = Fn11691(m, l3, w, b+56, b+72, l2, g, Y+56823)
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
	U = Fn11691(m, l3, w, b+56, b+72, l2, g, T+56823)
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
	ad = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ad == 0 {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ae == 0 {
		goto o
	}
	F = c + 4
	if F != 2 {
		c = F
		d = d + 16
		goto s
	}
	goto b
	goto b
}
func Fn11705(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, b, v, S, g, w, o, x, p, y, T, U, q, z, r, A int32
	var h, V, W, X, Y, Z, B, s, t, C, aa, D, E, u, c, d int32
	var ab, ac, ad, ae, F, af, G, ag, i, H, I, ah, j, J, ai, K int32
	var aj, ak, e, k, al, am, an, l, L, N, n, O, P, Q, f int32
	var ao int64
	_, _ = X, an
	R = m.G0
	b = R - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	v = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	ao = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 82401
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 29282
	V = m.G16
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, h+107209, b)
	a = m.M
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < O {
		goto f
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = P
	if P != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	Q = m.G1
	Fn11651(m, Q+82365, 60, Q+3087)
	a = m.M
	f = 0
e:
	m.G0 = b + 80
	return f
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 82401
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 29282
	al = m.G16
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, k+107209, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	af = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < G {
		goto p
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = G + 1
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
	ah = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if j == 0 {
		f = ah
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	ai = m.G5
	if 1073741823 < J {
		f = ai
		goto e
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = K
	aj = m.G5
	if K != 0 {
		f = aj
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	ak = m.G5
	f = ak
	goto e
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
		e = s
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
	c = u
	d = b + 72 + u<<2
s:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if ab == 0 {
		e = c
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ac != 0 {
		goto t
	}
	e = c + 1
	goto a
k:
	Y = m.G1
	Z = Fn11691(m, l3, w, b+56, b+72, l2, g, Y+82401)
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
	U = Fn11691(m, l3, w, b+56, b+72, l2, g, T+82401)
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
	ad = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ad == 0 {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ae == 0 {
		goto o
	}
	F = c + 4
	if F != 2 {
		c = F
		d = d + 16
		goto s
	}
	goto b
	goto b
}
func Fn11796(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, P, b, Q, n, o, s, R, S, e, i, T, U, V, j, t int32
	var d, f, W, X, Y, k, Z, aa, ab, u, v, w, x, y, l, p int32
	var ac, ad, ae, z, A, af, ag, c, B, C, D, E, ah, ai, F, G int32
	var q, H, I, J, K, g, L, N, O, h int32
	var aj int64
	_, _ = V, ab
	r = 0
	P = m.G0
	b = P - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	Q = m.G1
	aj = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	if l3 == r {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 40406
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 107829
	Z = m.G16
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, k+107209, b)
	a = m.M
a:
	O = m.G1
	Fn11729(m, O+40370, 90, O+934)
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
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		h = g
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		h = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = g
	goto b
d:
	K = m.G1
	Fn11729(m, K+40370, 92, K+934)
	a = m.M
	g = 0
	goto h
m:
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < w {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = w + 1
n:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	x = b + 68
	y = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[141])))
	p = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[142])))
	if p != ac {
		goto o
	}
	z = 24
p:
	A = *(*int32)(unsafe.Add(a, uint32(l+z)))
	if A == 0 {
		goto i
	}
	af = m.T0[A].(func(*base.Module, int32, int32, int32, int32) int32)(m, l, x, -2147483646, 0)
	a = m.M
	c = af
q:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < B {
		goto j
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	if C != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if c == 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = D + 1
r:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	ah = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	F = m.Env.PyObject_VectorcallMethod(m, ai, b+64, int32(-2147483647), E)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto e
	}
	q = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
		I = q
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto e
	}
	I = H
s:
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
e:
	if F != 0 {
		g = F
		goto h
	}
	goto d
t:
	if e == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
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
	W = m.G1
	X = m.G6
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, Y, W+53309)
	a = m.M
	goto d
f:
	if l2 != 1 {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		d = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
	d = j
	goto c
g:
	R = m.G1
	S = Fn11769(m, l3, l1+l2<<2, b+64, b+60, l2, n, R+40406)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if S < 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 40406
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 107829
	T = m.G16
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, i+107209, b+32)
	a = m.M
	goto a
k:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < s {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = s + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	goto g
i:
	ag = m.Env.PyObject_VectorcallDict(m, l, x, int32(-2147483646), int32(0))
	a = m.M
	c = ag
	goto q
o:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(p)+85)))
	if ad&8 == 0 {
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)+28))
	z = ae
	goto p
}
func Fn12145(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, K, s, L, N, O, j, P, Q, R, t, S, T, U, V, u int32
	var W, g, k, X, v, l, w, x, y, z, h, A, n, o, p, Y int32
	var Z, q, B, aa, r, ab, ac, ad, C, ae, af, ag, ah, ai, aj, D int32
	var ak, al, am, E, an, F, ao, ap, aq, ar, as, G, at, au, av, aw int32
	var ax, ay, az, aA, i, H, I, aB, aC, c, J, b int32
	var aD, aE, d, e float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = m.G25
	if f != K {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = m.G25
	if s != L {
		goto j
	}
	aD = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aE = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	N = m.G26
	if base.F64_lt(aE, aD) == 0 {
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
	aC = m.G14
	c = aC
	goto e
g:
	aB = m.G26
	if I < 0 {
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
	aA = m.G14
	return aA
m:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	az = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = ay - az
	goto f
c:
	ax = m.Env.PyObject_RichCompare(m, l0, l1, int32(0))
	a = m.M
	b = ax
	goto b
i:
	V = m.G27
	if f != V {
		goto n
	}
	if l0 == l1 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = m.G27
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
	O = m.G27
	if s != O {
		goto c
	}
	d = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(j) {
		goto s
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = m.G26
	if base.F64_lt(d, base.F64_convert_i32_s(P*(1-j&3))) == 0 {
		goto a
	}
	b = Q
	goto b
s:
	if uint64(base.I64_reinterpret_f64(d)<<1) < 18437736874454810624 {
		goto t
	}
	R = m.G26
	if base.F64_lt(d, float64(0)) == 0 {
		goto a
	}
	b = R
	goto b
t:
	t = j & 3
	if base.F64_ge(d, float64(0)) == 0 {
		goto u
	}
	if 1 < uint32(t) {
		goto a
	}
	S = m.G26
	if base.F64_lt(d, float64(1.073741824e+09)) != 0 {
		b = S
		goto b
	}
v:
	U = m.Env.PyObject_RichCompare(m, l0, l1, int32(0))
	a = m.M
	return U
u:
	T = m.G26
	if t == 0 {
		b = T
		goto b
	}
	if base.F64_gt(d, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto v
n:
	ah = m.G33
	if f != ah {
		goto w
	}
	if l0 == l1 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = m.G33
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
	aa = m.G25
	if u != aa {
		goto c
	}
	e = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(r) {
		goto x
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ac = m.G26
	if base.F64_gt(e, base.F64_convert_i32_s(ab*(1-r&3))) != 0 {
		b = ac
		goto b
	}
	goto a
p:
	X = m.G26
	v = 3
	l = g & v
	w = k & v
	if uint32(w) < uint32(l) {
		c = X
		goto e
	}
	if uint32(l) < uint32(w) {
		goto d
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
	ad = m.G26
	if base.F64_gt(e, float64(0)) == 0 {
		goto a
	}
	b = ad
	goto b
y:
	C = r & 3
	if base.F64_ge(e, float64(0)) == 0 {
		goto z
	}
	ae = m.G26
	if 1 < uint32(C) {
		b = ae
		goto b
	}
	if base.F64_lt(e, float64(1.073741824e+09)) != 0 {
		goto a
	}
A:
	ag = m.Env.PyObject_RichCompare(m, l0, l1, int32(0))
	a = m.M
	return ag
z:
	if C == 0 {
		goto a
	}
	af = m.G26
	if base.F64_gt(e, float64(-1.073741824e+09)) != 0 {
		b = af
		goto b
	}
	goto A
w:
	an = m.G42
	if f != an {
		goto B
	}
	if l0 == l1 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = m.G42
	if F != ao {
		goto C
	}
	ap = Fn12146(m, l0, l1)
	a = m.M
	return ap
h:
	al = m.G14
	am = m.G26
	if D < 0 {
		goto D
	}
	E = al
E:
	return E
D:
	E = am
	goto E
B:
	as = m.G38
	if f != as {
		goto c
	}
	if l0 == l1 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = m.G38
	if G != at {
		goto F
	}
	au = Fn12148(m, l0, l1)
	a = m.M
	return au
C:
	aq = m.G38
	if F != aq {
		goto c
	}
	ar = Fn12147(m, l0, l1)
	a = m.M
	return ar
F:
	av = m.G42
	if G != av {
		goto c
	}
	aw = Fn12149(m, l0, l1)
	a = m.M
	return aw
k:
	H = 0 - i
	goto l
}
func Fn12542(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	D = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[144])))
	if D < 1 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if al != 60 {
		goto d
	}
	E = m.G1
	F = D + -1
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[144]))) = F
	c = *(*int32)(unsafe.Add(a, uint32(E+1036132+F<<2)+472))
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
	Z = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[144])))
	if Z < 1 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aA != 60 {
		goto g
	}
	aa = m.G1
	ab = Z + -1
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[144]))) = ab
	d = *(*int32)(unsafe.Add(a, uint32(aa+1036132+ab<<2)+472))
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
