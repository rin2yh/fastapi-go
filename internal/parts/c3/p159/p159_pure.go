//go:build !arm64 && !amd64

package p159

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p158"
	"unsafe"
)

func Fn351(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var i, y, b, z, A, p, e, q, l, B, j, C, D, k, r, n int32
	var E, f, s, c, d, t, F, o, G, H, I, u, v, J, K, g int32
	var w, x, L, N, O, h int32
	i = 0
	y = m.G0
	b = y - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if l5 == i {
		c = l0
		d = i
		goto c
	}
	if l0 == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = *(*int32)(unsafe.Add(a, uint32(z)+84))
	if -1 < A {
		c = l0
		d = i
		goto c
	}
e:
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p < 1 {
		n = l0
		goto f
	}
	e = l0
	q = p
	l = l2 + 16
g:
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	j = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if e != 0 {
		goto h
	}
	k = j
d:
	r = q + -1
	if r != 0 {
		e = k
		q = r
		l = l + 4
		goto g
	}
	n = k
f:
	E = m.G8
	if n != 0 {
		goto i
	}
	f = E
j:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = s + 1
k:
	c = f
	d = f
c:
	t = b | 4
	if l4 != 0 {
		goto b
	}
	F = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[0])))
	if o != G {
		goto l
	}
	u = 24
m:
	v = *(*int32)(unsafe.Add(a, uint32(c+u)))
	if v == 0 {
		goto b
	}
	J = m.T0[v].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, t, -2147483645, 0)
	a = m.M
	g = J
n:
	if d == 0 {
		h = g
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < w {
		h = g
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x != 0 {
		h = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = g
a:
	m.G0 = b + 16
	return h
o:
	L = m.G1
	N = m.G15
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	m.Env.PyErr_SetString(m, O, L+19336)
	a = m.M
	h = 0
	goto a
h:
	C = m.Env.PyType_IsSubtype(m, e, j)
	a = m.M
	if C != 0 {
		k = e
		goto d
	}
	D = m.Env.PyType_IsSubtype(m, j, e)
	a = m.M
	if D == 0 {
		goto o
	}
	k = j
	goto d
i:
	f = n
	goto j
b:
	K = m.Env.PyObject_VectorcallDict(m, c, t, int32(-2147483645), l4)
	a = m.M
	g = K
	goto n
l:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(o)+85)))
	if H&8 == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(o)+28))
	u = I
	goto m
}
func Fn490(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var u, b, v, w, l, f, g, d, e, n, o, h, i, x, p, q int32
	var y, j, r, k, s, z, A, B, t, C, D, E, F, G, H, c int32
	_ = F
	u = m.G0
	b = u - 16
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+87)))
	if w&4 == 0 {
		goto c
	}
	l = l5 << 2
	f = l2 + l
	g = 0
d:
	d = g << 2
	e = *(*int32)(unsafe.Add(a, uint32(l0+16+d)))
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if n == 0 {
		goto e
	}
	o = n
	h = f + 4
	i = l4 + l
f:
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if x == e {
		goto g
	}
	p = 4
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	if q != 0 {
		o = q
		h = h + p
		i = i + p
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	y = Fn492(m, e, l2, f, b+12, l7)
	a = m.M
	switch y + 1 {
	case 0:
		goto h
	default:
	case 2:
		goto i
	}
	if l3 == 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	B = m.Env.PyDict_SetItem(m, l3, e, A)
	a = m.M
	if B == 0 {
		goto a
	}
h:
	c = -1
b:
	m.G0 = b + 16
	return c
c:
	if l3 == 0 {
		goto k
	}
	G = Fn493(m, l0, l2, l3, l4, l5, l7)
	a = m.M
	c = G
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	C = m.G1
	D = m.G15
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = m.Env.PyErr_Format(m, E, C+102900, b)
	a = m.M
	c = -1
	goto b
m:
	c = 0
	goto b
a:
	t = g + 1
	if t != l6 {
		g = t
		goto d
	}
	goto m
j:
	if l8 == 0 {
		goto l
	}
	goto a
i:
	k = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < s {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = s + 1
n:
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l4+z<<2))) = k
	goto a
g:
	j = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < r {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = r + 1
o:
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	goto a
k:
	H = Fn494(m, l0, l2, l4, l5, l6, l7, l8)
	a = m.M
	c = H
	goto b
}
func Fn530(m *base.Module) {
	a := m.M
	var R, d, w, x, S, b, T, c, U, V, W, X, y, Y, z, j int32
	var A, k, l, B, C, n, D, Z, g, E, o, p, F, aa, G, q int32
	var e, ab, ac, ad, i, r, H, s, I, ae, J, t, K, af, L, h int32
	var u, ag, v, ah, ai, N, aj, ak, f, O, al, am, P, Q int32
	R = m.G0
	d = R - 16
	m.G0 = d
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(w)+88))
	if x != 0 {
		goto i
	}
	b = 0
j:
	T = m.G30
	c = *(*int32)(unsafe.Add(a, uint32(T)))
	if b == c {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+84))
	if -1 < V {
		goto e
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(X)+84))
	if -1 < y {
		goto f
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if Y&64 == 0 {
		goto f
	}
	z = 1
	if b == c {
		g = z
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if j == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= A {
		goto m
	}
	E = 0
n:
	v = E
g:
	if v == 0 {
		goto d
	}
k:
	Fn531(m, w, d+12, d+8, d+4)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn325(m, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn325(m, ai)
	a = m.M
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 38916
	aj = m.G6
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = m.Env.PyObject_CallFunction(m, ak, N+21592, d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f != 0 {
		goto o
	}
	Fn325(m, O)
	a = m.M
d:
	m.G0 = d + 16
	return
i:
	S = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b = S
	goto j
e:
	ag = m.Env.PyErr_GivenExceptionMatches(m, b, c)
	a = m.M
	v = ag
	goto g
f:
	if y&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 <= o {
		goto p
	}
	u = 0
h:
	v = u
	goto g
a:
	E = g
	goto n
l:
	n = b
q:
	if n == 0 {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if D != c {
		n = D
		goto q
	}
	g = z
	goto a
m:
	k = j + 16
	l = A + -1
s:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	C = base.B2i32(B == c)
	if B == c {
		g = C
		goto a
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto s
	}
	g = C
	goto a
r:
	Z = m.G20
	g = base.B2i32(c == Z)
	goto a
p:
	p = c + 16
	F = o
t:
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if b == aa {
		goto u
	}
	G = F + -1
	if G != 0 {
		p = p + 4
		F = G
		goto t
	}
	q = 0
v:
	e = *(*int32)(unsafe.Add(a, uint32(c+16+q<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+84))
	if -1 < ac {
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if ad&64 == 0 {
		goto b
	}
	i = 1
	if b == e {
		h = i
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if r == 0 {
		goto w
	}
	H = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if H < 1 {
		goto b
	}
	s = r + 16
	I = H
x:
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if ae == e {
		h = i
		goto c
	}
	J = I + -1
	if J == 0 {
		goto b
	}
	s = s + 4
	I = J
	goto x
u:
	u = 1
	goto h
c:
	u = h
	goto h
y:
	h = 0
	goto c
b:
	L = q + 1
	if L != o {
		q = L
		goto v
	}
	goto y
w:
	t = b
z:
	if t == 0 {
		goto A
	}
	K = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if K != e {
		t = K
		goto z
	}
	h = i
	goto c
A:
	af = m.G20
	if e == af {
		h = i
		goto c
	}
	goto b
o:
	m.Env.PyException_SetCause(m, f, O)
	a = m.M
	al = m.G6
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetObject(m, am, f)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto d
}
func Fn760(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var u, b, v, w, l, f, g, d, e, n, o, h, i, x, p, q int32
	var y, j, r, k, s, z, A, B, t, C, D, E, F, G, H, c int32
	_ = F
	u = m.G0
	b = u - 16
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+87)))
	if w&4 == 0 {
		goto c
	}
	l = l5 << 2
	f = l2 + l
	g = 0
d:
	d = g << 2
	e = *(*int32)(unsafe.Add(a, uint32(l0+16+d)))
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if n == 0 {
		goto e
	}
	o = n
	h = f + 4
	i = l4 + l
f:
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if x == e {
		goto g
	}
	p = 4
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	if q != 0 {
		o = q
		h = h + p
		i = i + p
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	y = Fn761(m, e, l2, f, b+12, l7)
	a = m.M
	switch y + 1 {
	case 0:
		goto h
	default:
	case 2:
		goto i
	}
	if l3 == 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	B = m.Env.PyDict_SetItem(m, l3, e, A)
	a = m.M
	if B == 0 {
		goto a
	}
h:
	c = -1
b:
	m.G0 = b + 16
	return c
c:
	if l3 == 0 {
		goto k
	}
	G = Fn762(m, l0, l2, l3, l4, l5, l7)
	a = m.M
	c = G
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	C = m.G1
	D = m.G15
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = m.Env.PyErr_Format(m, E, C+102900, b)
	a = m.M
	c = -1
	goto b
m:
	c = 0
	goto b
a:
	t = g + 1
	if t != l6 {
		g = t
		goto d
	}
	goto m
j:
	if l8 == 0 {
		goto l
	}
	goto a
i:
	k = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < s {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = s + 1
n:
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l4+z<<2))) = k
	goto a
g:
	j = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < r {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = r + 1
o:
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	goto a
k:
	H = Fn763(m, l0, l2, l4, l5, l6, l7, l8)
	a = m.M
	c = H
	goto b
}
func Fn954(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var q, c, r, s, t, d, u, i, h, v, w, x, j, k, y, z int32
	var f, l, n, A, B, b, g, C, D, E, F, G, H, I, J, K int32
	var o, p, e int32
	_ = t
	q = m.G0
	c = q - 16
	m.G0 = c
	if l0 == 0 {
		goto d
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[3])))
	t = m.Env.PyObject_GetOptionalAttr(m, l0, s, c+4)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	u = m.G1
	i = c + 8
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[4])))
	if h != v {
		goto g
	}
	j = 24
h:
	k = *(*int32)(unsafe.Add(a, uint32(d+j)))
	if k == 0 {
		goto e
	}
	y = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, i, -2147483646, 0)
	a = m.M
	f = y
i:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		b = f
		goto b
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		b = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = f
b:
	if b != 0 {
		goto j
	}
	e = 0
a:
	m.G0 = c + 16
	return e
d:
	B = m.Env.PyDict_New(m)
	a = m.M
	b = B
	goto b
f:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A == 0 {
		goto d
	}
	e = 0
	goto a
e:
	z = m.Env.PyObject_VectorcallDict(m, d, i, int32(-2147483646), int32(0))
	a = m.M
	f = z
	goto i
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h)+85)))
	if w&8 == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+28))
	j = x
	goto h
j:
	g = 0
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[1])))
	E = m.Env.PyObject_SetItem(m, b, D, l4)
	a = m.M
	if E < g {
		goto c
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[2])))
	H = m.Env.PyObject_SetItem(m, b, G, l3)
	a = m.M
	if H < 0 {
		goto c
	}
	if l5 != 0 {
		goto k
	}
	e = b
	goto a
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		e = g
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		e = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	e = g
	goto a
k:
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[5])))
	K = m.Env.PyObject_SetItem(m, b, J, l5)
	a = m.M
	if K <= -1 {
		goto c
	}
	e = b
	goto a
}
func Fn1162(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, g, k, C, l, n, c, D, E, o, p, q, r, b, s, t int32
	var F, d, G, H, I, J, K, h, u, v, e, w, x, y, z, A int32
	var B, f int32
	var i int64
	_ = D
	j = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[6])))
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[7])))
	if k < 1 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if C != 32 {
		goto c
	}
	l = m.G1
	n = k + -1
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[7]))) = n
	c = *(*int32)(unsafe.Add(a, uint32(l+866948+n<<2)+2464))
	i = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(c))) = i
	D = m.Env.PyObject_Init(m, c, g)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	b = c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < s {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = s + 1
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < t {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = t + 1
g:
	F = m.G2
	d = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[8])))
	H = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[9])))
	I = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[10])))
	J = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[11])))
	K = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[12])))
	h = Fn1149(m, G, F+415, H, b, I, J, K)
	a = m.M
	if h == 0 {
		e = b
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < u {
		f = h
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	if v == 0 {
		A = h
		B = b
		goto d
	}
	f = h
a:
	return f
d:
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	f = A
	goto a
b:
	w = m.G1
	Fn956(m, w+24910, 1082, w+2608)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		f = 0
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	z = 0
	if y != 0 {
		f = z
		goto a
	}
	A = z
	B = e
	goto d
c:
	E = *(*int32)(unsafe.Add(a, uint32(g)+152))
	o = m.T0[E].(func(*base.Module, int32, int32) int32)(m, g, 0)
	a = m.M
	if o != 0 {
		b = o
		goto e
	}
	p = m.G5
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < q {
		e = p
		goto b
	}
	r = m.G5
	*(*int32)(unsafe.Add(a, uint32(r))) = q + 1
	e = r
	goto b
}
func Fn1163(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, g, k, C, l, n, c, D, E, o, p, q, r, b, s, t int32
	var F, d, G, H, I, J, K, h, u, v, e, w, x, y, z, A int32
	var B, f int32
	var i int64
	_ = D
	j = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[13])))
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[14])))
	if k < 1 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if C != 32 {
		goto c
	}
	l = m.G1
	n = k + -1
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[14]))) = n
	c = *(*int32)(unsafe.Add(a, uint32(l+866948+n<<2)+2500))
	i = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(c))) = i
	D = m.Env.PyObject_Init(m, c, g)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	b = c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < s {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = s + 1
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < t {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = t + 1
g:
	F = m.G2
	d = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[8])))
	H = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[15])))
	I = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[10])))
	J = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[11])))
	K = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[12])))
	h = Fn1149(m, G, F+416, H, b, I, J, K)
	a = m.M
	if h == 0 {
		e = b
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < u {
		f = h
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	if v == 0 {
		A = h
		B = b
		goto d
	}
	f = h
a:
	return f
d:
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	f = A
	goto a
b:
	w = m.G1
	Fn956(m, w+24910, 1132, w+2608)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		f = 0
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	z = 0
	if y != 0 {
		f = z
		goto a
	}
	A = z
	B = e
	goto d
c:
	E = *(*int32)(unsafe.Add(a, uint32(g)+152))
	o = m.T0[E].(func(*base.Module, int32, int32) int32)(m, g, 0)
	a = m.M
	if o != 0 {
		b = o
		goto e
	}
	p = m.G5
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < q {
		e = p
		goto b
	}
	r = m.G5
	*(*int32)(unsafe.Add(a, uint32(r))) = q + 1
	e = r
	goto b
}
func Fn1165(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, g, k, C, l, n, c, D, E, o, p, q, r, b, s, t int32
	var F, d, G, H, I, J, K, h, u, v, e, w, x, y, z, A int32
	var B, f int32
	var i int64
	_ = D
	j = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[16])))
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[17])))
	if k < 1 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if C != 32 {
		goto c
	}
	l = m.G1
	n = k + -1
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[17]))) = n
	c = *(*int32)(unsafe.Add(a, uint32(l+866948+n<<2)+2536))
	i = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(c))) = i
	D = m.Env.PyObject_Init(m, c, g)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	b = c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < s {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = s + 1
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < t {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = t + 1
g:
	F = m.G2
	d = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[8])))
	H = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[18])))
	I = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[10])))
	J = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[11])))
	K = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[12])))
	h = Fn1149(m, G, F+417, H, b, I, J, K)
	a = m.M
	if h == 0 {
		e = b
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < u {
		f = h
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	if v == 0 {
		A = h
		B = b
		goto d
	}
	f = h
a:
	return f
d:
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	f = A
	goto a
b:
	w = m.G1
	Fn956(m, w+24910, 1139, w+2608)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		f = 0
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	z = 0
	if y != 0 {
		f = z
		goto a
	}
	A = z
	B = e
	goto d
c:
	E = *(*int32)(unsafe.Add(a, uint32(g)+152))
	o = m.T0[E].(func(*base.Module, int32, int32) int32)(m, g, 0)
	a = m.M
	if o != 0 {
		b = o
		goto e
	}
	p = m.G5
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < q {
		e = p
		goto b
	}
	r = m.G5
	*(*int32)(unsafe.Add(a, uint32(r))) = q + 1
	e = r
	goto b
}
func Fn1247(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var u, b, v, w, l, f, g, d, e, n, o, h, i, x, p, q int32
	var y, j, r, k, s, z, A, B, t, C, D, E, F, G, H, c int32
	_ = F
	u = m.G0
	b = u - 16
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+87)))
	if w&4 == 0 {
		goto c
	}
	l = l5 << 2
	f = l2 + l
	g = 0
d:
	d = g << 2
	e = *(*int32)(unsafe.Add(a, uint32(l0+16+d)))
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if n == 0 {
		goto e
	}
	o = n
	h = f + 4
	i = l4 + l
f:
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if x == e {
		goto g
	}
	p = 4
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	if q != 0 {
		o = q
		h = h + p
		i = i + p
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	y = Fn1248(m, e, l2, f, b+12, l7)
	a = m.M
	switch y + 1 {
	case 0:
		goto h
	default:
	case 2:
		goto i
	}
	if l3 == 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	B = m.Env.PyDict_SetItem(m, l3, e, A)
	a = m.M
	if B == 0 {
		goto a
	}
h:
	c = -1
b:
	m.G0 = b + 16
	return c
c:
	if l3 == 0 {
		goto k
	}
	G = Fn1249(m, l0, l2, l3, l4, l5, l7)
	a = m.M
	c = G
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	C = m.G1
	D = m.G15
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = m.Env.PyErr_Format(m, E, C+102900, b)
	a = m.M
	c = -1
	goto b
m:
	c = 0
	goto b
a:
	t = g + 1
	if t != l6 {
		g = t
		goto d
	}
	goto m
j:
	if l8 == 0 {
		goto l
	}
	goto a
i:
	k = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < s {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = s + 1
n:
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l4+z<<2))) = k
	goto a
g:
	j = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < r {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = r + 1
o:
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	goto a
k:
	H = Fn1250(m, l0, l2, l4, l5, l6, l7, l8)
	a = m.M
	c = H
	goto b
}
func Fn1302(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var q, c, r, s, t, d, i, u, h, v, w, x, j, k, y, z int32
	var f, l, n, A, B, b, g, C, D, E, F, G, H, I, J, K int32
	var o, p, e int32
	_ = t
	q = m.G0
	c = q - 16
	m.G0 = c
	if l0 == 0 {
		goto e
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[21])))
	t = m.Env.PyObject_GetOptionalAttr(m, l0, s, c+4)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	i = c + 8
	if l4 != 0 {
		goto b
	}
	u = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[22])))
	if h != v {
		goto g
	}
	j = 24
h:
	k = *(*int32)(unsafe.Add(a, uint32(d+j)))
	if k == 0 {
		goto b
	}
	y = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, i, -2147483646, 0)
	a = m.M
	f = y
i:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		b = f
		goto c
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		b = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = f
c:
	if b != 0 {
		goto j
	}
	e = 0
a:
	m.G0 = c + 16
	return e
e:
	B = m.Env.PyDict_New(m)
	a = m.M
	b = B
	goto c
f:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A == 0 {
		goto e
	}
	e = 0
	goto a
b:
	z = m.Env.PyObject_VectorcallDict(m, d, i, int32(-2147483646), l4)
	a = m.M
	f = z
	goto i
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h)+85)))
	if w&8 == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+28))
	j = x
	goto h
j:
	g = 0
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[19])))
	E = m.Env.PyObject_SetItem(m, b, D, l5)
	a = m.M
	if E < g {
		goto d
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[20])))
	H = m.Env.PyObject_SetItem(m, b, G, l3)
	a = m.M
	if H < 0 {
		goto d
	}
	if l6 != 0 {
		goto k
	}
	e = b
	goto a
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		e = g
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		e = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	e = g
	goto a
k:
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[23])))
	K = m.Env.PyObject_SetItem(m, b, J, l6)
	a = m.M
	if K <= -1 {
		goto d
	}
	e = b
	goto a
}
func Fn1304(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var i, y, b, z, A, p, e, q, l, B, j, C, D, k, r, n int32
	var E, f, s, c, d, t, F, o, G, H, I, u, v, J, K, g int32
	var w, x, L, N, O, h int32
	i = 0
	y = m.G0
	b = y - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if l5 == i {
		c = l0
		d = i
		goto c
	}
	if l0 == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = *(*int32)(unsafe.Add(a, uint32(z)+84))
	if -1 < A {
		c = l0
		d = i
		goto c
	}
e:
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p < 1 {
		n = l0
		goto f
	}
	e = l0
	q = p
	l = l2 + 16
g:
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	j = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if e != 0 {
		goto h
	}
	k = j
d:
	r = q + -1
	if r != 0 {
		e = k
		q = r
		l = l + 4
		goto g
	}
	n = k
f:
	E = m.G8
	if n != 0 {
		goto i
	}
	f = E
j:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = s + 1
k:
	c = f
	d = f
c:
	t = b | 4
	if l4 != 0 {
		goto b
	}
	F = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[22])))
	if o != G {
		goto l
	}
	u = 24
m:
	v = *(*int32)(unsafe.Add(a, uint32(c+u)))
	if v == 0 {
		goto b
	}
	J = m.T0[v].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, t, -2147483645, 0)
	a = m.M
	g = J
n:
	if d == 0 {
		h = g
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < w {
		h = g
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x != 0 {
		h = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = g
a:
	m.G0 = b + 16
	return h
o:
	L = m.G1
	N = m.G15
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	m.Env.PyErr_SetString(m, O, L+19336)
	a = m.M
	h = 0
	goto a
h:
	C = m.Env.PyType_IsSubtype(m, e, j)
	a = m.M
	if C != 0 {
		k = e
		goto d
	}
	D = m.Env.PyType_IsSubtype(m, j, e)
	a = m.M
	if D == 0 {
		goto o
	}
	k = j
	goto d
i:
	f = n
	goto j
b:
	K = m.Env.PyObject_VectorcallDict(m, c, t, int32(-2147483645), l4)
	a = m.M
	g = K
	goto n
l:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(o)+85)))
	if H&8 == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(o)+28))
	u = I
	goto m
}
func Fn1671(m *base.Module, l0 int32) float64 {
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
	v = m.G11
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
	P = Fn1665(m, l0, x, y)
	a = m.M
	b = P
a:
	m.G0 = c + 16
	return b
e:
	z = m.G10
	if f != z {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	R = Fn1665(m, l0, l0+16, A)
	a = m.M
	b = R
	goto a
f:
	Q = Fn1666(m, l0)
	a = m.M
	b = Q
	goto a
g:
	B = m.G26
	if f == B {
		C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		S = Fn1665(m, l0, C, D)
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
	E = m.G22
	if k == E {
		e = d
		goto b
	}
	F = m.G22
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
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, J+102355, c)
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
	O = m.G22
	p = Fn1298(m, O, c+12, -2147483647, o)
	a = m.M
	if p != 0 {
		e = p
		goto b
	}
	b = float64(-1)
	goto a
}
func Fn1899(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var q, c, r, s, t, d, u, i, h, v, w, x, j, k, y, z int32
	var f, l, n, A, B, b, g, C, D, E, F, G, H, I, J, K int32
	var o, p, e int32
	_ = t
	q = m.G0
	c = q - 16
	m.G0 = c
	if l0 == 0 {
		goto d
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[26])))
	t = m.Env.PyObject_GetOptionalAttr(m, l0, s, c+4)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	u = m.G1
	i = c + 8
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[27])))
	if h != v {
		goto g
	}
	j = 24
h:
	k = *(*int32)(unsafe.Add(a, uint32(d+j)))
	if k == 0 {
		goto e
	}
	y = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, i, -2147483646, 0)
	a = m.M
	f = y
i:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		b = f
		goto b
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		b = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = f
b:
	if b != 0 {
		goto j
	}
	e = 0
a:
	m.G0 = c + 16
	return e
d:
	B = m.Env.PyDict_New(m)
	a = m.M
	b = B
	goto b
f:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A == 0 {
		goto d
	}
	e = 0
	goto a
e:
	z = m.Env.PyObject_VectorcallDict(m, d, i, int32(-2147483646), int32(0))
	a = m.M
	f = z
	goto i
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h)+85)))
	if w&8 == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+28))
	j = x
	goto h
j:
	g = 0
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[24])))
	E = m.Env.PyObject_SetItem(m, b, D, l4)
	a = m.M
	if E < g {
		goto c
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[25])))
	H = m.Env.PyObject_SetItem(m, b, G, l3)
	a = m.M
	if H < 0 {
		goto c
	}
	if l5 != 0 {
		goto k
	}
	e = b
	goto a
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		e = g
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		e = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	e = g
	goto a
k:
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[28])))
	K = m.Env.PyObject_SetItem(m, b, J, l5)
	a = m.M
	if K <= -1 {
		goto c
	}
	e = b
	goto a
}
func Fn1999(m *base.Module, l0 int32) {
	a := m.M
	var u, v, w, x, y, z, A, b, h, i, c, j, k, d, l, n int32
	var e, o, p, f, q, r, B, s, g, C, t, D int32
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+196))
	if v == 0 {
		goto a
	}
	w = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if w != 0 {
		goto a
	}
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+24))
	if z != x+988 {
		goto a
	}
	A = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if A != 0 {
		goto g
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto b
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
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
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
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
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		goto d
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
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
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		goto e
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if f == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < q {
		goto f
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	if r != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	B = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[29])))
	if 7 < g {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if C != 44 {
		goto h
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[29]))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(t+876036+g<<2+2976))) = l0
	return
g:
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(s)+160))
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto g
}
func Fn2040(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var u, b, v, w, l, f, g, d, e, n, o, h, i, x, p, q int32
	var y, j, r, k, s, z, A, B, t, C, D, E, F, G, H, c int32
	_ = F
	u = m.G0
	b = u - 16
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+87)))
	if w&4 == 0 {
		goto c
	}
	l = l5 << 2
	f = l2 + l
	g = 0
d:
	d = g << 2
	e = *(*int32)(unsafe.Add(a, uint32(l0+16+d)))
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if n == 0 {
		goto e
	}
	o = n
	h = f + 4
	i = l4 + l
f:
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if x == e {
		goto g
	}
	p = 4
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	if q != 0 {
		o = q
		h = h + p
		i = i + p
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	y = Fn2049(m, e, l2, f, b+12, l7)
	a = m.M
	switch y + 1 {
	case 0:
		goto h
	default:
	case 2:
		goto i
	}
	if l3 == 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	B = m.Env.PyDict_SetItem(m, l3, e, A)
	a = m.M
	if B == 0 {
		goto a
	}
h:
	c = -1
b:
	m.G0 = b + 16
	return c
c:
	if l3 == 0 {
		goto k
	}
	G = Fn2050(m, l0, l2, l3, l4, l5, l7)
	a = m.M
	c = G
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	C = m.G1
	D = m.G15
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = m.Env.PyErr_Format(m, E, C+102900, b)
	a = m.M
	c = -1
	goto b
m:
	c = 0
	goto b
a:
	t = g + 1
	if t != l6 {
		g = t
		goto d
	}
	goto m
j:
	if l8 == 0 {
		goto l
	}
	goto a
i:
	k = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < s {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = s + 1
n:
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l4+z<<2))) = k
	goto a
g:
	j = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < r {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = r + 1
o:
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	goto a
k:
	H = Fn2051(m, l0, l2, l4, l5, l6, l7, l8)
	a = m.M
	c = H
	goto b
}
func Fn2262(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	d = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	if d != 0 {
		b = d
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto c
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	if f != 0 {
		b = f
		goto a
	}
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g == 0 {
		goto d
	}
	h = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, g, l2)
	a = m.M
	if h != 0 {
		b = h
		goto a
	}
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i == 0 {
		goto e
	}
	j = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, i, l2)
	a = m.M
	if j != 0 {
		b = j
		goto a
	}
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if k == 0 {
		goto f
	}
	l = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, k, l2)
	a = m.M
	if l != 0 {
		b = l
		goto a
	}
f:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n == 0 {
		goto g
	}
	o = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, n, l2)
	a = m.M
	if o != 0 {
		b = o
		goto a
	}
g:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if p == 0 {
		goto h
	}
	q = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, p, l2)
	a = m.M
	if q != 0 {
		b = q
		goto a
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if r == 0 {
		goto i
	}
	s = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, r, l2)
	a = m.M
	if s != 0 {
		b = s
		goto a
	}
i:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if t == 0 {
		goto j
	}
	u = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, t, l2)
	a = m.M
	if u != 0 {
		b = u
		goto a
	}
j:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if v == 0 {
		goto k
	}
	w = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, v, l2)
	a = m.M
	if w != 0 {
		b = w
		goto a
	}
k:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if x == 0 {
		goto l
	}
	y = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, x, l2)
	a = m.M
	if y != 0 {
		b = y
		goto a
	}
l:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if z == 0 {
		goto m
	}
	A = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, z, l2)
	a = m.M
	if A != 0 {
		b = A
		goto a
	}
m:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if B == 0 {
		goto n
	}
	C = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, B, l2)
	a = m.M
	if C != 0 {
		b = C
		goto a
	}
n:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if D == 0 {
		goto o
	}
	E = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, D, l2)
	a = m.M
	if E != 0 {
		b = E
		goto a
	}
o:
	b = 0
a:
	return b
}
func Fn2328(m *base.Module, l0 int32) float64 {
	a := m.M
	var t, c, f, u, v, w, x, y, z, A, B, C, i, j, d, k int32
	var D, E, F, G, H, I, J, K, L, l, n, N, o, e, p, q int32
	var r int32
	var O, P, Q, R, g, h, s, b float64
	_ = L
	t = m.G0
	c = t - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = m.G11
	if f != u {
		goto e
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if v&64 == 0 {
		goto f
	}
	w = m.Env.PyUnicode_AsUTF8AndSize(m, l0, c+8)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	O = Fn2320(m, l0, w, x)
	a = m.M
	b = O
a:
	m.G0 = c + 16
	return b
e:
	y = m.G10
	if f != y {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Q = Fn2320(m, l0, l0+16, z)
	a = m.M
	b = Q
	goto a
f:
	P = Fn2321(m, l0)
	a = m.M
	b = P
	goto a
g:
	A = m.G26
	if f == A {
		B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		R = Fn2320(m, l0, B, C)
		a = m.M
		b = R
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
	D = m.G22
	if k == D {
		e = d
		goto b
	}
	E = m.G22
	F = m.Env.PyType_IsSubtype(m, k, E)
	a = m.M
	if F != 0 {
		e = d
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	I = m.G1
	J = m.G15
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = m.Env.PyErr_Format(m, K, I+102355, c)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		b = g
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n == 0 {
		r = d
		s = g
		goto d
	}
	b = g
	goto a
d:
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	b = s
	goto a
b:
	h = *(*float64)(unsafe.Add(a, uint32(e)+8))
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < p {
		b = h
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q != 0 {
		b = h
		goto a
	}
	r = e
	s = h
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	N = m.G22
	o = Fn2169(m, N, c+12, -2147483647)
	a = m.M
	if o != 0 {
		e = o
		goto b
	}
	b = float64(-1)
	goto a
}
func Fn2634(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var q, c, r, s, t, d, u, i, h, v, w, x, j, k, y, z int32
	var f, l, n, A, B, b, g, C, D, E, F, G, H, I, J, K int32
	var o, p, e int32
	_ = t
	q = m.G0
	c = q - 16
	m.G0 = c
	if l0 == 0 {
		goto d
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[32])))
	t = m.Env.PyObject_GetOptionalAttr(m, l0, s, c+4)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	u = m.G1
	i = c + 8
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[33])))
	if h != v {
		goto g
	}
	j = 24
h:
	k = *(*int32)(unsafe.Add(a, uint32(d+j)))
	if k == 0 {
		goto e
	}
	y = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, i, -2147483646, 0)
	a = m.M
	f = y
i:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		b = f
		goto b
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		b = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = f
b:
	if b != 0 {
		goto j
	}
	e = 0
a:
	m.G0 = c + 16
	return e
d:
	B = m.Env.PyDict_New(m)
	a = m.M
	b = B
	goto b
f:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A == 0 {
		goto d
	}
	e = 0
	goto a
e:
	z = m.Env.PyObject_VectorcallDict(m, d, i, int32(-2147483646), int32(0))
	a = m.M
	f = z
	goto i
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h)+85)))
	if w&8 == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+28))
	j = x
	goto h
j:
	g = 0
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[30])))
	E = m.Env.PyObject_SetItem(m, b, D, l4)
	a = m.M
	if E < g {
		goto c
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[31])))
	H = m.Env.PyObject_SetItem(m, b, G, l3)
	a = m.M
	if H < 0 {
		goto c
	}
	if l5 != 0 {
		goto k
	}
	e = b
	goto a
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		e = g
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		e = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	e = g
	goto a
k:
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[34])))
	K = m.Env.PyObject_SetItem(m, b, J, l5)
	a = m.M
	if K <= -1 {
		goto c
	}
	e = b
	goto a
}
func Fn2736(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var q, c, r, s, t, d, i, u, h, v, w, x, j, k, y, z int32
	var f, l, n, A, B, b, g, C, D, E, F, G, H, I, J, K int32
	var o, p, e int32
	_ = t
	q = m.G0
	c = q - 16
	m.G0 = c
	if l0 == 0 {
		goto e
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[37])))
	t = m.Env.PyObject_GetOptionalAttr(m, l0, s, c+4)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	i = c + 8
	if l4 != 0 {
		goto b
	}
	u = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[38])))
	if h != v {
		goto g
	}
	j = 24
h:
	k = *(*int32)(unsafe.Add(a, uint32(d+j)))
	if k == 0 {
		goto b
	}
	y = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, i, -2147483646, 0)
	a = m.M
	f = y
i:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		b = f
		goto c
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		b = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = f
c:
	if b != 0 {
		goto j
	}
	e = 0
a:
	m.G0 = c + 16
	return e
e:
	B = m.Env.PyDict_New(m)
	a = m.M
	b = B
	goto c
f:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A == 0 {
		goto e
	}
	e = 0
	goto a
b:
	z = m.Env.PyObject_VectorcallDict(m, d, i, int32(-2147483646), l4)
	a = m.M
	f = z
	goto i
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h)+85)))
	if w&8 == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+28))
	j = x
	goto h
j:
	g = 0
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[35])))
	E = m.Env.PyObject_SetItem(m, b, D, l5)
	a = m.M
	if E < g {
		goto d
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[36])))
	H = m.Env.PyObject_SetItem(m, b, G, l3)
	a = m.M
	if H < 0 {
		goto d
	}
	if l6 != 0 {
		goto k
	}
	e = b
	goto a
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		e = g
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		e = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	e = g
	goto a
k:
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[39])))
	K = m.Env.PyObject_SetItem(m, b, J, l6)
	a = m.M
	if K <= -1 {
		goto d
	}
	e = b
	goto a
}
func Fn2739(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[38])))
	b = m.Env.X_PyObject_GC_New(m, p)
	a = m.M
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	if l2 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = f + 1
b:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
e:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < i {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = i + 1
f:
	if l4 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < j {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = j + 1
c:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l4
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = r & 655
	switch e + -3 {
	case 0:
		goto g
	case 1:
		c = q + 1445
		goto a
	case 2, 3, 4:
		goto d
	case 5:
		goto h
	default:
	}
	if e == 130 {
		goto i
	}
	if e != 642 {
		goto d
	}
	s = m.G2
	c = s + 1446
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 1448
	goto a
d:
	u = m.G1
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+38636)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k <= 1073741823 {
		goto j
	}
	return 0
g:
	c = 0
	goto a
i:
	t = m.G2
	c = t + 1447
	goto a
j:
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn2742(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, h, i, j, k, l, n, o, p, q, r, s, t, u, v, w int32
	var x, y, z, A, B, C, D, E, F, G, H, I, J, K, L, N int32
	var O, P, Q, R, S, T, c, U, d, V, W, e, f, g int32
	b = m.Env.X_PyDict_NewPresized(m, int32(9))
	a = m.M
	if b == 0 {
		goto b
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[40])))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	l = m.Env.PyDict_SetItem(m, b, i, k)
	a = m.M
	if l < 0 {
		goto a
	}
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[41])))
	p = m.G5
	q = m.Env.PyDict_SetItem(m, b, o, p)
	a = m.M
	if q < 0 {
		goto a
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[42])))
	t = m.G5
	u = m.Env.PyDict_SetItem(m, b, s, t)
	a = m.M
	if u < 0 {
		goto a
	}
	v = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[43])))
	x = m.G5
	y = m.Env.PyDict_SetItem(m, b, w, x)
	a = m.M
	if y < 0 {
		goto a
	}
	z = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[44])))
	B = m.G5
	C = m.Env.PyDict_SetItem(m, b, A, B)
	a = m.M
	if C < 0 {
		goto a
	}
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[45])))
	F = m.G5
	G = m.Env.PyDict_SetItem(m, b, E, F)
	a = m.M
	if G < 0 {
		goto a
	}
	H = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[46])))
	J = m.G5
	K = m.Env.PyDict_SetItem(m, b, I, J)
	a = m.M
	if K < 0 {
		goto a
	}
	L = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[47])))
	O = m.G5
	P = m.Env.PyDict_SetItem(m, b, N, O)
	a = m.M
	if P < 0 {
		goto a
	}
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[48])))
	S = m.G5
	T = m.Env.PyDict_SetItem(m, b, R, S)
	a = m.M
	if T < 0 {
		goto a
	}
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	U = m.G5
	d = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < d {
		goto c
	}
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(V))) = d + 1
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = W
	return c
b:
	g = m.G1
	Fn2729(m, g+79543, 3050, g+2572)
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
func Fn2834(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var u, b, v, w, l, f, g, d, e, n, o, h, i, x, p, q int32
	var y, j, r, k, s, z, A, B, t, C, D, E, F, G, H, c int32
	_ = F
	u = m.G0
	b = u - 16
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+87)))
	if w&4 == 0 {
		goto c
	}
	l = l5 << 2
	f = l2 + l
	g = 0
d:
	d = g << 2
	e = *(*int32)(unsafe.Add(a, uint32(l0+16+d)))
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if n == 0 {
		goto e
	}
	o = n
	h = f + 4
	i = l4 + l
f:
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if x == e {
		goto g
	}
	p = 4
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	if q != 0 {
		o = q
		h = h + p
		i = i + p
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	y = Fn2835(m, e, l2, f, b+12, l7)
	a = m.M
	switch y + 1 {
	case 0:
		goto h
	default:
	case 2:
		goto i
	}
	if l3 == 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	B = m.Env.PyDict_SetItem(m, l3, e, A)
	a = m.M
	if B == 0 {
		goto a
	}
h:
	c = -1
b:
	m.G0 = b + 16
	return c
c:
	if l3 == 0 {
		goto k
	}
	G = Fn2836(m, l0, l2, l3, l4, l5, l7)
	a = m.M
	c = G
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	C = m.G1
	D = m.G15
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = m.Env.PyErr_Format(m, E, C+102900, b)
	a = m.M
	c = -1
	goto b
m:
	c = 0
	goto b
a:
	t = g + 1
	if t != l6 {
		g = t
		goto d
	}
	goto m
j:
	if l8 == 0 {
		goto l
	}
	goto a
i:
	k = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < s {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = s + 1
n:
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l4+z<<2))) = k
	goto a
g:
	j = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < r {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = r + 1
o:
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	goto a
k:
	H = Fn2837(m, l0, l2, l4, l5, l6, l7, l8)
	a = m.M
	c = H
	goto b
}
func Fn2997(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var q, c, r, s, t, d, u, i, h, v, w, x, j, k, y, z int32
	var f, l, n, A, B, b, g, C, D, E, F, G, H, I, J, K int32
	var o, p, e int32
	_ = t
	q = m.G0
	c = q - 16
	m.G0 = c
	if l0 == 0 {
		goto d
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[51])))
	t = m.Env.PyObject_GetOptionalAttr(m, l0, s, c+4)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	u = m.G1
	i = c + 8
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[52])))
	if h != v {
		goto g
	}
	j = 24
h:
	k = *(*int32)(unsafe.Add(a, uint32(d+j)))
	if k == 0 {
		goto e
	}
	y = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, i, -2147483646, 0)
	a = m.M
	f = y
i:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		b = f
		goto b
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		b = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = f
b:
	if b != 0 {
		goto j
	}
	e = 0
a:
	m.G0 = c + 16
	return e
d:
	B = m.Env.PyDict_New(m)
	a = m.M
	b = B
	goto b
f:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A == 0 {
		goto d
	}
	e = 0
	goto a
e:
	z = m.Env.PyObject_VectorcallDict(m, d, i, int32(-2147483646), int32(0))
	a = m.M
	f = z
	goto i
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h)+85)))
	if w&8 == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+28))
	j = x
	goto h
j:
	g = 0
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[49])))
	E = m.Env.PyObject_SetItem(m, b, D, l4)
	a = m.M
	if E < g {
		goto c
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[50])))
	H = m.Env.PyObject_SetItem(m, b, G, l3)
	a = m.M
	if H < 0 {
		goto c
	}
	if l5 != 0 {
		goto k
	}
	e = b
	goto a
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		e = g
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		e = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	e = g
	goto a
k:
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[53])))
	K = m.Env.PyObject_SetItem(m, b, J, l5)
	a = m.M
	if K <= -1 {
		goto c
	}
	e = b
	goto a
}
func Fn2998(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[52])))
	b = m.Env.X_PyObject_GC_New(m, p)
	a = m.M
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	if l2 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = f + 1
b:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
e:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < i {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = i + 1
f:
	if l4 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < j {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = j + 1
c:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l4
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = r & 655
	switch e + -3 {
	case 0:
		goto g
	case 1:
		c = q + 1632
		goto a
	case 2, 3, 4:
		goto d
	case 5:
		goto h
	default:
	}
	if e == 130 {
		goto i
	}
	if e != 642 {
		goto d
	}
	s = m.G2
	c = s + 1633
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 1635
	goto a
d:
	u = m.G1
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+38636)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k <= 1073741823 {
		goto j
	}
	return 0
g:
	c = 0
	goto a
i:
	t = m.G2
	c = t + 1634
	goto a
j:
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn3078(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var q, c, r, s, t, d, u, i, h, v, w, x, j, k, y, z int32
	var f, l, n, A, B, b, g, C, D, E, F, G, H, I, J, K int32
	var o, p, e int32
	_ = t
	q = m.G0
	c = q - 16
	m.G0 = c
	if l0 == 0 {
		goto d
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[56])))
	t = m.Env.PyObject_GetOptionalAttr(m, l0, s, c+4)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	u = m.G1
	i = c + 8
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[57])))
	if h != v {
		goto g
	}
	j = 24
h:
	k = *(*int32)(unsafe.Add(a, uint32(d+j)))
	if k == 0 {
		goto e
	}
	y = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, i, -2147483646, 0)
	a = m.M
	f = y
i:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		b = f
		goto b
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		b = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = f
b:
	if b != 0 {
		goto j
	}
	e = 0
a:
	m.G0 = c + 16
	return e
d:
	B = m.Env.PyDict_New(m)
	a = m.M
	b = B
	goto b
f:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A == 0 {
		goto d
	}
	e = 0
	goto a
e:
	z = m.Env.PyObject_VectorcallDict(m, d, i, int32(-2147483646), int32(0))
	a = m.M
	f = z
	goto i
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h)+85)))
	if w&8 == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+28))
	j = x
	goto h
j:
	g = 0
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[54])))
	E = m.Env.PyObject_SetItem(m, b, D, l4)
	a = m.M
	if E < g {
		goto c
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[55])))
	H = m.Env.PyObject_SetItem(m, b, G, l3)
	a = m.M
	if H < 0 {
		goto c
	}
	if l5 != 0 {
		goto k
	}
	e = b
	goto a
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		e = g
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		e = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	e = g
	goto a
k:
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[58])))
	K = m.Env.PyObject_SetItem(m, b, J, l5)
	a = m.M
	if K <= -1 {
		goto c
	}
	e = b
	goto a
}
func Fn3146(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var q, c, r, s, t, d, i, u, h, v, w, x, j, k, y, z int32
	var f, l, n, A, B, b, g, C, D, E, F, G, H, I, J, K int32
	var o, p, e int32
	_ = t
	q = m.G0
	c = q - 16
	m.G0 = c
	if l0 == 0 {
		goto e
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[61])))
	t = m.Env.PyObject_GetOptionalAttr(m, l0, s, c+4)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	i = c + 8
	if l4 != 0 {
		goto b
	}
	u = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[62])))
	if h != v {
		goto g
	}
	j = 24
h:
	k = *(*int32)(unsafe.Add(a, uint32(d+j)))
	if k == 0 {
		goto b
	}
	y = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, i, -2147483646, 0)
	a = m.M
	f = y
i:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		b = f
		goto c
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		b = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = f
c:
	if b != 0 {
		goto j
	}
	e = 0
a:
	m.G0 = c + 16
	return e
e:
	B = m.Env.PyDict_New(m)
	a = m.M
	b = B
	goto c
f:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A == 0 {
		goto e
	}
	e = 0
	goto a
b:
	z = m.Env.PyObject_VectorcallDict(m, d, i, int32(-2147483646), l4)
	a = m.M
	f = z
	goto i
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h)+85)))
	if w&8 == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+28))
	j = x
	goto h
j:
	g = 0
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[59])))
	E = m.Env.PyObject_SetItem(m, b, D, l5)
	a = m.M
	if E < g {
		goto d
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[60])))
	H = m.Env.PyObject_SetItem(m, b, G, l3)
	a = m.M
	if H < 0 {
		goto d
	}
	if l6 != 0 {
		goto k
	}
	e = b
	goto a
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		e = g
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		e = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	e = g
	goto a
k:
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[63])))
	K = m.Env.PyObject_SetItem(m, b, J, l6)
	a = m.M
	if K <= -1 {
		goto d
	}
	e = b
	goto a
}
func Fn3455(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var q, c, r, s, t, d, u, i, h, v, w, x, j, k, y, z int32
	var f, l, n, A, B, b, g, C, D, E, F, G, H, I, J, K int32
	var o, p, e int32
	_ = t
	q = m.G0
	c = q - 16
	m.G0 = c
	if l0 == 0 {
		goto d
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[66])))
	t = m.Env.PyObject_GetOptionalAttr(m, l0, s, c+4)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	u = m.G1
	i = c + 8
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[67])))
	if h != v {
		goto g
	}
	j = 24
h:
	k = *(*int32)(unsafe.Add(a, uint32(d+j)))
	if k == 0 {
		goto e
	}
	y = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, i, -2147483646, 0)
	a = m.M
	f = y
i:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		b = f
		goto b
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		b = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = f
b:
	if b != 0 {
		goto j
	}
	e = 0
a:
	m.G0 = c + 16
	return e
d:
	B = m.Env.PyDict_New(m)
	a = m.M
	b = B
	goto b
f:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A == 0 {
		goto d
	}
	e = 0
	goto a
e:
	z = m.Env.PyObject_VectorcallDict(m, d, i, int32(-2147483646), int32(0))
	a = m.M
	f = z
	goto i
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h)+85)))
	if w&8 == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+28))
	j = x
	goto h
j:
	g = 0
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[64])))
	E = m.Env.PyObject_SetItem(m, b, D, l4)
	a = m.M
	if E < g {
		goto c
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[65])))
	H = m.Env.PyObject_SetItem(m, b, G, l3)
	a = m.M
	if H < 0 {
		goto c
	}
	if l5 != 0 {
		goto k
	}
	e = b
	goto a
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		e = g
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		e = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	e = g
	goto a
k:
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[68])))
	K = m.Env.PyObject_SetItem(m, b, J, l5)
	a = m.M
	if K <= -1 {
		goto c
	}
	e = b
	goto a
}
func Fn3457(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[67])))
	b = m.Env.X_PyObject_GC_New(m, p)
	a = m.M
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	if l2 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = f + 1
b:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
e:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < i {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = i + 1
f:
	if l4 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < j {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = j + 1
c:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l4
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = r & 655
	switch e + -3 {
	case 0:
		goto g
	case 1:
		c = q + 1870
		goto a
	case 2, 3, 4:
		goto d
	case 5:
		goto h
	default:
	}
	if e == 130 {
		goto i
	}
	if e != 642 {
		goto d
	}
	s = m.G2
	c = s + 1871
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 1873
	goto a
d:
	u = m.G1
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+38636)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k <= 1073741823 {
		goto j
	}
	return 0
g:
	c = 0
	goto a
i:
	t = m.G2
	c = t + 1872
	goto a
j:
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn3551(m *base.Module) int32 {
	a := m.M
	var k, C, l, f, D, n, E, F, b, o, d, G, g, h, p, H int32
	var q, i, r, I, J, s, t, u, K, L, N, O, P, Q, R, v int32
	var S, T, j, w, x, y, c, U, V, z, A, B, W, e int32
	k = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[69])))
	l = *(*int32)(unsafe.Add(a, uint32(C)))
	f = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[70])))
	D = *(*int32)(unsafe.Add(a, uint32(f)+4))
	n = *(*int32)(unsafe.Add(a, uint32(D)+72))
	if n == 0 {
		goto f
	}
	E = m.T0[n].(func(*base.Module, int32, int32) int32)(m, f, l)
	a = m.M
	b = E
g:
	o = -1
	if b == 0 {
		e = o
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	G = m.G39
	if d == G {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if g != 0 {
		goto h
	}
	h = d
i:
	if h == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(h)+128))
	H = m.G39
	if p != H {
		h = p
		goto i
	}
d:
	t = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[71]))) = K
	L = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[72]))) = L & -113
	c = b
b:
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[73])))
	if V == 0 {
		goto j
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		e = z
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		e = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return 0
f:
	F = m.Env.PyObject_GetAttr(m, f, l)
	a = m.M
	b = F
	goto g
a:
	return e
c:
	N = m.G19
	if d == N {
		goto k
	}
	O = m.G19
	P = m.Env.PyType_IsSubtype(m, d, O)
	a = m.M
	if P == 0 {
		c = b
		goto b
	}
k:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+8)))
	if R&32 != 0 {
		c = b
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if v == 0 {
		c = b
		goto b
	}
	S = m.G5
	if v == S {
		c = b
		goto b
	}
	T = m.G1
	j = 0
	w = m.Env.PyCMethod_New(m, T+725524, b, j, j)
	a = m.M
	if w == j {
		e = o
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < x {
		goto e
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if y != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
e:
	c = w
	goto b
h:
	q = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if q < 1 {
		goto c
	}
	i = g + 16
	r = q
l:
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	J = m.G39
	if I == J {
		goto d
	}
	s = r + -1
	if s == 0 {
		goto c
	}
	i = i + 4
	r = s
	goto l
j:
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[73]))) = c
	e = 0
	goto a
}
func Fn3578(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[74])))
	b = m.Env.X_PyObject_GC_New(m, p)
	a = m.M
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	if l2 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = f + 1
b:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
e:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < i {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = i + 1
f:
	if l4 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < j {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = j + 1
c:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l4
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = r & 655
	switch e + -3 {
	case 0:
		goto g
	case 1:
		c = q + 1933
		goto a
	case 2, 3, 4:
		goto d
	case 5:
		goto h
	default:
	}
	if e == 130 {
		goto i
	}
	if e != 642 {
		goto d
	}
	s = m.G2
	c = s + 1934
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 1936
	goto a
d:
	u = m.G1
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+38636)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k <= 1073741823 {
		goto j
	}
	return 0
g:
	c = 0
	goto a
i:
	t = m.G2
	c = t + 1935
	goto a
j:
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn3693(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var q, c, r, s, t, d, u, i, h, v, w, x, j, k, y, z int32
	var f, l, n, A, B, b, g, C, D, E, F, G, H, I, J, K int32
	var o, p, e int32
	_ = t
	q = m.G0
	c = q - 16
	m.G0 = c
	if l0 == 0 {
		goto d
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[77])))
	t = m.Env.PyObject_GetOptionalAttr(m, l0, s, c+4)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	u = m.G1
	i = c + 8
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[78])))
	if h != v {
		goto g
	}
	j = 24
h:
	k = *(*int32)(unsafe.Add(a, uint32(d+j)))
	if k == 0 {
		goto e
	}
	y = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, i, -2147483646, 0)
	a = m.M
	f = y
i:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		b = f
		goto b
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		b = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = f
b:
	if b != 0 {
		goto j
	}
	e = 0
a:
	m.G0 = c + 16
	return e
d:
	B = m.Env.PyDict_New(m)
	a = m.M
	b = B
	goto b
f:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A == 0 {
		goto d
	}
	e = 0
	goto a
e:
	z = m.Env.PyObject_VectorcallDict(m, d, i, int32(-2147483646), int32(0))
	a = m.M
	f = z
	goto i
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h)+85)))
	if w&8 == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+28))
	j = x
	goto h
j:
	g = 0
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[75])))
	E = m.Env.PyObject_SetItem(m, b, D, l4)
	a = m.M
	if E < g {
		goto c
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[76])))
	H = m.Env.PyObject_SetItem(m, b, G, l3)
	a = m.M
	if H < 0 {
		goto c
	}
	if l5 != 0 {
		goto k
	}
	e = b
	goto a
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		e = g
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		e = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	e = g
	goto a
k:
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[79])))
	K = m.Env.PyObject_SetItem(m, b, J, l5)
	a = m.M
	if K <= -1 {
		goto c
	}
	e = b
	goto a
}
func Fn3694(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[78])))
	b = m.Env.X_PyObject_GC_New(m, p)
	a = m.M
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	if l3 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = f + 1
b:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < g {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = g + 1
e:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < i {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = i + 1
f:
	if l5 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < j {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = j + 1
c:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l5
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = r & 655
	switch e + -3 {
	case 0:
		goto g
	case 1:
		c = q + 1983
		goto a
	case 2, 3, 4:
		goto d
	case 5:
		goto h
	default:
	}
	if e == 130 {
		goto i
	}
	if e != 642 {
		goto d
	}
	s = m.G2
	c = s + 1984
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 1986
	goto a
d:
	u = m.G1
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+38636)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k <= 1073741823 {
		goto j
	}
	return 0
g:
	c = 0
	goto a
i:
	t = m.G2
	c = t + 1985
	goto a
j:
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn3829(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, b, d, s, f, t, u, g, v, w, x, h, i, y, j, k int32
	var z, l, A, n, B, o, C, D, E, F, G, H, I, J, K, L int32
	var c int32
	var p, e, q float64
	_ = L
	r = m.G0
	b = r - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = m.G25
	if d != s {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(f) {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = base.F64_convert_i32_s(t * (1 - f&3))
d:
	q = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	if base.F64_ne(q, float64(0)) != 0 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g <= 1073741823 {
		goto i
	}
	c = l0
a:
	m.G0 = b + 16
	return c
e:
	c = 0
	goto a
f:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if w&1 == 0 {
		goto c
	}
	x = m.G22
	h = *(*int32)(unsafe.Add(a, uint32(x)+48))
	if h == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if i == 0 {
		goto c
	}
	y = m.T0[i].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	c = y
	goto a
g:
	p = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(p, float64(-1)) != 0 {
		e = p
		goto d
	}
	u = m.Env.PyErr_Occurred(m)
	a = m.M
	if u != 0 {
		goto e
	}
	e = float64(-1)
	goto d
h:
	v = m.Env.PyFloat_FromDouble(m, base.F64_mul(e, q))
	a = m.M
	c = v
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = g + 1
	c = l0
	goto a
c:
	j = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if j == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if k == 0 {
		goto b
	}
	z = m.G42
	l = m.T0[k].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if z != l {
		c = l
		goto a
	}
	A = m.G42
	n = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < n {
		goto b
	}
	B = m.G42
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = o
	if o != 0 {
		goto b
	}
	C = m.G42
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 42
	if l2 == 0 {
		goto j
	}
	D = 61
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(D)
j:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(E)+12))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	J = m.G15
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = m.Env.PyErr_Format(m, K, I+102789, b)
	a = m.M
	goto e
}
func Fn3860(m *base.Module) int32 {
	a := m.M
	var k, C, l, f, D, n, E, F, b, o, d, G, g, h, p, H int32
	var q, i, r, I, J, s, t, u, K, L, N, O, P, Q, R, v int32
	var S, T, j, w, x, y, c, U, V, z, A, B, W, e int32
	k = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[80])))
	l = *(*int32)(unsafe.Add(a, uint32(C)))
	f = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[81])))
	D = *(*int32)(unsafe.Add(a, uint32(f)+4))
	n = *(*int32)(unsafe.Add(a, uint32(D)+72))
	if n == 0 {
		goto f
	}
	E = m.T0[n].(func(*base.Module, int32, int32) int32)(m, f, l)
	a = m.M
	b = E
g:
	o = -1
	if b == 0 {
		e = o
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	G = m.G39
	if d == G {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if g != 0 {
		goto h
	}
	h = d
i:
	if h == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(h)+128))
	H = m.G39
	if p != H {
		h = p
		goto i
	}
d:
	t = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[82]))) = K
	L = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[83]))) = L & -113
	c = b
b:
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[84])))
	if V == 0 {
		goto j
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		e = z
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		e = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return 0
f:
	F = m.Env.PyObject_GetAttr(m, f, l)
	a = m.M
	b = F
	goto g
a:
	return e
c:
	N = m.G19
	if d == N {
		goto k
	}
	O = m.G19
	P = m.Env.PyType_IsSubtype(m, d, O)
	a = m.M
	if P == 0 {
		c = b
		goto b
	}
k:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+8)))
	if R&32 != 0 {
		c = b
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if v == 0 {
		c = b
		goto b
	}
	S = m.G5
	if v == S {
		c = b
		goto b
	}
	T = m.G1
	j = 0
	w = m.Env.PyCMethod_New(m, T+729268, b, j, j)
	a = m.M
	if w == j {
		e = o
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < x {
		goto e
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if y != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
e:
	c = w
	goto b
h:
	q = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if q < 1 {
		goto c
	}
	i = g + 16
	r = q
l:
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	J = m.G39
	if I == J {
		goto d
	}
	s = r + -1
	if s == 0 {
		goto c
	}
	i = i + 4
	r = s
	goto l
j:
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[84]))) = c
	e = 0
	goto a
}
func Fn4060(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[85])))
	b = m.Env.X_PyObject_GC_New(m, p)
	a = m.M
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	if l2 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = f + 1
b:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
e:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < i {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = i + 1
f:
	if l4 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < j {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = j + 1
c:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l4
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = r & 655
	switch e + -3 {
	case 0:
		goto g
	case 1:
		c = q + 2144
		goto a
	case 2, 3, 4:
		goto d
	case 5:
		goto h
	default:
	}
	if e == 130 {
		goto i
	}
	if e != 642 {
		goto d
	}
	s = m.G2
	c = s + 2145
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 2147
	goto a
d:
	u = m.G1
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+38636)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k <= 1073741823 {
		goto j
	}
	return 0
g:
	c = 0
	goto a
i:
	t = m.G2
	c = t + 2146
	goto a
j:
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn4121(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[86])))
	b = m.Env.X_PyObject_GC_New(m, p)
	a = m.M
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	if l2 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = f + 1
b:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
e:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < i {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = i + 1
f:
	if l4 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < j {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = j + 1
c:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l4
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = r & 655
	switch e + -3 {
	case 0:
		goto g
	case 1:
		c = q + 2180
		goto a
	case 2, 3, 4:
		goto d
	case 5:
		goto h
	default:
	}
	if e == 130 {
		goto i
	}
	if e != 642 {
		goto d
	}
	s = m.G2
	c = s + 2181
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 2183
	goto a
d:
	u = m.G1
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+38636)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k <= 1073741823 {
		goto j
	}
	return 0
g:
	c = 0
	goto a
i:
	t = m.G2
	c = t + 2182
	goto a
j:
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn4127(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var q, c, r, s, t, d, i, u, h, v, w, x, j, k, y, z int32
	var f, l, n, A, B, b, g, C, D, E, F, G, H, I, J, K int32
	var o, p, e int32
	_ = t
	q = m.G0
	c = q - 16
	m.G0 = c
	if l0 == 0 {
		goto e
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[89])))
	t = m.Env.PyObject_GetOptionalAttr(m, l0, s, c+4)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	i = c + 8
	if l4 != 0 {
		goto b
	}
	u = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[86])))
	if h != v {
		goto g
	}
	j = 24
h:
	k = *(*int32)(unsafe.Add(a, uint32(d+j)))
	if k == 0 {
		goto b
	}
	y = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, i, -2147483646, 0)
	a = m.M
	f = y
i:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		b = f
		goto c
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		b = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = f
c:
	if b != 0 {
		goto j
	}
	e = 0
a:
	m.G0 = c + 16
	return e
e:
	B = m.Env.PyDict_New(m)
	a = m.M
	b = B
	goto c
f:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A == 0 {
		goto e
	}
	e = 0
	goto a
b:
	z = m.Env.PyObject_VectorcallDict(m, d, i, int32(-2147483646), l4)
	a = m.M
	f = z
	goto i
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h)+85)))
	if w&8 == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+28))
	j = x
	goto h
j:
	g = 0
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[87])))
	E = m.Env.PyObject_SetItem(m, b, D, l5)
	a = m.M
	if E < g {
		goto d
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[88])))
	H = m.Env.PyObject_SetItem(m, b, G, l3)
	a = m.M
	if H < 0 {
		goto d
	}
	if l6 != 0 {
		goto k
	}
	e = b
	goto a
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		e = g
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		e = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	e = g
	goto a
k:
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[90])))
	K = m.Env.PyObject_SetItem(m, b, J, l6)
	a = m.M
	if K <= -1 {
		goto d
	}
	e = b
	goto a
}
func Fn4128(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var i, y, b, z, A, p, e, q, l, B, j, C, D, k, r, n int32
	var E, f, s, c, d, t, F, o, G, H, I, u, v, J, K, g int32
	var w, x, L, N, O, h int32
	i = 0
	y = m.G0
	b = y - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if l5 == i {
		c = l0
		d = i
		goto c
	}
	if l0 == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = *(*int32)(unsafe.Add(a, uint32(z)+84))
	if -1 < A {
		c = l0
		d = i
		goto c
	}
e:
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p < 1 {
		n = l0
		goto f
	}
	e = l0
	q = p
	l = l2 + 16
g:
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	j = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if e != 0 {
		goto h
	}
	k = j
d:
	r = q + -1
	if r != 0 {
		e = k
		q = r
		l = l + 4
		goto g
	}
	n = k
f:
	E = m.G8
	if n != 0 {
		goto i
	}
	f = E
j:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = s + 1
k:
	c = f
	d = f
c:
	t = b | 4
	if l4 != 0 {
		goto b
	}
	F = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[86])))
	if o != G {
		goto l
	}
	u = 24
m:
	v = *(*int32)(unsafe.Add(a, uint32(c+u)))
	if v == 0 {
		goto b
	}
	J = m.T0[v].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, t, -2147483645, 0)
	a = m.M
	g = J
n:
	if d == 0 {
		h = g
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < w {
		h = g
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x != 0 {
		h = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = g
a:
	m.G0 = b + 16
	return h
o:
	L = m.G1
	N = m.G15
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	m.Env.PyErr_SetString(m, O, L+19336)
	a = m.M
	h = 0
	goto a
h:
	C = m.Env.PyType_IsSubtype(m, e, j)
	a = m.M
	if C != 0 {
		k = e
		goto d
	}
	D = m.Env.PyType_IsSubtype(m, j, e)
	a = m.M
	if D == 0 {
		goto o
	}
	k = j
	goto d
i:
	f = n
	goto j
b:
	K = m.Env.PyObject_VectorcallDict(m, c, t, int32(-2147483645), l4)
	a = m.M
	g = K
	goto n
l:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(o)+85)))
	if H&8 == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(o)+28))
	u = I
	goto m
}
func Fn4269(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[91])))
	b = m.Env.X_PyObject_GC_New(m, p)
	a = m.M
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	if l2 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = f + 1
b:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
e:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < i {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = i + 1
f:
	if l4 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < j {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = j + 1
c:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l4
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = r & 655
	switch e + -3 {
	case 0:
		goto g
	case 1:
		c = q + 2256
		goto a
	case 2, 3, 4:
		goto d
	case 5:
		goto h
	default:
	}
	if e == 130 {
		goto i
	}
	if e != 642 {
		goto d
	}
	s = m.G2
	c = s + 2257
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 2259
	goto a
d:
	u = m.G1
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+38636)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k <= 1073741823 {
		goto j
	}
	return 0
g:
	c = 0
	goto a
i:
	t = m.G2
	c = t + 2258
	goto a
j:
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn4392(m *base.Module) int32 {
	a := m.M
	var k, C, l, f, D, n, E, F, b, o, d, G, g, h, p, H int32
	var q, i, r, I, J, s, t, u, K, L, N, O, P, Q, R, v int32
	var S, T, j, w, x, y, c, U, V, z, A, B, W, e int32
	k = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[92])))
	l = *(*int32)(unsafe.Add(a, uint32(C)))
	f = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[93])))
	D = *(*int32)(unsafe.Add(a, uint32(f)+4))
	n = *(*int32)(unsafe.Add(a, uint32(D)+72))
	if n == 0 {
		goto f
	}
	E = m.T0[n].(func(*base.Module, int32, int32) int32)(m, f, l)
	a = m.M
	b = E
g:
	o = -1
	if b == 0 {
		e = o
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	G = m.G39
	if d == G {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if g != 0 {
		goto h
	}
	h = d
i:
	if h == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(h)+128))
	H = m.G39
	if p != H {
		h = p
		goto i
	}
d:
	t = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[94]))) = K
	L = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[95]))) = L & -113
	c = b
b:
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[96])))
	if V == 0 {
		goto j
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		e = z
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		e = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return 0
f:
	F = m.Env.PyObject_GetAttr(m, f, l)
	a = m.M
	b = F
	goto g
a:
	return e
c:
	N = m.G19
	if d == N {
		goto k
	}
	O = m.G19
	P = m.Env.PyType_IsSubtype(m, d, O)
	a = m.M
	if P == 0 {
		c = b
		goto b
	}
k:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+8)))
	if R&32 != 0 {
		c = b
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if v == 0 {
		c = b
		goto b
	}
	S = m.G5
	if v == S {
		c = b
		goto b
	}
	T = m.G1
	j = 0
	w = m.Env.PyCMethod_New(m, T+735552, b, j, j)
	a = m.M
	if w == j {
		e = o
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < x {
		goto e
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if y != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
e:
	c = w
	goto b
h:
	q = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if q < 1 {
		goto c
	}
	i = g + 16
	r = q
l:
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	J = m.G39
	if I == J {
		goto d
	}
	s = r + -1
	if s == 0 {
		goto c
	}
	i = i + 4
	r = s
	goto l
j:
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[96]))) = c
	e = 0
	goto a
}
func Fn4433(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var q, c, r, s, t, d, u, i, h, v, w, x, j, k, y, z int32
	var f, l, n, A, B, b, g, C, D, E, F, G, H, I, J, K int32
	var o, p, e int32
	_ = t
	q = m.G0
	c = q - 16
	m.G0 = c
	if l0 == 0 {
		goto d
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[99])))
	t = m.Env.PyObject_GetOptionalAttr(m, l0, s, c+4)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	u = m.G1
	i = c + 8
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[100])))
	if h != v {
		goto g
	}
	j = 24
h:
	k = *(*int32)(unsafe.Add(a, uint32(d+j)))
	if k == 0 {
		goto e
	}
	y = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, i, -2147483646, 0)
	a = m.M
	f = y
i:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		b = f
		goto b
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		b = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = f
b:
	if b != 0 {
		goto j
	}
	e = 0
a:
	m.G0 = c + 16
	return e
d:
	B = m.Env.PyDict_New(m)
	a = m.M
	b = B
	goto b
f:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A == 0 {
		goto d
	}
	e = 0
	goto a
e:
	z = m.Env.PyObject_VectorcallDict(m, d, i, int32(-2147483646), int32(0))
	a = m.M
	f = z
	goto i
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h)+85)))
	if w&8 == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+28))
	j = x
	goto h
j:
	g = 0
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[97])))
	E = m.Env.PyObject_SetItem(m, b, D, l4)
	a = m.M
	if E < g {
		goto c
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[98])))
	H = m.Env.PyObject_SetItem(m, b, G, l3)
	a = m.M
	if H < 0 {
		goto c
	}
	if l5 != 0 {
		goto k
	}
	e = b
	goto a
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		e = g
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		e = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	e = g
	goto a
k:
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[101])))
	K = m.Env.PyObject_SetItem(m, b, J, l5)
	a = m.M
	if K <= -1 {
		goto c
	}
	e = b
	goto a
}
func Fn4848(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[102])))
	b = m.Env.X_PyObject_GC_New(m, p)
	a = m.M
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	if l2 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = f + 1
b:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
e:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < i {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = i + 1
f:
	if l4 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < j {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = j + 1
c:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l4
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = r & 655
	switch e + -3 {
	case 0:
		goto g
	case 1:
		c = q + 2567
		goto a
	case 2, 3, 4:
		goto d
	case 5:
		goto h
	default:
	}
	if e == 130 {
		goto i
	}
	if e != 642 {
		goto d
	}
	s = m.G2
	c = s + 2568
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 2570
	goto a
d:
	u = m.G1
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+38636)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k <= 1073741823 {
		goto j
	}
	return 0
g:
	c = 0
	goto a
i:
	t = m.G2
	c = t + 2569
	goto a
j:
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn4852(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var q, c, r, s, t, d, u, i, h, v, w, x, j, k, y, z int32
	var f, l, n, A, B, b, g, C, D, E, F, G, H, I, J, K int32
	var o, p, e int32
	_ = t
	q = m.G0
	c = q - 16
	m.G0 = c
	if l0 == 0 {
		goto d
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[105])))
	t = m.Env.PyObject_GetOptionalAttr(m, l0, s, c+4)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	u = m.G1
	i = c + 8
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[102])))
	if h != v {
		goto g
	}
	j = 24
h:
	k = *(*int32)(unsafe.Add(a, uint32(d+j)))
	if k == 0 {
		goto e
	}
	y = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, i, -2147483646, 0)
	a = m.M
	f = y
i:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		b = f
		goto b
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		b = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = f
b:
	if b != 0 {
		goto j
	}
	e = 0
a:
	m.G0 = c + 16
	return e
d:
	B = m.Env.PyDict_New(m)
	a = m.M
	b = B
	goto b
f:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A == 0 {
		goto d
	}
	e = 0
	goto a
e:
	z = m.Env.PyObject_VectorcallDict(m, d, i, int32(-2147483646), int32(0))
	a = m.M
	f = z
	goto i
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h)+85)))
	if w&8 == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+28))
	j = x
	goto h
j:
	g = 0
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[103])))
	E = m.Env.PyObject_SetItem(m, b, D, l4)
	a = m.M
	if E < g {
		goto c
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[104])))
	H = m.Env.PyObject_SetItem(m, b, G, l3)
	a = m.M
	if H < 0 {
		goto c
	}
	if l5 != 0 {
		goto k
	}
	e = b
	goto a
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		e = g
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		e = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	e = g
	goto a
k:
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[106])))
	K = m.Env.PyObject_SetItem(m, b, J, l5)
	a = m.M
	if K <= -1 {
		goto c
	}
	e = b
	goto a
}
func Fn5013(m *base.Module) int32 {
	a := m.M
	var k, C, l, f, D, n, E, F, b, o, d, G, g, h, p, H int32
	var q, i, r, I, J, s, t, u, K, L, N, O, P, Q, R, v int32
	var S, T, j, w, x, y, c, U, V, z, A, B, W, e int32
	k = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[107])))
	l = *(*int32)(unsafe.Add(a, uint32(C)))
	f = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[108])))
	D = *(*int32)(unsafe.Add(a, uint32(f)+4))
	n = *(*int32)(unsafe.Add(a, uint32(D)+72))
	if n == 0 {
		goto f
	}
	E = m.T0[n].(func(*base.Module, int32, int32) int32)(m, f, l)
	a = m.M
	b = E
g:
	o = -1
	if b == 0 {
		e = o
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	G = m.G39
	if d == G {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if g != 0 {
		goto h
	}
	h = d
i:
	if h == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(h)+128))
	H = m.G39
	if p != H {
		h = p
		goto i
	}
d:
	t = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[109]))) = K
	L = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[110]))) = L & -113
	c = b
b:
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[111])))
	if V == 0 {
		goto j
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		e = z
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		e = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return 0
f:
	F = m.Env.PyObject_GetAttr(m, f, l)
	a = m.M
	b = F
	goto g
a:
	return e
c:
	N = m.G19
	if d == N {
		goto k
	}
	O = m.G19
	P = m.Env.PyType_IsSubtype(m, d, O)
	a = m.M
	if P == 0 {
		c = b
		goto b
	}
k:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+8)))
	if R&32 != 0 {
		c = b
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if v == 0 {
		c = b
		goto b
	}
	S = m.G5
	if v == S {
		c = b
		goto b
	}
	T = m.G1
	j = 0
	w = m.Env.PyCMethod_New(m, T+744692, b, j, j)
	a = m.M
	if w == j {
		e = o
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < x {
		goto e
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if y != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
e:
	c = w
	goto b
h:
	q = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if q < 1 {
		goto c
	}
	i = g + 16
	r = q
l:
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	J = m.G39
	if I == J {
		goto d
	}
	s = r + -1
	if s == 0 {
		goto c
	}
	i = i + 4
	r = s
	goto l
j:
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[111]))) = c
	e = 0
	goto a
}
func Fn5031(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[112])))
	b = m.Env.X_PyObject_GC_New(m, p)
	a = m.M
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	if l2 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = f + 1
b:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
e:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < i {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = i + 1
f:
	if l4 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < j {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = j + 1
c:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l4
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = r & 655
	switch e + -3 {
	case 0:
		goto g
	case 1:
		c = q + 2662
		goto a
	case 2, 3, 4:
		goto d
	case 5:
		goto h
	default:
	}
	if e == 130 {
		goto i
	}
	if e != 642 {
		goto d
	}
	s = m.G2
	c = s + 2663
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 2665
	goto a
d:
	u = m.G1
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+38636)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k <= 1073741823 {
		goto j
	}
	return 0
g:
	c = 0
	goto a
i:
	t = m.G2
	c = t + 2664
	goto a
j:
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn5161(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	d = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	if d != 0 {
		b = d
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto c
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	if f != 0 {
		b = f
		goto a
	}
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g == 0 {
		goto d
	}
	h = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, g, l2)
	a = m.M
	if h != 0 {
		b = h
		goto a
	}
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i == 0 {
		goto e
	}
	j = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, i, l2)
	a = m.M
	if j != 0 {
		b = j
		goto a
	}
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if k == 0 {
		goto f
	}
	l = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, k, l2)
	a = m.M
	if l != 0 {
		b = l
		goto a
	}
f:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if n == 0 {
		goto g
	}
	o = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, n, l2)
	a = m.M
	if o != 0 {
		b = o
		goto a
	}
g:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if p == 0 {
		goto h
	}
	q = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, p, l2)
	a = m.M
	if q != 0 {
		b = q
		goto a
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if r == 0 {
		goto i
	}
	s = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, r, l2)
	a = m.M
	if s != 0 {
		b = s
		goto a
	}
i:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if t == 0 {
		goto j
	}
	u = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, t, l2)
	a = m.M
	if u != 0 {
		b = u
		goto a
	}
j:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if v == 0 {
		goto k
	}
	w = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, v, l2)
	a = m.M
	if w != 0 {
		b = w
		goto a
	}
k:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if x == 0 {
		goto l
	}
	y = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, x, l2)
	a = m.M
	if y != 0 {
		b = y
		goto a
	}
l:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if z == 0 {
		goto m
	}
	A = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, z, l2)
	a = m.M
	if A != 0 {
		b = A
		goto a
	}
m:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if B == 0 {
		goto n
	}
	C = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, B, l2)
	a = m.M
	if C != 0 {
		b = C
		goto a
	}
n:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if D == 0 {
		goto o
	}
	E = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, D, l2)
	a = m.M
	if E != 0 {
		b = E
		goto a
	}
o:
	b = 0
a:
	return b
}
func Fn5243(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[113])))
	b = m.Env.X_PyObject_GC_New(m, p)
	a = m.M
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	if l3 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = f + 1
b:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < g {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = g + 1
e:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < i {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = i + 1
f:
	if l5 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < j {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = j + 1
c:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l5
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = r & 655
	switch e + -3 {
	case 0:
		goto g
	case 1:
		c = q + 2777
		goto a
	case 2, 3, 4:
		goto d
	case 5:
		goto h
	default:
	}
	if e == 130 {
		goto i
	}
	if e != 642 {
		goto d
	}
	s = m.G2
	c = s + 2778
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 2780
	goto a
d:
	u = m.G1
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+38636)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k <= 1073741823 {
		goto j
	}
	return 0
g:
	c = 0
	goto a
i:
	t = m.G2
	c = t + 2779
	goto a
j:
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn5309(m *base.Module, l0 int32) int32 {
	a := m.M
	var v, c, w, j, g, k, e, b, l, x, y, n, h, z, o, i int32
	var A, B, C, p, q, D, E, F, d, r, s, t, u, f int32
	v = m.G0
	c = v - 16
	m.G0 = c
	w = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(w)
	j = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(j)+132))
	if g == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < k {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = k + 1
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = g
f:
	e = 0
	b = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if b == e {
		f = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 1
h:
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	y = m.G28
	if x != y {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if n == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	z = m.G1
	o = c + 8
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[113])))
	if i != A {
		goto i
	}
	p = 24
j:
	q = *(*int32)(unsafe.Add(a, uint32(h+p)))
	if q == 0 {
		goto c
	}
	D = m.T0[q].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, o, -2147483646, 0)
	a = m.M
	d = D
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto e
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
e:
	if d != 0 {
		goto k
	}
	f = 1
a:
	m.G0 = c + 16
	return f
b:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	F = Fn5240(m, b, c+8, -2147483647)
	a = m.M
	d = F
	goto d
c:
	E = m.Env.PyObject_VectorcallDict(m, h, o, int32(-2147483646), int32(0))
	a = m.M
	d = E
	goto d
i:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(i)+85)))
	if B&8 == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)+28))
	p = C
	goto j
k:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		f = e
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		f = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = e
	goto a
}
func Fn5437(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[114])))
	b = m.Env.X_PyObject_GC_New(m, p)
	a = m.M
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	if l3 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = f + 1
b:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < g {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = g + 1
e:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < i {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = i + 1
f:
	if l5 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < j {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = j + 1
c:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l5
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = r & 655
	switch e + -3 {
	case 0:
		goto g
	case 1:
		c = q + 2895
		goto a
	case 2, 3, 4:
		goto d
	case 5:
		goto h
	default:
	}
	if e == 130 {
		goto i
	}
	if e != 642 {
		goto d
	}
	s = m.G2
	c = s + 2896
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 2898
	goto a
d:
	u = m.G1
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+38636)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k <= 1073741823 {
		goto j
	}
	return 0
g:
	c = 0
	goto a
i:
	t = m.G2
	c = t + 2897
	goto a
j:
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn5526(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var u, b, v, w, l, f, g, d, e, n, o, h, i, x, p, q int32
	var y, j, r, k, s, z, A, B, t, C, D, E, F, G, H, c int32
	_ = F
	u = m.G0
	b = u - 16
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+87)))
	if w&4 == 0 {
		goto c
	}
	l = l5 << 2
	f = l2 + l
	g = 0
d:
	d = g << 2
	e = *(*int32)(unsafe.Add(a, uint32(l0+16+d)))
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if n == 0 {
		goto e
	}
	o = n
	h = f + 4
	i = l4 + l
f:
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if x == e {
		goto g
	}
	p = 4
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	if q != 0 {
		o = q
		h = h + p
		i = i + p
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	y = Fn5527(m, e, l2, f, b+12, l7)
	a = m.M
	switch y + 1 {
	case 0:
		goto h
	default:
	case 2:
		goto i
	}
	if l3 == 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	B = m.Env.PyDict_SetItem(m, l3, e, A)
	a = m.M
	if B == 0 {
		goto a
	}
h:
	c = -1
b:
	m.G0 = b + 16
	return c
c:
	if l3 == 0 {
		goto k
	}
	G = Fn5528(m, l0, l2, l3, l4, l5, l7)
	a = m.M
	c = G
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	C = m.G1
	D = m.G15
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = m.Env.PyErr_Format(m, E, C+102900, b)
	a = m.M
	c = -1
	goto b
m:
	c = 0
	goto b
a:
	t = g + 1
	if t != l6 {
		g = t
		goto d
	}
	goto m
j:
	if l8 == 0 {
		goto l
	}
	goto a
i:
	k = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < s {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = s + 1
n:
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l4+z<<2))) = k
	goto a
g:
	j = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < r {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = r + 1
o:
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	goto a
k:
	H = Fn5529(m, l0, l2, l4, l5, l6, l7, l8)
	a = m.M
	c = H
	goto b
}
func Fn5559(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[115])))
	b = m.Env.X_PyObject_GC_New(m, p)
	a = m.M
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	if l3 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = f + 1
b:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < g {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = g + 1
e:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < i {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = i + 1
f:
	if l5 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < j {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = j + 1
c:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l5
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = r & 655
	switch e + -3 {
	case 0:
		goto g
	case 1:
		c = q + 2967
		goto a
	case 2, 3, 4:
		goto d
	case 5:
		goto h
	default:
	}
	if e == 130 {
		goto i
	}
	if e != 642 {
		goto d
	}
	s = m.G2
	c = s + 2968
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 2970
	goto a
d:
	u = m.G1
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+38636)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k <= 1073741823 {
		goto j
	}
	return 0
g:
	c = 0
	goto a
i:
	t = m.G2
	c = t + 2969
	goto a
j:
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn5657(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var u, b, v, w, l, f, g, d, e, n, o, h, i, x, p, q int32
	var y, j, r, k, s, z, A, B, t, C, D, E, F, G, H, c int32
	_ = F
	u = m.G0
	b = u - 16
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+87)))
	if w&4 == 0 {
		goto c
	}
	l = l5 << 2
	f = l2 + l
	g = 0
d:
	d = g << 2
	e = *(*int32)(unsafe.Add(a, uint32(l0+16+d)))
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if n == 0 {
		goto e
	}
	o = n
	h = f + 4
	i = l4 + l
f:
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if x == e {
		goto g
	}
	p = 4
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	if q != 0 {
		o = q
		h = h + p
		i = i + p
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	y = Fn5658(m, e, l2, f, b+12, l7)
	a = m.M
	switch y + 1 {
	case 0:
		goto h
	default:
	case 2:
		goto i
	}
	if l3 == 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	B = m.Env.PyDict_SetItem(m, l3, e, A)
	a = m.M
	if B == 0 {
		goto a
	}
h:
	c = -1
b:
	m.G0 = b + 16
	return c
c:
	if l3 == 0 {
		goto k
	}
	G = Fn5659(m, l0, l2, l3, l4, l5, l7)
	a = m.M
	c = G
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	C = m.G1
	D = m.G15
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = m.Env.PyErr_Format(m, E, C+102900, b)
	a = m.M
	c = -1
	goto b
m:
	c = 0
	goto b
a:
	t = g + 1
	if t != l6 {
		g = t
		goto d
	}
	goto m
j:
	if l8 == 0 {
		goto l
	}
	goto a
i:
	k = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < s {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = s + 1
n:
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l4+z<<2))) = k
	goto a
g:
	j = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < r {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = r + 1
o:
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	goto a
k:
	H = Fn5660(m, l0, l2, l4, l5, l6, l7, l8)
	a = m.M
	c = H
	goto b
}
func Fn5688(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[116])))
	b = m.Env.X_PyObject_GC_New(m, p)
	a = m.M
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	if l2 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = f + 1
b:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
e:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < i {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = i + 1
f:
	if l4 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < j {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = j + 1
c:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l4
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = r & 655
	switch e + -3 {
	case 0:
		goto g
	case 1:
		c = q + 3041
		goto a
	case 2, 3, 4:
		goto d
	case 5:
		goto h
	default:
	}
	if e == 130 {
		goto i
	}
	if e != 642 {
		goto d
	}
	s = m.G2
	c = s + 3042
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 3044
	goto a
d:
	u = m.G1
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+38636)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k <= 1073741823 {
		goto j
	}
	return 0
g:
	c = 0
	goto a
i:
	t = m.G2
	c = t + 3043
	goto a
j:
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn5783(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var q, c, r, s, t, d, u, i, h, v, w, x, j, k, y, z int32
	var f, l, n, A, B, b, g, C, D, E, F, G, H, I, J, K int32
	var o, p, e int32
	_ = t
	q = m.G0
	c = q - 16
	m.G0 = c
	if l0 == 0 {
		goto d
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[119])))
	t = m.Env.PyObject_GetOptionalAttr(m, l0, s, c+4)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	u = m.G1
	i = c + 8
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[120])))
	if h != v {
		goto g
	}
	j = 24
h:
	k = *(*int32)(unsafe.Add(a, uint32(d+j)))
	if k == 0 {
		goto e
	}
	y = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, i, -2147483646, 0)
	a = m.M
	f = y
i:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		b = f
		goto b
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		b = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = f
b:
	if b != 0 {
		goto j
	}
	e = 0
a:
	m.G0 = c + 16
	return e
d:
	B = m.Env.PyDict_New(m)
	a = m.M
	b = B
	goto b
f:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A == 0 {
		goto d
	}
	e = 0
	goto a
e:
	z = m.Env.PyObject_VectorcallDict(m, d, i, int32(-2147483646), int32(0))
	a = m.M
	f = z
	goto i
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h)+85)))
	if w&8 == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+28))
	j = x
	goto h
j:
	g = 0
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[117])))
	E = m.Env.PyObject_SetItem(m, b, D, l4)
	a = m.M
	if E < g {
		goto c
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[118])))
	H = m.Env.PyObject_SetItem(m, b, G, l3)
	a = m.M
	if H < 0 {
		goto c
	}
	if l5 != 0 {
		goto k
	}
	e = b
	goto a
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		e = g
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		e = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	e = g
	goto a
k:
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[121])))
	K = m.Env.PyObject_SetItem(m, b, J, l5)
	a = m.M
	if K <= -1 {
		goto c
	}
	e = b
	goto a
}
func Fn5786(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[120])))
	b = m.Env.X_PyObject_GC_New(m, p)
	a = m.M
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	if l3 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = f + 1
b:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < g {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = g + 1
e:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < i {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = i + 1
f:
	if l5 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < j {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = j + 1
c:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l5
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = r & 655
	switch e + -3 {
	case 0:
		goto g
	case 1:
		c = q + 3086
		goto a
	case 2, 3, 4:
		goto d
	case 5:
		goto h
	default:
	}
	if e == 130 {
		goto i
	}
	if e != 642 {
		goto d
	}
	s = m.G2
	c = s + 3087
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 3089
	goto a
d:
	u = m.G1
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+38636)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k <= 1073741823 {
		goto j
	}
	return 0
g:
	c = 0
	goto a
i:
	t = m.G2
	c = t + 3088
	goto a
j:
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn5908(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var u, b, v, w, l, f, g, d, e, n, o, h, i, x, p, q int32
	var y, j, r, k, s, z, A, B, t, C, D, E, F, G, H, c int32
	_ = F
	u = m.G0
	b = u - 16
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+87)))
	if w&4 == 0 {
		goto c
	}
	l = l5 << 2
	f = l2 + l
	g = 0
d:
	d = g << 2
	e = *(*int32)(unsafe.Add(a, uint32(l0+16+d)))
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if n == 0 {
		goto e
	}
	o = n
	h = f + 4
	i = l4 + l
f:
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if x == e {
		goto g
	}
	p = 4
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	if q != 0 {
		o = q
		h = h + p
		i = i + p
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	y = Fn5910(m, e, l2, f, b+12, l7)
	a = m.M
	switch y + 1 {
	case 0:
		goto h
	default:
	case 2:
		goto i
	}
	if l3 == 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	B = m.Env.PyDict_SetItem(m, l3, e, A)
	a = m.M
	if B == 0 {
		goto a
	}
h:
	c = -1
b:
	m.G0 = b + 16
	return c
c:
	if l3 == 0 {
		goto k
	}
	G = Fn5911(m, l0, l2, l3, l4, l5, l7)
	a = m.M
	c = G
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	C = m.G1
	D = m.G15
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = m.Env.PyErr_Format(m, E, C+102900, b)
	a = m.M
	c = -1
	goto b
m:
	c = 0
	goto b
a:
	t = g + 1
	if t != l6 {
		g = t
		goto d
	}
	goto m
j:
	if l8 == 0 {
		goto l
	}
	goto a
i:
	k = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < s {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = s + 1
n:
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l4+z<<2))) = k
	goto a
g:
	j = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < r {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = r + 1
o:
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	goto a
k:
	H = Fn5912(m, l0, l2, l4, l5, l6, l7, l8)
	a = m.M
	c = H
	goto b
}
func Fn6079(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var q, c, r, s, t, d, u, i, h, v, w, x, j, k, y, z int32
	var f, l, n, A, B, b, g, C, D, E, F, G, H, I, J, K int32
	var o, p, e int32
	_ = t
	q = m.G0
	c = q - 16
	m.G0 = c
	if l0 == 0 {
		goto d
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[124])))
	t = m.Env.PyObject_GetOptionalAttr(m, l0, s, c+4)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	u = m.G1
	i = c + 8
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[125])))
	if h != v {
		goto g
	}
	j = 24
h:
	k = *(*int32)(unsafe.Add(a, uint32(d+j)))
	if k == 0 {
		goto e
	}
	y = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, i, -2147483646, 0)
	a = m.M
	f = y
i:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		b = f
		goto b
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		b = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = f
b:
	if b != 0 {
		goto j
	}
	e = 0
a:
	m.G0 = c + 16
	return e
d:
	B = m.Env.PyDict_New(m)
	a = m.M
	b = B
	goto b
f:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A == 0 {
		goto d
	}
	e = 0
	goto a
e:
	z = m.Env.PyObject_VectorcallDict(m, d, i, int32(-2147483646), int32(0))
	a = m.M
	f = z
	goto i
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h)+85)))
	if w&8 == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+28))
	j = x
	goto h
j:
	g = 0
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[122])))
	E = m.Env.PyObject_SetItem(m, b, D, l4)
	a = m.M
	if E < g {
		goto c
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[123])))
	H = m.Env.PyObject_SetItem(m, b, G, l3)
	a = m.M
	if H < 0 {
		goto c
	}
	if l5 != 0 {
		goto k
	}
	e = b
	goto a
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		e = g
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		e = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	e = g
	goto a
k:
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[126])))
	K = m.Env.PyObject_SetItem(m, b, J, l5)
	a = m.M
	if K <= -1 {
		goto c
	}
	e = b
	goto a
}
func Fn6080(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[125])))
	b = m.Env.X_PyObject_GC_New(m, p)
	a = m.M
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	if l2 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = f + 1
b:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
e:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < i {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = i + 1
f:
	if l4 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < j {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = j + 1
c:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l4
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = r & 655
	switch e + -3 {
	case 0:
		goto g
	case 1:
		c = q + 3281
		goto a
	case 2, 3, 4:
		goto d
	case 5:
		goto h
	default:
	}
	if e == 130 {
		goto i
	}
	if e != 642 {
		goto d
	}
	s = m.G2
	c = s + 3282
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 3284
	goto a
d:
	u = m.G1
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+38636)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k <= 1073741823 {
		goto j
	}
	return 0
g:
	c = 0
	goto a
i:
	t = m.G2
	c = t + 3283
	goto a
j:
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn6159(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[127])))
	b = m.Env.X_PyObject_GC_New(m, p)
	a = m.M
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	if l3 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = f + 1
b:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < g {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = g + 1
e:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < i {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = i + 1
f:
	if l5 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < j {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = j + 1
c:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l5
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = r & 655
	switch e + -3 {
	case 0:
		goto g
	case 1:
		c = q + 3319
		goto a
	case 2, 3, 4:
		goto d
	case 5:
		goto h
	default:
	}
	if e == 130 {
		goto i
	}
	if e != 642 {
		goto d
	}
	s = m.G2
	c = s + 3320
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 3322
	goto a
d:
	u = m.G1
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+38636)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k <= 1073741823 {
		goto j
	}
	return 0
g:
	c = 0
	goto a
i:
	t = m.G2
	c = t + 3321
	goto a
j:
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn6212(m *base.Module, l0 int32) {
	a := m.M
	var u, v, w, x, y, z, A, b, h, i, c, j, k, d, l, n int32
	var e, o, p, f, q, r, B, s, g, C, t, D int32
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+196))
	if v == 0 {
		goto a
	}
	w = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if w != 0 {
		goto a
	}
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+24))
	if z != x+3323 {
		goto a
	}
	A = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if A != 0 {
		goto g
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto b
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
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
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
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
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		goto d
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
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
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		goto e
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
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
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < q {
		goto f
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	if r != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	B = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[128])))
	if 7 < g {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if C != 28 {
		goto h
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[128]))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(t+916548+g<<2+1112))) = l0
	return
g:
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(s)+160))
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto g
}
func Fn6318(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[129])))
	b = m.Env.X_PyObject_GC_New(m, p)
	a = m.M
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	if l2 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = f + 1
b:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
e:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < i {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = i + 1
f:
	if l4 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < j {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = j + 1
c:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l4
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = r & 655
	switch e + -3 {
	case 0:
		goto g
	case 1:
		c = q + 3406
		goto a
	case 2, 3, 4:
		goto d
	case 5:
		goto h
	default:
	}
	if e == 130 {
		goto i
	}
	if e != 642 {
		goto d
	}
	s = m.G2
	c = s + 3407
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 3409
	goto a
d:
	u = m.G1
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+38636)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k <= 1073741823 {
		goto j
	}
	return 0
g:
	c = 0
	goto a
i:
	t = m.G2
	c = t + 3408
	goto a
j:
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn6367(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var u, b, v, w, l, f, g, d, e, n, o, h, i, x, p, q int32
	var y, j, r, k, s, z, A, B, t, C, D, E, F, G, H, c int32
	_ = F
	u = m.G0
	b = u - 16
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+87)))
	if w&4 == 0 {
		goto c
	}
	l = l5 << 2
	f = l2 + l
	g = 0
d:
	d = g << 2
	e = *(*int32)(unsafe.Add(a, uint32(l0+16+d)))
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if n == 0 {
		goto e
	}
	o = n
	h = f + 4
	i = l4 + l
f:
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if x == e {
		goto g
	}
	p = 4
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	if q != 0 {
		o = q
		h = h + p
		i = i + p
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	y = Fn6365(m, e, l2, f, b+12, l7)
	a = m.M
	switch y + 1 {
	case 0:
		goto h
	default:
	case 2:
		goto i
	}
	if l3 == 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	B = m.Env.PyDict_SetItem(m, l3, e, A)
	a = m.M
	if B == 0 {
		goto a
	}
h:
	c = -1
b:
	m.G0 = b + 16
	return c
c:
	if l3 == 0 {
		goto k
	}
	G = Fn6368(m, l0, l2, l3, l4, l5, l7)
	a = m.M
	c = G
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	C = m.G1
	D = m.G15
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = m.Env.PyErr_Format(m, E, C+102900, b)
	a = m.M
	c = -1
	goto b
m:
	c = 0
	goto b
a:
	t = g + 1
	if t != l6 {
		g = t
		goto d
	}
	goto m
j:
	if l8 == 0 {
		goto l
	}
	goto a
i:
	k = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < s {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = s + 1
n:
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l4+z<<2))) = k
	goto a
g:
	j = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < r {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = r + 1
o:
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	goto a
k:
	H = Fn6366(m, l0, l2, l4, l5, l6, l7, l8)
	a = m.M
	c = H
	goto b
}
func Fn6395(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var q, c, r, s, t, d, u, i, h, v, w, x, j, k, y, z int32
	var f, l, n, A, B, b, g, C, D, E, F, G, H, I, J, K int32
	var o, p, e int32
	_ = t
	q = m.G0
	c = q - 16
	m.G0 = c
	if l0 == 0 {
		goto d
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[132])))
	t = m.Env.PyObject_GetOptionalAttr(m, l0, s, c+4)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	u = m.G1
	i = c + 8
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[133])))
	if h != v {
		goto g
	}
	j = 24
h:
	k = *(*int32)(unsafe.Add(a, uint32(d+j)))
	if k == 0 {
		goto e
	}
	y = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, i, -2147483646, 0)
	a = m.M
	f = y
i:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		b = f
		goto b
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		b = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = f
b:
	if b != 0 {
		goto j
	}
	e = 0
a:
	m.G0 = c + 16
	return e
d:
	B = m.Env.PyDict_New(m)
	a = m.M
	b = B
	goto b
f:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A == 0 {
		goto d
	}
	e = 0
	goto a
e:
	z = m.Env.PyObject_VectorcallDict(m, d, i, int32(-2147483646), int32(0))
	a = m.M
	f = z
	goto i
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h)+85)))
	if w&8 == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+28))
	j = x
	goto h
j:
	g = 0
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[130])))
	E = m.Env.PyObject_SetItem(m, b, D, l4)
	a = m.M
	if E < g {
		goto c
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[131])))
	H = m.Env.PyObject_SetItem(m, b, G, l3)
	a = m.M
	if H < 0 {
		goto c
	}
	if l5 != 0 {
		goto k
	}
	e = b
	goto a
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		e = g
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		e = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	e = g
	goto a
k:
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[134])))
	K = m.Env.PyObject_SetItem(m, b, J, l5)
	a = m.M
	if K <= -1 {
		goto c
	}
	e = b
	goto a
}
func Fn6401(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[133])))
	b = m.Env.X_PyObject_GC_New(m, p)
	a = m.M
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	if l3 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = f + 1
b:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < g {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = g + 1
e:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < i {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = i + 1
f:
	if l5 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < j {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = j + 1
c:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l5
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = r & 655
	switch e + -3 {
	case 0:
		goto g
	case 1:
		c = q + 3442
		goto a
	case 2, 3, 4:
		goto d
	case 5:
		goto h
	default:
	}
	if e == 130 {
		goto i
	}
	if e != 642 {
		goto d
	}
	s = m.G2
	c = s + 3443
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 3445
	goto a
d:
	u = m.G1
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+38636)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k <= 1073741823 {
		goto j
	}
	return 0
g:
	c = 0
	goto a
i:
	t = m.G2
	c = t + 3444
	goto a
j:
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn6456(m *base.Module, l0 int32) {
	a := m.M
	var u, v, w, x, y, z, A, b, h, i, c, j, k, d, l, n int32
	var e, o, p, f, q, r, B, s, g, C, t, D int32
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+196))
	if v == 0 {
		goto a
	}
	w = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if w != 0 {
		goto a
	}
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+24))
	if z != x+3446 {
		goto a
	}
	A = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if A != 0 {
		goto g
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto b
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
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
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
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
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		goto d
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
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
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		goto e
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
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
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < q {
		goto f
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	if r != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	B = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[135])))
	if 7 < g {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if C != 28 {
		goto h
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[135]))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(t+918244+g<<2+664))) = l0
	return
g:
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(s)+160))
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto g
}
func Fn6560(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[136])))
	b = m.Env.X_PyObject_GC_New(m, p)
	a = m.M
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	if l3 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = f + 1
b:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < g {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = g + 1
e:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < i {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = i + 1
f:
	if l5 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < j {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = j + 1
c:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l5
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = r & 655
	switch e + -3 {
	case 0:
		goto g
	case 1:
		c = q + 3534
		goto a
	case 2, 3, 4:
		goto d
	case 5:
		goto h
	default:
	}
	if e == 130 {
		goto i
	}
	if e != 642 {
		goto d
	}
	s = m.G2
	c = s + 3535
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 3537
	goto a
d:
	u = m.G1
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+38636)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k <= 1073741823 {
		goto j
	}
	return 0
g:
	c = 0
	goto a
i:
	t = m.G2
	c = t + 3536
	goto a
j:
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn6622(m *base.Module, l0 int32) {
	a := m.M
	var u, v, w, x, y, z, A, b, h, i, c, j, k, d, l, n int32
	var e, o, p, f, q, r, B, s, g, C, t, D int32
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+196))
	if v == 0 {
		goto a
	}
	w = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if w != 0 {
		goto a
	}
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+24))
	if z != x+3540 {
		goto a
	}
	A = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if A != 0 {
		goto g
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto b
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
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
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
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
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		goto d
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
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
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		goto e
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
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
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < q {
		goto f
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	if r != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	B = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[137])))
	if 7 < g {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if C != 28 {
		goto h
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[137]))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(t+919108+g<<2+872))) = l0
	return
g:
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(s)+160))
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto g
}
func Fn6664(m *base.Module) int32 {
	a := m.M
	var k, C, l, f, D, n, E, F, b, o, d, G, g, h, p, H int32
	var q, i, r, I, J, s, t, u, K, L, N, O, P, Q, R, v int32
	var S, T, j, w, x, y, c, U, V, z, A, B, W, e int32
	k = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[138])))
	l = *(*int32)(unsafe.Add(a, uint32(C)))
	f = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[139])))
	D = *(*int32)(unsafe.Add(a, uint32(f)+4))
	n = *(*int32)(unsafe.Add(a, uint32(D)+72))
	if n == 0 {
		goto f
	}
	E = m.T0[n].(func(*base.Module, int32, int32) int32)(m, f, l)
	a = m.M
	b = E
g:
	o = -1
	if b == 0 {
		e = o
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	G = m.G39
	if d == G {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if g != 0 {
		goto h
	}
	h = d
i:
	if h == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(h)+128))
	H = m.G39
	if p != H {
		h = p
		goto i
	}
d:
	t = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[140]))) = K
	L = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[141]))) = L & -113
	c = b
b:
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[142])))
	if V == 0 {
		goto j
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		e = z
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		e = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return 0
f:
	F = m.Env.PyObject_GetAttr(m, f, l)
	a = m.M
	b = F
	goto g
a:
	return e
c:
	N = m.G19
	if d == N {
		goto k
	}
	O = m.G19
	P = m.Env.PyType_IsSubtype(m, d, O)
	a = m.M
	if P == 0 {
		c = b
		goto b
	}
k:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+8)))
	if R&32 != 0 {
		c = b
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if v == 0 {
		c = b
		goto b
	}
	S = m.G5
	if v == S {
		c = b
		goto b
	}
	T = m.G1
	j = 0
	w = m.Env.PyCMethod_New(m, T+769836, b, j, j)
	a = m.M
	if w == j {
		e = o
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < x {
		goto e
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if y != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
e:
	c = w
	goto b
h:
	q = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if q < 1 {
		goto c
	}
	i = g + 16
	r = q
l:
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	J = m.G39
	if I == J {
		goto d
	}
	s = r + -1
	if s == 0 {
		goto c
	}
	i = i + 4
	r = s
	goto l
j:
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[142]))) = c
	e = 0
	goto a
}
func Fn6694(m *base.Module) int32 {
	a := m.M
	var u, b, d, v, w, g, h, x, i, e, y, z, j, c, A, B int32
	var C, D, k, f, E, F, l, n, G, o, p, q, r, H, s, t int32
	var I int64
	u = m.G0
	b = u - 16
	m.G0 = b
	d = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	w = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	g = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[145]))) = g
	if g == 0 {
		goto a
	}
	h = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	i = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[147]))) = i
	if i == 0 {
		goto a
	}
	e = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	z = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	j = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[150]))) = j
	if j == 0 {
		goto a
	}
	c = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	B = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B
	C = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = C
	D = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
	k = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[155]))) = k
	if k == 0 {
		goto a
	}
	f = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	F = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	l = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[158]))) = l
	if l == 0 {
		goto a
	}
	n = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	o = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[160]))) = o
	if o == 0 {
		goto a
	}
	p = m.G1
	I = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	q = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[162]))) = q
	if q == 0 {
		goto a
	}
	r = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	s = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[164]))) = s
	if s != 0 {
		t = 0
		goto b
	}
a:
	t = -1
b:
	m.G0 = b + 16
	return t
}
func Fn6762(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	d = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	if d != 0 {
		b = d
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto c
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	if f != 0 {
		b = f
		goto a
	}
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g == 0 {
		goto d
	}
	h = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, g, l2)
	a = m.M
	if h != 0 {
		b = h
		goto a
	}
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i == 0 {
		goto e
	}
	j = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, i, l2)
	a = m.M
	if j != 0 {
		b = j
		goto a
	}
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if k == 0 {
		goto f
	}
	l = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, k, l2)
	a = m.M
	if l != 0 {
		b = l
		goto a
	}
f:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if n == 0 {
		goto g
	}
	o = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, n, l2)
	a = m.M
	if o != 0 {
		b = o
		goto a
	}
g:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if p == 0 {
		goto h
	}
	q = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, p, l2)
	a = m.M
	if q != 0 {
		b = q
		goto a
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if r == 0 {
		goto i
	}
	s = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, r, l2)
	a = m.M
	if s != 0 {
		b = s
		goto a
	}
i:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if t == 0 {
		goto j
	}
	u = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, t, l2)
	a = m.M
	if u != 0 {
		b = u
		goto a
	}
j:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if v == 0 {
		goto k
	}
	w = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, v, l2)
	a = m.M
	if w != 0 {
		b = w
		goto a
	}
k:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if x == 0 {
		goto l
	}
	y = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, x, l2)
	a = m.M
	if y != 0 {
		b = y
		goto a
	}
l:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if z == 0 {
		goto m
	}
	A = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, z, l2)
	a = m.M
	if A != 0 {
		b = A
		goto a
	}
m:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if B == 0 {
		goto n
	}
	C = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, B, l2)
	a = m.M
	if C != 0 {
		b = C
		goto a
	}
n:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if D == 0 {
		goto o
	}
	E = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, D, l2)
	a = m.M
	if E != 0 {
		b = E
		goto a
	}
o:
	b = 0
a:
	return b
}
func Fn6779(m *base.Module, l0 int32) {
	a := m.M
	var u, v, w, x, y, z, A, b, h, i, c, j, k, d, l, n int32
	var e, o, p, f, q, r, B, s, g, C, t, D int32
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+196))
	if v == 0 {
		goto a
	}
	w = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if w != 0 {
		goto a
	}
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+24))
	if z != x+3627 {
		goto a
	}
	A = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if A != 0 {
		goto g
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto b
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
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
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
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
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		goto d
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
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
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		goto e
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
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
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < q {
		goto f
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	if r != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	B = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[165])))
	if 7 < g {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if C != 28 {
		goto h
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[165]))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(t+920100+g<<2+1008))) = l0
	return
g:
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(s)+160))
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto g
}
func Fn6860(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[166])))
	b = m.Env.X_PyObject_GC_New(m, p)
	a = m.M
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	if l3 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = f + 1
b:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < g {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = g + 1
e:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < i {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = i + 1
f:
	if l5 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < j {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = j + 1
c:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l5
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = r & 655
	switch e + -3 {
	case 0:
		goto g
	case 1:
		c = q + 3708
		goto a
	case 2, 3, 4:
		goto d
	case 5:
		goto h
	default:
	}
	if e == 130 {
		goto i
	}
	if e != 642 {
		goto d
	}
	s = m.G2
	c = s + 3709
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 3711
	goto a
d:
	u = m.G1
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+38636)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k <= 1073741823 {
		goto j
	}
	return 0
g:
	c = 0
	goto a
i:
	t = m.G2
	c = t + 3710
	goto a
j:
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn6915(m *base.Module, l0 int32) {
	a := m.M
	var u, v, w, x, y, z, A, b, h, i, c, j, k, d, l, n int32
	var e, o, p, f, q, r, B, s, g, C, t, D int32
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+196))
	if v == 0 {
		goto a
	}
	w = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if w != 0 {
		goto a
	}
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+24))
	if z != x+3712 {
		goto a
	}
	A = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if A != 0 {
		goto g
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto b
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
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
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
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
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		goto d
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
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
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		goto e
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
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
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < q {
		goto f
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	if r != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	B = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[167])))
	if 7 < g {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if C != 28 {
		goto h
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[167]))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(t+921204+g<<2+564))) = l0
	return
g:
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(s)+160))
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto g
}
func Fn7006(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[168])))
	b = m.Env.X_PyObject_GC_New(m, p)
	a = m.M
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	if l3 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = f + 1
b:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < g {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = g + 1
e:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < i {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = i + 1
f:
	if l5 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < j {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = j + 1
c:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l5
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = r & 655
	switch e + -3 {
	case 0:
		goto g
	case 1:
		c = q + 3791
		goto a
	case 2, 3, 4:
		goto d
	case 5:
		goto h
	default:
	}
	if e == 130 {
		goto i
	}
	if e != 642 {
		goto d
	}
	s = m.G2
	c = s + 3792
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 3794
	goto a
d:
	u = m.G1
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+38636)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k <= 1073741823 {
		goto j
	}
	return 0
g:
	c = 0
	goto a
i:
	t = m.G2
	c = t + 3793
	goto a
j:
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn7206(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[169])))
	b = m.Env.X_PyObject_GC_New(m, p)
	a = m.M
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	if l3 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = f + 1
b:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < g {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = g + 1
e:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < i {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = i + 1
f:
	if l5 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < j {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = j + 1
c:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l5
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = r & 655
	switch e + -3 {
	case 0:
		goto g
	case 1:
		c = q + 3911
		goto a
	case 2, 3, 4:
		goto d
	case 5:
		goto h
	default:
	}
	if e == 130 {
		goto i
	}
	if e != 642 {
		goto d
	}
	s = m.G2
	c = s + 3912
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 3914
	goto a
d:
	u = m.G1
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+38636)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k <= 1073741823 {
		goto j
	}
	return 0
g:
	c = 0
	goto a
i:
	t = m.G2
	c = t + 3913
	goto a
j:
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn7321(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[170])))
	b = m.Env.X_PyObject_GC_New(m, p)
	a = m.M
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	if l3 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = f + 1
b:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < g {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = g + 1
e:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < i {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = i + 1
f:
	if l5 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < j {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = j + 1
c:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l5
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = r & 655
	switch e + -3 {
	case 0:
		goto g
	case 1:
		c = q + 3975
		goto a
	case 2, 3, 4:
		goto d
	case 5:
		goto h
	default:
	}
	if e == 130 {
		goto i
	}
	if e != 642 {
		goto d
	}
	s = m.G2
	c = s + 3976
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 3978
	goto a
d:
	u = m.G1
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+38636)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k <= 1073741823 {
		goto j
	}
	return 0
g:
	c = 0
	goto a
i:
	t = m.G2
	c = t + 3977
	goto a
j:
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn7457(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[171])))
	b = m.Env.X_PyObject_GC_New(m, p)
	a = m.M
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	if l3 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = f + 1
b:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < g {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = g + 1
e:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < i {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = i + 1
f:
	if l5 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < j {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = j + 1
c:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l5
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = r & 655
	switch e + -3 {
	case 0:
		goto g
	case 1:
		c = q + 4040
		goto a
	case 2, 3, 4:
		goto d
	case 5:
		goto h
	default:
	}
	if e == 130 {
		goto i
	}
	if e != 642 {
		goto d
	}
	s = m.G2
	c = s + 4041
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 4043
	goto a
d:
	u = m.G1
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+38636)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k <= 1073741823 {
		goto j
	}
	return 0
g:
	c = 0
	goto a
i:
	t = m.G2
	c = t + 4042
	goto a
j:
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn7460(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var q, c, r, s, t, d, u, i, h, v, w, x, j, k, y, z int32
	var f, l, n, A, B, b, g, C, D, E, F, G, H, I, J, K int32
	var o, p, e int32
	_ = t
	q = m.G0
	c = q - 16
	m.G0 = c
	if l0 == 0 {
		goto d
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[174])))
	t = m.Env.PyObject_GetOptionalAttr(m, l0, s, c+4)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	u = m.G1
	i = c + 8
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[171])))
	if h != v {
		goto g
	}
	j = 24
h:
	k = *(*int32)(unsafe.Add(a, uint32(d+j)))
	if k == 0 {
		goto e
	}
	y = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, i, -2147483646, 0)
	a = m.M
	f = y
i:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		b = f
		goto b
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		b = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = f
b:
	if b != 0 {
		goto j
	}
	e = 0
a:
	m.G0 = c + 16
	return e
d:
	B = m.Env.PyDict_New(m)
	a = m.M
	b = B
	goto b
f:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A == 0 {
		goto d
	}
	e = 0
	goto a
e:
	z = m.Env.PyObject_VectorcallDict(m, d, i, int32(-2147483646), int32(0))
	a = m.M
	f = z
	goto i
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h)+85)))
	if w&8 == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+28))
	j = x
	goto h
j:
	g = 0
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[172])))
	E = m.Env.PyObject_SetItem(m, b, D, l4)
	a = m.M
	if E < g {
		goto c
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[173])))
	H = m.Env.PyObject_SetItem(m, b, G, l3)
	a = m.M
	if H < 0 {
		goto c
	}
	if l5 != 0 {
		goto k
	}
	e = b
	goto a
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		e = g
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		e = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	e = g
	goto a
k:
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[175])))
	K = m.Env.PyObject_SetItem(m, b, J, l5)
	a = m.M
	if K <= -1 {
		goto c
	}
	e = b
	goto a
}
func Fn7530(m *base.Module, l0 int32) int32 {
	a := m.M
	var w, c, x, j, g, k, e, b, l, y, z, n, h, A, o, i int32
	var B, C, D, p, q, E, F, r, G, d, s, t, u, v, f int32
	w = m.G0
	c = w - 16
	m.G0 = c
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(x)
	j = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(j)+132))
	if g == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < k {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = k + 1
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = g
f:
	e = 0
	b = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if b == e {
		f = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 1
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = m.G28
	if y != z {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if n == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	A = m.G1
	o = c + 8
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[171])))
	if i != B {
		goto i
	}
	p = 24
j:
	q = *(*int32)(unsafe.Add(a, uint32(h+p)))
	if q == 0 {
		goto c
	}
	E = m.T0[q].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, o, -2147483646, 0)
	a = m.M
	d = E
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		goto e
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
e:
	if d != 0 {
		goto k
	}
	f = 1
a:
	m.G0 = c + 16
	return f
b:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	r = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	G = Fn7464(m, b, c+8, -2147483647, r)
	a = m.M
	d = G
	goto d
c:
	F = m.Env.PyObject_VectorcallDict(m, h, o, int32(-2147483646), int32(0))
	a = m.M
	d = F
	goto d
i:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(i)+85)))
	if C&8 == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(i)+28))
	p = D
	goto j
k:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < u {
		f = e
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		f = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = e
	goto a
}
func Fn7597(m *base.Module, l0 int32) {
	a := m.M
	var u, v, w, x, y, z, A, b, h, i, c, j, k, d, l, n int32
	var e, o, p, f, q, r, B, s, g, C, t, D int32
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+196))
	if v == 0 {
		goto a
	}
	w = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if w != 0 {
		goto a
	}
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+24))
	if z != x+4062 {
		goto a
	}
	A = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if A != 0 {
		goto g
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto b
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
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
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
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
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		goto d
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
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
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		goto e
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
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
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < q {
		goto f
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	if r != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	B = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[176])))
	if 7 < g {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if C != 28 {
		goto h
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[176]))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(t+924372+g<<2+1924))) = l0
	return
g:
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(s)+160))
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto g
}
func Fn7602(m *base.Module, l0 int32) {
	a := m.M
	var u, v, w, x, y, z, A, b, h, i, c, j, k, d, l, n int32
	var e, o, p, f, q, r, B, s, g, C, t, D int32
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+196))
	if v == 0 {
		goto a
	}
	w = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if w != 0 {
		goto a
	}
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+24))
	if z != x+4064 {
		goto a
	}
	A = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if A != 0 {
		goto g
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto b
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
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
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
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
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		goto d
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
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
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		goto e
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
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
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < q {
		goto f
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	if r != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	B = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[177])))
	if 7 < g {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if C != 28 {
		goto h
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[177]))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(t+924372+g<<2+1960))) = l0
	return
g:
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(s)+160))
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto g
}
func Fn7638(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var u, b, v, w, l, f, g, d, e, n, o, h, i, x, p, q int32
	var y, j, r, k, s, z, A, B, t, C, D, E, F, G, H, c int32
	_ = F
	u = m.G0
	b = u - 16
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+87)))
	if w&4 == 0 {
		goto c
	}
	l = l5 << 2
	f = l2 + l
	g = 0
d:
	d = g << 2
	e = *(*int32)(unsafe.Add(a, uint32(l0+16+d)))
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if n == 0 {
		goto e
	}
	o = n
	h = f + 4
	i = l4 + l
f:
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if x == e {
		goto g
	}
	p = 4
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	if q != 0 {
		o = q
		h = h + p
		i = i + p
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	y = Fn7641(m, e, l2, f, b+12, l7)
	a = m.M
	switch y + 1 {
	case 0:
		goto h
	default:
	case 2:
		goto i
	}
	if l3 == 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	B = m.Env.PyDict_SetItem(m, l3, e, A)
	a = m.M
	if B == 0 {
		goto a
	}
h:
	c = -1
b:
	m.G0 = b + 16
	return c
c:
	if l3 == 0 {
		goto k
	}
	G = Fn7642(m, l0, l2, l3, l4, l5, l7)
	a = m.M
	c = G
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	C = m.G1
	D = m.G15
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = m.Env.PyErr_Format(m, E, C+102900, b)
	a = m.M
	c = -1
	goto b
m:
	c = 0
	goto b
a:
	t = g + 1
	if t != l6 {
		g = t
		goto d
	}
	goto m
j:
	if l8 == 0 {
		goto l
	}
	goto a
i:
	k = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < s {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = s + 1
n:
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l4+z<<2))) = k
	goto a
g:
	j = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < r {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = r + 1
o:
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	goto a
k:
	H = Fn7643(m, l0, l2, l4, l5, l6, l7, l8)
	a = m.M
	c = H
	goto b
}
func Fn7805(m *base.Module, l0 int32) int32 {
	a := m.M
	var v, c, w, j, g, k, e, b, l, x, y, n, h, z, o, i int32
	var A, B, C, p, q, D, E, F, d, r, s, t, u, f int32
	v = m.G0
	c = v - 16
	m.G0 = c
	w = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(w)
	j = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(j)+132))
	if g == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < k {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = k + 1
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = g
f:
	e = 0
	b = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if b == e {
		f = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 1
h:
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	y = m.G28
	if x != y {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if n == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	z = m.G1
	o = c + 8
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[178])))
	if i != A {
		goto i
	}
	p = 24
j:
	q = *(*int32)(unsafe.Add(a, uint32(h+p)))
	if q == 0 {
		goto c
	}
	D = m.T0[q].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, o, -2147483646, 0)
	a = m.M
	d = D
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto e
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
e:
	if d != 0 {
		goto k
	}
	f = 1
a:
	m.G0 = c + 16
	return f
b:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	F = Fn7732(m, b, c+8, -2147483647)
	a = m.M
	d = F
	goto d
c:
	E = m.Env.PyObject_VectorcallDict(m, h, o, int32(-2147483646), int32(0))
	a = m.M
	d = E
	goto d
i:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(i)+85)))
	if B&8 == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)+28))
	p = C
	goto j
k:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		f = e
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		f = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = e
	goto a
}
func Fn7874(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	d = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	if d != 0 {
		b = d
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto c
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	if f != 0 {
		b = f
		goto a
	}
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g == 0 {
		goto d
	}
	h = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, g, l2)
	a = m.M
	if h != 0 {
		b = h
		goto a
	}
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i == 0 {
		goto e
	}
	j = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, i, l2)
	a = m.M
	if j != 0 {
		b = j
		goto a
	}
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if k == 0 {
		goto f
	}
	l = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, k, l2)
	a = m.M
	if l != 0 {
		b = l
		goto a
	}
f:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n == 0 {
		goto g
	}
	o = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, n, l2)
	a = m.M
	if o != 0 {
		b = o
		goto a
	}
g:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if p == 0 {
		goto h
	}
	q = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, p, l2)
	a = m.M
	if q != 0 {
		b = q
		goto a
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if r == 0 {
		goto i
	}
	s = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, r, l2)
	a = m.M
	if s != 0 {
		b = s
		goto a
	}
i:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if t == 0 {
		goto j
	}
	u = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, t, l2)
	a = m.M
	if u != 0 {
		b = u
		goto a
	}
j:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if v == 0 {
		goto k
	}
	w = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, v, l2)
	a = m.M
	if w != 0 {
		b = w
		goto a
	}
k:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if x == 0 {
		goto l
	}
	y = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, x, l2)
	a = m.M
	if y != 0 {
		b = y
		goto a
	}
l:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if z == 0 {
		goto m
	}
	A = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, z, l2)
	a = m.M
	if A != 0 {
		b = A
		goto a
	}
m:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if B == 0 {
		goto n
	}
	C = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, B, l2)
	a = m.M
	if C != 0 {
		b = C
		goto a
	}
n:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if D == 0 {
		goto o
	}
	E = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, D, l2)
	a = m.M
	if E != 0 {
		b = E
		goto a
	}
o:
	b = 0
a:
	return b
}
func Fn7915(m *base.Module, l0 int32) {
	a := m.M
	var u, v, w, x, y, z, A, b, h, i, c, j, k, d, l, n int32
	var e, o, p, f, q, r, B, s, g, C, t, D int32
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+196))
	if v == 0 {
		goto a
	}
	w = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if w != 0 {
		goto a
	}
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+24))
	if z != x+4255 {
		goto a
	}
	A = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if A != 0 {
		goto g
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto b
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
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
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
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
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		goto d
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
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
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		goto e
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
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
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < q {
		goto f
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	if r != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	B = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[179])))
	if 7 < g {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if C != 36 {
		goto h
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[179]))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(t+927092+g<<2+2908))) = l0
	return
g:
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(s)+160))
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto g
}
func Fn8001(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, g, k, D, l, n, c, E, F, o, p, q, r, b, i, s int32
	var t, G, d, H, I, J, K, L, h, u, v, e, w, x, y, z int32
	var A, B, f int32
	var C int64
	_ = E
	j = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[180])))
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[181])))
	if k < 1 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if D != 16 {
		goto c
	}
	l = m.G1
	n = k + -1
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[181]))) = n
	c = *(*int32)(unsafe.Add(a, uint32(l+927092+n<<2)+2512))
	C = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(c))) = C
	E = m.Env.PyObject_Init(m, c, g)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	b = c
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < s {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = s + 1
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < t {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = t + 1
g:
	G = m.G2
	d = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[182])))
	I = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[183])))
	J = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[184])))
	K = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[185])))
	L = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[186])))
	h = Fn7978(m, H, G+4263, I, b, J, K, L)
	a = m.M
	if h == 0 {
		e = b
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < u {
		f = h
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	if v == 0 {
		A = h
		B = b
		goto d
	}
	f = h
a:
	return f
d:
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	f = A
	goto a
b:
	w = m.G1
	Fn7741(m, w+35069, 282, w+1683)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		f = 0
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	z = 0
	if y != 0 {
		f = z
		goto a
	}
	A = z
	B = e
	goto d
c:
	F = *(*int32)(unsafe.Add(a, uint32(g)+152))
	o = m.T0[F].(func(*base.Module, int32, int32) int32)(m, g, 0)
	a = m.M
	if o != 0 {
		b = o
		goto e
	}
	p = m.G5
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < q {
		e = p
		goto b
	}
	r = m.G5
	*(*int32)(unsafe.Add(a, uint32(r))) = q + 1
	e = r
	goto b
}
func Fn8106(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var q, c, r, s, t, d, u, i, h, v, w, x, j, k, y, z int32
	var f, l, n, A, B, b, g, C, D, E, F, G, H, I, J, K int32
	var o, p, e int32
	_ = t
	q = m.G0
	c = q - 16
	m.G0 = c
	if l0 == 0 {
		goto d
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[189])))
	t = m.Env.PyObject_GetOptionalAttr(m, l0, s, c+4)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	u = m.G1
	i = c + 8
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[190])))
	if h != v {
		goto g
	}
	j = 24
h:
	k = *(*int32)(unsafe.Add(a, uint32(d+j)))
	if k == 0 {
		goto e
	}
	y = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, i, -2147483646, 0)
	a = m.M
	f = y
i:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		b = f
		goto b
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		b = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = f
b:
	if b != 0 {
		goto j
	}
	e = 0
a:
	m.G0 = c + 16
	return e
d:
	B = m.Env.PyDict_New(m)
	a = m.M
	b = B
	goto b
f:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A == 0 {
		goto d
	}
	e = 0
	goto a
e:
	z = m.Env.PyObject_VectorcallDict(m, d, i, int32(-2147483646), int32(0))
	a = m.M
	f = z
	goto i
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h)+85)))
	if w&8 == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+28))
	j = x
	goto h
j:
	g = 0
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[187])))
	E = m.Env.PyObject_SetItem(m, b, D, l4)
	a = m.M
	if E < g {
		goto c
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[188])))
	H = m.Env.PyObject_SetItem(m, b, G, l3)
	a = m.M
	if H < 0 {
		goto c
	}
	if l5 != 0 {
		goto k
	}
	e = b
	goto a
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		e = g
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		e = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	e = g
	goto a
k:
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[191])))
	K = m.Env.PyObject_SetItem(m, b, J, l5)
	a = m.M
	if K <= -1 {
		goto c
	}
	e = b
	goto a
}
func Fn8182(m *base.Module, l0 int32) {
	a := m.M
	var u, v, w, x, y, z, A, b, h, i, c, j, k, d, l, n int32
	var e, o, p, f, q, r, B, s, g, C, t, D int32
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+196))
	if v == 0 {
		goto a
	}
	w = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if w != 0 {
		goto a
	}
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+24))
	if z != x+4446 {
		goto a
	}
	A = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if A != 0 {
		goto g
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto b
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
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
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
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
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		goto d
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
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
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		goto e
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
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
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < q {
		goto f
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	if r != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	B = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[192])))
	if 7 < g {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if C != 28 {
		goto h
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[192]))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(t+930772+g<<2+2540))) = l0
	return
g:
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(s)+160))
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto g
}
func Fn8275(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	d = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	if d != 0 {
		b = d
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto c
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	if f != 0 {
		b = f
		goto a
	}
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g == 0 {
		goto d
	}
	h = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, g, l2)
	a = m.M
	if h != 0 {
		b = h
		goto a
	}
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i == 0 {
		goto e
	}
	j = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, i, l2)
	a = m.M
	if j != 0 {
		b = j
		goto a
	}
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if k == 0 {
		goto f
	}
	l = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, k, l2)
	a = m.M
	if l != 0 {
		b = l
		goto a
	}
f:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n == 0 {
		goto g
	}
	o = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, n, l2)
	a = m.M
	if o != 0 {
		b = o
		goto a
	}
g:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if p == 0 {
		goto h
	}
	q = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, p, l2)
	a = m.M
	if q != 0 {
		b = q
		goto a
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if r == 0 {
		goto i
	}
	s = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, r, l2)
	a = m.M
	if s != 0 {
		b = s
		goto a
	}
i:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if t == 0 {
		goto j
	}
	u = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, t, l2)
	a = m.M
	if u != 0 {
		b = u
		goto a
	}
j:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if v == 0 {
		goto k
	}
	w = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, v, l2)
	a = m.M
	if w != 0 {
		b = w
		goto a
	}
k:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if x == 0 {
		goto l
	}
	y = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, x, l2)
	a = m.M
	if y != 0 {
		b = y
		goto a
	}
l:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if z == 0 {
		goto m
	}
	A = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, z, l2)
	a = m.M
	if A != 0 {
		b = A
		goto a
	}
m:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if B == 0 {
		goto n
	}
	C = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, B, l2)
	a = m.M
	if C != 0 {
		b = C
		goto a
	}
n:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if D == 0 {
		goto o
	}
	E = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, D, l2)
	a = m.M
	if E != 0 {
		b = E
		goto a
	}
o:
	b = 0
a:
	return b
}
func Fn8310(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var u, b, v, w, l, f, g, d, e, n, o, h, i, x, p, q int32
	var y, j, r, k, s, z, A, B, t, C, D, E, F, G, H, c int32
	_ = F
	u = m.G0
	b = u - 16
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+87)))
	if w&4 == 0 {
		goto c
	}
	l = l5 << 2
	f = l2 + l
	g = 0
d:
	d = g << 2
	e = *(*int32)(unsafe.Add(a, uint32(l0+16+d)))
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if n == 0 {
		goto e
	}
	o = n
	h = f + 4
	i = l4 + l
f:
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if x == e {
		goto g
	}
	p = 4
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	if q != 0 {
		o = q
		h = h + p
		i = i + p
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	y = Fn8312(m, e, l2, f, b+12, l7)
	a = m.M
	switch y + 1 {
	case 0:
		goto h
	default:
	case 2:
		goto i
	}
	if l3 == 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	B = m.Env.PyDict_SetItem(m, l3, e, A)
	a = m.M
	if B == 0 {
		goto a
	}
h:
	c = -1
b:
	m.G0 = b + 16
	return c
c:
	if l3 == 0 {
		goto k
	}
	G = Fn8313(m, l0, l2, l3, l4, l5, l7)
	a = m.M
	c = G
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	C = m.G1
	D = m.G15
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = m.Env.PyErr_Format(m, E, C+102900, b)
	a = m.M
	c = -1
	goto b
m:
	c = 0
	goto b
a:
	t = g + 1
	if t != l6 {
		g = t
		goto d
	}
	goto m
j:
	if l8 == 0 {
		goto l
	}
	goto a
i:
	k = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < s {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = s + 1
n:
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l4+z<<2))) = k
	goto a
g:
	j = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < r {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = r + 1
o:
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	goto a
k:
	H = Fn8314(m, l0, l2, l4, l5, l6, l7, l8)
	a = m.M
	c = H
	goto b
}
func Fn8459(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[193])))
	b = m.Env.X_PyObject_GC_New(m, p)
	a = m.M
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	if l3 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = f + 1
b:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < g {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = g + 1
e:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < i {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = i + 1
f:
	if l5 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < j {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = j + 1
c:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l5
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = r & 655
	switch e + -3 {
	case 0:
		goto g
	case 1:
		c = q + 4682
		goto a
	case 2, 3, 4:
		goto d
	case 5:
		goto h
	default:
	}
	if e == 130 {
		goto i
	}
	if e != 642 {
		goto d
	}
	s = m.G2
	c = s + 4683
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 4685
	goto a
d:
	u = m.G1
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+38636)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k <= 1073741823 {
		goto j
	}
	return 0
g:
	c = 0
	goto a
i:
	t = m.G2
	c = t + 4684
	goto a
j:
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn8530(m *base.Module, l0 int32) {
	a := m.M
	var u, v, w, x, y, z, A, b, h, i, c, j, k, d, l, n int32
	var e, o, p, f, q, r, B, s, g, C, t, D int32
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+196))
	if v == 0 {
		goto a
	}
	w = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if w != 0 {
		goto a
	}
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+24))
	if z != x+4690 {
		goto a
	}
	A = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if A != 0 {
		goto g
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto b
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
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
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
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
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		goto d
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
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
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		goto e
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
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
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < q {
		goto f
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	if r != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	B = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[194])))
	if 7 < g {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if C != 28 {
		goto h
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[194]))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(t+934052+g<<2+1108))) = l0
	return
g:
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(s)+160))
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto g
}
func Fn8619(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[195])))
	b = m.Env.X_PyObject_GC_New(m, p)
	a = m.M
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	if l2 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = f + 1
b:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
e:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < i {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = i + 1
f:
	if l4 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < j {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = j + 1
c:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l4
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = r & 655
	switch e + -3 {
	case 0:
		goto g
	case 1:
		c = q + 4767
		goto a
	case 2, 3, 4:
		goto d
	case 5:
		goto h
	default:
	}
	if e == 130 {
		goto i
	}
	if e != 642 {
		goto d
	}
	s = m.G2
	c = s + 4768
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 4770
	goto a
d:
	u = m.G1
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+38636)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k <= 1073741823 {
		goto j
	}
	return 0
g:
	c = 0
	goto a
i:
	t = m.G2
	c = t + 4769
	goto a
j:
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn8713(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var q, c, r, s, t, d, u, i, h, v, w, x, j, k, y, z int32
	var f, l, n, A, B, b, g, C, D, E, F, G, H, I, J, K int32
	var o, p, e int32
	_ = t
	q = m.G0
	c = q - 16
	m.G0 = c
	if l0 == 0 {
		goto d
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[198])))
	t = m.Env.PyObject_GetOptionalAttr(m, l0, s, c+4)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	u = m.G1
	i = c + 8
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[199])))
	if h != v {
		goto g
	}
	j = 24
h:
	k = *(*int32)(unsafe.Add(a, uint32(d+j)))
	if k == 0 {
		goto e
	}
	y = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, i, -2147483646, 0)
	a = m.M
	f = y
i:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		b = f
		goto b
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		b = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = f
b:
	if b != 0 {
		goto j
	}
	e = 0
a:
	m.G0 = c + 16
	return e
d:
	B = m.Env.PyDict_New(m)
	a = m.M
	b = B
	goto b
f:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A == 0 {
		goto d
	}
	e = 0
	goto a
e:
	z = m.Env.PyObject_VectorcallDict(m, d, i, int32(-2147483646), int32(0))
	a = m.M
	f = z
	goto i
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h)+85)))
	if w&8 == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+28))
	j = x
	goto h
j:
	g = 0
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[196])))
	E = m.Env.PyObject_SetItem(m, b, D, l4)
	a = m.M
	if E < g {
		goto c
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[197])))
	H = m.Env.PyObject_SetItem(m, b, G, l3)
	a = m.M
	if H < 0 {
		goto c
	}
	if l5 != 0 {
		goto k
	}
	e = b
	goto a
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		e = g
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		e = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	e = g
	goto a
k:
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[200])))
	K = m.Env.PyObject_SetItem(m, b, J, l5)
	a = m.M
	if K <= -1 {
		goto c
	}
	e = b
	goto a
}
func Fn8715(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[199])))
	b = m.Env.X_PyObject_GC_New(m, p)
	a = m.M
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	if l3 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = f + 1
b:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < g {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = g + 1
e:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < i {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = i + 1
f:
	if l5 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < j {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = j + 1
c:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l5
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = r & 655
	switch e + -3 {
	case 0:
		goto g
	case 1:
		c = q + 4803
		goto a
	case 2, 3, 4:
		goto d
	case 5:
		goto h
	default:
	}
	if e == 130 {
		goto i
	}
	if e != 642 {
		goto d
	}
	s = m.G2
	c = s + 4804
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 4806
	goto a
d:
	u = m.G1
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+38636)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k <= 1073741823 {
		goto j
	}
	return 0
g:
	c = 0
	goto a
i:
	t = m.G2
	c = t + 4805
	goto a
j:
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn8781(m *base.Module, l0 int32) int32 {
	a := m.M
	var v, c, w, j, g, k, e, b, l, x, y, n, h, z, o, i int32
	var A, B, C, p, q, D, E, F, d, r, s, t, u, f int32
	v = m.G0
	c = v - 16
	m.G0 = c
	w = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(w)
	j = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(j)+132))
	if g == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < k {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = k + 1
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = g
f:
	e = 0
	b = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if b == e {
		f = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 1
h:
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	y = m.G28
	if x != y {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if n == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	z = m.G1
	o = c + 8
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[199])))
	if i != A {
		goto i
	}
	p = 24
j:
	q = *(*int32)(unsafe.Add(a, uint32(h+p)))
	if q == 0 {
		goto c
	}
	D = m.T0[q].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, o, -2147483646, 0)
	a = m.M
	d = D
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto e
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
e:
	if d != 0 {
		goto k
	}
	f = 1
a:
	m.G0 = c + 16
	return f
b:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	F = Fn8722(m, b, c+8, -2147483647)
	a = m.M
	d = F
	goto d
c:
	E = m.Env.PyObject_VectorcallDict(m, h, o, int32(-2147483646), int32(0))
	a = m.M
	d = E
	goto d
i:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(i)+85)))
	if B&8 == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)+28))
	p = C
	goto j
k:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		f = e
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		f = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = e
	goto a
}
func Fn9058(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var u, b, v, w, l, f, g, d, e, n, o, h, i, x, p, q int32
	var y, j, r, k, s, z, A, B, t, C, D, E, F, G, H, c int32
	_ = F
	u = m.G0
	b = u - 16
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+87)))
	if w&4 == 0 {
		goto c
	}
	l = l5 << 2
	f = l2 + l
	g = 0
d:
	d = g << 2
	e = *(*int32)(unsafe.Add(a, uint32(l0+16+d)))
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if n == 0 {
		goto e
	}
	o = n
	h = f + 4
	i = l4 + l
f:
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if x == e {
		goto g
	}
	p = 4
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	if q != 0 {
		o = q
		h = h + p
		i = i + p
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	y = Fn9059(m, e, l2, f, b+12, l7)
	a = m.M
	switch y + 1 {
	case 0:
		goto h
	default:
	case 2:
		goto i
	}
	if l3 == 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	B = m.Env.PyDict_SetItem(m, l3, e, A)
	a = m.M
	if B == 0 {
		goto a
	}
h:
	c = -1
b:
	m.G0 = b + 16
	return c
c:
	if l3 == 0 {
		goto k
	}
	G = Fn9060(m, l0, l2, l3, l4, l5, l7)
	a = m.M
	c = G
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	C = m.G1
	D = m.G15
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = m.Env.PyErr_Format(m, E, C+102900, b)
	a = m.M
	c = -1
	goto b
m:
	c = 0
	goto b
a:
	t = g + 1
	if t != l6 {
		g = t
		goto d
	}
	goto m
j:
	if l8 == 0 {
		goto l
	}
	goto a
i:
	k = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < s {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = s + 1
n:
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l4+z<<2))) = k
	goto a
g:
	j = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < r {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = r + 1
o:
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	goto a
k:
	H = Fn9061(m, l0, l2, l4, l5, l6, l7, l8)
	a = m.M
	c = H
	goto b
}
func Fn9126(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[201])))
	b = m.Env.X_PyObject_GC_New(m, p)
	a = m.M
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	if l2 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = f + 1
b:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
e:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < i {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = i + 1
f:
	if l4 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < j {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = j + 1
c:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l4
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = r & 655
	switch e + -3 {
	case 0:
		goto g
	case 1:
		c = q + 5068
		goto a
	case 2, 3, 4:
		goto d
	case 5:
		goto h
	default:
	}
	if e == 130 {
		goto i
	}
	if e != 642 {
		goto d
	}
	s = m.G2
	c = s + 5069
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 5071
	goto a
d:
	u = m.G1
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+38636)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k <= 1073741823 {
		goto j
	}
	return 0
g:
	c = 0
	goto a
i:
	t = m.G2
	c = t + 5070
	goto a
j:
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn9280(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var q, c, r, s, t, d, u, i, h, v, w, x, j, k, y, z int32
	var f, l, n, A, B, b, g, C, D, E, F, G, H, I, J, K int32
	var o, p, e int32
	_ = t
	q = m.G0
	c = q - 16
	m.G0 = c
	if l0 == 0 {
		goto d
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[204])))
	t = m.Env.PyObject_GetOptionalAttr(m, l0, s, c+4)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	u = m.G1
	i = c + 8
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[205])))
	if h != v {
		goto g
	}
	j = 24
h:
	k = *(*int32)(unsafe.Add(a, uint32(d+j)))
	if k == 0 {
		goto e
	}
	y = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, i, -2147483646, 0)
	a = m.M
	f = y
i:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		b = f
		goto b
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		b = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = f
b:
	if b != 0 {
		goto j
	}
	e = 0
a:
	m.G0 = c + 16
	return e
d:
	B = m.Env.PyDict_New(m)
	a = m.M
	b = B
	goto b
f:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A == 0 {
		goto d
	}
	e = 0
	goto a
e:
	z = m.Env.PyObject_VectorcallDict(m, d, i, int32(-2147483646), int32(0))
	a = m.M
	f = z
	goto i
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h)+85)))
	if w&8 == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+28))
	j = x
	goto h
j:
	g = 0
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[202])))
	E = m.Env.PyObject_SetItem(m, b, D, l4)
	a = m.M
	if E < g {
		goto c
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[203])))
	H = m.Env.PyObject_SetItem(m, b, G, l3)
	a = m.M
	if H < 0 {
		goto c
	}
	if l5 != 0 {
		goto k
	}
	e = b
	goto a
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		e = g
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		e = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	e = g
	goto a
k:
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[206])))
	K = m.Env.PyObject_SetItem(m, b, J, l5)
	a = m.M
	if K <= -1 {
		goto c
	}
	e = b
	goto a
}
func Fn9372(m *base.Module, l0 int32) {
	a := m.M
	var u, v, w, x, y, z, A, b, h, i, c, j, k, d, l, n int32
	var e, o, p, f, q, r, B, s, g, C, t, D int32
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+196))
	if v == 0 {
		goto a
	}
	w = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if w != 0 {
		goto a
	}
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+24))
	if z != x+5154 {
		goto a
	}
	A = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if A != 0 {
		goto g
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto b
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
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
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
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
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		goto d
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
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
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		goto e
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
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
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < q {
		goto f
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	if r != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	B = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[207])))
	if 7 < g {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if C != 28 {
		goto h
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[207]))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(t+941972+g<<2+2492))) = l0
	return
g:
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(s)+160))
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto g
}
func Fn9548(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[208])))
	b = m.Env.X_PyObject_GC_New(m, p)
	a = m.M
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	if l2 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = f + 1
b:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
e:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < i {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = i + 1
f:
	if l4 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < j {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = j + 1
c:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l4
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = r & 655
	switch e + -3 {
	case 0:
		goto g
	case 1:
		c = q + 5307
		goto a
	case 2, 3, 4:
		goto d
	case 5:
		goto h
	default:
	}
	if e == 130 {
		goto i
	}
	if e != 642 {
		goto d
	}
	s = m.G2
	c = s + 5308
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 5310
	goto a
d:
	u = m.G1
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+38636)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k <= 1073741823 {
		goto j
	}
	return 0
g:
	c = 0
	goto a
i:
	t = m.G2
	c = t + 5309
	goto a
j:
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn9625(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var u, b, v, w, l, f, g, d, e, n, o, h, i, x, p, q int32
	var y, j, r, k, s, z, A, B, t, C, D, E, F, G, H, c int32
	_ = F
	u = m.G0
	b = u - 16
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+87)))
	if w&4 == 0 {
		goto c
	}
	l = l5 << 2
	f = l2 + l
	g = 0
d:
	d = g << 2
	e = *(*int32)(unsafe.Add(a, uint32(l0+16+d)))
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if n == 0 {
		goto e
	}
	o = n
	h = f + 4
	i = l4 + l
f:
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if x == e {
		goto g
	}
	p = 4
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	if q != 0 {
		o = q
		h = h + p
		i = i + p
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	y = Fn9626(m, e, l2, f, b+12, l7)
	a = m.M
	switch y + 1 {
	case 0:
		goto h
	default:
	case 2:
		goto i
	}
	if l3 == 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	B = m.Env.PyDict_SetItem(m, l3, e, A)
	a = m.M
	if B == 0 {
		goto a
	}
h:
	c = -1
b:
	m.G0 = b + 16
	return c
c:
	if l3 == 0 {
		goto k
	}
	G = Fn9627(m, l0, l2, l3, l4, l5, l7)
	a = m.M
	c = G
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	C = m.G1
	D = m.G15
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = m.Env.PyErr_Format(m, E, C+102900, b)
	a = m.M
	c = -1
	goto b
m:
	c = 0
	goto b
a:
	t = g + 1
	if t != l6 {
		g = t
		goto d
	}
	goto m
j:
	if l8 == 0 {
		goto l
	}
	goto a
i:
	k = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < s {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = s + 1
n:
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l4+z<<2))) = k
	goto a
g:
	j = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < r {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = r + 1
o:
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	goto a
k:
	H = Fn9628(m, l0, l2, l4, l5, l6, l7, l8)
	a = m.M
	c = H
	goto b
}
func Fn9657(m *base.Module) int32 {
	a := m.M
	var k, C, l, f, D, n, E, F, b, o, d, G, g, h, p, H int32
	var q, i, r, I, J, s, t, u, K, L, N, O, P, Q, R, v int32
	var S, T, j, w, x, y, c, U, V, z, A, B, W, e int32
	k = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[209])))
	l = *(*int32)(unsafe.Add(a, uint32(C)))
	f = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[210])))
	D = *(*int32)(unsafe.Add(a, uint32(f)+4))
	n = *(*int32)(unsafe.Add(a, uint32(D)+72))
	if n == 0 {
		goto f
	}
	E = m.T0[n].(func(*base.Module, int32, int32) int32)(m, f, l)
	a = m.M
	b = E
g:
	o = -1
	if b == 0 {
		e = o
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	G = m.G39
	if d == G {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if g != 0 {
		goto h
	}
	h = d
i:
	if h == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(h)+128))
	H = m.G39
	if p != H {
		h = p
		goto i
	}
d:
	t = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[211]))) = K
	L = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[212]))) = L & -113
	c = b
b:
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[213])))
	if V == 0 {
		goto j
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		e = z
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		e = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return 0
f:
	F = m.Env.PyObject_GetAttr(m, f, l)
	a = m.M
	b = F
	goto g
a:
	return e
c:
	N = m.G19
	if d == N {
		goto k
	}
	O = m.G19
	P = m.Env.PyType_IsSubtype(m, d, O)
	a = m.M
	if P == 0 {
		c = b
		goto b
	}
k:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+8)))
	if R&32 != 0 {
		c = b
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if v == 0 {
		c = b
		goto b
	}
	S = m.G5
	if v == S {
		c = b
		goto b
	}
	T = m.G1
	j = 0
	w = m.Env.PyCMethod_New(m, T+821528, b, j, j)
	a = m.M
	if w == j {
		e = o
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < x {
		goto e
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if y != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
e:
	c = w
	goto b
h:
	q = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if q < 1 {
		goto c
	}
	i = g + 16
	r = q
l:
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	J = m.G39
	if I == J {
		goto d
	}
	s = r + -1
	if s == 0 {
		goto c
	}
	i = i + 4
	r = s
	goto l
j:
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[213]))) = c
	e = 0
	goto a
}
func Fn9717(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var q, c, r, s, t, d, u, i, h, v, w, x, j, k, y, z int32
	var f, l, n, A, B, b, g, C, D, E, F, G, H, I, J, K int32
	var o, p, e int32
	_ = t
	q = m.G0
	c = q - 16
	m.G0 = c
	if l0 == 0 {
		goto d
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[216])))
	t = m.Env.PyObject_GetOptionalAttr(m, l0, s, c+4)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	u = m.G1
	i = c + 8
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[217])))
	if h != v {
		goto g
	}
	j = 24
h:
	k = *(*int32)(unsafe.Add(a, uint32(d+j)))
	if k == 0 {
		goto e
	}
	y = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, i, -2147483646, 0)
	a = m.M
	f = y
i:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		b = f
		goto b
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		b = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = f
b:
	if b != 0 {
		goto j
	}
	e = 0
a:
	m.G0 = c + 16
	return e
d:
	B = m.Env.PyDict_New(m)
	a = m.M
	b = B
	goto b
f:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A == 0 {
		goto d
	}
	e = 0
	goto a
e:
	z = m.Env.PyObject_VectorcallDict(m, d, i, int32(-2147483646), int32(0))
	a = m.M
	f = z
	goto i
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h)+85)))
	if w&8 == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+28))
	j = x
	goto h
j:
	g = 0
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[214])))
	E = m.Env.PyObject_SetItem(m, b, D, l4)
	a = m.M
	if E < g {
		goto c
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[215])))
	H = m.Env.PyObject_SetItem(m, b, G, l3)
	a = m.M
	if H < 0 {
		goto c
	}
	if l5 != 0 {
		goto k
	}
	e = b
	goto a
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		e = g
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		e = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	e = g
	goto a
k:
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[218])))
	K = m.Env.PyObject_SetItem(m, b, J, l5)
	a = m.M
	if K <= -1 {
		goto c
	}
	e = b
	goto a
}
func Fn9756(m *base.Module, l0 int32) {
	a := m.M
	var u, v, w, x, y, z, A, b, h, i, c, j, k, d, l, n int32
	var e, o, p, f, q, r, B, s, g, C, t, D int32
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+196))
	if v == 0 {
		goto a
	}
	w = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if w != 0 {
		goto a
	}
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+24))
	if z != x+5385 {
		goto a
	}
	A = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if A != 0 {
		goto g
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto b
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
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
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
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
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		goto d
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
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
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		goto e
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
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
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < q {
		goto f
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	if r != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	B = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[219])))
	if 7 < g {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if C != 28 {
		goto h
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[219]))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(t+945556+g<<2+3224))) = l0
	return
g:
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(s)+160))
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto g
}
func Fn9802(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var u, b, v, w, l, f, g, d, e, n, o, h, i, x, p, q int32
	var y, j, r, k, s, z, A, B, t, C, D, E, F, G, H, c int32
	_ = F
	u = m.G0
	b = u - 16
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+87)))
	if w&4 == 0 {
		goto c
	}
	l = l5 << 2
	f = l2 + l
	g = 0
d:
	d = g << 2
	e = *(*int32)(unsafe.Add(a, uint32(l0+16+d)))
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if n == 0 {
		goto e
	}
	o = n
	h = f + 4
	i = l4 + l
f:
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if x == e {
		goto g
	}
	p = 4
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	if q != 0 {
		o = q
		h = h + p
		i = i + p
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	y = Fn9803(m, e, l2, f, b+12, l7)
	a = m.M
	switch y + 1 {
	case 0:
		goto h
	default:
	case 2:
		goto i
	}
	if l3 == 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	B = m.Env.PyDict_SetItem(m, l3, e, A)
	a = m.M
	if B == 0 {
		goto a
	}
h:
	c = -1
b:
	m.G0 = b + 16
	return c
c:
	if l3 == 0 {
		goto k
	}
	G = Fn9804(m, l0, l2, l3, l4, l5, l7)
	a = m.M
	c = G
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	C = m.G1
	D = m.G15
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = m.Env.PyErr_Format(m, E, C+102900, b)
	a = m.M
	c = -1
	goto b
m:
	c = 0
	goto b
a:
	t = g + 1
	if t != l6 {
		g = t
		goto d
	}
	goto m
j:
	if l8 == 0 {
		goto l
	}
	goto a
i:
	k = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < s {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = s + 1
n:
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l4+z<<2))) = k
	goto a
g:
	j = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < r {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = r + 1
o:
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	goto a
k:
	H = Fn9805(m, l0, l2, l4, l5, l6, l7, l8)
	a = m.M
	c = H
	goto b
}
func Fn9990(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[220])))
	b = m.Env.X_PyObject_GC_New(m, p)
	a = m.M
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	if l2 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = f + 1
b:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
e:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < i {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = i + 1
f:
	if l4 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < j {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = j + 1
c:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l4
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = r & 655
	switch e + -3 {
	case 0:
		goto g
	case 1:
		c = q + 5560
		goto a
	case 2, 3, 4:
		goto d
	case 5:
		goto h
	default:
	}
	if e == 130 {
		goto i
	}
	if e != 642 {
		goto d
	}
	s = m.G2
	c = s + 5561
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 5563
	goto a
d:
	u = m.G1
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+38636)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k <= 1073741823 {
		goto j
	}
	return 0
g:
	c = 0
	goto a
i:
	t = m.G2
	c = t + 5562
	goto a
j:
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn10059(m *base.Module) int32 {
	a := m.M
	var q, b, e, r, s, g, h, t, i, f, u, v, j, c, w, x int32
	var y, z, A, B, C, k, l, n, d, D, E, F, G, H, I, o int32
	var p int32
	var J int64
	q = m.G0
	b = q - 32
	m.G0 = b
	e = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	s = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	g = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[223]))) = g
	if g == 0 {
		goto a
	}
	h = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	i = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[224]))) = i
	if i == 0 {
		goto a
	}
	f = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	v = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	j = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[226]))) = j
	if j == 0 {
		goto a
	}
	c = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	x = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	z = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	A = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	B = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B
	C = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	k = m.Env.PyTuple_FromArray(m, b, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[234]))) = k
	if k == 0 {
		goto a
	}
	l = m.G1
	J = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[235])))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	n = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[236]))) = n
	if n == 0 {
		goto a
	}
	d = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	E = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E
	F = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	G = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G
	H = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H
	I = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = I
	o = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[243]))) = o
	if o != 0 {
		p = 0
		goto b
	}
a:
	p = -1
b:
	m.G0 = b + 32
	return p
}
func Fn10070(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[244])))
	b = m.Env.X_PyObject_GC_New(m, p)
	a = m.M
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	if l2 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = f + 1
b:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
e:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < i {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = i + 1
f:
	if l4 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < j {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = j + 1
c:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l4
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = r & 655
	switch e + -3 {
	case 0:
		goto g
	case 1:
		c = q + 5595
		goto a
	case 2, 3, 4:
		goto d
	case 5:
		goto h
	default:
	}
	if e == 130 {
		goto i
	}
	if e != 642 {
		goto d
	}
	s = m.G2
	c = s + 5596
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 5598
	goto a
d:
	u = m.G1
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+38636)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k <= 1073741823 {
		goto j
	}
	return 0
g:
	c = 0
	goto a
i:
	t = m.G2
	c = t + 5597
	goto a
j:
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn10076(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var q, c, r, s, t, d, u, i, h, v, w, x, j, k, y, z int32
	var f, l, n, A, B, b, g, C, D, E, F, G, H, I, J, K int32
	var o, p, e int32
	_ = t
	q = m.G0
	c = q - 16
	m.G0 = c
	if l0 == 0 {
		goto d
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[247])))
	t = m.Env.PyObject_GetOptionalAttr(m, l0, s, c+4)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	u = m.G1
	i = c + 8
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[244])))
	if h != v {
		goto g
	}
	j = 24
h:
	k = *(*int32)(unsafe.Add(a, uint32(d+j)))
	if k == 0 {
		goto e
	}
	y = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, i, -2147483646, 0)
	a = m.M
	f = y
i:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		b = f
		goto b
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		b = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = f
b:
	if b != 0 {
		goto j
	}
	e = 0
a:
	m.G0 = c + 16
	return e
d:
	B = m.Env.PyDict_New(m)
	a = m.M
	b = B
	goto b
f:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A == 0 {
		goto d
	}
	e = 0
	goto a
e:
	z = m.Env.PyObject_VectorcallDict(m, d, i, int32(-2147483646), int32(0))
	a = m.M
	f = z
	goto i
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h)+85)))
	if w&8 == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+28))
	j = x
	goto h
j:
	g = 0
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[245])))
	E = m.Env.PyObject_SetItem(m, b, D, l4)
	a = m.M
	if E < g {
		goto c
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[246])))
	H = m.Env.PyObject_SetItem(m, b, G, l3)
	a = m.M
	if H < 0 {
		goto c
	}
	if l5 != 0 {
		goto k
	}
	e = b
	goto a
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		e = g
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		e = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	e = g
	goto a
k:
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[248])))
	K = m.Env.PyObject_SetItem(m, b, J, l5)
	a = m.M
	if K <= -1 {
		goto c
	}
	e = b
	goto a
}
func Fn10233(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[249])))
	b = m.Env.X_PyObject_GC_New(m, p)
	a = m.M
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	if l2 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = f + 1
b:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
e:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < i {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = i + 1
f:
	if l4 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < j {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = j + 1
c:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l4
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = r & 655
	switch e + -3 {
	case 0:
		goto g
	case 1:
		c = q + 5678
		goto a
	case 2, 3, 4:
		goto d
	case 5:
		goto h
	default:
	}
	if e == 130 {
		goto i
	}
	if e != 642 {
		goto d
	}
	s = m.G2
	c = s + 5679
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 5681
	goto a
d:
	u = m.G1
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+38636)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k <= 1073741823 {
		goto j
	}
	return 0
g:
	c = 0
	goto a
i:
	t = m.G2
	c = t + 5680
	goto a
j:
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn10328(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var q, c, r, s, t, d, u, i, h, v, w, x, j, k, y, z int32
	var f, l, n, A, B, b, g, C, D, E, F, G, H, I, J, K int32
	var o, p, e int32
	_ = t
	q = m.G0
	c = q - 16
	m.G0 = c
	if l0 == 0 {
		goto d
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[252])))
	t = m.Env.PyObject_GetOptionalAttr(m, l0, s, c+4)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	u = m.G1
	i = c + 8
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[253])))
	if h != v {
		goto g
	}
	j = 24
h:
	k = *(*int32)(unsafe.Add(a, uint32(d+j)))
	if k == 0 {
		goto e
	}
	y = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, i, -2147483646, 0)
	a = m.M
	f = y
i:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		b = f
		goto b
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		b = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = f
b:
	if b != 0 {
		goto j
	}
	e = 0
a:
	m.G0 = c + 16
	return e
d:
	B = m.Env.PyDict_New(m)
	a = m.M
	b = B
	goto b
f:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A == 0 {
		goto d
	}
	e = 0
	goto a
e:
	z = m.Env.PyObject_VectorcallDict(m, d, i, int32(-2147483646), int32(0))
	a = m.M
	f = z
	goto i
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h)+85)))
	if w&8 == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+28))
	j = x
	goto h
j:
	g = 0
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[250])))
	E = m.Env.PyObject_SetItem(m, b, D, l4)
	a = m.M
	if E < g {
		goto c
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[251])))
	H = m.Env.PyObject_SetItem(m, b, G, l3)
	a = m.M
	if H < 0 {
		goto c
	}
	if l5 != 0 {
		goto k
	}
	e = b
	goto a
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		e = g
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		e = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	e = g
	goto a
k:
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[254])))
	K = m.Env.PyObject_SetItem(m, b, J, l5)
	a = m.M
	if K <= -1 {
		goto c
	}
	e = b
	goto a
}
func Fn10470(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var u, b, v, w, l, f, g, d, e, n, o, h, i, x, p, q int32
	var y, j, r, k, s, z, A, B, t, C, D, E, F, G, H, c int32
	_ = F
	u = m.G0
	b = u - 16
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+87)))
	if w&4 == 0 {
		goto c
	}
	l = l5 << 2
	f = l2 + l
	g = 0
d:
	d = g << 2
	e = *(*int32)(unsafe.Add(a, uint32(l0+16+d)))
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if n == 0 {
		goto e
	}
	o = n
	h = f + 4
	i = l4 + l
f:
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if x == e {
		goto g
	}
	p = 4
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	if q != 0 {
		o = q
		h = h + p
		i = i + p
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	y = Fn10471(m, e, l2, f, b+12, l7)
	a = m.M
	switch y + 1 {
	case 0:
		goto h
	default:
	case 2:
		goto i
	}
	if l3 == 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	B = m.Env.PyDict_SetItem(m, l3, e, A)
	a = m.M
	if B == 0 {
		goto a
	}
h:
	c = -1
b:
	m.G0 = b + 16
	return c
c:
	if l3 == 0 {
		goto k
	}
	G = Fn10472(m, l0, l2, l3, l4, l5, l7)
	a = m.M
	c = G
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	C = m.G1
	D = m.G15
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = m.Env.PyErr_Format(m, E, C+102900, b)
	a = m.M
	c = -1
	goto b
m:
	c = 0
	goto b
a:
	t = g + 1
	if t != l6 {
		g = t
		goto d
	}
	goto m
j:
	if l8 == 0 {
		goto l
	}
	goto a
i:
	k = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < s {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = s + 1
n:
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l4+z<<2))) = k
	goto a
g:
	j = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < r {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = r + 1
o:
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	goto a
k:
	H = Fn10473(m, l0, l2, l4, l5, l6, l7, l8)
	a = m.M
	c = H
	goto b
}
func Fn10639(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[255])))
	b = m.Env.X_PyObject_GC_New(m, p)
	a = m.M
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	if l3 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = f + 1
b:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < g {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = g + 1
e:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < i {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = i + 1
f:
	if l5 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < j {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = j + 1
c:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l5
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = r & 655
	switch e + -3 {
	case 0:
		goto g
	case 1:
		c = q + 5911
		goto a
	case 2, 3, 4:
		goto d
	case 5:
		goto h
	default:
	}
	if e == 130 {
		goto i
	}
	if e != 642 {
		goto d
	}
	s = m.G2
	c = s + 5912
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 5914
	goto a
d:
	u = m.G1
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+38636)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k <= 1073741823 {
		goto j
	}
	return 0
g:
	c = 0
	goto a
i:
	t = m.G2
	c = t + 5913
	goto a
j:
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn10883(m *base.Module) int32 {
	a := m.M
	var k, C, l, f, D, n, E, F, b, o, d, G, g, h, p, H int32
	var q, i, r, I, J, s, t, u, K, L, N, O, P, Q, R, v int32
	var S, T, j, w, x, y, c, U, V, z, A, B, W, e int32
	k = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[256])))
	l = *(*int32)(unsafe.Add(a, uint32(C)))
	f = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[257])))
	D = *(*int32)(unsafe.Add(a, uint32(f)+4))
	n = *(*int32)(unsafe.Add(a, uint32(D)+72))
	if n == 0 {
		goto f
	}
	E = m.T0[n].(func(*base.Module, int32, int32) int32)(m, f, l)
	a = m.M
	b = E
g:
	o = -1
	if b == 0 {
		e = o
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	G = m.G39
	if d == G {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if g != 0 {
		goto h
	}
	h = d
i:
	if h == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(h)+128))
	H = m.G39
	if p != H {
		h = p
		goto i
	}
d:
	t = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[258]))) = K
	L = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[259]))) = L & -113
	c = b
b:
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[260])))
	if V == 0 {
		goto j
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		e = z
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		e = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return 0
f:
	F = m.Env.PyObject_GetAttr(m, f, l)
	a = m.M
	b = F
	goto g
a:
	return e
c:
	N = m.G19
	if d == N {
		goto k
	}
	O = m.G19
	P = m.Env.PyType_IsSubtype(m, d, O)
	a = m.M
	if P == 0 {
		c = b
		goto b
	}
k:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+8)))
	if R&32 != 0 {
		c = b
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if v == 0 {
		c = b
		goto b
	}
	S = m.G5
	if v == S {
		c = b
		goto b
	}
	T = m.G1
	j = 0
	w = m.Env.PyCMethod_New(m, T+838240, b, j, j)
	a = m.M
	if w == j {
		e = o
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < x {
		goto e
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if y != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
e:
	c = w
	goto b
h:
	q = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if q < 1 {
		goto c
	}
	i = g + 16
	r = q
l:
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	J = m.G39
	if I == J {
		goto d
	}
	s = r + -1
	if s == 0 {
		goto c
	}
	i = i + 4
	r = s
	goto l
j:
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[260]))) = c
	e = 0
	goto a
}
func Fn10897(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[261])))
	b = m.Env.X_PyObject_GC_New(m, p)
	a = m.M
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	if l2 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = f + 1
b:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
e:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < i {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = i + 1
f:
	if l4 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < j {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = j + 1
c:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l4
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = r & 655
	switch e + -3 {
	case 0:
		goto g
	case 1:
		c = q + 6041
		goto a
	case 2, 3, 4:
		goto d
	case 5:
		goto h
	default:
	}
	if e == 130 {
		goto i
	}
	if e != 642 {
		goto d
	}
	s = m.G2
	c = s + 6042
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 6044
	goto a
d:
	u = m.G1
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+38636)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k <= 1073741823 {
		goto j
	}
	return 0
g:
	c = 0
	goto a
i:
	t = m.G2
	c = t + 6043
	goto a
j:
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn10984(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var q, c, r, s, t, d, u, i, h, v, w, x, j, k, y, z int32
	var f, l, n, A, B, b, g, C, D, E, F, G, H, I, J, K int32
	var o, p, e int32
	_ = t
	q = m.G0
	c = q - 16
	m.G0 = c
	if l0 == 0 {
		goto d
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[264])))
	t = m.Env.PyObject_GetOptionalAttr(m, l0, s, c+4)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	u = m.G1
	i = c + 8
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[265])))
	if h != v {
		goto g
	}
	j = 24
h:
	k = *(*int32)(unsafe.Add(a, uint32(d+j)))
	if k == 0 {
		goto e
	}
	y = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, i, -2147483646, 0)
	a = m.M
	f = y
i:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		b = f
		goto b
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		b = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = f
b:
	if b != 0 {
		goto j
	}
	e = 0
a:
	m.G0 = c + 16
	return e
d:
	B = m.Env.PyDict_New(m)
	a = m.M
	b = B
	goto b
f:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A == 0 {
		goto d
	}
	e = 0
	goto a
e:
	z = m.Env.PyObject_VectorcallDict(m, d, i, int32(-2147483646), int32(0))
	a = m.M
	f = z
	goto i
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h)+85)))
	if w&8 == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+28))
	j = x
	goto h
j:
	g = 0
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[262])))
	E = m.Env.PyObject_SetItem(m, b, D, l4)
	a = m.M
	if E < g {
		goto c
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[263])))
	H = m.Env.PyObject_SetItem(m, b, G, l3)
	a = m.M
	if H < 0 {
		goto c
	}
	if l5 != 0 {
		goto k
	}
	e = b
	goto a
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		e = g
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		e = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	e = g
	goto a
k:
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[266])))
	K = m.Env.PyObject_SetItem(m, b, J, l5)
	a = m.M
	if K <= -1 {
		goto c
	}
	e = b
	goto a
}
func Fn11052(m *base.Module, l0 int32) {
	a := m.M
	var u, v, w, x, y, z, A, b, h, i, c, j, k, d, l, n int32
	var e, o, p, f, q, r, B, s, g, C, t, D int32
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+196))
	if v == 0 {
		goto a
	}
	w = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if w != 0 {
		goto a
	}
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+24))
	if z != x+6085 {
		goto a
	}
	A = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if A != 0 {
		goto g
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto b
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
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
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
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
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		goto d
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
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
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		goto e
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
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
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < q {
		goto f
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	if r != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	B = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[267])))
	if 7 < g {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if C != 40 {
		goto h
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[267]))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(t+958852+g<<2+1644))) = l0
	return
g:
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(s)+160))
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto g
}
func Fn11072(m *base.Module, l0 int32) {
	a := m.M
	var u, v, w, x, y, z, A, b, h, i, c, j, k, d, l, n int32
	var e, o, p, f, q, r, B, s, g, C, t, D int32
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+196))
	if v == 0 {
		goto a
	}
	w = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if w != 0 {
		goto a
	}
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+24))
	if z != x+6093 {
		goto a
	}
	A = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if A != 0 {
		goto g
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto b
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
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
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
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
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		goto d
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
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
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		goto e
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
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
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < q {
		goto f
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	if r != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	B = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[268])))
	if 7 < g {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if C != 40 {
		goto h
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[268]))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(t+958852+g<<2+1788))) = l0
	return
g:
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(s)+160))
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto g
}
func Fn11118(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var u, b, v, w, l, f, g, d, e, n, o, h, i, x, p, q int32
	var y, j, r, k, s, z, A, B, t, C, D, E, F, G, H, c int32
	_ = F
	u = m.G0
	b = u - 16
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+87)))
	if w&4 == 0 {
		goto c
	}
	l = l5 << 2
	f = l2 + l
	g = 0
d:
	d = g << 2
	e = *(*int32)(unsafe.Add(a, uint32(l0+16+d)))
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if n == 0 {
		goto e
	}
	o = n
	h = f + 4
	i = l4 + l
f:
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if x == e {
		goto g
	}
	p = 4
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	if q != 0 {
		o = q
		h = h + p
		i = i + p
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	y = Fn11122(m, e, l2, f, b+12, l7)
	a = m.M
	switch y + 1 {
	case 0:
		goto h
	default:
	case 2:
		goto i
	}
	if l3 == 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	B = m.Env.PyDict_SetItem(m, l3, e, A)
	a = m.M
	if B == 0 {
		goto a
	}
h:
	c = -1
b:
	m.G0 = b + 16
	return c
c:
	if l3 == 0 {
		goto k
	}
	G = Fn11123(m, l0, l2, l3, l4, l5, l7)
	a = m.M
	c = G
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	C = m.G1
	D = m.G15
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = m.Env.PyErr_Format(m, E, C+102900, b)
	a = m.M
	c = -1
	goto b
m:
	c = 0
	goto b
a:
	t = g + 1
	if t != l6 {
		g = t
		goto d
	}
	goto m
j:
	if l8 == 0 {
		goto l
	}
	goto a
i:
	k = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < s {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = s + 1
n:
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l4+z<<2))) = k
	goto a
g:
	j = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < r {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = r + 1
o:
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	goto a
k:
	H = Fn11124(m, l0, l2, l4, l5, l6, l7, l8)
	a = m.M
	c = H
	goto b
}
func Fn11259(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var q, c, r, s, t, d, u, i, h, v, w, x, j, k, y, z int32
	var f, l, n, A, B, b, g, C, D, E, F, G, H, I, J, K int32
	var o, p, e int32
	_ = t
	q = m.G0
	c = q - 16
	m.G0 = c
	if l0 == 0 {
		goto d
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[271])))
	t = m.Env.PyObject_GetOptionalAttr(m, l0, s, c+4)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	u = m.G1
	i = c + 8
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[272])))
	if h != v {
		goto g
	}
	j = 24
h:
	k = *(*int32)(unsafe.Add(a, uint32(d+j)))
	if k == 0 {
		goto e
	}
	y = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, i, -2147483646, 0)
	a = m.M
	f = y
i:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		b = f
		goto b
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		b = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = f
b:
	if b != 0 {
		goto j
	}
	e = 0
a:
	m.G0 = c + 16
	return e
d:
	B = m.Env.PyDict_New(m)
	a = m.M
	b = B
	goto b
f:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A == 0 {
		goto d
	}
	e = 0
	goto a
e:
	z = m.Env.PyObject_VectorcallDict(m, d, i, int32(-2147483646), int32(0))
	a = m.M
	f = z
	goto i
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h)+85)))
	if w&8 == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+28))
	j = x
	goto h
j:
	g = 0
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[269])))
	E = m.Env.PyObject_SetItem(m, b, D, l4)
	a = m.M
	if E < g {
		goto c
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[270])))
	H = m.Env.PyObject_SetItem(m, b, G, l3)
	a = m.M
	if H < 0 {
		goto c
	}
	if l5 != 0 {
		goto k
	}
	e = b
	goto a
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		e = g
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		e = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	e = g
	goto a
k:
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[273])))
	K = m.Env.PyObject_SetItem(m, b, J, l5)
	a = m.M
	if K <= -1 {
		goto c
	}
	e = b
	goto a
}
func Fn11267(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, s, e, g, t, u, h, v, f, i, w, x, j, y, k, z int32
	var A, B, l, C, D, c, E, F, G, H, I, J, K, L, d, n int32
	var o, p, q, r int32
	b = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if b == 0 {
		goto a
	}
	s = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[274])))
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < g {
		h = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = g + 1
	t = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[274])))
	h = u
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	f = *(*int32)(unsafe.Add(a, uint32(v)+8))
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < i {
		j = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = i + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	x = *(*int32)(unsafe.Add(a, uint32(w)+8))
	j = x
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	y = m.G23
	k = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < k {
		goto f
	}
	z = m.G23
	*(*int32)(unsafe.Add(a, uint32(z))) = k + 1
f:
	A = m.G23
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	B = m.G5
	l = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < l {
		goto g
	}
	C = m.G5
	*(*int32)(unsafe.Add(a, uint32(C))) = l + 1
g:
	D = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		goto b
	}
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[275])))
	G = m.G23
	H = m.Env.PyDict_SetItem(m, c, F, G)
	a = m.M
	if H < 0 {
		goto b
	}
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[276])))
	K = m.G5
	L = m.Env.PyDict_SetItem(m, c, J, K)
	a = m.M
	if L < 0 {
		goto b
	}
	d = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b
	return d
a:
	r = m.G1
	Fn11252(m, r+79472, 1448, r+2891)
	a = m.M
	return 0
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto c
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	if c == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < p {
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn11608(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, g, k, C, l, n, c, D, E, o, p, q, r, b, s, t int32
	var F, d, G, H, I, J, K, h, u, v, e, w, x, y, z, A int32
	var B, f int32
	var i int64
	_ = D
	j = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[277])))
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[278])))
	if k < 1 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if C != 32 {
		goto c
	}
	l = m.G1
	n = k + -1
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[278]))) = n
	c = *(*int32)(unsafe.Add(a, uint32(l+960804+n<<2)+uint32(_consts[284])))
	i = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(c))) = i
	D = m.Env.PyObject_Init(m, c, g)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	b = c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < s {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = s + 1
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < t {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = t + 1
g:
	F = m.G2
	d = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[279])))
	H = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[280])))
	I = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[281])))
	J = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[282])))
	K = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[283])))
	h = Fn11418(m, G, F+6282, H, b, I, J, K)
	a = m.M
	if h == 0 {
		e = b
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < u {
		f = h
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	if v == 0 {
		A = h
		B = b
		goto d
	}
	f = h
a:
	return f
d:
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	f = A
	goto a
b:
	w = m.G1
	Fn11252(m, w+24841, 1940, w+2891)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		f = 0
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	z = 0
	if y != 0 {
		f = z
		goto a
	}
	A = z
	B = e
	goto d
c:
	E = *(*int32)(unsafe.Add(a, uint32(g)+152))
	o = m.T0[E].(func(*base.Module, int32, int32) int32)(m, g, 0)
	a = m.M
	if o != 0 {
		b = o
		goto e
	}
	p = m.G5
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < q {
		e = p
		goto b
	}
	r = m.G5
	*(*int32)(unsafe.Add(a, uint32(r))) = q + 1
	e = r
	goto b
}
func Fn11648(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[285])))
	b = m.Env.X_PyObject_GC_New(m, p)
	a = m.M
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	if l3 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = f + 1
b:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < g {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = g + 1
e:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < i {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = i + 1
f:
	if l5 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < j {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = j + 1
c:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l5
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = r & 655
	switch e + -3 {
	case 0:
		goto g
	case 1:
		c = q + 6468
		goto a
	case 2, 3, 4:
		goto d
	case 5:
		goto h
	default:
	}
	if e == 130 {
		goto i
	}
	if e != 642 {
		goto d
	}
	s = m.G2
	c = s + 6469
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 6471
	goto a
d:
	u = m.G1
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+38636)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k <= 1073741823 {
		goto j
	}
	return 0
g:
	c = 0
	goto a
i:
	t = m.G2
	c = t + 6470
	goto a
j:
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn11649(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var q, c, r, s, t, d, u, i, h, v, w, x, j, k, y, z int32
	var f, l, n, A, B, b, g, C, D, E, F, G, H, I, J, K int32
	var o, p, e int32
	_ = t
	q = m.G0
	c = q - 16
	m.G0 = c
	if l0 == 0 {
		goto d
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[288])))
	t = m.Env.PyObject_GetOptionalAttr(m, l0, s, c+4)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	u = m.G1
	i = c + 8
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[285])))
	if h != v {
		goto g
	}
	j = 24
h:
	k = *(*int32)(unsafe.Add(a, uint32(d+j)))
	if k == 0 {
		goto e
	}
	y = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, i, -2147483646, 0)
	a = m.M
	f = y
i:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		b = f
		goto b
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		b = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = f
b:
	if b != 0 {
		goto j
	}
	e = 0
a:
	m.G0 = c + 16
	return e
d:
	B = m.Env.PyDict_New(m)
	a = m.M
	b = B
	goto b
f:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A == 0 {
		goto d
	}
	e = 0
	goto a
e:
	z = m.Env.PyObject_VectorcallDict(m, d, i, int32(-2147483646), int32(0))
	a = m.M
	f = z
	goto i
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h)+85)))
	if w&8 == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+28))
	j = x
	goto h
j:
	g = 0
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[286])))
	E = m.Env.PyObject_SetItem(m, b, D, l4)
	a = m.M
	if E < g {
		goto c
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[287])))
	H = m.Env.PyObject_SetItem(m, b, G, l3)
	a = m.M
	if H < 0 {
		goto c
	}
	if l5 != 0 {
		goto k
	}
	e = b
	goto a
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		e = g
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		e = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	e = g
	goto a
k:
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[289])))
	K = m.Env.PyObject_SetItem(m, b, J, l5)
	a = m.M
	if K <= -1 {
		goto c
	}
	e = b
	goto a
}
func Fn11740(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var u, b, v, w, l, f, g, d, e, n, o, h, i, x, p, q int32
	var y, j, r, k, s, z, A, B, t, C, D, E, F, G, H, c int32
	_ = F
	u = m.G0
	b = u - 16
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+87)))
	if w&4 == 0 {
		goto c
	}
	l = l5 << 2
	f = l2 + l
	g = 0
d:
	d = g << 2
	e = *(*int32)(unsafe.Add(a, uint32(l0+16+d)))
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if n == 0 {
		goto e
	}
	o = n
	h = f + 4
	i = l4 + l
f:
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if x == e {
		goto g
	}
	p = 4
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	if q != 0 {
		o = q
		h = h + p
		i = i + p
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	y = Fn11741(m, e, l2, f, b+12, l7)
	a = m.M
	switch y + 1 {
	case 0:
		goto h
	default:
	case 2:
		goto i
	}
	if l3 == 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	B = m.Env.PyDict_SetItem(m, l3, e, A)
	a = m.M
	if B == 0 {
		goto a
	}
h:
	c = -1
b:
	m.G0 = b + 16
	return c
c:
	if l3 == 0 {
		goto k
	}
	G = Fn11742(m, l0, l2, l3, l4, l5, l7)
	a = m.M
	c = G
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	C = m.G1
	D = m.G15
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = m.Env.PyErr_Format(m, E, C+102900, b)
	a = m.M
	c = -1
	goto b
m:
	c = 0
	goto b
a:
	t = g + 1
	if t != l6 {
		g = t
		goto d
	}
	goto m
j:
	if l8 == 0 {
		goto l
	}
	goto a
i:
	k = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < s {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = s + 1
n:
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l4+z<<2))) = k
	goto a
g:
	j = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < r {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = r + 1
o:
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	goto a
k:
	H = Fn11743(m, l0, l2, l4, l5, l6, l7, l8)
	a = m.M
	c = H
	goto b
}
func Fn11813(m *base.Module) int32 {
	a := m.M
	var u, b, j, c, d, v, w, x, y, z, A, B, k, e, C, D int32
	var l, E, F, G, H, n, f, I, J, K, L, N, O, o, p, q int32
	var h, r, i, s, t, g int32
	var P int64
	u = m.G0
	b = u - 48
	m.G0 = b
	j = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		g = j
		goto a
	}
	d = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	w = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	x = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	P = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[294])))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = base.I64_rotl(P, int64(32))
	z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[295])))
	A = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[296])))
	B = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[297])))
	k = Fn11819(m, b+12, b+16, z, A, B, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[298]))) = k
	if k == 0 {
		goto b
	}
	e = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C
	D = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D
	l = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	E = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = E
	F = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[295])))
	G = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[302])))
	H = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[303])))
	n = Fn11819(m, b+8, b+16, F, G, H, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[304]))) = n
	if n == 0 {
		goto b
	}
	f = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J
	K = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K
	L = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[295])))
	N = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[308])))
	O = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[309])))
	o = Fn11819(m, b+4, b+16, L, N, O, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[310]))) = o
	if o == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < p {
		g = 0
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	h = 0
	if q == h {
		t = h
		goto c
	}
	g = h
a:
	m.G0 = b + 48
	return g
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = t
	goto a
b:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		g = j
		goto a
	}
	i = -1
	s = r + i
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		g = i
		goto a
	}
	t = i
	goto c
}
func Fn11864(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var u, b, v, w, l, f, g, d, e, n, o, h, i, x, p, q int32
	var y, j, r, k, s, z, A, B, t, C, D, E, F, G, H, c int32
	_ = F
	u = m.G0
	b = u - 16
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+87)))
	if w&4 == 0 {
		goto c
	}
	l = l5 << 2
	f = l2 + l
	g = 0
d:
	d = g << 2
	e = *(*int32)(unsafe.Add(a, uint32(l0+16+d)))
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if n == 0 {
		goto e
	}
	o = n
	h = f + 4
	i = l4 + l
f:
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if x == e {
		goto g
	}
	p = 4
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	if q != 0 {
		o = q
		h = h + p
		i = i + p
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	y = Fn11866(m, e, l2, f, b+12, l7)
	a = m.M
	switch y + 1 {
	case 0:
		goto h
	default:
	case 2:
		goto i
	}
	if l3 == 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	B = m.Env.PyDict_SetItem(m, l3, e, A)
	a = m.M
	if B == 0 {
		goto a
	}
h:
	c = -1
b:
	m.G0 = b + 16
	return c
c:
	if l3 == 0 {
		goto k
	}
	G = Fn11867(m, l0, l2, l3, l4, l5, l7)
	a = m.M
	c = G
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	C = m.G1
	D = m.G15
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = m.Env.PyErr_Format(m, E, C+102900, b)
	a = m.M
	c = -1
	goto b
m:
	c = 0
	goto b
a:
	t = g + 1
	if t != l6 {
		g = t
		goto d
	}
	goto m
j:
	if l8 == 0 {
		goto l
	}
	goto a
i:
	k = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < s {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = s + 1
n:
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l4+z<<2))) = k
	goto a
g:
	j = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < r {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = r + 1
o:
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	goto a
k:
	H = Fn11868(m, l0, l2, l4, l5, l6, l7, l8)
	a = m.M
	c = H
	goto b
}
func Fn11887(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[311])))
	b = m.Env.X_PyObject_GC_New(m, p)
	a = m.M
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	if l2 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = f + 1
b:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
e:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < i {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = i + 1
f:
	if l4 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < j {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = j + 1
c:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l4
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = r & 655
	switch e + -3 {
	case 0:
		goto g
	case 1:
		c = q + 6613
		goto a
	case 2, 3, 4:
		goto d
	case 5:
		goto h
	default:
	}
	if e == 130 {
		goto i
	}
	if e != 642 {
		goto d
	}
	s = m.G2
	c = s + 6614
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 6616
	goto a
d:
	u = m.G1
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+38636)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k <= 1073741823 {
		goto j
	}
	return 0
g:
	c = 0
	goto a
i:
	t = m.G2
	c = t + 6615
	goto a
j:
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn12010(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[312])))
	b = m.Env.X_PyObject_GC_New(m, p)
	a = m.M
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	if l2 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = f + 1
b:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
e:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < i {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = i + 1
f:
	if l4 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < j {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = j + 1
c:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l4
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = r & 655
	switch e + -3 {
	case 0:
		goto g
	case 1:
		c = q + 6682
		goto a
	case 2, 3, 4:
		goto d
	case 5:
		goto h
	default:
	}
	if e == 130 {
		goto i
	}
	if e != 642 {
		goto d
	}
	s = m.G2
	c = s + 6683
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 6685
	goto a
d:
	u = m.G1
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+38636)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k <= 1073741823 {
		goto j
	}
	return 0
g:
	c = 0
	goto a
i:
	t = m.G2
	c = t + 6684
	goto a
j:
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn12032(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, v, w, c, d, e, h, i, f, j, k, x, l, y, g, n int32
	var z, o, p, A, q, B, C, D, E, r, F, G, H, I, J, K int32
	var s, t, L, N, u int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = m.G19
	w = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[312])))
	if b == v {
		goto a
	}
	if b == c {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if d != 0 {
		goto e
	}
	e = b
f:
	if e == 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+128))
	if h != c {
		e = h
		goto f
	}
a:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if p&8 == 0 {
		goto b
	}
	if p&32 != 0 {
		q = 0
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = A
h:
	B = *(*int32)(unsafe.Add(a, uint32(o)+4))
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = m.G1
	E = m.Env.Py_EnterRecursiveCall(m, D+10679)
	a = m.M
	if E == 0 {
		goto i
	}
	return 0
c:
	return u
b:
	if b != c {
		goto j
	}
	s = 24
k:
	t = *(*int32)(unsafe.Add(a, uint32(l0+s)))
	if t == 0 {
		goto d
	}
	L = m.T0[t].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, -2147483647, 0)
	a = m.M
	return L
g:
	y = m.G20
	if c == y {
		goto a
	}
	g = b
l:
	if g == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)+128))
	z = m.G19
	if n != z {
		g = n
		goto l
	}
	goto a
e:
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i < 1 {
		goto b
	}
	f = d + 16
	j = i
m:
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	if k == c {
		goto a
	}
	x = m.G19
	if k == x {
		goto a
	}
	l = j + -1
	if l == 0 {
		goto b
	}
	f = f + 4
	j = l
	goto m
i:
	r = m.T0[B].(func(*base.Module, int32, int32) int32)(m, q, C)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if r != 0 {
		u = r
		goto c
	}
	F = m.Env.PyErr_Occurred(m)
	a = m.M
	if F != 0 {
		return 0
	}
	G = m.G1
	H = m.G16
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	m.Env.PyErr_SetString(m, I, G+42561)
	a = m.M
	return 0
d:
	N = m.Env.PyObject_VectorcallDict(m, l0, l1, int32(-2147483647), int32(0))
	a = m.M
	u = N
	goto c
j:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+85)))
	if J&8 == 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+28))
	s = K
	goto k
}
func Fn12074(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var q, c, r, s, t, d, u, i, h, v, w, x, j, k, y, z int32
	var f, l, n, A, B, b, g, C, D, E, F, G, H, I, J, K int32
	var o, p, e int32
	_ = t
	q = m.G0
	c = q - 16
	m.G0 = c
	if l0 == 0 {
		goto d
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[315])))
	t = m.Env.PyObject_GetOptionalAttr(m, l0, s, c+4)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	u = m.G1
	i = c + 8
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[316])))
	if h != v {
		goto g
	}
	j = 24
h:
	k = *(*int32)(unsafe.Add(a, uint32(d+j)))
	if k == 0 {
		goto e
	}
	y = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, i, -2147483646, 0)
	a = m.M
	f = y
i:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		b = f
		goto b
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		b = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = f
b:
	if b != 0 {
		goto j
	}
	e = 0
a:
	m.G0 = c + 16
	return e
d:
	B = m.Env.PyDict_New(m)
	a = m.M
	b = B
	goto b
f:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A == 0 {
		goto d
	}
	e = 0
	goto a
e:
	z = m.Env.PyObject_VectorcallDict(m, d, i, int32(-2147483646), int32(0))
	a = m.M
	f = z
	goto i
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h)+85)))
	if w&8 == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+28))
	j = x
	goto h
j:
	g = 0
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[313])))
	E = m.Env.PyObject_SetItem(m, b, D, l4)
	a = m.M
	if E < g {
		goto c
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[314])))
	H = m.Env.PyObject_SetItem(m, b, G, l3)
	a = m.M
	if H < 0 {
		goto c
	}
	if l5 != 0 {
		goto k
	}
	e = b
	goto a
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		e = g
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		e = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	e = g
	goto a
k:
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[317])))
	K = m.Env.PyObject_SetItem(m, b, J, l5)
	a = m.M
	if K <= -1 {
		goto c
	}
	e = b
	goto a
}
func Fn12216(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, p, b, f, d, g, h, i, j, q, r, e, s, t, u, v int32
	var w, k, l, x, c int32
	var n int64
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[318])))
	b = m.Env.X_PyObject_GC_New(m, p)
	a = m.M
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	if l2 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = f + 1
b:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
e:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < i {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = i + 1
f:
	if l4 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < j {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = j + 1
c:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l4
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = r & 655
	switch e + -3 {
	case 0:
		goto g
	case 1:
		c = q + 6787
		goto a
	case 2, 3, 4:
		goto d
	case 5:
		goto h
	default:
	}
	if e == 130 {
		goto i
	}
	if e != 642 {
		goto d
	}
	s = m.G2
	c = s + 6788
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
h:
	x = m.G2
	c = x + 6790
	goto a
d:
	u = m.G1
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+38636)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k <= 1073741823 {
		goto j
	}
	return 0
g:
	c = 0
	goto a
i:
	t = m.G2
	c = t + 6789
	goto a
j:
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn12222(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var q, c, r, s, t, d, u, i, h, v, w, x, j, k, y, z int32
	var f, l, n, A, B, b, g, C, D, E, F, G, H, I, J, K int32
	var o, p, e int32
	_ = t
	q = m.G0
	c = q - 16
	m.G0 = c
	if l0 == 0 {
		goto d
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[321])))
	t = m.Env.PyObject_GetOptionalAttr(m, l0, s, c+4)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	u = m.G1
	i = c + 8
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[318])))
	if h != v {
		goto g
	}
	j = 24
h:
	k = *(*int32)(unsafe.Add(a, uint32(d+j)))
	if k == 0 {
		goto e
	}
	y = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, i, -2147483646, 0)
	a = m.M
	f = y
i:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		b = f
		goto b
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		b = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = f
b:
	if b != 0 {
		goto j
	}
	e = 0
a:
	m.G0 = c + 16
	return e
d:
	B = m.Env.PyDict_New(m)
	a = m.M
	b = B
	goto b
f:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A == 0 {
		goto d
	}
	e = 0
	goto a
e:
	z = m.Env.PyObject_VectorcallDict(m, d, i, int32(-2147483646), int32(0))
	a = m.M
	f = z
	goto i
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h)+85)))
	if w&8 == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+28))
	j = x
	goto h
j:
	g = 0
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[319])))
	E = m.Env.PyObject_SetItem(m, b, D, l4)
	a = m.M
	if E < g {
		goto c
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[320])))
	H = m.Env.PyObject_SetItem(m, b, G, l3)
	a = m.M
	if H < 0 {
		goto c
	}
	if l5 != 0 {
		goto k
	}
	e = b
	goto a
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		e = g
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		e = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	e = g
	goto a
k:
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[322])))
	K = m.Env.PyObject_SetItem(m, b, J, l5)
	a = m.M
	if K <= -1 {
		goto c
	}
	e = b
	goto a
}
